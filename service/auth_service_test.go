package service

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/repository"
)

func TestAuthService_RegisterLoginAndWelcome(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_auth_service.db")
	defer os.Remove(tempDB)

	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar BD de prueba: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	authSvc := NewAuthService(userRepo)

	// 1. Registro exitoso devuelve bienvenida dual de Goku y Vegeta + Token válido
	regResp, err := authSvc.Register(models.RegisterRequest{
		Username:    "Gohan_SSJ2",
		DisplayName: "Gohan",
		Password:    "kamehameha123",
	})
	if err != nil {
		t.Fatalf("Fallo al registrar usuario: %v", err)
	}
	if !regResp.IsNew {
		t.Errorf("Se esperaba IsNew=true en registro")
	}
	if regResp.Token == "" {
		t.Errorf("Se esperaba token generado")
	}
	if regResp.User.Username != "gohan_ssj2" || regResp.User.DisplayName != "Gohan" {
		t.Errorf("Usuario devuelto inesperado: %+v", regResp.User)
	}
	if !strings.Contains(regResp.Welcome.GokuMessage, "Gohan") {
		t.Errorf("Se esperaba saludo de Goku mencionando a Gohan, obtenido: %s", regResp.Welcome.GokuMessage)
	}
	if !strings.Contains(regResp.Welcome.VegetaMessage, "Gohan") {
		t.Errorf("Se esperaba saludo de Vegeta mencionando a Gohan, obtenido: %s", regResp.Welcome.VegetaMessage)
	}

	// 2. Registro duplicado devuelve ConflictError
	_, err = authSvc.Register(models.RegisterRequest{
		Username: "gohan_ssj2",
		Password: "otraPassword",
	})
	var conflictErr *ConflictError
	if !errors.As(err, &conflictErr) {
		t.Errorf("Se esperaba ConflictError para usuario duplicado, obtenido: %v", err)
	}

	// 3. Login con contraseña errónea devuelve AuthError
	_, err = authSvc.Login(models.LoginRequest{
		Username: "gohan_ssj2",
		Password: "wrong",
	})
	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Errorf("Se esperaba AuthError para password incorrecto, obtenido: %v", err)
	}

	// 4. Login válido funciona (case-insensitive username) y retorna bienvenida de regreso
	loginResp, err := authSvc.Login(models.LoginRequest{
		Username: "GOHAN_SSJ2",
		Password: "kamehameha123",
	})
	if err != nil {
		t.Fatalf("Fallo en login válido: %v", err)
	}
	if loginResp.IsNew {
		t.Errorf("Se esperaba IsNew=false en login")
	}
	if !strings.Contains(loginResp.Welcome.GokuMessage, "Gohan") || !strings.Contains(loginResp.Welcome.VegetaMessage, "Gohan") {
		t.Errorf("Se esperaban mensajes de bienvenida personalizados tras login: %+v", loginResp.Welcome)
	}

	// 5. VerifyToken valida correctamente el token emitido
	verified, err := authSvc.VerifyToken("Bearer " + loginResp.Token)
	if err != nil {
		t.Fatalf("VerifyToken falló para token válido: %v", err)
	}
	if verified.ID != regResp.User.ID {
		t.Errorf("ID esperado %d, obtenido %d", regResp.User.ID, verified.ID)
	}

	// 6. Logout revoca la sesión inmediatamente en el almacén
	if err := authSvc.Logout("Bearer " + loginResp.Token); err != nil {
		t.Fatalf("Logout falló: %v", err)
	}
	if _, err := authSvc.VerifyToken("Bearer " + loginResp.Token); err == nil {
		t.Errorf("Se esperaba error al verificar un token ya revocado tras Logout")
	}
}

func TestAuthService_FallbackSurvivesRestartAndRevokesLogout(t *testing.T) {
	t.Setenv("CAPSULE_AUTH_SECRET", "test-cloud-restart-secret")

	tempDB := filepath.Join(t.TempDir(), "test_auth_restart.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar BD de prueba: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	authSvcBeforeRestart := NewAuthService(userRepo)

	regResp, err := authSvcBeforeRestart.Register(models.RegisterRequest{
		Username:    "trunks_future",
		DisplayName: "Trunks",
		Password:    "capsulecorp99",
	})
	if err != nil {
		t.Fatalf("Fallo al registrar usuario: %v", err)
	}

	// Simular reinicio de contenedor sin Redis (nuevo AuthService con almacén en memoria vacío)
	authSvcAfterRestart := NewAuthService(userRepo)
	verified, err := authSvcAfterRestart.VerifyToken("Bearer " + regResp.Token)
	if err != nil {
		t.Fatalf("El token HMAC válido debería sobrevivir a un reinicio en modo sin Redis: %v", err)
	}
	if verified.Username != "trunks_future" {
		t.Errorf("Usuario esperado 'trunks_future', obtenido '%s'", verified.Username)
	}

	// Tras Logout explícito en el servicio reiniciado, el token debe quedar revocado
	if err := authSvcAfterRestart.Logout("Bearer " + regResp.Token); err != nil {
		t.Fatalf("Logout falló: %v", err)
	}
	if _, err := authSvcAfterRestart.VerifyToken("Bearer " + regResp.Token); err == nil {
		t.Errorf("Se esperaba error al verificar el token tras Logout en modo fallback")
	}
}
