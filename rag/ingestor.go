package rag

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"capsule-corp-training/models"
)

// IngestKnowledgeBase escanea los documentos Markdown, los divide en fragmentos,
// genera embeddings usando EmbedderClient y los indexa tanto en Qdrant como en la base relacional.
func IngestKnowledgeBase(db *sql.DB, knowledgeDir string, embedderClient *EmbedderClient) (int, error) {
	qdrantClient := NewQdrantClient("http://localhost:6333")
	_ = qdrantClient.EnsureCollection(CollectionKnowledgeBase, 384)

	// Verificar si el directorio existe
	if _, err := os.Stat(knowledgeDir); os.IsNotExist(err) {
		return 0, fmt.Errorf("el directorio de base de conocimiento no existe: %s", knowledgeDir)
	}

	files, err := os.ReadDir(knowledgeDir)
	if err != nil {
		return 0, fmt.Errorf("error al leer directorio %s: %w", knowledgeDir, err)
	}

	var allChunks []models.KnowledgeChunk
	var qdrantPoints []QdrantPoint
	pointID := 1

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".md") {
			continue
		}

		filePath := filepath.Join(knowledgeDir, file.Name())
		contentBytes, err := os.ReadFile(filePath)
		if err != nil {
			return 0, fmt.Errorf("error al leer archivo %s: %w", filePath, err)
		}

		text := string(contentBytes)
		textChunks := ChunkText(text, 180, 30)

		// Batch de embeddings
		embeddings, err := embedderClient.GetEmbeddings(textChunks)
		if err != nil {
			return 0, fmt.Errorf("error al obtener embeddings para %s: %w", file.Name(), err)
		}

		for i, textChunk := range textChunks {
			vec := embeddings[i]
			allChunks = append(allChunks, models.KnowledgeChunk{
				DocName:    file.Name(),
				ChunkIndex: i,
				Content:    textChunk,
				Embedding:  vec,
			})

			qdrantPoints = append(qdrantPoints, QdrantPoint{
				ID:     pointID,
				Vector: vec,
				Payload: map[string]interface{}{
					"doc_name":    file.Name(),
					"chunk_index": i,
					"content":     textChunk,
				},
			})
			pointID++
		}
	}

	if len(allChunks) == 0 {
		log.Println("[RAG Ingestor] No se encontraron documentos Markdown para indexar.")
		return 0, nil
	}

	// Indexar en Qdrant
	if err := qdrantClient.UpsertPoints(CollectionKnowledgeBase, qdrantPoints); err != nil {
		log.Printf("[RAG Ingestor] Advertencia al indexar en Qdrant: %v", err)
	} else {
		log.Printf("[RAG Ingestor] %d vectores indexados exitosamente en colección Qdrant '%s'.", len(qdrantPoints), CollectionKnowledgeBase)
	}

	// Persistencia de respaldo en BD si la tabla existe
	if db != nil {
		_ = SaveChunks(db, allChunks)
	}

	return len(allChunks), nil
}
