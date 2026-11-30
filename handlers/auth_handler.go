package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"capsule-corp-training/models"
	"capsule-corp-training/service"
)

// AuthHandler expone los endpoints HTTP de autenticación (/api/auth/*).
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler construye el controlador de autenticación.
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register maneja POST /api/auth/register
func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Datos de registro inválidos",
		})
	}

	resp, err := h.authService.Register(req)
	if err != nil {
		var valErr *service.ValidationError
		var conflictErr *service.ConflictError
		switch {
		case errors.As(err, &valErr):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": valErr.Error()})
		case errors.As(err, &conflictErr):
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": conflictErr.Error()})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error interno al crear la cuenta"})
		}
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

// Login maneja POST /api/auth/login
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Formato de inicio de sesión inválido",
		})
	}

	resp, err := h.authService.Login(req)
	if err != nil {
		var valErr *service.ValidationError
		var authErr *service.AuthError
		switch {
		case errors.As(err, &valErr):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": valErr.Error()})
		case errors.As(err, &authErr):
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": authErr.Error()})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error interno al iniciar sesión"})
		}
	}

	return c.Status(fiber.StatusOK).JSON(resp)
}

// Me maneja GET /api/auth/me
func (h *AuthHandler) Me(c fiber.Ctx) error {
	if user, ok := c.Locals("user").(*models.User); ok && user != nil {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"user": user,
		})
	}

	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Token de autorización requerido",
		})
	}

	user, err := h.authService.VerifyToken(authHeader)
	if err != nil {
		var authErr *service.AuthError
		if errors.As(err, &authErr) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": authErr.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error al validar sesión"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user": user,
	})
}

// Logout maneja POST /api/auth/logout y revoca la sesión activa en Redis.
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		authHeader = c.Get("authorization")
	}
	if err := h.authService.Logout(authHeader); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al cerrar sesión en Redis",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Sesión cerrada y revocada exitosamente",
	})
}
