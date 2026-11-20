package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/static"

	"capsule-corp-training/database"
	"capsule-corp-training/handlers"
	"capsule-corp-training/repository"
	"capsule-corp-training/service"
)

func main() {
	log.Println("[Capsule Corp] Iniciando sistema de entrenamiento...")

	// 1. Inicialización de la Base de Datos SQLite (modernc.org/sqlite, sin CGO)
	db, err := database.InitDB("capsule_tracker.db")
	if err != nil {
		log.Fatalf("Error crítico al inicializar la base de datos: %v", err)
	}
	defer db.Close()

	// 2. Inyección Manual de Dependencias (Wiring entre capas)
	// Database -> Repository -> Service -> Handlers
	workoutRepo := repository.NewWorkoutRepository(db)
	workoutService := service.NewWorkoutService(workoutRepo, "http://127.0.0.1:8080/v1/chat/completions")
	workoutHandler := handlers.NewWorkoutHandler(workoutService)

	// 3. Crear aplicación Fiber v3
	app := fiber.New(fiber.Config{
		AppName: "Capsule Corp Training Tracker API v3",
	})

	// 4. Middlewares globales
	app.Use(logger.New())

	// Middleware CORS de Fiber v3: permite que el Frontend en Vue 3 se comunique sin bloqueos
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin, Content-Type, Accept"},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
	}))

	// 5. Registro de los 3 Endpoints Exactos del MVP
	api := app.Group("/api")
	api.Get("/exercises", workoutHandler.GetExercises)
	api.Get("/workouts", workoutHandler.GetWorkouts)
	api.Post("/workouts", workoutHandler.CreateWorkout)

	// 6. Servir Frontend estático compilado en Vue 3 + Vuetify 3
	app.Use("/", static.New("./frontend/dist"))

	// 7. Arrancar el servidor en el puerto 3000
	log.Println("[Capsule Corp] Servidor HTTP listo en http://127.0.0.1:3000")
	log.Fatal(app.Listen(":3000"))
}
