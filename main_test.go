package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/static"

	"capsule-corp-training/database"
	"capsule-corp-training/handlers"
	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
	"capsule-corp-training/service"
)

// TestStaticFrontendServing valida que Fiber v3 sirva correctamente los archivos estáticos
// compilados en frontend/dist (index.html, JS y CSS).
func TestStaticFrontendServing(t *testing.T) {
	app := fiber.New()
	app.Use("/", static.New("./frontend/dist"))

	// 1. Probar GET / debe retornar 200 y el index.html de Vue
	req := httptest.NewRequest("GET", "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Fallo en la petición HTTP a la raíz: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("Código de estado esperado 200 OK para '/', obtenido: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Error al leer el cuerpo de la respuesta: %v", err)
	}

	bodyStr := string(body)
	if !strings.Contains(bodyStr, "Capsule Corp") {
		t.Errorf("El HTML servido no contiene 'Capsule Corp'. Contenido: %s", bodyStr)
	}
	if !strings.Contains(bodyStr, `id="app"`) {
		t.Errorf("El HTML servido no contiene el montaje de Vue id='app'. Contenido: %s", bodyStr)
	}

	t.Logf("✓ Frontend estático compilado servido correctamente por Fiber (Tamaño HTML: %d bytes)", len(bodyStr))

	// 2. Verificar que los assets compilados (.js y .css) existan y se sirvan con 200 OK
	assetFiles, err := os.ReadDir("./frontend/dist/assets")
	if err != nil {
		t.Fatalf("No se pudo leer el directorio de assets compilados: %v", err)
	}

	foundJS := false
	foundCSS := false
	for _, entry := range assetFiles {
		if strings.HasSuffix(entry.Name(), ".js") {
			foundJS = true
			assetReq := httptest.NewRequest("GET", "/assets/"+entry.Name(), nil)
			assetResp, err := app.Test(assetReq)
			if err != nil || assetResp.StatusCode != fiber.StatusOK {
				t.Errorf("Fallo al servir archivo JS %s: status %d", entry.Name(), assetResp.StatusCode)
			}
			assetResp.Body.Close()
		}
		if strings.HasSuffix(entry.Name(), ".css") {
			foundCSS = true
			assetReq := httptest.NewRequest("GET", "/assets/"+entry.Name(), nil)
			assetResp, err := app.Test(assetReq)
			if err != nil || assetResp.StatusCode != fiber.StatusOK {
				t.Errorf("Fallo al servir archivo CSS %s: status %d", entry.Name(), assetResp.StatusCode)
			}
			assetResp.Body.Close()
		}
	}

	if !foundJS || !foundCSS {
		t.Errorf("No se encontraron assets JS o CSS en frontend/dist/assets")
	} else {
		t.Logf("✓ Bundles JS y CSS estáticos verificados exitosamente con Fiber v3")
	}
}

