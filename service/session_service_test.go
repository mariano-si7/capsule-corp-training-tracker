package service

import (
	"os"
	"path/filepath"
	"testing"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
)

func TestSessionService(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_session_service.db")
	defer os.Remove(tempDB)

	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar base de datos: %v", err)
	}
	defer db.Close()

	sessionRepo := repository.NewSessionRepository(db)
	workoutRepo := repository.NewWorkoutRepository(db)
	embedderClient := rag.NewEmbedderClient("")
	_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	retriever := rag.NewRetriever(db, embedderClient)
	_ = retriever.Warmup()

	svc := NewSessionService(sessionRepo, workoutRepo, retriever, "http://127.0.0.1:54321/v1/chat/completions")

	t.Run("Primer Check-in Diario exitoso asigna Coach Goku", func(t *testing.T) {
		req := models.DailyCheckinRequest{
			SessionDate: "2026-11-20",
			Notes:       "Primer día en la cámara de gravedad",
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 1, Sets: 3, Reps: 10}, // Dominadas: 30
				{ExerciseID: 2, Sets: 3, Reps: 10}, // Fondos: 30
				{ExerciseID: 4, Sets: 3, Reps: 10}, // Sentadillas: 30
			},
		}

		resp, err := svc.RegisterDailyCheckin(req)
		if err != nil {
			t.Fatalf("Fallo al registrar check-in: %v", err)
		}

		if resp.TotalVolume != 90 {
			t.Errorf("Volumen esperado 90, obtenido: %d", resp.TotalVolume)
		}
		if resp.CoachName != "Goku" {
			t.Errorf("Coach esperado Goku, obtenido: %s", resp.CoachName)
		}
		if resp.BalanceStatus != "Rutina Integral (Full Body)" {
			t.Errorf("Estado de balance esperado 'Rutina Integral (Full Body)', obtenido: '%s'", resp.BalanceStatus)
		}
		if len(resp.Exercises) != 3 {
			t.Fatalf("Se esperaban 3 ejercicios en la sesión, obtenidos: %d", len(resp.Exercises))
		}
	})

	t.Run("Segundo Check-in con bajada severa de volumen asigna Coach Vegeta", func(t *testing.T) {
		req := models.DailyCheckinRequest{
			SessionDate: "2026-11-21",
			Notes:       "Poco tiempo hoy",
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 3, Sets: 3, Reps: 10}, // Flexiones: 30 reps (bajada de 90 a 30 -> diff = -60)
			},
		}

		resp, err := svc.RegisterDailyCheckin(req)
		if err != nil {
			t.Fatalf("Fallo al registrar segundo check-in: %v", err)
		}

		if resp.TotalVolume != 30 {
			t.Errorf("Volumen esperado 30, obtenido: %d", resp.TotalVolume)
		}
		if resp.VolumeDiff != -60 {
			t.Errorf("VolumeDiff esperado -60, obtenido: %d", resp.VolumeDiff)
		}
		if resp.CoachName != "Vegeta" {
			t.Errorf("Coach esperado Vegeta ante bajón severo, obtenido: %s", resp.CoachName)
		}
	})

	t.Run("Validación de datos vacíos o incorrectos", func(t *testing.T) {
		// Sin ejercicios
		_, err := svc.RegisterDailyCheckin(models.DailyCheckinRequest{Exercises: []models.CheckinExerciseItem{}})
		if err == nil {
			t.Error("Se esperaba error al registrar sesión sin ejercicios")
		}

		// Ejercicio con series <= 0
		badReq := models.DailyCheckinRequest{
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 1, Sets: 0, Reps: 10},
			},
		}
		_, err = svc.RegisterDailyCheckin(badReq)
		if err == nil {
			t.Error("Se esperaba error al registrar ejercicio con series = 0")
		}
	})
}
