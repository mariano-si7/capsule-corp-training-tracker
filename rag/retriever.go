package rag

import (
	"database/sql"
	"fmt"
	"sort"
	"sync"

	"capsule-corp-training/models"
)

// Retriever encapsula la búsqueda semántica sobre la base de conocimiento de calistenia.
type Retriever struct {
	db       *sql.DB
	embedder *Embedder
	mu       sync.RWMutex
	cache    []models.KnowledgeChunk
}

// NewRetriever inicializa el buscador vectorial con caché en memoria para máxima velocidad.
func NewRetriever(db *sql.DB, embedder *Embedder) *Retriever {
	return &Retriever{
		db:       db,
		embedder: embedder,
	}
}

// Warmup carga los fragmentos desde SQLite a memoria para que las búsquedas tomen < 1 milisegundo.
func (r *Retriever) Warmup() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	chunks, err := GetAllChunks(r.db)
	if err != nil {
		return fmt.Errorf("error al precargar chunks en memoria: %w", err)
	}
	r.cache = chunks
	return nil
}

// Retrieve busca los topK fragmentos más relevantes para una consulta dada.
func (r *Retriever) Retrieve(query string, topK int) ([]models.ChunkMatch, error) {
	if topK <= 0 {
		topK = 2
	}

	// 1. Vectorizar la consulta
	queryVec, err := r.embedder.Embed(query)
	if err != nil {
		return nil, fmt.Errorf("error al vectorizar consulta: %w", err)
	}

	// 2. Obtener fragmentos (de memoria si está disponible, o de SQLite)
	r.mu.RLock()
	chunks := r.cache
	r.mu.RUnlock()

	if len(chunks) == 0 {
		var err error
		chunks, err = GetAllChunks(r.db)
		if err != nil {
			return nil, fmt.Errorf("error al obtener chunks para recuperación: %w", err)
		}
	}

	if len(chunks) == 0 {
		return nil, nil
	}

	// 3. Calcular similitud coseno con cada fragmento
	type scoredChunk struct {
		chunk models.KnowledgeChunk
		score float32
	}

	scored := make([]scoredChunk, len(chunks))
	for i, chunk := range chunks {
		similarity := CosineSimilarity(queryVec, chunk.Embedding)
		scored[i] = scoredChunk{
			chunk: chunk,
			score: similarity,
		}
	}

	// 4. Ordenar de mayor a menor similitud
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	// 5. Retornar los topK mejores resultados
	limit := topK
	if limit > len(scored) {
		limit = len(scored)
	}

	results := make([]models.ChunkMatch, limit)
	for i := 0; i < limit; i++ {
		results[i] = models.ChunkMatch{
			DocName: scored[i].chunk.DocName,
			Content: scored[i].chunk.Content,
			Score:   scored[i].score,
		}
	}

	return results, nil
}
