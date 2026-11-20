package main

import (
	"fmt"
	"log"
	"strings"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/repository"
)

func main() {
	fmt.Println(strings.Repeat("=", 65))
	fmt.Println("     CAPSULE CORP TRAINING TRACKER - DEMOSTRACIÓN TÉCNICA")
	fmt.Println(strings.Repeat("=", 65))
	fmt.Println("Inicializando base de datos SQLite 'capsule_tracker.db'...")

	// 1. Inicializar conexión, esquema y semilla
	db, err := database.InitDB("capsule_tracker.db")
	if err != nil {
		log.Fatalf("Error al inicializar la base de datos: %v", err)
	}
	defer db.Close()

	repo := repository.NewWorkoutRepository(db)
	fmt.Println("[OK] Base de datos conectada, tablas creadas y semilla verificada.\n")

	// 2. Consultar y mostrar los 5 ejercicios base
	fmt.Println(">> 1. CONSULTANDO EJERCICIOS BASE DESDE SQLITE:")
	exercises, err := repo.GetAllExercises()
	if err != nil {
		log.Fatalf("Error al obtener ejercicios: %v", err)
	}

	for _, ex := range exercises {
		fmt.Printf("   [ID %d] %-25s -> Grupo: %s\n", ex.ID, ex.Name, ex.MuscleGroup)
	}

	// 3. Simular registro de un entrenamiento para demostrar la capa Repository
	fmt.Println("\n>> 2. REGISTRANDO UN ENTRENAMIENTO DE PRUEBA:")
	demoLog := &models.WorkoutLog{
		ExerciseID:   1, // Dominadas
		Sets:         3,
		Reps:         10,
		TotalVolume:  30,
		VolumeDiff:   0,
		CoachName:    "Goku",
		CoachMessage: "¡Increíble energía! ¡Tus dominadas están aumentando tu poder de pelea!",
	}

	if err := repo.SaveWorkout(demoLog); err != nil {
		log.Fatalf("Error al guardar entrenamiento de prueba: %v", err)
	}
	fmt.Printf("   [OK] Entrenamiento guardado exitosamente con ID: #%d\n", demoLog.ID)

	// 4. Consultar historial con INNER JOIN
	fmt.Println("\n>> 3. CONSULTANDO HISTORIAL RECIENTE (INNER JOIN WORKOUT_LOGS + EXERCISES):")
	history, err := repo.GetRecentWorkouts(5)
	if err != nil {
		log.Fatalf("Error al obtener historial: %v", err)
	}

	for _, item := range history {
		fmt.Println("   -------------------------------------------------------------")
		fmt.Printf("   Log #%d | Ejercicio: %s (%s)\n", item.ID, item.ExerciseName, item.MuscleGroup)
		fmt.Printf("   Series: %d | Reps: %d | Volumen Total: %d reps\n", item.Sets, item.Reps, item.TotalVolume)
		fmt.Printf("   Coach: %s | Comentario: \"%s\"\n", item.CoachName, item.CoachMessage)
		fmt.Printf("   Fecha: %s\n", item.CreatedAt.Format("2006-01-02 15:04:05"))
	}
	fmt.Println("   -------------------------------------------------------------")

	fmt.Println("\n" + strings.Repeat("=", 65))
	fmt.Println(" ¡DEMOSTRACIÓN EXITOSA! Arquitectura en Capas y SQLite funcionando.")
	fmt.Println(strings.Repeat("=", 65))
}
