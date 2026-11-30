package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
)

// RerankResultItem es un resultado retornado por el Cross-Encoder Re-ranker.
type RerankResultItem struct {
	Index          int     `json:"index"`
	RelevanceScore float32 `json:"relevance_score"`
	Document       string  `json:"document"`
}

// EmbedderClient se comunica con el microservicio en Docker (FastAPI) para generar
// embeddings con BGE-Small (Bi-Encoder) y re-ranking con BGE-Reranker (Cross-Encoder).
type EmbedderClient struct {
	baseURL    string
	httpClient *http.Client
	fallback   *Embedder
}

// NewEmbedderClient crea una nueva instancia del cliente de embeddings.
// Usa Dialer con timeout corto (1.5s) para fallback inmediato si Docker no está arriba,
// pero permite hasta 20s por inferencia en lote cuando el microservicio responde.
func NewEmbedderClient(baseURL string) *EmbedderClient {
	if baseURL == "" {
		baseURL = "http://localhost:8000"
	}
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: 1500 * time.Millisecond,
		}).DialContext,
	}
	return &EmbedderClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout:   20 * time.Second,
			Transport: transport,
		},
		fallback: NewEmbedder(""),
	}
}

// GetEmbeddings llama al endpoint POST /embeddings del microservicio.
func (c *EmbedderClient) GetEmbeddings(texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()

	payload := map[string]interface{}{
		"texts": texts,
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/embeddings", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			var res struct {
				Embeddings [][]float32 `json:"embeddings"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&res); err == nil && len(res.Embeddings) == len(texts) {
				return res.Embeddings, nil
			}
		}
	}

	// Fallback determinista local en Go si el microservicio está iniciando
	embeddings := make([][]float32, len(texts))
	for i, t := range texts {
		vec, err := c.fallback.Embed(t)
		if err != nil {
			return nil, fmt.Errorf("error en fallback embedding: %w", err)
		}
		embeddings[i] = vec
	}

	return embeddings, nil
}

// Embed genera el vector para un único texto.
func (c *EmbedderClient) Embed(text string) ([]float32, error) {
	res, err := c.GetEmbeddings([]string{text})
	if err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("no se obtuvo embedding")
	}
	return res[0], nil
}

// Rerank ejecuta la Fase 2 del RAG usando el Cross-Encoder (POST /rerank).
func (c *EmbedderClient) Rerank(query string, documents []string, topN int) ([]RerankResultItem, error) {
	if len(documents) == 0 {
		return []RerankResultItem{}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	payload := map[string]interface{}{
		"query":     query,
		"documents": documents,
		"top_n":     topN,
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/rerank", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			var res struct {
				Results []RerankResultItem `json:"results"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&res); err == nil && len(res.Results) > 0 {
				return res.Results, nil
			}
		}
	}

	// Fallback determinista: puntuar usando similitud coseno del embedder local
	queryVec, _ := c.fallback.Embed(query)
	var items []RerankResultItem
	for i, doc := range documents {
		docVec, _ := c.fallback.Embed(doc)
		score := CosineSimilarity(queryVec, docVec)
		items = append(items, RerankResultItem{
			Index:          i,
			RelevanceScore: score,
			Document:       doc,
		})
	}

	// Ordenar descendente
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].RelevanceScore > items[i].RelevanceScore {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	if topN > len(items) {
		topN = len(items)
	}

	return items[:topN], nil
}
