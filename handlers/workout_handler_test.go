package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
	"capsule-corp-training/service"
)

func setupTestApp(t *testing.T, withRAGIngest bool) (*fiber.App, *repository.SessionRepository, func()) {
	tempDB := filepath.Join(t.TempDir(), "test_handlers.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar base de datos de test: %v", err)
	}

	repo := repository.NewWorkoutRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	embedderClient := rag.NewEmbedderClient("")
	if withRAGIngest {
		_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	}
	retriever := rag.NewRetriever(db, embedderClient)
	if withRAGIngest {
		_ = retriever.Warmup()
	}

	svc := service.NewWorkoutService(repo, retriever, "http://127.0.0.1:54321/v1/chat/completions")
	svc.SetSessionRepository(sessionRepo)
	svc.SetKnowledgeDir("../knowledge_base")
	handler := NewWorkoutHandler(svc)

	app := fiber.New()
	api := app.Group("/api")
	api.Get("/exercises", handler.GetExercises)
	api.Post("/exercises", handler.AddExercise)
	api.Get("/workouts", handler.GetWorkouts)
	api.Post("/workouts", handler.CreateWorkout)
	api.Get("/analytics/insights", handler.GetAnalyticsInsights)
	api.Post("/rag/ask", handler.AskCoach)
	api.Post("/rag/reindex", handler.ReindexKnowledgeBase)

	cleanup := func() {
		db.Close()
		os.Remove(tempDB)
	}

	return app, sessionRepo, cleanup
}

func TestGetExercisesHandler(t *testing.T) {
	app, _, cleanup := setupTestApp(t, false)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/exercises", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test: %v", err)
	}
	defer resp.Body.Close()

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

func TestAddExerciseHandler(t *testing.T) {
	app, _, cleanup := setupTestApp(t, false)
	defer cleanup()

	body, _ := json.Marshal(map[string]string{"name": "Pike Push Ups"})
	req := httptest.NewRequest(http.MethodPost, "/api/exercises", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusCreated {
		t.Errorf("Código de estado esperado 201, obtenido: %d", resp.StatusCode)
	}

	var ex models.Exercise
	if err := json.NewDecoder(resp.Body).Decode(&ex); err != nil {
		t.Fatalf("Error al decodificar respuesta JSON: %v", err)
	}
	if ex.Name != "Pike Push Ups" || ex.MuscleGroup != "Hombros / Deltoides" {
		t.Errorf("Respuesta inesperada: %+v", ex)
	}
}

func TestCreateWorkoutHandler(t *testing.T) {
	app, _, cleanup := setupTestApp(t, true)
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

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test: %v", err)
	}
	defer resp.Body.Close()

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

	badResp, err := app.Test(badReq, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test con datos inválidos: %v", err)
	}
	defer badResp.Body.Close()

	if badResp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Código de estado esperado 400 Bad Request, obtenido: %d", badResp.StatusCode)
	}
}

