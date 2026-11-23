package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
)

// SessionService orquesta la lógica de negocio para check-ins diarios multi-ejercicio,
// análisis biomecánico de empuje/tirón y evaluación holística con RAG y Dragon Ball Coaches.
type SessionService struct {
	sessionRepo *repository.SessionRepository
	workoutRepo *repository.WorkoutRepository
	retriever   *rag.Retriever
	aiEndpoint  string
	httpClient  *http.Client
}

// NewSessionService es el constructor del servicio inyectando repositorios y retriever RAG.
func NewSessionService(
	sessionRepo *repository.SessionRepository,
	workoutRepo *repository.WorkoutRepository,
	retriever *rag.Retriever,
	aiEndpoint string,
) *SessionService {
	if aiEndpoint == "" {
		aiEndpoint = "http://127.0.0.1:8080/v1/chat/completions"
	}
	return &SessionService{
		sessionRepo: sessionRepo,
		workoutRepo: workoutRepo,
		retriever:   retriever,
		aiEndpoint:  aiEndpoint,
		httpClient: &http.Client{
			Timeout: 6 * time.Second,
		},
	}
}

// RegisterDailyCheckin valida la jornada, calcula volumen total acumulado, evalúa balance muscular,
// compara contra la sesión previa y genera el dictamen holístico del Coach con RAG.
func (s *SessionService) RegisterDailyCheckin(req models.DailyCheckinRequest) (*models.DailySessionResponse, error) {
	// 1. Normalizar fecha (por defecto hoy en YYYY-MM-DD)
	sessionDate := strings.TrimSpace(req.SessionDate)
	if sessionDate == "" {
		sessionDate = time.Now().Format("2006-01-02")
	}

	// 2. Validaciones básicas
	if len(req.Exercises) == 0 {
		return nil, fmt.Errorf("debes agregar al menos un ejercicio para completar el check-in diario")
	}

	totalVolume := 0
	pushCount := 0
	pullCount := 0
	legsCount := 0
	coreCount := 0

	for i, item := range req.Exercises {
		if item.ExerciseID <= 0 || item.Sets <= 0 || item.Reps <= 0 {
			return nil, fmt.Errorf("ejercicio en posición %d inválido: series y repeticiones deben ser mayores a cero", i+1)
		}
		totalVolume += item.Sets * item.Reps

		// Clasificación biomecánica Dragon Ball
		switch item.ExerciseID {
		case 1: // Dominadas
			pullCount++
		case 2, 3: // Fondos, Flexiones
			pushCount++
		case 4: // Sentadillas
			legsCount++
		case 5: // Elevaciones de piernas
			coreCount++
		}
	}

	// 3. Determinar Balance Anatómico de la Jornada
	var balanceStatus string
	if pushCount > 0 && pullCount > 0 && (legsCount > 0 || coreCount > 0) {
		balanceStatus = "Rutina Integral (Full Body)"
	} else if pushCount > 0 && pullCount > 0 {
		balanceStatus = "Equilibrado (Empuje y Tirón)"
	} else if pushCount > 0 && pullCount == 0 {
		balanceStatus = "Dominio de Empuje"
	} else if pullCount > 0 && pushCount == 0 {
		balanceStatus = "Dominio de Tirón"
	} else if legsCount > 0 && pushCount == 0 && pullCount == 0 {
		balanceStatus = "Enfoque en Piernas"
	} else if coreCount > 0 && pushCount == 0 && pullCount == 0 {
		balanceStatus = "Enfoque en Core"
	} else {
		balanceStatus = "Sesión Especializada"
	}

	// 4. Comparar contra la última sesión previa a esta fecha
	volumeDiff := 0
	prevSession, err := s.sessionRepo.GetPreviousDailySession(sessionDate)
	if err != nil {
		log.Printf("[SessionService] Advertencia al buscar sesión previa: %v", err)
	} else if prevSession != nil {
		volumeDiff = totalVolume - prevSession.TotalVolume
	}

	// 5. Determinar Coach asignado según rendimiento y balance
	coachName := "Goku"
	if volumeDiff < -10 || (pushCount > 1 && pullCount == 0) {
		coachName = "Vegeta"
	}

	// 6. Consultar base de conocimiento RAG sobre fatiga, recuperación y sobrecarga
	var ragContext string
	if s.retriever != nil {
		ragQuery := fmt.Sprintf("recuperación de fatiga y balance de sobrecarga para volumen diario %d estado %s", totalVolume, balanceStatus)
		matches, err := s.retriever.Retrieve(ragQuery, 2)
		if err == nil && len(matches) > 0 {
			var sb strings.Builder
			for _, m := range matches {
				sb.WriteString(fmt.Sprintf("[%s]: %s ", m.DocName, m.Content))
			}
			ragContext = sb.String()
			if len(ragContext) > 300 {
				ragContext = ragContext[:300] + "..."
			}
		}
	}

	// 7. Generar feedback holístico (IA llama.cpp o fallback temático fundamentado)
	coachFeedback := s.generateCoachDailyFeedback(coachName, totalVolume, volumeDiff, balanceStatus, ragContext, prevSession != nil)

	// 8. Persistir sesión diaria y ejercicios en la base de datos
	record := &models.DailySessionRecord{
		SessionDate:   sessionDate,
		TotalVolume:   totalVolume,
		VolumeDiff:    volumeDiff,
		CoachName:     coachName,
		CoachFeedback: coachFeedback,
		BalanceStatus: balanceStatus,
		Notes:         strings.TrimSpace(req.Notes),
	}

	return s.sessionRepo.SaveDailySession(record, req.Exercises)
}

