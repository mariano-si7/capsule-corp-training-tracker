package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// QdrantPoint representa un vector y su carga de metadatos en Qdrant.
type QdrantPoint struct {
	ID      int                    `json:"id"`
	Vector  []float32              `json:"vector"`
	Payload map[string]interface{} `json:"payload"`
}

// QdrantMatch representa una coincidencia devuelta por la búsqueda en Qdrant.
type QdrantMatch struct {
	ID      int                    `json:"id"`
	Score   float32                `json:"score"`
	Payload map[string]interface{} `json:"payload"`
}

// QdrantClient interactúa con la API REST de Qdrant (puerto 6333) con fallback en memoria.
type QdrantClient struct {
	baseURL    string
	httpClient *http.Client
	mu         sync.RWMutex
	memStore   map[string][]QdrantPoint // Fallback en memoria si Qdrant está offline
}

// NewQdrantClient crea un nuevo cliente para Qdrant con dial timeout corto para fallback rápido.
func NewQdrantClient(baseURL string) *QdrantClient {
	if baseURL == "" {
		baseURL = os.Getenv("QDRANT_URL")
		if baseURL == "" {
			baseURL = "http://localhost:6333"
		}
	}
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: 1500 * time.Millisecond,
		}).DialContext,
	}
	return &QdrantClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout:   12 * time.Second,
			Transport: transport,
		},
		memStore: make(map[string][]QdrantPoint),
	}
}

// EnsureCollection verifica si la colección existe en Qdrant o la crea con 384 dimensiones y métrica Coseno.
func (q *QdrantClient) EnsureCollection(collectionName string, vectorSize int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 1. Verificar si ya existe
	checkURL := fmt.Sprintf("%s/collections/%s", q.baseURL, collectionName)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, checkURL, nil)
	resp, err := q.httpClient.Do(req)
	if err == nil {
		statusCode := resp.StatusCode
		resp.Body.Close()
		if statusCode == http.StatusOK {
			return nil
		}
	}

	// 2. Crear colección si no existe
	createPayload := map[string]interface{}{
		"vectors": map[string]interface{}{
			"size":     vectorSize,
			"distance": "Cosine",
		},
	}
	body, _ := json.Marshal(createPayload)
	putReq, _ := http.NewRequestWithContext(ctx, http.MethodPut, checkURL, bytes.NewBuffer(body))
	putReq.Header.Set("Content-Type", "application/json")
	putResp, err := q.httpClient.Do(putReq)
	if err == nil {
		defer putResp.Body.Close()
		if putResp.StatusCode == http.StatusOK {
			return nil
		}
	}

	// Fallback silencioso en memoria
	q.mu.Lock()
	if _, ok := q.memStore[collectionName]; !ok {
		q.memStore[collectionName] = make([]QdrantPoint, 0)
	}
	q.mu.Unlock()

	return nil
}

// DeleteCollection elimina una colección completa en Qdrant (útil para re-indexación limpia).
func (q *QdrantClient) DeleteCollection(collectionName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	delURL := fmt.Sprintf("%s/collections/%s", q.baseURL, collectionName)
	req, _ := http.NewRequestWithContext(ctx, http.MethodDelete, delURL, nil)
	resp, err := q.httpClient.Do(req)
	if err == nil {
		resp.Body.Close()
	}

	q.mu.Lock()
	delete(q.memStore, collectionName)
	q.mu.Unlock()

	return nil
}

// RecreateCollection elimina y vuelve a crear una colección en Qdrant con las dimensiones indicadas.
func (q *QdrantClient) RecreateCollection(collectionName string, vectorSize int) error {
	_ = q.DeleteCollection(collectionName)
	return q.EnsureCollection(collectionName, vectorSize)
}

// EnsureCollectionStrict verifica o crea la colección en Qdrant propagando errores HTTP o de conexión.
func (q *QdrantClient) EnsureCollectionStrict(collectionName string, vectorSize int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	checkURL := fmt.Sprintf("%s/collections/%s", q.baseURL, collectionName)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checkURL, nil)
	if err != nil {
		return fmt.Errorf("error al construir petición GET a Qdrant: %w", err)
	}
	resp, err := q.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error de conexión con Qdrant al verificar colección %s: %w", collectionName, err)
	}
	checkBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	statusCode := resp.StatusCode
	resp.Body.Close()

	if statusCode == http.StatusOK {
		return nil
	}
	if statusCode != http.StatusNotFound {
		return fmt.Errorf("Qdrant devolvió HTTP %d al verificar colección %s: %s", statusCode, collectionName, strings.TrimSpace(string(checkBody)))
	}

	createPayload := map[string]interface{}{
		"vectors": map[string]interface{}{
			"size":     vectorSize,
			"distance": "Cosine",
		},
	}
	body, err := json.Marshal(createPayload)
	if err != nil {
		return fmt.Errorf("error al serializar configuración de colección Qdrant: %w", err)
	}
	putReq, err := http.NewRequestWithContext(ctx, http.MethodPut, checkURL, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error al construir petición PUT a Qdrant: %w", err)
	}
	putReq.Header.Set("Content-Type", "application/json")
	putResp, err := q.httpClient.Do(putReq)
	if err != nil {
		return fmt.Errorf("error de conexión con Qdrant al crear colección %s: %w", collectionName, err)
	}
	putBody, _ := io.ReadAll(io.LimitReader(putResp.Body, 512))
	putStatus := putResp.StatusCode
	putResp.Body.Close()

	if putStatus < 200 || putStatus >= 300 {
		return fmt.Errorf("Qdrant devolvió HTTP %d al crear colección %s: %s", putStatus, collectionName, strings.TrimSpace(string(putBody)))
	}
	return nil
}

