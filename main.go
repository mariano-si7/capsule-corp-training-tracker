package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/static"

	"capsule-corp-training/database"
	"capsule-corp-training/handlers"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
	"capsule-corp-training/service"
)

func main() {
	log.Println("[Capsule Corp] Iniciando sistema de entrenamiento y motor RAG...")

	// 1. Inicialización de la Base de Datos SQLite (modernc.org/sqlite, sin CGO)
	db, err := database.InitDB("capsule_tracker.db")
	if err != nil {
		log.Fatalf("Error crítico al inicializar la base de datos: %v", err)
	}
	defer db.Close()

	// 2. Inicialización del Subsistema RAG (Embeddings, Ingestión y Retriever)
	embedder := rag.NewEmbedder("http://127.0.0.1:8080/v1/embeddings")
	if count, err := rag.IngestKnowledgeBase(db, "./knowledge_base", embedder); err != nil {
		log.Printf("[RAG Advertencia] Ingestión de base de conocimiento: %v", err)
	} else if count > 0 {
		log.Printf("[RAG] %d fragmentos nuevos indexados en la base de datos.", count)
	}

	retriever := rag.NewRetriever(db, embedder)
	if err := retriever.Warmup(); err != nil {
		log.Printf("[RAG Advertencia] Warmup de vectores en memoria: %v", err)
	}

	// 3. Inyección Manual de Dependencias (Wiring entre capas)
	// Database -> Repositories -> Retriever -> Services -> Handlers
	workoutRepo := repository.NewWorkoutRepository(db)
	workoutService := service.NewWorkoutService(workoutRepo, retriever, "http://127.0.0.1:8080/v1/chat/completions")
	workoutHandler := handlers.NewWorkoutHandler(workoutService)

	sessionRepo := repository.NewSessionRepository(db)
	sessionService := service.NewSessionService(sessionRepo, workoutRepo, retriever, "http://127.0.0.1:8080/v1/chat/completions")
	sessionHandler := handlers.NewSessionHandler(sessionService)

	// 4. Crear aplicación Fiber v3
	app := fiber.New(fiber.Config{
		AppName: "Capsule Corp Training Tracker API v3 + RAG & Daily Check-in",
	})

	// 5. Middlewares globales
	app.Use(logger.New())

	// Middleware CORS de Fiber v3: permite que el Frontend en Vue 3 se comunique sin bloqueos
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin, Content-Type, Accept"},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
	}))

	// 6. Registro de Endpoints REST (MVP + RAG & Analytics + Daily Sessions)
	api := app.Group("/api")
	api.Get("/exercises", workoutHandler.GetExercises)
	api.Get("/workouts", workoutHandler.GetWorkouts)
	api.Post("/workouts", workoutHandler.CreateWorkout)
	api.Get("/analytics/insights", workoutHandler.GetAnalyticsInsights)
	api.Post("/rag/ask", workoutHandler.AskCoach)

	// Endpoints para Check-in Diario y Sesiones Multi-ejercicio por Fecha
	api.Post("/sessions/checkin", sessionHandler.RegisterDailyCheckin)
	api.Get("/sessions/history", sessionHandler.GetSessionHistory)
	api.Get("/sessions/today", sessionHandler.GetTodaySession)

	// 7. Servir Frontend estático compilado en Vue 3 + Vuetify 3
	app.Use("/", static.New("./frontend/dist"))

	// 8. Arrancar el servidor en el puerto 3000
	log.Println("[Capsule Corp] Servidor HTTP listo en http://127.0.0.1:3000")
	log.Fatal(app.Listen(":3000"))
}
