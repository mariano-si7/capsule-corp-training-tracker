package repository

import (
	"os"
	"path/filepath"
	"testing"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
)

func TestSessionRepository(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_session_repo.db")
	defer os.Remove(tempDB)

	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar base de datos de test: %v", err)
	}
	defer db.Close()

	repo := NewSessionRepository(db)

	t.Run("SaveDailySession y GetDailySessionByID", func(t *testing.T) {
		record := &models.DailySessionRecord{
			SessionDate:   "2026-11-22",
			TotalVolume:   110,
			VolumeDiff:    0,
			CoachName:     "Goku",
			CoachFeedback: "¡Excelente jornada de entrenamiento!",
			BalanceStatus: "Equilibrado",
			Notes:         "Sensaciones muy buenas en dominadas",
		}

		items := []models.CheckinExerciseItem{
			{ExerciseID: 1, Sets: 3, Reps: 10}, // Dominadas: 30
			{ExerciseID: 2, Sets: 4, Reps: 10}, // Fondos: 40
			{ExerciseID: 4, Sets: 4, Reps: 10}, // Sentadillas: 40
		}

		saved, err := repo.SaveDailySession(record, items)
		if err != nil {
			t.Fatalf("Error al guardar sesión diaria: %v", err)
		}

		if saved.ID <= 0 {
			t.Errorf("ID esperado > 0, obtenido: %d", saved.ID)
		}
		if saved.SessionDate != "2026-11-22" {
			t.Errorf("Fecha esperada 2026-11-22, obtenida: %s", saved.SessionDate)
		}
		if saved.TotalVolume != 110 {
			t.Errorf("Volumen esperado 110, obtenido: %d", saved.TotalVolume)
		}
		if len(saved.Exercises) != 3 {
			t.Fatalf("Se esperaban 3 ejercicios en la sesión, obtenidos: %d", len(saved.Exercises))
		}
		if saved.Exercises[0].ExerciseName != "Dominadas" {
			t.Errorf("Ejercicio 1 esperado Dominadas, obtenido: %s", saved.Exercises[0].ExerciseName)
		}
	})

	t.Run("Actualización de sesión en la misma fecha (Idempotencia / Merge)", func(t *testing.T) {
		recordUpdated := &models.DailySessionRecord{
			SessionDate:   "2026-11-22",
			TotalVolume:   60,
			VolumeDiff:    0,
			CoachName:     "Vegeta",
			CoachFeedback: "¡Actualización de sesión!",
			BalanceStatus: "Dominio Empuje",
			Notes:         "Segunda tanda del día",
		}

		updatedItems := []models.CheckinExerciseItem{
			{ExerciseID: 2, Sets: 3, Reps: 10}, // Fondos: 30
			{ExerciseID: 3, Sets: 3, Reps: 10}, // Flexiones: 30
		}

		updated, err := repo.SaveDailySession(recordUpdated, updatedItems)
		if err != nil {
			t.Fatalf("Error al actualizar sesión: %v", err)
		}

		if updated.TotalVolume != 60 {
			t.Errorf("Volumen esperado 60 tras actualización, obtenido: %d", updated.TotalVolume)
		}
		if len(updated.Exercises) != 2 {
			t.Fatalf("Se esperaban 2 ejercicios tras actualización, obtenidos: %d", len(updated.Exercises))
		}
	})

	t.Run("GetPreviousDailySession y GetRecentDailySessions", func(t *testing.T) {
		// Insertar sesión para 2026-11-20
		recPrev := &models.DailySessionRecord{
			SessionDate:   "2026-11-20",
			TotalVolume:   80,
			VolumeDiff:    0,
			CoachName:     "Goku",
			CoachFeedback: "Sesión anterior",
			BalanceStatus: "Equilibrado",
		}
		itemsPrev := []models.CheckinExerciseItem{
			{ExerciseID: 1, Sets: 4, Reps: 10}, // 40
			{ExerciseID: 4, Sets: 4, Reps: 10}, // 40
		}
		_, err := repo.SaveDailySession(recPrev, itemsPrev)
		if err != nil {
			t.Fatalf("Error al insertar sesión previa: %v", err)
		}

		prev, err := repo.GetPreviousDailySession("2026-11-22")
		if err != nil {
			t.Fatalf("Error al obtener sesión previa: %v", err)
		}
		if prev == nil {
			t.Fatal("Se esperaba encontrar la sesión del 2026-11-20 como previa a 2026-11-22")
		}
		if prev.SessionDate != "2026-11-20" {
			t.Errorf("Fecha previa esperada 2026-11-20, obtenida: %s", prev.SessionDate)
		}

		recent, err := repo.GetRecentDailySessions(10)
		if err != nil {
			t.Fatalf("Error al obtener sesiones recientes: %v", err)
		}
		if len(recent) != 2 {
			t.Fatalf("Se esperaban 2 sesiones en el historial, obtenidas: %d", len(recent))
		}
		// Orden descendente por fecha
		if recent[0].SessionDate != "2026-11-22" || recent[1].SessionDate != "2026-11-20" {
			t.Errorf("Orden cronológico incorrecto: [0]=%s, [1]=%s", recent[0].SessionDate, recent[1].SessionDate)
		}
	})
}
