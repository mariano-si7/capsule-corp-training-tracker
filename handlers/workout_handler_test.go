package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gofiber/fiber/v3"
	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/repository"
	"capsule-corp-training/service"
)

func setupTestApp(t *testing.T) (*fiber.App, func()) {
	tempDB := "test_handlers.db"
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar base de datos de test: %v", err)
	}

	repo := repository.NewWorkoutRepository(db)
	svc := service.NewWorkoutService(repo, "http://127.0.0.1:54321/v1/chat/completions")
	handler := NewWorkoutHandler(svc)

	app := fiber.New()
	api := app.Group("/api")
	api.Get("/exercises", handler.GetExercises)
	api.Get("/workouts", handler.GetWorkouts)
	api.Post("/workouts", handler.CreateWorkout)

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
	resp, err := app.Test(req)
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

	resp, err := app.Test(req)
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
