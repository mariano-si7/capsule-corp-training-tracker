package rag

import (
	"database/sql"
	"fmt"
	"log"

	"capsule-corp-training/models"
)

const CollectionKnowledgeBase = "knowledge_base"

// Retriever orquesta el Pipeline RAG en 2 Fases (Bi-Encoder + Cross-Encoder Re-ranker) con Qdrant.
type Retriever struct {
	db             *sql.DB
	embedderClient *EmbedderClient
	qdrantClient   *QdrantClient
}

// NewRetriever crea un Retriever integrando el cliente de embeddings y Qdrant.
func NewRetriever(db *sql.DB, embedderClient *EmbedderClient) *Retriever {
	qdrantClient := NewQdrantClient("")
	return &Retriever{
		db:             db,
		embedderClient: embedderClient,
		qdrantClient:   qdrantClient,
	}
}

// Reindex ejecuta una re-indexación completa de la base de conocimiento usando los clientes actuales.
func (r *Retriever) Reindex(knowledgeDir string) (*models.ReindexResponse, error) {
	return ReindexKnowledgeBase(r.db, knowledgeDir, r.embedderClient)
}

// Warmup asegura que la colección en Qdrant esté creada e inicializada.
func (r *Retriever) Warmup() error {
	if err := r.qdrantClient.EnsureCollection(CollectionKnowledgeBase, 384); err != nil {
		log.Printf("[Retriever] Advertencia al verificar colección Qdrant: %v", err)
	}
	return nil
}

// Retrieve ejecuta el Pipeline en 2 Fases:
// Fase 1: Búsqueda vectorial densa en Qdrant para obtener top-10 candidatos.
// Fase 2: Re-ranking cruzado con Cross-Encoder para seleccionar los top-K más relevantes.
func (r *Retriever) Retrieve(query string, topK int) ([]models.ChunkMatch, error) {
	if topK <= 0 {
		topK = 2
	}

	// 1. Vectorizar la consulta del usuario (Bi-Encoder Modelo 1)
	queryVec, err := r.embedderClient.Embed(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener embedding de la consulta: %w", err)
	}

	// 2. FASE 1: Búsqueda vectorial inicial en Qdrant (top-10 candidatos)
	candidatesLimit := topK * 3
	if candidatesLimit < 10 {
		candidatesLimit = 10
	}

	matches, err := r.qdrantClient.Search(CollectionKnowledgeBase, queryVec, candidatesLimit)
	if err != nil || len(matches) == 0 {
		// Fallback: recuperar de base de datos SQLite si Qdrant no tiene datos
		return r.fallbackRetrieveFromDB(queryVec, topK)
	}

	// 3. FASE 2: Re-ranking con Cross-Encoder (Modelo 2)
	candidateDocs := make([]string, len(matches))
	for i, m := range matches {
		if content, ok := m.Payload["content"].(string); ok {
			candidateDocs[i] = content
		}
	}

	reranked, err := r.embedderClient.Rerank(query, candidateDocs, topK)
	if err != nil || len(reranked) == 0 {
		// Si falla el re-ranking, usar los mejores de la Fase 1
		limit := topK
		if limit > len(matches) {
			limit = len(matches)
		}
		results := make([]models.ChunkMatch, limit)
		for i := 0; i < limit; i++ {
			docName, _ := matches[i].Payload["doc_name"].(string)
			secTitle, _ := matches[i].Payload["section_title"].(string)
			cat, _ := matches[i].Payload["category"].(string)
			content, _ := matches[i].Payload["content"].(string)
			results[i] = models.ChunkMatch{
				DocName:      docName,
				SectionTitle: secTitle,
				Category:     cat,
				Content:      content,
				Score:        matches[i].Score,
			}
		}
		return results, nil
	}

	// 4. Mapear resultados re-rankeados a models.ChunkMatch
	finalResults := make([]models.ChunkMatch, len(reranked))
	for i, res := range reranked {
		originalMatch := matches[res.Index]
		docName, _ := originalMatch.Payload["doc_name"].(string)
		secTitle, _ := originalMatch.Payload["section_title"].(string)
		cat, _ := originalMatch.Payload["category"].(string)
		finalResults[i] = models.ChunkMatch{
			DocName:      docName,
			SectionTitle: secTitle,
			Category:     cat,
			Content:      res.Document,
			Score:        res.RelevanceScore,
		}
	}

	return finalResults, nil
}

func (r *Retriever) fallbackRetrieveFromDB(queryVec []float32, topK int) ([]models.ChunkMatch, error) {
	if r.db == nil {
		return nil, nil
	}
	chunks, err := GetAllChunks(r.db)
	if err != nil || len(chunks) == 0 {
		return nil, nil
	}

	type scored struct {
		chunk models.KnowledgeChunk
		score float32
	}
	var list []scored
	for _, c := range chunks {
		list = append(list, scored{chunk: c, score: CosineSimilarity(queryVec, c.Embedding)})
	}

	for i := 0; i < len(list)-1; i++ {
		for j := i + 1; j < len(list); j++ {
			if list[j].score > list[i].score {
				list[i], list[j] = list[j], list[i]
			}
		}
	}

	limit := topK
	if limit > len(list) {
		limit = len(list)
	}

	results := make([]models.ChunkMatch, limit)
	for i := 0; i < limit; i++ {
		results[i] = models.ChunkMatch{
			DocName: list[i].chunk.DocName,
			Content: list[i].chunk.Content,
			Score:   list[i].score,
		}
	}
	return results, nil
}
