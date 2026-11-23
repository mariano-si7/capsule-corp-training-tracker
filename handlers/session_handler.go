package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"capsule-corp-training/models"
	"capsule-corp-training/service"
)

// SessionHandler expone los controladores REST para check-ins diarios y sesiones multi-ejercicio.
type SessionHandler struct {
	sessionService *service.SessionService
}

// NewSessionHandler es el constructor con inyección de dependencias del servicio de sesiones.
func NewSessionHandler(sessionService *service.SessionService) *SessionHandler {
	return &SessionHandler{sessionService: sessionService}
}

// RegisterDailyCheckin maneja POST /api/sessions/checkin
// Recibe los ejercicios completados en la jornada, evalúa el balance anatómico con la IA y persiste la sesión.
func (h *SessionHandler) RegisterDailyCheckin(c fiber.Ctx) error {
	var req models.DailyCheckinRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cuerpo de petición inválido: asegúrese de enviar un JSON con los ejercicios del check-in",
		})
	}

	if len(req.Exercises) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Debe incluir al menos un ejercicio en el check-in diario",
		})
	}

	for _, item := range req.Exercises {
		if item.ExerciseID <= 0 || item.Sets <= 0 || item.Reps <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Todos los ejercicios deben tener exercise_id, sets y reps mayores a cero",
			})
		}
	}

	response, err := h.sessionService.RegisterDailyCheckin(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(response)
}

// GetSessionHistory maneja GET /api/sessions/history
// Retorna las sesiones diarias organizadas cronológicamente con su desglose de ejercicios.
func (h *SessionHandler) GetSessionHistory(c fiber.Ctx) error {
	limitStr := c.Query("limit", "15")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 15
	}

	history, err := h.sessionService.GetSessionHistory(limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al consultar historial de check-ins diarios: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(history)
}

// GetTodaySession maneja GET /api/sessions/today
// Consulta si ya existe un check-in registrado para el día de hoy.
func (h *SessionHandler) GetTodaySession(c fiber.Ctx) error {
	todaySession, err := h.sessionService.GetTodaySession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al consultar sesión de hoy: " + err.Error(),
		})
	}

	if todaySession == nil {
		return c.Status(fiber.StatusOK).JSON(nil)
	}

	return c.Status(fiber.StatusOK).JSON(todaySession)
}
