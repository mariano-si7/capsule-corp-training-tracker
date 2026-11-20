package repository

import (
	"os"
	"testing"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
)

func TestWorkoutRepository(t *testing.T) {
	tempDB := "test_repo.db"
	defer os.Remove(tempDB)

	// 1. Inicializar base de datos de prueba
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Fallo al inicializar base de datos: %v", err)
	}
	defer db.Close()

	repo := NewWorkoutRepository(db)

	// 2. Probar GetAllExercises
	t.Run("GetAllExercises retorna los 5 ejercicios base", func(t *testing.T) {
		exercises, err := repo.GetAllExercises()
		if err != nil {
			t.Fatalf("Error inesperado en GetAllExercises: %v", err)
		}
		if len(exercises) != 5 {
			t.Fatalf("Se esperaban 5 ejercicios, se obtuvieron: %d", len(exercises))
		}
		t.Logf("✓ Ejercicios cargados correctamente: %d ejercicios encontrados", len(exercises))
		for _, ex := range exercises {
			t.Logf("  - ID: %d | Nombre: %s | Grupo: %s", ex.ID, ex.Name, ex.MuscleGroup)
		}
	})

	// 3. Probar GetLastWorkoutByExercise sin registros previos (debe retornar nil, nil sin error)
	t.Run("GetLastWorkoutByExercise maneja sql.ErrNoRows retornando nil", func(t *testing.T) {
		lastWorkout, err := repo.GetLastWorkoutByExercise(1)
		if err != nil {
			t.Fatalf("No debería arrojar error cuando no hay registros: %v", err)
		}
		if lastWorkout != nil {
			t.Fatalf("Se esperaba nil para el primer entrenamiento, se obtuvo: %+v", lastWorkout)
		}
		t.Log("✓ sql.ErrNoRows manejado exitosamente: retorno nil para primer entrenamiento")
	})

	// 4. Probar SaveWorkout
	firstLog := &models.WorkoutLog{
		ExerciseID:   1, // Dominadas
		Sets:         3,
		Reps:         8,
		TotalVolume:  24,
		VolumeDiff:   0,
		CoachName:    "Goku",
		CoachMessage: "¡Buen comienzo! ¡Tu ki está aumentando!",
	}

	t.Run("SaveWorkout inserta y asigna ID autogenerado", func(t *testing.T) {
		err := repo.SaveWorkout(firstLog)
		if err != nil {
			t.Fatalf("Error al guardar workout: %v", err)
		}
		if firstLog.ID <= 0 {
			t.Fatalf("Se esperaba un ID positivo autogenerado, se obtuvo: %d", firstLog.ID)
		}
		t.Logf("✓ Workout guardado con ID generado: %d", firstLog.ID)
	})

	// 5. Probar GetLastWorkoutByExercise ahora que existe un registro
	t.Run("GetLastWorkoutByExercise retorna el ultimo registro guardado", func(t *testing.T) {
		lastWorkout, err := repo.GetLastWorkoutByExercise(1)
		if err != nil {
			t.Fatalf("Error al consultar ultimo workout: %v", err)
		}
		if lastWorkout == nil {
			t.Fatal("Se esperaba encontrar el registro recién guardado, se obtuvo nil")
		}
		if lastWorkout.TotalVolume != 24 {
			t.Errorf("Se esperaba volumen total de 24, se obtuvo: %d", lastWorkout.TotalVolume)
		}
		t.Logf("✓ Ultimo workout encontrado: ID=%d, Volumen=%d, Coach=%s", lastWorkout.ID, lastWorkout.TotalVolume, lastWorkout.CoachName)
	})

	// 6. Probar GetRecentWorkouts con INNER JOIN
	t.Run("GetRecentWorkouts retorna datos combinados con exercises", func(t *testing.T) {
		history, err := repo.GetRecentWorkouts(10)
		if err != nil {
			t.Fatalf("Error al obtener historial: %v", err)
		}
		if len(history) != 1 {
			t.Fatalf("Se esperaba 1 registro en el historial, se obtuvieron: %d", len(history))
		}
		item := history[0]
		if item.ExerciseName != "Dominadas" {
			t.Errorf("El INNER JOIN falló: se esperaba 'Dominadas', se obtuvo: '%s'", item.ExerciseName)
		}
		t.Logf("✓ Historial con INNER JOIN exitoso:")
		t.Logf("  - Ejercicio: %s (%s)", item.ExerciseName, item.MuscleGroup)
		t.Logf("  - Series: %d | Reps: %d | Volumen: %d | Coach: %s", item.Sets, item.Reps, item.TotalVolume, item.CoachName)
		t.Logf("  - Mensaje: \"%s\"", item.CoachMessage)
	})
}
