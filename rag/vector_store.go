package rag

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"capsule-corp-training/models"
)

// SaveChunks reemplaza y guarda los fragmentos con sus embeddings en la base relacional dentro de una transacción.
func SaveChunks(db *sql.DB, chunks []models.KnowledgeChunk) error {
	if len(chunks) == 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("error al iniciar transacción para guardar chunks: %w", err)
	}
	defer tx.Rollback()

	// Limpiar fragmentos anteriores para garantizar idempotencia en re-ingesta
	if _, err := tx.Exec("DELETE FROM knowledge_chunks"); err != nil {
		return fmt.Errorf("error al limpiar knowledge_chunks previos: %w", err)
	}

	query := `
		INSERT INTO knowledge_chunks (doc_name, chunk_index, content, embedding)
		VALUES (?, ?, ?, ?)
	`
	stmt, err := tx.Prepare(query)
	if err != nil {
		return fmt.Errorf("error al preparar sentencia de inserción de chunks: %w", err)
	}
	defer stmt.Close()

	for _, chunk := range chunks {
		embeddingJSON, err := json.Marshal(chunk.Embedding)
		if err != nil {
			return fmt.Errorf("error al serializar vector de embedding a JSON: %w", err)
		}

		if _, err := stmt.Exec(chunk.DocName, chunk.ChunkIndex, chunk.Content, string(embeddingJSON)); err != nil {
			return fmt.Errorf("error al insertar chunk %d de %s: %w", chunk.ChunkIndex, chunk.DocName, err)
		}
	}

	return tx.Commit()
}

// GetAllChunks lee todos los fragmentos indexados en la base de datos relacional (Firebird 5 / SQLite) y deserializa sus vectores.
func GetAllChunks(db *sql.DB) ([]models.KnowledgeChunk, error) {
	query := `SELECT id, doc_name, chunk_index, content, embedding, created_at FROM knowledge_chunks ORDER BY id ASC`
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al consultar knowledge_chunks: %w", err)
	}
	defer rows.Close()

	var chunks []models.KnowledgeChunk
	for rows.Next() {
		var c models.KnowledgeChunk
		var embeddingStr string

		if err := rows.Scan(&c.ID, &c.DocName, &c.ChunkIndex, &c.Content, &embeddingStr, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("error al escanear knowledge_chunk: %w", err)
		}

		if err := json.Unmarshal([]byte(embeddingStr), &c.Embedding); err != nil {
			return nil, fmt.Errorf("error al deserializar embedding del chunk %d: %w", c.ID, err)
		}

		chunks = append(chunks, c)
	}

	return chunks, rows.Err()
}

// CountChunks retorna la cantidad total de fragmentos indexados.
func CountChunks(db *sql.DB) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM knowledge_chunks").Scan(&count)
	return count, err
}