// GetSessionHistory recupera el historial de check-ins diarios.
func (s *SessionService) GetSessionHistory(limit int) ([]models.DailySessionResponse, error) {
	if limit <= 0 {
		limit = 15
	}
	return s.sessionRepo.GetRecentDailySessions(limit)
}

// GetTodaySession recupera el check-in registrado para el día de hoy, si existe.
func (s *SessionService) GetTodaySession() (*models.DailySessionResponse, error) {
	today := time.Now().Format("2006-01-02")
	return s.sessionRepo.GetDailySessionByDate(today)
}

// generateCoachDailyFeedback genera el mensaje holístico del Coach.
func (s *SessionService) generateCoachDailyFeedback(
	coachName string,
	totalVolume int,
	volumeDiff int,
	balanceStatus string,
	ragContext string,
	hasPrevSession bool,
) string {
	// Intentar llamada a llama.cpp si está configurado
	feedback, err := s.callLlamaDailySession(coachName, totalVolume, volumeDiff, balanceStatus, ragContext)
	if err == nil && strings.TrimSpace(feedback) != "" {
		return strings.TrimSpace(feedback)
	}

	// Fallback inteligente determinista basado en el conocimiento RAG
	if coachName == "Goku" {
		if !hasPrevSession {
			return fmt.Sprintf("¡Hola, soy Goku! ¡Primer check-in completado con %d repeticiones totales y estado '%s'! La cámara de gravedad de Capsule Corp registró tu ki base. ¡Mañana seguiremos elevando el nivel!", totalVolume, balanceStatus)
		}
		if volumeDiff > 0 {
			return fmt.Sprintf("¡Increíble trabajo! Hoy sumaste %d repeticiones en total (+%d reps vs tu sesión previa), logrando un estado '%s'. Según la doctrina Saiyajin, este estímulo superará tus límites. ¡Descansa y come bien!", totalVolume, volumeDiff, balanceStatus)
		}
		return fmt.Sprintf("¡Buen entrenamiento! Mantuviste un volumen sólido de %d repeticiones con balance '%s'. Recuerda que la constancia diaria es el secreto para dominar el ki.", totalVolume, balanceStatus)
	}

	// Coach Vegeta
	if volumeDiff < 0 {
		return fmt.Sprintf("¡Atención, insecto! Tu volumen total hoy fue de %d repeticiones (%d reps respecto a tu sesión anterior). Tu estado fue '%s'. La ciencia del entrenamiento prohíbe la flojera en la gravedad de 100G. ¡Mañana recupera el terreno perdido!", totalVolume, volumeDiff, balanceStatus)
	}
	return fmt.Sprintf("¡Escucha bien! Terminaste tu jornada con %d repeticiones pero detecté '%s'. Si descuidas las cadenas opuestas tu postura colapsará en combate. ¡Aplica intensidad con disciplina!", totalVolume, balanceStatus)
}

// callLlamaDailySession envía la petición HTTP a llama.cpp para evaluar la sesión diaria.
func (s *SessionService) callLlamaDailySession(
	coachName string,
	totalVolume int,
	volumeDiff int,
	balanceStatus string,
	ragContext string,
) (string, error) {
	var systemPrompt string
	if coachName == "Goku" {
		systemPrompt = "Eres Son Goku de Dragon Ball Z en la sala de entrenamiento de Capsule Corp. Eres motivador, enérgico y cordial. Evalúa el check-in diario del atleta en 2-3 oraciones concisas basándote en su volumen y balance muscular."
	} else {
		systemPrompt = "Eres el Príncipe Vegeta de Dragon Ball Z en Capsule Corp. Eres estricto, orgulloso y disciplinado. Corrige los desbalances y exige superación en 2-3 oraciones concisas sin rodeos."
	}

	userPrompt := fmt.Sprintf(
		"Check-in diario del atleta:\n- Volumen acumulado de la jornada: %d reps\n- Diferencia respecto a la sesión anterior: %+d reps\n- Balance anatómico: %s\n- Contexto de la base de conocimiento: %s\nDa tu evaluación para el día.",
		totalVolume, volumeDiff, balanceStatus, ragContext,
	)

	type Message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}

	payload := struct {
		Model       string    `json:"model"`
		Messages    []Message `json:"messages"`
		Temperature float64   `json:"temperature"`
		MaxTokens   int       `json:"max_tokens"`
	}{
		Model: "llama-3.2-1b",
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: 0.6,
		MaxTokens:   120,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.aiEndpoint, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("código HTTP inesperado: %d", resp.StatusCode)
	}

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return "", err
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no hubo respuestas de la IA")
	}

	return chatResp.Choices[0].Message.Content, nil
}
