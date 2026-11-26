package rag

import (
	"os"
	"testing"

	"capsule-corp-training/database"
)

func TestCosineSimilarity(t *testing.T) {
	// Vectores idénticos -> 1.0
	v1 := []float32{1.0, 2.0, 3.0}
	v2 := []float32{1.0, 2.0, 3.0}
	sim := CosineSimilarity(v1, v2)
	if sim < 0.99 || sim > 1.01 {
		t.Errorf("Se esperaba similitud 1.0 para vectores idénticos, obtenida: %f", sim)
	}

	// Vectores ortogonales -> 0.0
	vOrth1 := []float32{1.0, 0.0}
	vOrth2 := []float32{0.0, 1.0}
	simOrth := CosineSimilarity(vOrth1, vOrth2)
	if simOrth != 0.0 {
		t.Errorf("Se esperaba similitud 0.0 para vectores ortogonales, obtenida: %f", simOrth)
	}

	// Vectores opuestos -> -1.0
	vOp1 := []float32{1.0, 0.0}
	vOp2 := []float32{-1.0, 0.0}
	simOp := CosineSimilarity(vOp1, vOp2)
	if simOp < -1.01 || simOp > -0.99 {
		t.Errorf("Se esperaba similitud -1.0 para vectores opuestos, obtenida: %f", simOp)
	}
}

func TestChunker(t *testing.T) {
	sample := "palabra1 palabra2 palabra3 palabra4 palabra5 palabra6 palabra7 palabra8 palabra9 palabra10"
	chunks := ChunkText(sample, 4, 1)

	if len(chunks) == 0 {
		t.Fatal("Se esperaban fragmentos, se obtuvo nil")
	}

	t.Logf("Fragmentos generados: %d", len(chunks))
	for i, c := range chunks {
		t.Logf("  Chunk %d: %s", i, c)
	}
}

func TestIngestAndRetrieve(t *testing.T) {
	tempDB := "test_rag.db"
	defer os.Remove(tempDB)

	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar base de datos de test: %v", err)
	}
	defer db.Close()

	embedderClient := NewEmbedderClient("")

	// 1. Ingesta de la base de conocimiento real
	ingestedCount, err := IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	if err != nil {
		t.Fatalf("Error en IngestKnowledgeBase: %v", err)
	}

	if ingestedCount == 0 {
		t.Fatal("Se esperaba indexar fragmentos, pero count fue 0")
	}
	t.Logf("✓ Fragmentos indexados exitosamente: %d", ingestedCount)

	// 2. Verificar idempotencia
	secondCount, err := IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	if err != nil {
		t.Fatalf("Error en segunda llamada de ingesta: %v", err)
	}
	if secondCount != ingestedCount {
		t.Errorf("Idempotencia falló: el conteo cambió de %d a %d", ingestedCount, secondCount)
	}

	// 3. Probar recuperación semántica (Retriever con 2-Fases y Fallback)
	retriever := NewRetriever(db, embedderClient)
	if err := retriever.Warmup(); err != nil {
		t.Fatalf("Error en warmup del retriever: %v", err)
	}

	query := "¿Cómo romper una meseta o estancamiento de volumen en calistenia?"
	matches, err := retriever.Retrieve(query, 2)
	if err != nil {
		t.Fatalf("Error en Retrieve: %v", err)
	}

	if len(matches) == 0 {
		t.Fatal("Se esperaban coincidencias semánticas, se obtuvo 0")
	}

	t.Logf("✓ Recuperación exitosa para: \"%s\"", query)
	for i, m := range matches {
		t.Logf("  [Match %d] Doc: %s | Score: %.4f", i+1, m.DocName, m.Score)
		t.Logf("  Contenido extracto: %s...", m.Content[:min(100, len(m.Content))])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestQdrantLiveIntegration(t *testing.T) {
	client := NewQdrantClient("http://localhost:6333")
	collection := "test_capsule_collection"
	err := client.EnsureCollection(collection, 4)
	if err != nil {
		t.Skipf("Qdrant no disponible en localhost:6333: %v", err)
	}

	points := []QdrantPoint{
		{ID: 1, Vector: []float32{1.0, 0.0, 0.0, 0.0}, Payload: map[string]interface{}{"topic": "Dominadas"}},
		{ID: 2, Vector: []float32{0.0, 1.0, 0.0, 0.0}, Payload: map[string]interface{}{"topic": "Sentadillas"}},
	}
	if err := client.UpsertPoints(collection, points); err != nil {
		t.Fatalf("Fallo en UpsertPoints: %v", err)
	}

	query := []float32{0.9, 0.1, 0.0, 0.0}
	matches, err := client.Search(collection, query, 1)
	if err != nil {
		t.Fatalf("Fallo en Search: %v", err)
	}
	if len(matches) == 0 {
		t.Fatal("Se esperaba al menos 1 resultado de Qdrant")
	}
	if matches[0].ID != 1 {
		t.Errorf("Se esperaba que el punto más similar fuera ID 1, obtenido: %d", matches[0].ID)
	}
	t.Logf("✓ Búsqueda vectorial en Qdrant (Docker :6333) exitosa: ID=%d, Score=%.4f, Payload=%v", matches[0].ID, matches[0].Score, matches[0].Payload)
}
