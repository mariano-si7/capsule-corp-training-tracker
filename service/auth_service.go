package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/repository"
)

const sessionTTL = 7 * 24 * time.Hour

// AuthError representa errores de credenciales o autenticación (HTTP 401).
type AuthError struct {
	Message string
}

func (e *AuthError) Error() string {
	return e.Message
}

// ConflictError representa conflictos de unicidad como usuario duplicado (HTTP 409).
type ConflictError struct {
	Message string
}

func (e *ConflictError) Error() string {
	return e.Message
}

// AuthService gestiona registro, login, emisión/verificación de tokens, sesiones en Redis y bienvenidas de Goku y Vegeta.
type AuthService struct {
	userRepo     *repository.UserRepository
	sessionStore *database.RedisSessionStore
	secret       []byte
}

// NewAuthService construye el servicio de autenticación con secreto HMAC configurable y almacén de sesiones.
func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	secretStr := strings.TrimSpace(os.Getenv("CAPSULE_AUTH_SECRET"))
	if secretStr == "" {
		secretStr = "capsule-corp-gravity-chamber-100g-local-secret"
	}
	return &AuthService{
		userRepo:     userRepo,
		sessionStore: database.NewMemorySessionStore(),
		secret:       []byte(secretStr),
	}
}

// SetSessionStore inyecta el almacén de sesiones respaldado por Redis.
func (s *AuthService) SetSessionStore(store *database.RedisSessionStore) {
	if store != nil {
		s.sessionStore = store
	}
}

type tokenClaims struct {
	UserID   int    `json:"uid"`
	Username string `json:"usr"`
	Exp      int64  `json:"exp"`
}

// Register crea una cuenta nueva y genera el saludo dual de bienvenida de Goku y Vegeta.
func (s *AuthService) Register(req models.RegisterRequest) (*models.AuthResponse, error) {
	username := strings.TrimSpace(req.Username)
	displayName := strings.TrimSpace(req.DisplayName)
	password := req.Password

	if len(username) < 3 {
		return nil, &ValidationError{Message: "El nombre de usuario debe tener al menos 3 caracteres"}
	}
	if strings.ContainsAny(username, " \t\n\r") {
		return nil, &ValidationError{Message: "El nombre de usuario no puede contener espacios"}
	}
	if len(password) < 4 {
		return nil, &ValidationError{Message: "La contraseña debe tener al menos 4 caracteres"}
	}
	if displayName == "" {
		displayName = username
	}

	existing, err := s.userRepo.GetUserByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("error al verificar disponibilidad de usuario: %w", err)
	}
	if existing != nil {
		return nil, &ConflictError{Message: fmt.Sprintf("El guerrero '%s' ya existe en Capsule Corp. Elige otro nombre o inicia sesión.", username)}
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("error al proteger la contraseña: %w", err)
	}

	user, err := s.userRepo.CreateUser(username, displayName, string(hashBytes))
	if err != nil {
		return nil, err
	}

	token, err := s.signToken(user)
	if err != nil {
		return nil, err
	}

	if s.sessionStore != nil {
		if err := s.sessionStore.StoreSession(context.Background(), token, user, sessionTTL); err != nil {
			return nil, fmt.Errorf("error al almacenar sesión en Redis: %w", err)
		}
	}

	return &models.AuthResponse{
		Token:   token,
		User:    *user,
		IsNew:   true,
		Welcome: buildCoachWelcome(user.DisplayName, true),
	}, nil
}

// Login valida credenciales existentes y devuelve el saludo dual de Goku y Vegeta.
func (s *AuthService) Login(req models.LoginRequest) (*models.AuthResponse, error) {
	username := strings.TrimSpace(req.Username)
	password := req.Password

	if username == "" || password == "" {
		return nil, &ValidationError{Message: "Ingresa tu usuario y contraseña para entrar a la cámara"}
	}

	user, err := s.userRepo.GetUserByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("error al consultar cuenta: %w", err)
	}
	if user == nil {
		return nil, &AuthError{Message: "Usuario o contraseña incorrectos"}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, &AuthError{Message: "Usuario o contraseña incorrectos"}
	}

	token, err := s.signToken(user)
	if err != nil {
		return nil, err
	}

	if s.sessionStore != nil {
		if err := s.sessionStore.StoreSession(context.Background(), token, user, sessionTTL); err != nil {
			return nil, fmt.Errorf("error al almacenar sesión en Redis: %w", err)
		}
	}

	return &models.AuthResponse{
		Token:   token,
		User:    *user,
		IsNew:   false,
		Welcome: buildCoachWelcome(user.DisplayName, false),
	}, nil
}

