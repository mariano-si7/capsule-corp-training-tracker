package rag

import (
	"math"
)

// CosineSimilarity calcula la similitud coseno entre dos vectores numéricos de igual dimensión:
// Cosine(A, B) = (A · B) / (||A|| * ||B||)
// Devuelve un valor en el rango [-1.0, 1.0], donde 1.0 indica máxima similitud de dirección.
func CosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}

	var dotProduct float64
	var normA float64
	var normB float64

	for i := 0; i < len(a); i++ {
		valA := float64(a[i])
		valB := float64(b[i])

		dotProduct += valA * valB
		normA += valA * valA
		normB += valB * valB
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	similarity := dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))

	// Control de precisión por desbordamiento de punto flotante
	if similarity > 1.0 {
		return 1.0
	}
	if similarity < -1.0 {
		return -1.0
	}

	return float32(similarity)
}
