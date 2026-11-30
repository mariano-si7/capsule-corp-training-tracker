package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"capsule-corp-training/models"
	"capsule-corp-training/service"
)

// WorkoutHandler expone los controladores HTTP de la API REST usando Fiber v3.
type WorkoutHandler struct {
	service     *service.WorkoutService
	authService *service.AuthService
}

// NewWorkoutHandler es el constructor con inyección de dependencias del servicio.
func NewWorkoutHandler(service *service.WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{service: service}
}

// SetAuthService permite inyectar el servicio de autenticación para resolución multi-inquilino.
func (h *WorkoutHandler) SetAuthService(authService *service.AuthService) {
	h.authService = authService
}

func (h *WorkoutHandler) requireUserID(c fiber.Ctx) (int, bool) {
	if user, ok := c.Locals("user").(*models.User); ok && user != nil && user.ID > 0 {
		return user.ID, true
	}
	if h.authService == nil {
		return 3, true
	}
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		authHeader = c.Get("authorization")
	}
	if strings.TrimSpace(authHeader) == "" {
		_ = c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Sesión requerida. Inicia sesión para acceder a tus entrenamientos.",
		})
		return 0, false
	}
	user, err := h.authService.VerifyToken(authHeader)
	if err != nil || user == nil || user.ID <= 0 {
		_ = c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Tu sesión ha expirado o es inválida. Inicia sesión nuevamente.",
		})
		return 0, false
	}
	return user.ID, true
}

// GetExercises maneja GET /api/exercises
// Retorna la lista de los ejercicios para que el frontend pueble el selector.
func (h *WorkoutHandler) GetExercises(c fiber.Ctx) error {
	exercises, err := h.service.GetAllExercises()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al consultar los ejercicios en la base de datos",
		})
	}
	return c.Status(fiber.StatusOK).JSON(exercises)
}

// AddExerciseRequest representa el cuerpo recibido para investigar e insertar un nuevo ejercicio.
type AddExerciseRequest struct {
	Name string `json:"name"`
}

// AddExercise maneja POST /api/exercises
// Investiga en la web el ejercicio, infiere su grupo muscular con análisis biomecánico/IA,
// lo persiste en Firebird/SQLite y lo devuelve para ser seleccionado inmediatamente.
func (h *WorkoutHandler) AddExercise(c fiber.Ctx) error {
	var req AddExerciseRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cuerpo de solicitud inválido",
		})
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Debes especificar el nombre del ejercicio a insertar",
		})
	}

	ex, err := h.service.AddOrDiscoverExercise(c.Context(), name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(ex)
}

// GetWorkouts maneja GET /api/workouts
// Permite consultar el historial de entrenamientos con un límite opcional vía query param (?limit=10).
func (h *WorkoutHandler) GetWorkouts(c fiber.Ctx) error {
	userID, ok := h.requireUserID(c)
	if !ok {
		return nil
	}

	limitStr := c.Query("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	workouts, err := h.service.GetRecentWorkoutsForUser(userID, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al consultar el historial de entrenamientos",
		})
	}
	return c.Status(fiber.StatusOK).JSON(workouts)
}

// CreateWorkout maneja POST /api/workouts
// Recibe el JSON con {exercise_id, sets, reps}, ejecuta la lógica de sobrecarga progresiva,
// obtiene el comentario de Goku/Vegeta (vía IA o fallback) y responde con el registro creado.
func (h *WorkoutHandler) CreateWorkout(c fiber.Ctx) error {
	userID, ok := h.requireUserID(c)
	if !ok {
		return nil
	}

	var req models.CreateWorkoutRequest

	// En Fiber v3, c.Bind().Body(&req) reemplaza a BodyParser
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cuerpo de petición inválido: asegúrese de enviar un JSON válido",
		})
	}

	// Validación de entrada a nivel de controlador
	if req.ExerciseID <= 0 || req.Sets <= 0 || req.Reps <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Los campos exercise_id, sets y reps deben ser números enteros mayores a cero",
		})
	}

	response, err := h.service.RegisterWorkoutForUser(userID, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(response)
}

// GetAnalyticsInsights maneja GET /api/analytics/insights
// Retorna el análisis de tendencias, patrones, detección de estancamiento y predicciones de volumen
// para cada uno de los ejercicios registrados, enriquecido con la base de conocimiento RAG.
func (h *WorkoutHandler) GetAnalyticsInsights(c fiber.Ctx) error {
	userID, ok := h.requireUserID(c)
	if !ok {
		return nil
	}

	insights, err := h.service.GetAnalyticsInsightsForUser(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al calcular las métricas analíticas: " + err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(insights)
}

// AskCoach maneja POST /api/rag/ask
// Recibe una pregunta en lenguaje natural, consulta la base de conocimiento vía RAG
// y retorna la respuesta del Coach (Goku o Vegeta) con citas bibliográficas.
func (h *WorkoutHandler) AskCoach(c fiber.Ctx) error {
	userID, ok := h.requireUserID(c)
	if !ok {
		return nil
	}

	var req models.AskRAGRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cuerpo de petición inválido: asegúrese de enviar un JSON con la propiedad 'question'",
		})
	}

	if strings.TrimSpace(req.Question) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "La pregunta no puede estar vacía",
		})
	}

	response, err := h.service.AskCoachWithRAGForUser(userID, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al procesar la consulta con el Coach RAG: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

// ReindexKnowledgeBase maneja POST /api/rag/reindex
// Escanea ./knowledge_base, re-vectoriza los fragmentos en Qdrant y actualiza el respaldo relacional.
func (h *WorkoutHandler) ReindexKnowledgeBase(c fiber.Ctx) error {
	resp, err := h.service.ReindexKnowledgeBase("")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al reindexar la base de conocimiento: " + err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}
