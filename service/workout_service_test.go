package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
)

func setupTestService(t *testing.T, aiURL string) (*WorkoutService, func()) {
	tempDB := filepath.Join(t.TempDir(), "test_service.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar base de datos de test: %v", err)
	}

	embedderClient := rag.NewEmbedderClient("")
	// Ingestar base de conocimiento para pruebas RAG
	_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)

	retriever := rag.NewRetriever(db, embedderClient)
	_ = retriever.Warmup()

	repo := repository.NewWorkoutRepository(db)
	svc := NewWorkoutService(repo, retriever, aiURL)

	cleanup := func() {
		db.Close()
		os.Remove(tempDB)
	}

	return svc, cleanup
}

func TestWorkoutService_LogicAndFallback(t *testing.T) {
	svc, cleanup := setupTestService(t, "http://127.0.0.1:54321/v1/chat/completions")
	defer cleanup()

	// CASO 1: Primer entrenamiento -> Coach Goku, Diff 0, Fallback activo
	t.Run("Primer entrenamiento asigna Goku con diff 0 y fallback", func(t *testing.T) {
		req := models.CreateWorkoutRequest{
			ExerciseID: 1, // Dominadas
			Sets:       3,
			Reps:       8, // Total: 24
		}

		res, err := svc.RegisterWorkout(req)
		if err != nil {
			t.Fatalf("RegisterWorkout no debería fallar con fallback: %v", err)
		}

		if res.TotalVolume != 24 {
			t.Errorf("Volumen esperado 24, obtenido: %d", res.TotalVolume)
		}
		if res.VolumeDiff != 0 {
			t.Errorf("Diff esperada 0 en primer entrenamiento, obtenida: %d", res.VolumeDiff)
		}
		if res.CoachName != "Goku" {
			t.Errorf("Coach esperado Goku, obtenido: %s", res.CoachName)
		}
		if res.CoachMessage == "" {
			t.Error("El mensaje del coach no debería estar vacío")
		}
		t.Logf("✓ Primer entreno: Coach %s | Diff: %d | Mensaje: %s", res.CoachName, res.VolumeDiff, res.CoachMessage)
	})

	// CASO 2: Sobrecarga progresiva (sube volumen) -> Coach Goku
	t.Run("Superacion de volumen asigna Coach Goku", func(t *testing.T) {
		req := models.CreateWorkoutRequest{
			ExerciseID: 1, // Dominadas
			Sets:       4,
			Reps:       8, // Total: 32 (anterior fue 24 -> diff +8)
		}

		res, err := svc.RegisterWorkout(req)
		if err != nil {
			t.Fatalf("Error inesperado: %v", err)
		}

		if res.TotalVolume != 32 {
			t.Errorf("Volumen esperado 32, obtenido: %d", res.TotalVolume)
		}
		if res.VolumeDiff != 8 {
			t.Errorf("Diff esperada +8, obtenida: %d", res.VolumeDiff)
		}
		if res.CoachName != "Goku" {
			t.Errorf("Coach esperado Goku, obtenido: %s", res.CoachName)
		}
		t.Logf("✓ Superación (+8): Coach %s | Mensaje: %s", res.CoachName, res.CoachMessage)
	})

	// CASO 3: Estancamiento o bajón de volumen -> Coach Vegeta
	t.Run("Bajon de volumen asigna Coach Vegeta", func(t *testing.T) {
		req := models.CreateWorkoutRequest{
			ExerciseID: 1, // Dominadas
			Sets:       3,
			Reps:       7, // Total: 21 (anterior fue 32 -> diff -11)
		}

		res, err := svc.RegisterWorkout(req)
		if err != nil {
			t.Fatalf("Error inesperado: %v", err)
		}

		if res.TotalVolume != 21 {
			t.Errorf("Volumen esperado 21, obtenido: %d", res.TotalVolume)
		}
		if res.VolumeDiff != -11 {
			t.Errorf("Diff esperada -11, obtenida: %d", res.VolumeDiff)
		}
		if res.CoachName != "Vegeta" {
			t.Errorf("Coach esperado Vegeta, obtenido: %s", res.CoachName)
		}
		t.Logf("✓ Bajón (-11): Coach %s | Mensaje: %s", res.CoachName, res.CoachMessage)
	})
}

