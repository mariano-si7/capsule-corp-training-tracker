package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"net/http"
	"strings"
	"time"
)

// Embedder gestiona la vectorización de texto, intentando conectar con llama.cpp
// y ofreciendo un fallback determinista en Go puro si el modelo local no tiene embeddings activos.
type Embedder struct {
	endpoint   string
	dimensions int
	httpClient *http.Client
}

// NewEmbedder crea una instancia con dimensión estándar (384 float32).
func NewEmbedder(endpoint string) *Embedder {
	if endpoint == "" {
		endpoint = "http://127.0.0.1:8080/v1/embeddings"
	}
	return &Embedder{
		endpoint:   endpoint,
		dimensions: 384,
		httpClient: &http.Client{Timeout: 3 * time.Second},
	}
}

// openAIEmbedRequest define el payload para /v1/embeddings
type openAIEmbedRequest struct {
	Model string `json:"model"`
	Input string `json:"input"`
}

type openAIEmbedResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// Embed genera un vector denso de 384 flotantes normalizado a norma unitaria.
func (e *Embedder) Embed(text string) ([]float32, error) {
	cleanText := strings.TrimSpace(text)
	if cleanText == "" {
		return make([]float32, e.dimensions), nil
	}

	// 1. Intentar llamar al endpoint de embeddings de llama.cpp
	vec, err := e.callRemoteEmbeddings(cleanText)
	if err == nil && len(vec) > 0 {
		return normalizeVector(vec), nil
	}

	// 2. Degradación Elegante (Fallback Local en Go Puro):
	// Generador semántico denso basado en n-gramas y feature hashing a 384 dimensiones.
	return e.generateDeterministicVector(cleanText), nil
}

func (e *Embedder) callRemoteEmbeddings(text string) ([]float32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	payload := openAIEmbedRequest{
		Model: "local",
		Input: text,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code %d", resp.StatusCode)
	}

	var embedResp openAIEmbedResponse
	if err := json.NewDecoder(resp.Body).Decode(&embedResp); err != nil {
		return nil, err
	}

	if len(embedResp.Data) == 0 || len(embedResp.Data[0].Embedding) == 0 {
		return nil, fmt.Errorf("embedding vacío devuelto por el servidor")
	}

	return embedResp.Data[0].Embedding, nil
}

// generateDeterministicVector proyecta texto a un vector denso de 384 dimensiones
// combinando frecuencias de palabras, pares de palabras (bigramas) y hashing semántico.
func (e *Embedder) generateDeterministicVector(text string) []float32 {
	vector := make([]float32, e.dimensions)
	words := strings.Fields(strings.ToLower(text))

	// Ponderar términos clave y unigramas
	for _, word := range words {
		// Limpiar puntuación
		cleanWord := strings.Trim(word, ".,;:!?()[]\"'")
		if len(cleanWord) == 0 {
			continue
		}

		h := fnv.New32a()
		h.Write([]byte(cleanWord))
		hashVal := h.Sum32()

		idx := int(hashVal % uint32(e.dimensions))
		vector[idx] += 1.0

		// Signo alternado para balancear colisiones
		altIdx := int((hashVal >> 16) % uint32(e.dimensions))
		vector[altIdx] += 0.5
	}

	// Ponderar bigramas para capturar relaciones semánticas ("sobrecarga progresiva", "fondo paralelas")
	for i := 0; i < len(words)-1; i++ {
		bigram := words[i] + "_" + words[i+1]
		h := fnv.New32a()
		h.Write([]byte(bigram))
		hashVal := h.Sum32()

		idx := int(hashVal % uint32(e.dimensions))
		vector[idx] += 1.5
	}

	return normalizeVector(vector)
}

// normalizeVector convierte un vector a magnitud unitaria (||V|| = 1.0)
func normalizeVector(v []float32) []float32 {
	var sumSquares float64
	for _, val := range v {
		sumSquares += float64(val) * float64(val)
	}

	norm := math.Sqrt(sumSquares)
	if norm == 0 {
		return v
	}

	normalized := make([]float32, len(v))
	for i, val := range v {
		normalized[i] = float32(float64(val) / norm)
	}
	return normalized
}