func TestGetAnalyticsInsightsHandler(t *testing.T) {
	app, sessionRepo, cleanup := setupTestApp(t, true)
	defer cleanup()

	// Insertar dos entrenamientos para Dominadas (ID: 1) y un check-in diario para Dominadas
	w1 := models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 8} // 24
	b1, _ := json.Marshal(w1)
	req1 := httptest.NewRequest(http.MethodPost, "/api/workouts", bytes.NewBuffer(b1))
	req1.Header.Set("Content-Type", "application/json")
	resp1, err := app.Test(req1, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Error al crear workout 1: %v", err)
	}
	resp1.Body.Close()

	w2 := models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 10} // 30
	b2, _ := json.Marshal(w2)
	req2 := httptest.NewRequest(http.MethodPost, "/api/workouts", bytes.NewBuffer(b2))
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := app.Test(req2, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Error al crear workout 2: %v", err)
	}
	resp2.Body.Close()

	// Agregar también un check-in diario para verificar unificación
	_, err = sessionRepo.SaveDailySession(&models.DailySessionRecord{
		SessionDate:   "2026-11-24",
		TotalVolume:   36,
		VolumeDiff:    0,
		CoachName:     "Goku",
		CoachFeedback: "Buen ritmo",
		BalanceStatus: "Dominio de Tirón",
	}, []models.CheckinExerciseItem{{ExerciseID: 1, Sets: 3, Reps: 12}})
	if err != nil {
		t.Fatalf("Error al guardar check-in diario para analytics: %v", err)
	}

	// Consultar GET /api/analytics/insights
	req := httptest.NewRequest(http.MethodGet, "/api/analytics/insights", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test: %v", err)
	}
	defer resp.Body.Close()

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
	if pullupInsight.TotalSessions != 3 {
		t.Errorf("TotalSessions unificado esperado 3 (2 workouts + 1 check-in), obtenido %d", pullupInsight.TotalSessions)
	}
	if pullupInsight.AverageVolume != 30.0 {
		t.Errorf("AverageVolume esperado 30.0, obtenido %f", pullupInsight.AverageVolume)
	}
	if pullupInsight.VolumeTrend != "Ascendente" {
		t.Errorf("VolumeTrend esperado 'Ascendente', obtenido '%s'", pullupInsight.VolumeTrend)
	}
	if len(pullupInsight.KnowledgeSources) == 0 {
		t.Errorf("Se esperaban citas de conocimiento RAG en el insight")
	}
	for _, src := range pullupInsight.KnowledgeSources {
		if src == "sobrecarga_progresiva.md" || src == "progresiones_calistenia.md" {
			t.Errorf("Fuente legada inválida en insight: %s", src)
		}
	}
}

func TestAskCoachHandler(t *testing.T) {
	app, _, cleanup := setupTestApp(t, true)
	defer cleanup()

	// 1. Petición válida a RAG Ask
	askReq := models.AskRAGRequest{
		Question: "¿Cómo aplico sobrecarga progresiva en dominadas?",
	}
	body, _ := json.Marshal(askReq)
	req := httptest.NewRequest(http.MethodPost, "/api/rag/ask", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test: %v", err)
	}
	defer resp.Body.Close()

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
	if strings.TrimSpace(ragResp.DetectedPattern) == "" {
		t.Errorf("Se esperaba DetectedPattern poblado en AskRAGResponse")
	}
	if strings.TrimSpace(ragResp.RecommendedAction) == "" || strings.TrimSpace(ragResp.PrecautionNote) == "" {
		t.Errorf("Se esperaban RecommendedAction y PrecautionNote poblados: %+v", ragResp)
	}

	// 2. Petición con pregunta vacía
	emptyReq := models.AskRAGRequest{Question: "   "}
	emptyBody, _ := json.Marshal(emptyReq)
	badReq := httptest.NewRequest(http.MethodPost, "/api/rag/ask", bytes.NewBuffer(emptyBody))
	badReq.Header.Set("Content-Type", "application/json")

	badResp, err := app.Test(badReq, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test con pregunta vacía: %v", err)
	}
	defer badResp.Body.Close()
	if badResp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Código esperado 400 Bad Request para pregunta vacía, obtenido: %d", badResp.StatusCode)
	}

	// 3. Petición con JSON malformado
	malformedReq := httptest.NewRequest(http.MethodPost, "/api/rag/ask", bytes.NewBuffer([]byte("{invalid-json")))
	malformedReq.Header.Set("Content-Type", "application/json")

	malformedResp, err := app.Test(malformedReq, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en app.Test con JSON malformado: %v", err)
	}
	defer malformedResp.Body.Close()
	if malformedResp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Código esperado 400 Bad Request para JSON malformado, obtenido: %d", malformedResp.StatusCode)
	}
}