// TestFullApplicationIntegration valida el flujo completo de la aplicación (Base de Datos + RAG + API REST + Frontend estático)
func TestFullApplicationIntegration(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_integration.db")

	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar DB de prueba: %v", err)
	}
	defer db.Close()

	embedderClient := rag.NewEmbedderClient("")
	_, err = rag.IngestKnowledgeBase(db, "./knowledge_base", embedderClient)
	if err != nil {
		t.Fatalf("Error al ingerir base de conocimiento: %v", err)
	}

	retriever := rag.NewRetriever(db, embedderClient)
	if err := retriever.Warmup(); err != nil {
		t.Fatalf("Error en warmup del retriever: %v", err)
	}

	repo := repository.NewWorkoutRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	svc := service.NewWorkoutService(repo, retriever, "http://127.0.0.1:54321/v1/chat/completions")
	svc.SetSessionRepository(sessionRepo)
	svc.SetKnowledgeDir("./knowledge_base")
	handler := handlers.NewWorkoutHandler(svc)

	sessionSvc := service.NewSessionService(sessionRepo, repo, retriever, "http://127.0.0.1:54321/v1/chat/completions")
	sessionHandler := handlers.NewSessionHandler(sessionSvc)

	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin, Content-Type, Accept"},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
	}))

	api := app.Group("/api")
	api.Get("/exercises", handler.GetExercises)
	api.Get("/workouts", handler.GetWorkouts)
	api.Post("/workouts", handler.CreateWorkout)
	api.Get("/analytics/insights", handler.GetAnalyticsInsights)
	api.Post("/rag/ask", handler.AskCoach)
	api.Post("/rag/reindex", handler.ReindexKnowledgeBase)

	api.Post("/sessions/checkin", sessionHandler.RegisterDailyCheckin)
	api.Get("/sessions/history", sessionHandler.GetSessionHistory)
	api.Get("/sessions/today", sessionHandler.GetTodaySession)

	app.Use("/", static.New("./frontend/dist"))

	// 1. Probar GET /api/exercises
	{
		req := httptest.NewRequest("GET", "/api/exercises", nil)
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
		if err != nil || resp.StatusCode != fiber.StatusOK {
			t.Fatalf("GET /api/exercises falló: status=%d, err=%v", resp.StatusCode, err)
		}
		var exercises []models.Exercise
		if err := json.NewDecoder(resp.Body).Decode(&exercises); err != nil {
			t.Fatalf("Error al decodificar ejercicios: %v", err)
		}
		resp.Body.Close()
		if len(exercises) != 5 {
			t.Fatalf("Se esperaban 5 ejercicios, obtenidos: %d", len(exercises))
		}
		t.Logf("✓ GET /api/exercises retornó 5 ejercicios correctamente")
	}

	// 2. Probar GET /api/workouts con base de datos vacía (no debe retornar null, sino [])
	{
		req := httptest.NewRequest("GET", "/api/workouts", nil)
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
		if err != nil || resp.StatusCode != fiber.StatusOK {
			t.Fatalf("GET /api/workouts falló: status=%d, err=%v", resp.StatusCode, err)
		}
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if strings.TrimSpace(string(bodyBytes)) == "null" {
			t.Fatalf("GET /api/workouts no debe retornar JSON 'null', debe ser '[]'")
		}
		t.Logf("✓ GET /api/workouts con BD vacía retorna array JSON válido")
	}

	// 3. Probar POST /api/workouts (registro de Ki)
	{
		payload := models.CreateWorkoutRequest{
			ExerciseID: 1, // Dominadas
			Sets:       4,
			Reps:       10,
		}
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest("POST", "/api/workouts", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
		if err != nil {
			t.Fatalf("POST /api/workouts falló con error: %v", err)
		}
		if resp.StatusCode != fiber.StatusCreated {
			t.Fatalf("POST /api/workouts falló: status=%d", resp.StatusCode)
		}
		var workout models.WorkoutResponse
		if err := json.NewDecoder(resp.Body).Decode(&workout); err != nil {
			t.Fatalf("Error al decodificar workout creado: %v", err)
		}
		resp.Body.Close()

		if workout.ExerciseName != "Dominadas" || workout.TotalVolume != 40 || workout.CoachName != "Goku" {
			t.Fatalf("Datos del workout no esperados: %+v", workout)
		}
		t.Logf("✓ POST /api/workouts registró sesión de Ki exitosamente: ID=%d, Coach=%s", workout.ID, workout.CoachName)
	}

	// 4. Probar POST /api/sessions/checkin (Check-in Diario Multi-ejercicio) con SessionPrescription
	{
		checkinPayload := models.DailyCheckinRequest{
			SessionDate: "2026-11-22",
			Notes:       "Rutina completa de calistenia",
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 1, Sets: 3, Reps: 10}, // Dominadas: 30
				{ExerciseID: 2, Sets: 3, Reps: 12}, // Fondos: 36
				{ExerciseID: 4, Sets: 4, Reps: 15}, // Sentadillas: 60
			},
		}
		body, _ := json.Marshal(checkinPayload)
		req := httptest.NewRequest("POST", "/api/sessions/checkin", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
		if err != nil {
			t.Fatalf("POST /api/sessions/checkin falló con error: %v", err)
		}
		if resp.StatusCode != fiber.StatusCreated {
			t.Fatalf("POST /api/sessions/checkin falló: status=%d", resp.StatusCode)
		}
		var sessionResp models.DailySessionResponse
		if err := json.NewDecoder(resp.Body).Decode(&sessionResp); err != nil {
			t.Fatalf("Error al decodificar checkin response: %v", err)
		}
		resp.Body.Close()

		if sessionResp.TotalVolume != 126 {
			t.Errorf("Volumen de checkin esperado 126, obtenido: %d", sessionResp.TotalVolume)
		}
		if len(sessionResp.Exercises) != 3 {
			t.Errorf("Se esperaban 3 ejercicios en la sesión, obtenidos: %d", len(sessionResp.Exercises))
		}
		if sessionResp.TrainingPattern == "" || sessionResp.RecommendedReturnDate == "" || sessionResp.NextRoutineSuggestion == "" || sessionResp.VegetaPrecaution == "" {
			t.Errorf("SessionPrescription incompleta en POST /api/sessions/checkin: %+v", sessionResp)
		}
		t.Logf("✓ POST /api/sessions/checkin completado: Fecha=%s, Volumen=%d reps, Patrón='%s', Coach=%s",
			sessionResp.SessionDate, sessionResp.TotalVolume, sessionResp.TrainingPattern, sessionResp.CoachName)
	}

	// 5. Probar GET /api/analytics/insights (unificando workout_logs + daily_sessions)
	{
		req := httptest.NewRequest("GET", "/api/analytics/insights", nil)
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
		if err != nil {
			t.Fatalf("GET /api/analytics/insights falló con error: %v", err)
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("GET /api/analytics/insights falló: status=%d", resp.StatusCode)
		}
		var insights []models.AnalyticsInsight
		if err := json.NewDecoder(resp.Body).Decode(&insights); err != nil {
			t.Fatalf("Error al decodificar insights: %v", err)
		}
		resp.Body.Close()

		if len(insights) != 5 {
			t.Fatalf("Se esperaban 5 insights (1 por ejercicio), obtenidos: %d", len(insights))
		}
		if insights[0].TotalSessions != 2 {
			t.Errorf("Se esperaban 2 sesiones unificadas para Dominadas (1 workout + 1 check-in), obtenidas: %d", insights[0].TotalSessions)
		}
		t.Logf("✓ GET /api/analytics/insights retornó 5 insights unificados con citas RAG")
	}

	// 6. Probar POST /api/rag/ask con campos estructurados
	{
		askPayload := models.AskRAGRequest{
			Question: "¿Cómo aplico sobrecarga progresiva en calistenia?",
		}
		body, _ := json.Marshal(askPayload)
		req := httptest.NewRequest("POST", "/api/rag/ask", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
		if err != nil {
			t.Fatalf("POST /api/rag/ask falló con error: %v", err)
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("POST /api/rag/ask falló: status=%d", resp.StatusCode)
		}
		var ragResp models.AskRAGResponse
		if err := json.NewDecoder(resp.Body).Decode(&ragResp); err != nil {
			t.Fatalf("Error al decodificar respuesta RAG: %v", err)
		}
		resp.Body.Close()

		if strings.TrimSpace(ragResp.Answer) == "" || len(ragResp.Sources) == 0 {
			t.Fatalf("Respuesta RAG vacía o sin fuentes: %+v", ragResp)
		}
		if ragResp.DetectedPattern == "" || ragResp.RecommendedAction == "" || ragResp.PrecautionNote == "" {
			t.Errorf("Campos estructurados faltantes en /api/rag/ask: %+v", ragResp)
		}
		t.Logf("✓ POST /api/rag/ask respondió exitosamente: Coach=%s, Patrón=%s, Fuentes=%v",
			ragResp.CoachName, ragResp.DetectedPattern, ragResp.Sources)
	}

	// 7. Probar GET /api/sessions/history
	{
		req := httptest.NewRequest("GET", "/api/sessions/history", nil)
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
		if err != nil || resp.StatusCode != fiber.StatusOK {
			t.Fatalf("GET /api/sessions/history falló: status=%d, err=%v", resp.StatusCode, err)
		}
		var history []models.DailySessionResponse
		if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
			t.Fatalf("Error al decodificar historial de sesiones: %v", err)
		}
		resp.Body.Close()

		if len(history) != 1 {
			t.Errorf("Se esperaba 1 sesión en historial diario, obtenidas: %d", len(history))
		}
		if history[0].NextRoutineSuggestion == "" || history[0].VegetaPrecaution == "" {
			t.Errorf("SessionPrescription faltante en historial: %+v", history[0])
		}
		t.Logf("✓ GET /api/sessions/history retornó %d sesiones diarias con su prescripción", len(history))
	}
}