func TestWorkoutService_AnalyticsInsights(t *testing.T) {
	svc, cleanup := setupTestService(t, "http://127.0.0.1:54321/v1/chat/completions")
	defer cleanup()

	// Registrar 3 sesiones para Dominadas (ID: 1) simulando estancamiento
	// Sesión 1: 3x8 = 24
	_, _ = svc.RegisterWorkout(models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 8})
	// Sesión 2: 3x8 = 24 (sin incremento)
	_, _ = svc.RegisterWorkout(models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 8})
	// Sesión 3: 3x7 = 21 (bajada)
	_, _ = svc.RegisterWorkout(models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 7})

	insights, err := svc.GetAnalyticsInsights()
	if err != nil {
		t.Fatalf("Error en GetAnalyticsInsights: %v", err)
	}

	if len(insights) != 5 {
		t.Fatalf("Se esperaban insights para los 5 ejercicios, obtenidos: %d", len(insights))
	}

	// Verificar el análisis de Dominadas (ID: 1)
	domInsight := insights[0]
	if domInsight.TotalSessions != 3 {
		t.Errorf("Se esperaban 3 sesiones en Dominadas, obtenidas: %d", domInsight.TotalSessions)
	}
	if domInsight.Status != "Meseta / Estancamiento" && domInsight.Status != "Fatiga Detectada" {
		t.Errorf("Se esperaba estado de Meseta o Fatiga, obtenido: %s", domInsight.Status)
	}
	if domInsight.CoachName != "Vegeta" {
		t.Errorf("Para meseta/estancamiento el coach debe ser Vegeta, obtenido: %s", domInsight.CoachName)
	}
	if len(domInsight.KnowledgeSources) == 0 {
		t.Error("Se esperaba al menos una fuente técnica citada")
	}

	t.Logf("✓ Insights de Dominadas calculados:")
	t.Logf("  - Estado: %s | Tendencia: %s", domInsight.Status, domInsight.VolumeTrend)
	t.Logf("  - Promedio: %.1f | Crecimiento: %.1f%%", domInsight.AverageVolume, domInsight.WeeklyGrowthRate)
	t.Logf("  - Próximo Volumen Proyectado: %d reps", domInsight.PredictedNextVolume)
	t.Logf("  - Coach %s: \"%s\"", domInsight.CoachName, domInsight.CoachPrediction)
	t.Logf("  - Acción Recomendada: %s", domInsight.RecommendedAction)
	t.Logf("  - Fuentes RAG: %v", domInsight.KnowledgeSources)
}

func TestWorkoutService_AskCoachWithRAG(t *testing.T) {
	svc, cleanup := setupTestService(t, "http://127.0.0.1:54321/v1/chat/completions")
	defer cleanup()

	req := models.AskRAGRequest{
		Question: "¿Cómo puedo romper un estancamiento en dominadas sin pesas?",
	}

	resp, err := svc.AskCoachWithRAG(req)
	if err != nil {
		t.Fatalf("Error en AskCoachWithRAG: %v", err)
	}

	if resp.Answer == "" {
		t.Error("La respuesta del coach no puede estar vacía")
	}
	if len(resp.Sources) == 0 {
		t.Error("Se esperaba al menos una fuente RAG citada")
	}

	t.Logf("✓ Consulta RAG exitosa:")
	t.Logf("  - Coach: %s", resp.CoachName)
	t.Logf("  - Fuentes: %v", resp.Sources)
	t.Logf("  - Respuesta: %s", resp.Answer)
}

func TestWorkoutService_WithMockLlamaServer(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openAIChatRequest
		json.NewDecoder(r.Body).Decode(&req)

		resp := openAIChatResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{
				{
					Message: struct {
						Content string `json:"content"`
					}{
						Content: "¡Oye, bien hecho! ¡Siento que tu nivel de pelea aumentó bastante hoy!",
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	svc, cleanup := setupTestService(t, mockServer.URL)
	defer cleanup()

	req := models.CreateWorkoutRequest{
		ExerciseID: 2, // Fondos en paralelas
		Sets:       3,
		Reps:       12, // Total: 36
	}

	res, err := svc.RegisterWorkout(req)
	if err != nil {
		t.Fatalf("Error al registrar con mock IA: %v", err)
	}

	expectedMsg := "¡Oye, bien hecho! ¡Siento que tu nivel de pelea aumentó bastante hoy!"
	if res.CoachMessage != expectedMsg {
		t.Errorf("Mensaje esperado '%s', obtenido '%s'", expectedMsg, res.CoachMessage)
	}
	t.Logf("✓ Respuesta de IA capturada e integrada exitosamente: %s", res.CoachMessage)
}