// DeleteCollectionStrict elimina una colección en Qdrant propagando errores HTTP o de conexión.
func (q *QdrantClient) DeleteCollectionStrict(collectionName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	delURL := fmt.Sprintf("%s/collections/%s", q.baseURL, collectionName)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, delURL, nil)
	if err != nil {
		return fmt.Errorf("error al construir petición DELETE a Qdrant: %w", err)
	}
	resp, err := q.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error de conexión con Qdrant al eliminar colección %s: %w", collectionName, err)
	}
	delBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	statusCode := resp.StatusCode
	resp.Body.Close()

	if statusCode != http.StatusNotFound && (statusCode < 200 || statusCode >= 300) {
		return fmt.Errorf("Qdrant devolvió HTTP %d al eliminar colección %s: %s", statusCode, collectionName, strings.TrimSpace(string(delBody)))
	}

	q.mu.Lock()
	delete(q.memStore, collectionName)
	q.mu.Unlock()
	return nil
}

// RecreateCollectionStrict elimina y vuelve a crear una colección en Qdrant sin ocultar errores.
func (q *QdrantClient) RecreateCollectionStrict(collectionName string, vectorSize int) error {
	if err := q.DeleteCollectionStrict(collectionName); err != nil {
		return err
	}
	return q.EnsureCollectionStrict(collectionName, vectorSize)
}

// UpsertPointsStrict inserta o actualiza puntos vectoriales en Qdrant propagando errores HTTP o de conexión.
func (q *QdrantClient) UpsertPointsStrict(collectionName string, points []QdrantPoint) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/collections/%s/points", q.baseURL, collectionName)
	payload := map[string]interface{}{
		"points": points,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error al serializar puntos para Qdrant: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error al construir petición PUT de puntos a Qdrant: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error de conexión con Qdrant al indexar puntos en %s: %w", collectionName, err)
	}
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	statusCode := resp.StatusCode
	resp.Body.Close()

	if statusCode < 200 || statusCode >= 300 {
		return fmt.Errorf("Qdrant devolvió HTTP %d al indexar puntos en %s: %s", statusCode, collectionName, strings.TrimSpace(string(respBody)))
	}
	return nil
}

// UpsertPoints inserta o actualiza puntos vectoriales en la colección de Qdrant.
func (q *QdrantClient) UpsertPoints(collectionName string, points []QdrantPoint) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/collections/%s/points", q.baseURL, collectionName)
	payload := map[string]interface{}{
		"points": points,
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.httpClient.Do(req)
	if err == nil {
		statusCode := resp.StatusCode
		resp.Body.Close()
		if statusCode == http.StatusOK {
			return nil
		}
	}

	// Guardar en memoria para fallback
	q.mu.Lock()
	q.memStore[collectionName] = append(q.memStore[collectionName], points...)
	q.mu.Unlock()

	return nil
}

// Search busca los vectores más cercanos al vector de consulta (Fase 1 de RAG).
func (q *QdrantClient) Search(collectionName string, vector []float32, limit int) ([]QdrantMatch, error) {
	if limit <= 0 {
		limit = 10
	}

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/collections/%s/points/search", q.baseURL, collectionName)
	searchBody := map[string]interface{}{
		"vector":       vector,
		"limit":        limit,
		"with_payload": true,
	}
	body, _ := json.Marshal(searchBody)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.httpClient.Do(req)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			respBytes, _ := io.ReadAll(resp.Body)
			var qdrantResp struct {
				Result []struct {
					ID      int                    `json:"id"`
					Score   float32                `json:"score"`
					Payload map[string]interface{} `json:"payload"`
				} `json:"result"`
			}
			if err := json.Unmarshal(respBytes, &qdrantResp); err == nil && len(qdrantResp.Result) > 0 {
				matches := make([]QdrantMatch, len(qdrantResp.Result))
				for i, r := range qdrantResp.Result {
					matches[i] = QdrantMatch{
						ID:      r.ID,
						Score:   r.Score,
						Payload: r.Payload,
					}
				}
				return matches, nil
			}
		}
	}

	// Fallback en memoria si Qdrant no respondió
	q.mu.RLock()
	points := q.memStore[collectionName]
	q.mu.RUnlock()

	if len(points) == 0 {
		return []QdrantMatch{}, nil
	}

	type scored struct {
		p     QdrantPoint
		score float32
	}
	var scoredList []scored
	for _, p := range points {
		score := CosineSimilarity(vector, p.Vector)
		scoredList = append(scoredList, scored{p: p, score: score})
	}

	// Ordenar descendente
	for i := 0; i < len(scoredList)-1; i++ {
		for j := i + 1; j < len(scoredList); j++ {
			if scoredList[j].score > scoredList[i].score {
				scoredList[i], scoredList[j] = scoredList[j], scoredList[i]
			}
		}
	}

	maxResults := limit
	if maxResults > len(scoredList) {
		maxResults = len(scoredList)
	}

	matches := make([]QdrantMatch, maxResults)
	for i := 0; i < maxResults; i++ {
		matches[i] = QdrantMatch{
			ID:      scoredList[i].p.ID,
			Score:   scoredList[i].score,
			Payload: scoredList[i].p.Payload,
		}
	}

	return matches, nil
}
