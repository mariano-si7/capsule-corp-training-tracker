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

// IngestKnowledgeBase escanea los archivos Markdown de la carpeta knowledgeDir,
// los divide en fragmentos semánticos, calcula sus embeddings y los indexa en SQLite.
// Es idempotente: si la tabla ya contiene fragmentos, no repite el proceso.
func IngestKnowledgeBase(db *sql.DB, knowledgeDir string, embedder *Embedder) (int, error) {
	// 1. Verificación de Idempotencia
	count, err := CountChunks(db)
	if err != nil {
		return 0, fmt.Errorf("error al verificar existencia de chunks: %w", err)
	}
	if count > 0 {
		log.Printf("[RAG Ingestor] Base de conocimiento ya indexada (%d fragmentos disponibles). Omitiendo re-ingesta.", count)
		return count, nil
	}

	// 2. Verificar que el directorio existe
	if _, err := os.Stat(knowledgeDir); os.IsNotExist(err) {
		return 0, fmt.Errorf("el directorio de base de conocimiento no existe: %s", knowledgeDir)
	}

	files, err := os.ReadDir(knowledgeDir)
	if err != nil {
		return 0, fmt.Errorf("error al leer directorio %s: %w", knowledgeDir, err)
	}

	var allChunks []models.KnowledgeChunk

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
		// Dividir en fragmentos de ~180 palabras con solapamiento de 30 palabras
		textChunks := ChunkText(text, 180, 30)

		for i, textChunk := range textChunks {
			vec, err := embedder.Embed(textChunk)
			if err != nil {
				return 0, fmt.Errorf("error al generar embedding para chunk %d de %s: %w", i, file.Name(), err)
			}

			allChunks = append(allChunks, models.KnowledgeChunk{
				DocName:    file.Name(),
				ChunkIndex: i,
				Content:    textChunk,
				Embedding:  vec,
			})
		}
	}

	if len(allChunks) == 0 {
		log.Println("[RAG Ingestor] No se encontraron documentos Markdown para indexar.")
		return 0, nil
	}

	// 3. Guardar en SQLite
	if err := SaveChunks(db, allChunks); err != nil {
		return 0, fmt.Errorf("error al persistir fragmentos en SQLite: %w", err)
	}

	log.Printf("[RAG Ingestor] Ingesta completada con éxito: %d fragmentos vectorizados e indexados en SQLite.", len(allChunks))
	return len(allChunks), nil
}
