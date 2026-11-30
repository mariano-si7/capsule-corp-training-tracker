package rag

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"capsule-corp-training/models"
)

// IngestKnowledgeBase escanea los documentos Markdown en orden alfabético, aplica chunking semántico,
// genera embeddings usando EmbedderClient y los indexa con metadatos en Qdrant y respaldo relacional.
func IngestKnowledgeBase(db *sql.DB, knowledgeDir string, embedderClient *EmbedderClient) (int, error) {
	chunksCount, _, err := ingestInternal(db, knowledgeDir, embedderClient, false)
	return chunksCount, err
}

// ReindexKnowledgeBase limpia y recrea la colección en Qdrant antes de re-ingestar toda la base documental.
func ReindexKnowledgeBase(db *sql.DB, knowledgeDir string, embedderClient *EmbedderClient) (*models.ReindexResponse, error) {
	start := time.Now()
	chunksCount, docsCount, err := ingestInternal(db, knowledgeDir, embedderClient, true)
	if err != nil {
		return nil, err
	}
	elapsed := time.Since(start)

	return &models.ReindexResponse{
		DocumentsIndexed:  docsCount,
		ChunksIndexed:     chunksCount,
		VectorCollection:  CollectionKnowledgeBase,
		DurationMs:        elapsed.Milliseconds(),
		IngestionDuration: fmt.Sprintf("%.2fs", elapsed.Seconds()),
		Message:           fmt.Sprintf("Base de conocimiento re-indexada con éxito: %d documentos y %d fragmentos vectoriales en Qdrant.", docsCount, chunksCount),
	}, nil
}

func ingestInternal(db *sql.DB, knowledgeDir string, embedderClient *EmbedderClient, recreate bool) (int, int, error) {
	info, err := os.Stat(knowledgeDir)
	if err != nil {
		return 0, 0, fmt.Errorf("el directorio de base de conocimiento no existe o no es accesible (%s): %w", knowledgeDir, err)
	}
	if !info.IsDir() {
		return 0, 0, fmt.Errorf("la ruta de base de conocimiento no es un directorio: %s", knowledgeDir)
	}

	qdrantURL := os.Getenv("QDRANT_URL")
	if qdrantURL == "" {
		qdrantURL = "http://localhost:6333"
	}
	qdrantClient := NewQdrantClient(qdrantURL)

	if recreate {
		if err := qdrantClient.RecreateCollectionStrict(CollectionKnowledgeBase, 384); err != nil {
			return 0, 0, fmt.Errorf("error al recrear colección en Qdrant: %w", err)
		}
	} else {
		if err := qdrantClient.EnsureCollection(CollectionKnowledgeBase, 384); err != nil {
			log.Printf("[RAG Ingestor] Advertencia al asegurar colección en Qdrant: %v", err)
		}
	}

	files, err := os.ReadDir(knowledgeDir)
	if err != nil {
		return 0, 0, fmt.Errorf("error al leer directorio %s: %w", knowledgeDir, err)
	}

	// Ordenar archivos para asignación determinista de IDs de puntos en Qdrant
	sort.Slice(files, func(i, j int) bool {
		return files[i].Name() < files[j].Name()
	})

	var allChunks []models.KnowledgeChunk
	var qdrantPoints []QdrantPoint
	pointID := 1
	docsCount := 0

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".md") {
			continue
		}

		filePath := filepath.Join(knowledgeDir, file.Name())
		contentBytes, err := os.ReadFile(filePath)
		if err != nil {
			return 0, 0, fmt.Errorf("error al leer archivo %s: %w", filePath, err)
		}

		docsCount++
		semanticChunks := ChunkMarkdownDocument(file.Name(), string(contentBytes))
		if len(semanticChunks) == 0 {
			continue
		}

		texts := make([]string, len(semanticChunks))
		for i, sc := range semanticChunks {
			texts[i] = sc.Content
		}

		// Batch de embeddings vía FastEmbed Bi-Encoder
		embeddings, err := embedderClient.GetEmbeddings(texts)
		if err != nil {
			return 0, 0, fmt.Errorf("error al obtener embeddings para %s: %w", file.Name(), err)
		}

		for i, sc := range semanticChunks {
			vec := embeddings[i]
			allChunks = append(allChunks, models.KnowledgeChunk{
				DocName:    sc.DocName,
				ChunkIndex: i,
				Content:    sc.Content,
				Embedding:  vec,
			})

			qdrantPoints = append(qdrantPoints, QdrantPoint{
				ID:     pointID,
				Vector: vec,
				Payload: map[string]interface{}{
					"doc_name":      sc.DocName,
					"chunk_index":   i,
					"category":      sc.Category,
					"section_title": sc.SectionTitle,
					"exercise_tags": sc.ExerciseTags,
					"content":       sc.Content,
				},
			})
			pointID++
		}
	}

	if len(allChunks) == 0 {
		log.Println("[RAG Ingestor] No se encontraron documentos Markdown para indexar.")
		return 0, 0, nil
	}

	// Indexar en Qdrant
	if recreate {
		if err := qdrantClient.UpsertPointsStrict(CollectionKnowledgeBase, qdrantPoints); err != nil {
			return 0, 0, fmt.Errorf("error al indexar fragmentos en Qdrant: %w", err)
		}
		log.Printf("[RAG Ingestor] %d fragmentos semánticos (%d docs) indexados exitosamente en Qdrant '%s'.", len(qdrantPoints), docsCount, CollectionKnowledgeBase)
	} else {
		if err := qdrantClient.UpsertPoints(CollectionKnowledgeBase, qdrantPoints); err != nil {
			log.Printf("[RAG Ingestor] Advertencia al indexar en Qdrant: %v", err)
		} else {
			log.Printf("[RAG Ingestor] %d fragmentos semánticos (%d docs) indexados exitosamente en Qdrant '%s'.", len(qdrantPoints), docsCount, CollectionKnowledgeBase)
		}
	}

	// Persistencia de respaldo en BD relacional (Firebird / SQLite)
	if db != nil {
		if err := SaveChunks(db, allChunks); err != nil {
			log.Printf("[RAG Ingestor] Error al guardar chunks en BD relacional: %v", err)
			return 0, 0, fmt.Errorf("error al guardar chunks en base de datos relacional: %w", err)
		}
	}

	return len(allChunks), docsCount, nil
}
