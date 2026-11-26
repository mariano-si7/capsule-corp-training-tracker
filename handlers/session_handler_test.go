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

func setupTestSessionApp(t *testing.T) (*fiber.App, func()) {
	tempDB := filepath.Join(t.TempDir(), "test_session_handlers.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar DB de test: %v", err)
	}

	sessionRepo := repository.NewSessionRepository(db)
	workoutRepo := repository.NewWorkoutRepository(db)
	embedderClient := rag.NewEmbedderClient("")
	_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	retriever := rag.NewRetriever(db, embedderClient)
	_ = retriever.Warmup()

	svc := service.NewSessionService(sessionRepo, workoutRepo, retriever, "http://127.0.0.1:54321/v1/chat/completions")
	handler := NewSessionHandler(svc)

	app := fiber.New()
	api := app.Group("/api/sessions")
	api.Post("/checkin", handler.RegisterDailyCheckin)
	api.Get("/history", handler.GetSessionHistory)
	api.Get("/today", handler.GetTodaySession)

	cleanup := func() {
		db.Close()
		os.Remove(tempDB)
	}

	return app, cleanup
}

func TestSessionHandlers(t *testing.T) {
	app, cleanup := setupTestSessionApp(t)
	defer cleanup()

	t.Run("POST /api/sessions/checkin exitoso", func(t *testing.T) {
		reqPayload := models.DailyCheckinRequest{
			SessionDate: "2026-11-22",
			Notes:       "Sesión de dominadas y fondos",
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 1, Sets: 3, Reps: 10},
				{ExerciseID: 2, Sets: 3, Reps: 10},
			},
		}
		body, _ := json.Marshal(reqPayload)

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/checkin", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("Error en app.Test: %v", err)
		}

		if resp.StatusCode != fiber.StatusCreated {
			t.Errorf("Código esperado 201 Created, obtenido: %d", resp.StatusCode)
		}

		var created models.DailySessionResponse
		if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
			t.Fatalf("Error al decodificar respuesta JSON: %v", err)
		}

		if created.TotalVolume != 60 {
			t.Errorf("Volumen esperado 60, obtenido: %d", created.TotalVolume)
		}
		if len(created.Exercises) != 2 {
			t.Errorf("Se esperaban 2 ejercicios, obtenidos: %d", len(created.Exercises))
		}
	})

	t.Run("POST /api/sessions/checkin con datos inválidos (sin ejercicios)", func(t *testing.T) {
		reqPayload := models.DailyCheckinRequest{
			SessionDate: "2026-11-22",
			Exercises:   []models.CheckinExerciseItem{},
		}
		body, _ := json.Marshal(reqPayload)

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/checkin", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("Error en app.Test: %v", err)
		}

		if resp.StatusCode != fiber.StatusBadRequest {
			t.Errorf("Código esperado 400 Bad Request, obtenido: %d", resp.StatusCode)
		}
	})

	t.Run("GET /api/sessions/history retorna array", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/sessions/history", nil)
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("Error en app.Test: %v", err)
		}

		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("Código esperado 200 OK, obtenido: %d", resp.StatusCode)
		}

		var history []models.DailySessionResponse
		if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
			t.Fatalf("Error al decodificar historial: %v", err)
		}

		if len(history) != 1 {
			t.Errorf("Se esperaba 1 sesión en el historial, obtenidas: %d", len(history))
		}
	})

	t.Run("GET /api/sessions/today responde 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/sessions/today", nil)
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("Error en app.Test: %v", err)
		}

		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("Código esperado 200 OK, obtenido: %d", resp.StatusCode)
		}
	})
}