func TestReindexEndpointIntegration(t *testing.T) {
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

	tempDB := filepath.Join(t.TempDir(), "test_reindex_main.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar DB: %v", err)
	}
	defer db.Close()

	embedderClient := rag.NewEmbedderClient(mockEmbedder.URL)
	retriever := rag.NewRetriever(db, embedderClient)
	repo := repository.NewWorkoutRepository(db)
	svc := service.NewWorkoutService(repo, retriever, "http://127.0.0.1:54321/v1/chat/completions")
	svc.SetKnowledgeDir("./knowledge_base")
	handler := handlers.NewWorkoutHandler(svc)

	app := fiber.New()
	app.Post("/api/rag/reindex", handler.ReindexKnowledgeBase)

	req := httptest.NewRequest("POST", "/api/rag/reindex", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("POST /api/rag/reindex falló: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("Status esperado 200 OK, obtenido: %d", resp.StatusCode)
	}

	var result models.ReindexResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Error decodificando ReindexResponse: %v", err)
	}
	if result.DocumentsIndexed != 6 || result.ChunksIndexed <= 25 {
		t.Errorf("Conteo inesperado: %+v", result)
	}
	if result.DurationMs < 0 || result.IngestionDuration == "" {
		t.Errorf("Duración inválida: %+v", result)
	}
}
