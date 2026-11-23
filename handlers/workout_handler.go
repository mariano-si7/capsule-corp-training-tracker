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
	service *service.WorkoutService
}

// NewWorkoutHandler es el constructor con inyección de dependencias del servicio.
func NewWorkoutHandler(service *service.WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{service: service}
}

// GetExercises maneja GET /api/exercises
// Retorna la lista de los 5 ejercicios base para que el frontend pueble el selector.
func (h *WorkoutHandler) GetExercises(c fiber.Ctx) error {
	exercises, err := h.service.GetAllExercises()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al consultar los ejercicios en la base de datos",
		})
	}
	return c.Status(fiber.StatusOK).JSON(exercises)
}

// GetWorkouts maneja GET /api/workouts
// Permite consultar el historial de entrenamientos con un límite opcional vía query param (?limit=10).
func (h *WorkoutHandler) GetWorkouts(c fiber.Ctx) error {
	limitStr := c.Query("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	workouts, err := h.service.GetRecentWorkouts(limit)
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

	response, err := h.service.RegisterWorkout(req)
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
	insights, err := h.service.GetAnalyticsInsights()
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

	response, err := h.service.AskCoachWithRAG(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al procesar la consulta con el Coach RAG: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
