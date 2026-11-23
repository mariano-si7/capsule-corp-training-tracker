//go:build ignore

package main

import (
	"fmt"
	"log"
	"strings"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
	"capsule-corp-training/service"
)

func main() {
	fmt.Println(strings.Repeat("=", 68))
	fmt.Println("       CAPSULE CORP TRAINING TRACKER - DEMOSTRACIÓN TÉCNICA")
	fmt.Println(strings.Repeat("=", 68))
	fmt.Println("Inicializando SQLite y Capas de Software...")

	// 1. Inicializar conexión SQLite y Repository
	db, err := database.InitDB("capsule_tracker.db")
	if err != nil {
		log.Fatalf("Error al inicializar la base de datos: %v", err)
	}
	defer db.Close()

	repo := repository.NewWorkoutRepository(db)
	embedder := rag.NewEmbedder("")
	retriever := rag.NewRetriever(db, embedder)
	_ = retriever.Warmup()
	svc := service.NewWorkoutService(repo, retriever, "http://127.0.0.1:8080/v1/chat/completions")
	fmt.Println("[OK] Base de datos conectada, tablas creadas y servicio instanciado.")

	// 2. Consultar y mostrar los 5 ejercicios base
	fmt.Println("\n>> 1. CONSULTANDO EJERCICIOS BASE DESDE SQLITE:")
	exercises, err := svc.GetAllExercises()
	if err != nil {
		log.Fatalf("Error al obtener ejercicios: %v", err)
	}

	for _, ex := range exercises {
		fmt.Printf("   [ID %d] %-25s -> Grupo: %s\n", ex.ID, ex.Name, ex.MuscleGroup)
	}

	// 3. Probar lógica de negocio: Entrenamiento 1 (Superación / Inicio -> Coach Goku)
	fmt.Println("\n>> 2. REGISTRANDO SESIÓN 1 (Dominadas - Alto Rendimiento):")
	workout1, err := svc.RegisterWorkout(models.CreateWorkoutRequest{
		ExerciseID: 1, // Dominadas
		Sets:       4,
		Reps:       10, // Total: 40
	})
	if err != nil {
		log.Fatalf("Error en sesión 1: %v", err)
	}
	fmt.Printf("   [OK] ID: #%d | Volumen: %d | Diff: %+d reps\n", workout1.ID, workout1.TotalVolume, workout1.VolumeDiff)
	fmt.Printf("   Coach asignado: %s\n", workout1.CoachName)
	fmt.Printf("   Mensaje: \"%s\"\n", workout1.CoachMessage)

	// 4. Probar lógica de negocio: Entrenamiento 2 (Bajada de volumen -> Coach Vegeta)
	fmt.Println("\n>> 3. REGISTRANDO SESIÓN 2 (Dominadas - Bajada de Volumen):")
	workout2, err := svc.RegisterWorkout(models.CreateWorkoutRequest{
		ExerciseID: 1, // Dominadas
		Sets:       3,
		Reps:       6, // Total: 18 (vs 40 anterior -> Diff: -22)
	})
	if err != nil {
		log.Fatalf("Error en sesión 2: %v", err)
	}
	fmt.Printf("   [OK] ID: #%d | Volumen: %d | Diff: %+d reps\n", workout2.ID, workout2.TotalVolume, workout2.VolumeDiff)
	fmt.Printf("   Coach asignado: %s\n", workout2.CoachName)
	fmt.Printf("   Mensaje: \"%s\"\n", workout2.CoachMessage)

	// 5. Consultar historial con INNER JOIN
	fmt.Println("\n>> 4. HISTORIAL RECIENTE COMPLETO (INNER JOIN SQLITE):")
	history, err := svc.GetRecentWorkouts(5)
	if err != nil {
		log.Fatalf("Error al obtener historial: %v", err)
	}

	for _, item := range history {
		fmt.Println("   " + strings.Repeat("-", 64))
		fmt.Printf("   Registro #%d | Ejercicio: %s (%s)\n", item.ID, item.ExerciseName, item.MuscleGroup)
		fmt.Printf("   Series: %d | Reps: %d | Volumen: %d reps (Diff: %+d)\n", item.Sets, item.Reps, item.TotalVolume, item.VolumeDiff)
		fmt.Printf("   Coach: %s\n", item.CoachName)
		fmt.Printf("   Feedback: \"%s\"\n", item.CoachMessage)
		fmt.Printf("   Fecha: %s\n", item.CreatedAt.Format("2006-01-02 15:04:05"))
	}
	fmt.Println("   " + strings.Repeat("-", 64))

	fmt.Println("\n" + strings.Repeat("=", 68))
	fmt.Println(" ¡DEMOSTRACIÓN EXITOSA! Lógica de Sobrecarga, Goku y Vegeta funcionando.")
	fmt.Println(strings.Repeat("=", 68))
}