func TestReindexKnowledgeBaseHandler(t *testing.T) {
	mockQdrant := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":true,"status":"ok"}`))
	}))
	defer mockQdrant.Close()
	t.Setenv("QDRANT_URL", mockQdrant.URL)

	localEmbedder := rag.NewEmbedder("")
	mockEmbedder := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Texts []string `json:"texts"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		vecs := make([][]float32, len(req.Texts))
		for i, txt := range req.Texts {
			vec, _ := localEmbedder.Embed(txt)
			vecs[i] = vec
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"embeddings": vecs})
	}))
	defer mockEmbedder.Close()

	tempDB := filepath.Join(t.TempDir(), "test_reindex_handler.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar DB: %v", err)
	}
	defer db.Close()

	embedderClient := rag.NewEmbedderClient(mockEmbedder.URL)
	retriever := rag.NewRetriever(db, embedderClient)
	repo := repository.NewWorkoutRepository(db)
	svc := service.NewWorkoutService(repo, retriever, "http://127.0.0.1:54321/v1/chat/completions")
	svc.SetKnowledgeDir("../knowledge_base")
	handler := NewWorkoutHandler(svc)

	app := fiber.New()
	app.Post("/api/rag/reindex", handler.ReindexKnowledgeBase)

	req := httptest.NewRequest(http.MethodPost, "/api/rag/reindex", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en POST /api/rag/reindex: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("Código esperado 200 OK, obtenido: %d", resp.StatusCode)
	}

	var result models.ReindexResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Error al decodificar ReindexResponse: %v", err)
	}

	if result.DocumentsIndexed != 6 {
		t.Errorf("DocumentsIndexed esperado 6, obtenido: %d", result.DocumentsIndexed)
	}
	if result.ChunksIndexed <= 25 {
		t.Errorf("Se esperaban >25 chunks indexados, obtenidos: %d", result.ChunksIndexed)
	}
	if result.DurationMs < 0 || result.IngestionDuration == "" {
		t.Errorf("Campos de duración inválidos: %+v", result)
	}
}

func TestReindexKnowledgeBaseHandler_MissingExplicitDirReturns500(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_reindex_missing_dir.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar DB: %v", err)
	}
	defer db.Close()

	embedderClient := rag.NewEmbedderClient("")
	retriever := rag.NewRetriever(db, embedderClient)
	repo := repository.NewWorkoutRepository(db)
	svc := service.NewWorkoutService(repo, retriever, "http://127.0.0.1:54321/v1/chat/completions")
	missingDir := filepath.Join(t.TempDir(), "DOES_NOT_EXIST")
	svc.SetKnowledgeDir(missingDir)
	handler := NewWorkoutHandler(svc)

	app := fiber.New()
	app.Post("/api/rag/reindex", handler.ReindexKnowledgeBase)

	req := httptest.NewRequest(http.MethodPost, "/api/rag/reindex", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en POST /api/rag/reindex: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("Se esperaba HTTP 500 para directorio explícito inexistente, obtenido: %d", resp.StatusCode)
	}

	var errBody map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("Error decodificando JSON de error: %v", err)
	}
	if strings.TrimSpace(errBody["error"]) == "" {
		t.Errorf("Se esperaba mensaje de error JSON no vacío, obtenido: %+v", errBody)
	}
}

func TestReindexKnowledgeBaseHandler_QdrantHTTP500Returns500(t *testing.T) {
	mockQdrant := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"status":{"error":"internal qdrant error"}}`))
	}))
	defer mockQdrant.Close()
	t.Setenv("QDRANT_URL", mockQdrant.URL)

	tempDB := filepath.Join(t.TempDir(), "test_reindex_qdrant_500.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar DB: %v", err)
	}
	defer db.Close()

	embedderClient := rag.NewEmbedderClient("")
	retriever := rag.NewRetriever(db, embedderClient)
	repo := repository.NewWorkoutRepository(db)
	svc := service.NewWorkoutService(repo, retriever, "http://127.0.0.1:54321/v1/chat/completions")
	svc.SetKnowledgeDir("../knowledge_base")
	handler := NewWorkoutHandler(svc)

	app := fiber.New()
	app.Post("/api/rag/reindex", handler.ReindexKnowledgeBase)

	req := httptest.NewRequest(http.MethodPost, "/api/rag/reindex", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en POST /api/rag/reindex: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("Se esperaba HTTP 500 cuando Qdrant responde 500, obtenido: %d", resp.StatusCode)
	}

	var errBody map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("Error decodificando JSON de error: %v", err)
	}
	if !strings.Contains(errBody["error"], "Qdrant") {
		t.Errorf("Se esperaba que el error mencionara Qdrant, obtenido: %+v", errBody)
	}
}
