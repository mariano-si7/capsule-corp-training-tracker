package main

import (
	"database/sql"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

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

func getEnvOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	log.Println("[Capsule Corp] Iniciando sistema de entrenamiento y motor RAG...")

	// 1. Inicialización de la Base de Datos (Firebird 5 en Docker con fallback automático a SQLite)
	dbDriver := strings.ToLower(getEnvOrDefault("DB_DRIVER", "auto"))
	sqlitePath := getEnvOrDefault("SQLITE_PATH", "capsule_tracker.db")
	dbDSN := getEnvOrDefault("FIREBIRD_DSN", "sysdba:MasterKey@127.0.0.1:3050/capsule_db?charset=UTF8")
	shouldTryFirebird := dbDriver != "sqlite"
	if shouldTryFirebird && (strings.Contains(dbDSN, "127.0.0.1:3050") || strings.Contains(dbDSN, "localhost:3050")) {
		conn, err := net.DialTimeout("tcp", "127.0.0.1:3050", 300*time.Millisecond)
		if err != nil {
			shouldTryFirebird = false
		} else {
			conn.Close()
		}
	}

	var db *sql.DB
	if shouldTryFirebird {
		var err error
		db, err = database.InitDB(dbDSN)
		if err != nil {
			log.Printf("[Database Advertencia] Firebird 5 no disponible en %s (%v). Recurriendo a SQLite local (%s)...", dbDSN, err, sqlitePath)
			db = nil
		}
	}

	if db == nil {
		if dir := filepath.Dir(sqlitePath); dir != "" && dir != "." {
			if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
				log.Printf("[Database Advertencia] No se pudo crear directorio %s: %v", dir, mkErr)
			}
		}
		var err error
		db, err = database.InitDB(sqlitePath)
		if err != nil {
			log.Fatalf("Error crítico al inicializar la base de datos: %v", err)
		}
	}
	defer db.Close()

	// 2. Inicialización del Subsistema RAG Dual-Model (Bi-Encoder BGE-Small + Cross-Encoder BGE-Reranker con Qdrant)
	fastEmbedURL := getEnvOrDefault("FASTEMBED_URL", "http://127.0.0.1:8000")
	knowledgeDir := getEnvOrDefault("KNOWLEDGE_BASE_DIR", "./knowledge_base")
	embedderClient := rag.NewEmbedderClient(fastEmbedURL)
	if count, err := rag.IngestKnowledgeBase(db, knowledgeDir, embedderClient); err != nil {
		log.Printf("[RAG Advertencia] Ingestión de base de conocimiento: %v", err)
	} else if count > 0 {
		log.Printf("[RAG] %d fragmentos nuevos indexados en Qdrant y base relacional.", count)
	}

	retriever := rag.NewRetriever(db, embedderClient)
	if err := retriever.Warmup(); err != nil {
		log.Printf("[RAG Advertencia] Warmup de vectores en Qdrant: %v", err)
	}

	// 3. Inyección Manual de Dependencias (Wiring entre capas)
	aiURL := getEnvOrDefault("LLAMA_API_URL", "")
	if aiURL == "" {
		if conn, err := net.DialTimeout("tcp", "127.0.0.1:8080", 150*time.Millisecond); err == nil {
			conn.Close()
			aiURL = "http://127.0.0.1:8080/v1/chat/completions"
			log.Println("[Capsule Corp] Motor IA detectado en 127.0.0.1:8080 (llama-server local).")
		} else {
			aiURL = "http://127.0.0.1:9090/v1/chat/completions"
		}
	}
	workoutRepo := repository.NewWorkoutRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	userRepo := repository.NewUserRepository(db)

	workoutService := service.NewWorkoutService(workoutRepo, retriever, aiURL)
	workoutService.SetSessionRepository(sessionRepo)
	workoutService.SetKnowledgeDir(knowledgeDir)
	workoutHandler := handlers.NewWorkoutHandler(workoutService)

	sessionService := service.NewSessionService(sessionRepo, workoutRepo, retriever, aiURL)
	sessionHandler := handlers.NewSessionHandler(sessionService)

	authService := service.NewAuthService(userRepo)
	redisStore := database.InitRedis("")
	defer redisStore.Close()
	authService.SetSessionStore(redisStore)
	authHandler := handlers.NewAuthHandler(authService)

	workoutHandler.SetAuthService(authService)
	sessionHandler.SetAuthService(authService)

	// 4. Crear aplicación Fiber v3
	app := fiber.New(fiber.Config{
		AppName: "Capsule Corp Training Tracker API v3 + RAG & Daily Check-in",
	})

	// 5. Middlewares globales
	app.Use(logger.New())

	// Middleware CORS de Fiber v3: permite que el Frontend en Vue 3 se comunique sin bloqueos
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin, Content-Type, Accept, Authorization"},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
	}))

	// 6. Registro de Endpoints REST (MVP + RAG & Analytics + Daily Sessions + Auth)
	api := app.Group("/api")
	// Rutas públicas
	api.Post("/auth/register", authHandler.Register)
	api.Post("/auth/login", authHandler.Login)
	api.Get("/exercises", workoutHandler.GetExercises)

	// Rutas protegidas por Middleware de Fiber v3 + Redis
	protected := api.Group("", handlers.NewAuthMiddleware(authService))
	protected.Get("/auth/me", authHandler.Me)
	protected.Post("/auth/logout", authHandler.Logout)

	protected.Post("/exercises", workoutHandler.AddExercise)
	protected.Get("/workouts", workoutHandler.GetWorkouts)
	protected.Post("/workouts", workoutHandler.CreateWorkout)
	protected.Get("/analytics/insights", workoutHandler.GetAnalyticsInsights)
	protected.Post("/rag/ask", workoutHandler.AskCoach)
	protected.Post("/rag/reindex", workoutHandler.ReindexKnowledgeBase)

	// Endpoints para Check-in Diario y Sesiones Multi-ejercicio por Fecha
	protected.Post("/sessions/checkin", sessionHandler.RegisterDailyCheckin)
	protected.Get("/sessions/history", sessionHandler.GetSessionHistory)
	protected.Get("/sessions/today", sessionHandler.GetTodaySession)

	// Endpoint ligero de salud para monitoreo y despliegues cloud (Railway / Docker)
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":       "ok",
			"db_driver":    database.DriverName,
			"redis_active": redisStore.IsRedisActive(),
		})
	})

	// 7. Servir Frontend estático compilado en Vue 3 + Vuetify 3 (con cabeceras sin caché para metadatos PWA)
	app.Get("/manifest.webmanifest", func(c fiber.Ctx) error {
		data, err := os.ReadFile("./frontend/dist/manifest.webmanifest")
		if err != nil {
			return fiber.ErrNotFound
		}
		c.Set(fiber.HeaderContentType, "application/manifest+json; charset=utf-8")
		c.Set(fiber.HeaderCacheControl, "no-cache, no-store, must-revalidate")
		return c.Send(data)
	})
	app.Use(func(c fiber.Ctx) error {
		p := c.Path()
		if p == "/sw.js" {
			c.Set("Cache-Control", "no-cache, no-store, must-revalidate")
		}
		return c.Next()
	})
	app.Use("/", static.New("./frontend/dist"))

	// 8. Arrancar el servidor en el puerto configurado (PORT o 3000 por defecto)
	port := getEnvOrDefault("PORT", "3000")
	log.Printf("[Capsule Corp] Servidor HTTP listo en http://0.0.0.0:%s", port)
	log.Fatal(app.Listen(":" + port))
}
