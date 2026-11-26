package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
	"capsule-corp-training/service"
)

func setupTestApp(t *testing.T) (*fiber.App, func()) {
	tempDB := filepath.Join(t.TempDir(), "test_handlers.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar base de datos de test: %v", err)
	}

	repo := repository.NewWorkoutRepository(db)
	embedderClient := rag.NewEmbedderClient("")
	_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	retriever := rag.NewRetriever(db, embedderClient)
	_ = retriever.Warmup()

	svc := service.NewWorkoutService(repo, retriever, "http://127.0.0.1:54321/v1/chat/completions")
	handler := NewWorkoutHandler(svc)

	app := fiber.New()
	api := app.Group("/api")
	api.Get("/exercises", handler.GetExercises)
	api.Get("/workouts", handler.GetWorkouts)
	api.Post("/workouts", handler.CreateWorkout)
	api.Get("/analytics/insights", handler.GetAnalyticsInsights)
	api.Post("/rag/ask", handler.AskCoach)

	cleanup := func() {
		db.Close()
		os.Remove(tempDB)
	}

	return app, cleanup
}

func TestGetExercisesHandler(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/exercises", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Código de estado esperado 200, obtenido: %d", resp.StatusCode)
	}

	var exercises []models.Exercise
	if err := json.NewDecoder(resp.Body).Decode(&exercises); err != nil {
		t.Fatalf("Error al decodificar respuesta JSON: %v", err)
	}

	if len(exercises) != 5 {
		t.Errorf("Se esperaban 5 ejercicios en la respuesta, obtenidos: %d", len(exercises))
	}
}

func TestCreateWorkoutHandler(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Petición POST válida
	payload := models.CreateWorkoutRequest{
		ExerciseID: 1, // Dominadas
		Sets:       3,
		Reps:       10,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/workouts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test: %v", err)
	}

	if resp.StatusCode != fiber.StatusCreated {
		t.Errorf("Código de estado esperado 201 Created, obtenido: %d", resp.StatusCode)
	}

	var created models.WorkoutResponse
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("Error al decodificar respuesta: %v", err)
	}

	if created.TotalVolume != 30 {
		t.Errorf("Volumen esperado 30, obtenido: %d", created.TotalVolume)
	}
	if created.CoachName != "Goku" {
		t.Errorf("Coach esperado Goku, obtenido: %s", created.CoachName)
	}

	// 2. Petición con datos inválidos (series = 0)
	invalidPayload := models.CreateWorkoutRequest{
		ExerciseID: 1,
		Sets:       0,
		Reps:       10,
	}
	badBody, _ := json.Marshal(invalidPayload)
	badReq := httptest.NewRequest(http.MethodPost, "/api/workouts", bytes.NewBuffer(badBody))
	badReq.Header.Set("Content-Type", "application/json")

	badResp, err := app.Test(badReq)
	if err != nil {
		t.Fatalf("Fallo en app.Test con datos inválidos: %v", err)
	}

	if badResp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Código de estado esperado 400 Bad Request, obtenido: %d", badResp.StatusCode)
	}
}

func TestGetAnalyticsInsightsHandler(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	// Insertar dos entrenamientos para un ejercicio
	w1 := models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 8}
	b1, _ := json.Marshal(w1)
	req1 := httptest.NewRequest(http.MethodPost, "/api/workouts", bytes.NewBuffer(b1))
	req1.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(req1, fiber.TestConfig{Timeout: 10 * time.Second})

	w2 := models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 10}
	b2, _ := json.Marshal(w2)
	req2 := httptest.NewRequest(http.MethodPost, "/api/workouts", bytes.NewBuffer(b2))
	req2.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(req2, fiber.TestConfig{Timeout: 10 * time.Second})

	// Consultar GET /api/analytics/insights
	req := httptest.NewRequest(http.MethodGet, "/api/analytics/insights", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Código de estado esperado 200, obtenido: %d", resp.StatusCode)
	}

	var insights []models.AnalyticsInsight
	if err := json.NewDecoder(resp.Body).Decode(&insights); err != nil {
		t.Fatalf("Error al decodificar insights JSON: %v", err)
	}

	if len(insights) != 5 {
		t.Fatalf("Se esperaban 5 insights (uno por cada ejercicio base), obtenidos: %d", len(insights))
	}

	// Verificar ejercicio 1 (Dominadas)
	var pullupInsight *models.AnalyticsInsight
	for i := range insights {
		if insights[i].ExerciseID == 1 {
			pullupInsight = &insights[i]
			break
		}
	}

	if pullupInsight == nil {
		t.Fatal("No se encontró insight para ExerciseID=1")
	}
	if pullupInsight.TotalSessions != 2 {
		t.Errorf("TotalSessions esperado 2, obtenido %d", pullupInsight.TotalSessions)
	}
	if pullupInsight.AverageVolume != 27.0 {
		t.Errorf("AverageVolume esperado 27.0, obtenido %f", pullupInsight.AverageVolume)
	}
	if pullupInsight.VolumeTrend != "Ascendente" {
		t.Errorf("VolumeTrend esperado 'Ascendente', obtenido '%s'", pullupInsight.VolumeTrend)
	}
	if len(pullupInsight.KnowledgeSources) == 0 {
		t.Errorf("Se esperaban citas de conocimiento RAG en el insight")
	}
}

func TestAskCoachHandler(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Petición válida a RAG Ask
	askReq := models.AskRAGRequest{
		Question: "¿Cómo aplico sobrecarga progresiva en dominadas?",
	}
	body, _ := json.Marshal(askReq)
	req := httptest.NewRequest(http.MethodPost, "/api/rag/ask", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Código esperado 200, obtenido: %d", resp.StatusCode)
	}

	var ragResp models.AskRAGResponse
	if err := json.NewDecoder(resp.Body).Decode(&ragResp); err != nil {
		t.Fatalf("Error al decodificar respuesta RAG: %v", err)
	}

	if ragResp.Answer == "" {
		t.Errorf("La respuesta no debe estar vacía")
	}
	if ragResp.CoachName == "" {
		t.Errorf("El coach name no debe estar vacío")
	}
	if len(ragResp.Sources) == 0 {
		t.Errorf("Se esperaban fuentes citadas en la respuesta RAG")
	}

	// 2. Petición con pregunta vacía
	emptyReq := models.AskRAGRequest{Question: "   "}
	emptyBody, _ := json.Marshal(emptyReq)
	badReq := httptest.NewRequest(http.MethodPost, "/api/rag/ask", bytes.NewBuffer(emptyBody))
	badReq.Header.Set("Content-Type", "application/json")

	badResp, err := app.Test(badReq)
	if err != nil {
		t.Fatalf("Fallo en app.Test con pregunta vacía: %v", err)
	}
	if badResp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Código esperado 400 Bad Request para pregunta vacía, obtenido: %d", badResp.StatusCode)
	}

	// 3. Petición con JSON malformado
	malformedReq := httptest.NewRequest(http.MethodPost, "/api/rag/ask", bytes.NewBuffer([]byte("{invalid-json")))
	malformedReq.Header.Set("Content-Type", "application/json")

	malformedResp, err := app.Test(malformedReq)
	if err != nil {
		t.Fatalf("Fallo en app.Test con JSON malformado: %v", err)
	}
	if malformedResp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Código esperado 400 Bad Request para JSON malformado, obtenido: %d", malformedResp.StatusCode)
	}
}
