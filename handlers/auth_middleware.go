package handlers

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"capsule-corp-training/service"
)

// NewAuthMiddleware crea un middleware oficial de Fiber v3 que valida el token Bearer
// y verifica que la sesión siga activa en Redis antes de ejecutar el controlador.
func NewAuthMiddleware(authService *service.AuthService) fiber.Handler {
	return func(c fiber.Ctx) error {
		if authService == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Servicio de autenticación no disponible",
			})
		}

		authHeader := strings.TrimSpace(c.Get("Authorization"))
		if authHeader == "" {
			authHeader = strings.TrimSpace(c.Get("authorization"))
		}
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Sesión requerida. Inicia sesión para acceder a tus entrenamientos.",
			})
		}

		user, err := authService.VerifyToken(authHeader)
		if err != nil || user == nil || user.ID <= 0 {
			var authErr *service.AuthError
			if errors.As(err, &authErr) {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": authErr.Error(),
				})
			}
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Tu sesión ha expirado o es inválida. Inicia sesión nuevamente.",
			})
		}

		c.Locals("user", user)
		return c.Next()
	}
}