// VerifyToken valida un token HMAC-SHA256 y recupera el usuario vigente de BD.
func (s *AuthService) VerifyToken(token string) (*models.User, error) {
	token = strings.TrimSpace(strings.TrimPrefix(token, "Bearer "))
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, &AuthError{Message: "Sesión inválida o expirada"}
	}

	payloadB64, sigB64 := parts[0], parts[1]
	expectedSig := s.computeMAC(payloadB64)
	providedSig, err := base64.RawURLEncoding.DecodeString(sigB64)
	if err != nil || !hmac.Equal(expectedSig, providedSig) {
		return nil, &AuthError{Message: "Firma de sesión inválida"}
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return nil, &AuthError{Message: "Token corrupto"}
	}

	var claims tokenClaims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return nil, &AuthError{Message: "No se pudieron leer los datos de sesión"}
	}

	if time.Now().Unix() > claims.Exp {
		return nil, &AuthError{Message: "Tu sesión ha expirado. Inicia sesión nuevamente."}
	}

	if s.sessionStore != nil {
		if s.sessionStore.IsRedisActive() {
			sessionUser, err := s.sessionStore.GetSession(context.Background(), token)
			if err != nil {
				return nil, fmt.Errorf("error al validar sesión en Redis: %w", err)
			}
			if sessionUser == nil {
				return nil, &AuthError{Message: "Sesión expirada o cerrada. Inicia sesión nuevamente."}
			}
		} else if s.sessionStore.IsRevoked(token) {
			return nil, &AuthError{Message: "Sesión expirada o cerrada. Inicia sesión nuevamente."}
		}
	}

	user, err := s.userRepo.GetUserByID(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("error al validar usuario de sesión: %w", err)
	}
	if user == nil {
		return nil, &AuthError{Message: "La cuenta asociada ya no existe"}
	}

	return user, nil
}

// Logout revoca inmediatamente una sesión activa eliminándola de Redis.
func (s *AuthService) Logout(token string) error {
	cleanToken := strings.TrimSpace(strings.TrimPrefix(token, "Bearer "))
	if cleanToken == "" || s.sessionStore == nil {
		return nil
	}
	return s.sessionStore.DeleteSession(context.Background(), cleanToken)
}

func (s *AuthService) signToken(user *models.User) (string, error) {
	claims := tokenClaims{
		UserID:   user.ID,
		Username: user.Username,
		Exp:      time.Now().Add(7 * 24 * time.Hour).Unix(),
	}
	raw, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("error al serializar claims de sesión: %w", err)
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(raw)
	sigB64 := base64.RawURLEncoding.EncodeToString(s.computeMAC(payloadB64))
	return payloadB64 + "." + sigB64, nil
}

func (s *AuthService) computeMAC(data string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func buildCoachWelcome(displayName string, isNew bool) models.CoachWelcome {
	if isNew {
		return models.CoachWelcome{
			GokuMessage: fmt.Sprintf(
				"¡Hola, %s! ¡Qué increíble tener a un nuevo guerrero en la Cámara de Gravedad de Capsule Corp! Yo te ayudaré a planear tu próxima rutina y a mantener el entusiasmo arriba. ¡Vamos a entrenar juntos!",
				displayName,
			),
			VegetaMessage: fmt.Sprintf(
				"¡Hmph! Así que eres el nuevo recluta, %s... Bienvenido a los 100G. No me importa tu nivel inicial, pero vigilaré cada movimiento para proteger tus articulaciones y exigirte técnica perfecta. ¡No me decepciones!",
				displayName,
			),
		}
	}

	return models.CoachWelcome{
		GokuMessage: fmt.Sprintf(
			"¡Hey, %s! ¡Qué alegría verte de regreso en la Cámara de Gravedad! Estoy listo para revisar tu progreso de hoy y sugerirte cómo superar tus límites en la siguiente sesión.",
			displayName,
		),
		VegetaMessage: fmt.Sprintf(
			"¡Por fin regresas, %s! La gravedad a 100G no perdona a los indisciplinados. Registra tus ejercicios de hoy y recuerda reportar cualquier molestia para ajustar la carga como un verdadero Saiyajin.",
			displayName,
		),
	}
}
