package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/repository"
	"capsule-corp-training/service"
)

func setupAuthTestApp(t *testing.T) (*fiber.App, func()) {
	tempDB := filepath.Join(t.TempDir(), "test_auth_handler.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar BD de prueba: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo)
	authHandler := NewAuthHandler(authSvc)

	app := fiber.New()
	api := app.Group("/api")
	api.Post("/auth/register", authHandler.Register)
	api.Post("/auth/login", authHandler.Login)
	protected := api.Group("", NewAuthMiddleware(authSvc))
	protected.Get("/auth/me", authHandler.Me)
	protected.Post("/auth/logout", authHandler.Logout)

	return app, func() {
		db.Close()
		os.Remove(tempDB)
	}
}

func TestAuthHandlers_EndToEnd(t *testing.T) {
	app, cleanup := setupAuthTestApp(t)
	defer cleanup()

	// 1. Register
	regBody, _ := json.Marshal(models.RegisterRequest{
		Username:    "trunks",
		DisplayName: "Trunks",
		Password:    "capsule100g",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBuffer(regBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("Fallo en POST /api/auth/register: %v", err)
	}
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("Status esperado 201, obtenido %d", resp.StatusCode)
	}
	var regResp models.AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&regResp); err != nil {
		t.Fatalf("Error al decodificar registro: %v", err)
	}
	resp.Body.Close()

	if !strings.Contains(regResp.Welcome.GokuMessage, "Trunks") || !strings.Contains(regResp.Welcome.VegetaMessage, "Trunks") {
		t.Errorf("Mensajes de Goku y Vegeta inesperados: %+v", regResp.Welcome)
	}

	// 2. Me con token válido
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+regResp.Token)
	meResp, err := app.Test(meReq, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil || meResp.StatusCode != fiber.StatusOK {
		t.Fatalf("GET /api/auth/me falló: err=%v status=%d", err, meResp.StatusCode)
	}
	meResp.Body.Close()

	// 3. Login con credenciales válidas
	loginBody, _ := json.Marshal(models.LoginRequest{
		Username: "trunks",
		Password: "capsule100g",
	})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, err := app.Test(loginReq, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil || loginResp.StatusCode != fiber.StatusOK {
		t.Fatalf("POST /api/auth/login falló: err=%v status=%d", err, loginResp.StatusCode)
	}
	var loginData models.AuthResponse
	if err := json.NewDecoder(loginResp.Body).Decode(&loginData); err != nil {
		t.Fatalf("Error al decodificar login: %v", err)
	}
	loginResp.Body.Close()

	// 4. Logout revoca la sesión y el middleware rechaza el token después (401)
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutReq.Header.Set("Authorization", "Bearer "+loginData.Token)
	logoutResp, err := app.Test(logoutReq, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil || logoutResp.StatusCode != fiber.StatusOK {
		t.Fatalf("POST /api/auth/logout falló: err=%v status=%d", err, logoutResp.StatusCode)
	}
	logoutResp.Body.Close()

	meAfterLogout := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meAfterLogout.Header.Set("Authorization", "Bearer "+loginData.Token)
	meAfterResp, err := app.Test(meAfterLogout, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil || meAfterResp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("Se esperaba 401 tras logout, obtenido: err=%v status=%d", err, meAfterResp.StatusCode)
	}
	meAfterResp.Body.Close()
}
