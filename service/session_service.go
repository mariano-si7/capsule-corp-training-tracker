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

// ValidationError representa un error de validación de entrada del usuario (HTTP 400 Bad Request).
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// SessionService orquesta la lógica de negocio para check-ins diarios multi-ejercicio,
// análisis biomecánico de empuje/tirón, detección de cadencia y evaluación holística con RAG y Dragon Ball Coaches.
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
		aiEndpoint = "http://127.0.0.1:9090/v1/chat/completions"
	}
	return &SessionService{
		sessionRepo: sessionRepo,
		workoutRepo: workoutRepo,
		retriever:   retriever,
		aiEndpoint:  aiEndpoint,
		httpClient:  newLlamaHTTPClientForEndpoint(aiEndpoint),
	}
}

// RegisterDailyCheckin valida la jornada, consulta los ejercicios reales en BD, analiza cadencia e historial,
// consulta el pipeline RAG (top-3 sin truncado) y genera la prescripción estructurada Goku/Vegeta.
// Mantiene retrocompatibilidad delegando al usuario por defecto (Mariano, user_id=3).
func (s *SessionService) RegisterDailyCheckin(req models.DailyCheckinRequest) (*models.DailySessionResponse, error) {
	return s.RegisterDailyCheckinForUser(3, req)
}

// RegisterDailyCheckinForUser valida y persiste el check-in diario aislando los datos para el usuario especificado.
func (s *SessionService) RegisterDailyCheckinForUser(userID int, req models.DailyCheckinRequest) (*models.DailySessionResponse, error) {
	if userID <= 0 {
		userID = 3
	}
	// 1. Normalizar y validar fecha (por defecto hoy en YYYY-MM-DD)
	sessionDate := strings.TrimSpace(req.SessionDate)
	if sessionDate == "" {
		sessionDate = time.Now().Format("2006-01-02")
	} else if _, err := time.Parse("2006-01-02", sessionDate); err != nil {
		return nil, &ValidationError{Message: "formato de session_date inválido (se esperaba YYYY-MM-DD)"}
	}

	// 2. Validaciones básicas
	if len(req.Exercises) == 0 {
		return nil, &ValidationError{Message: "debes agregar al menos un ejercicio para completar el check-in diario"}
	}

	exMap := make(map[int]models.Exercise)
	if s.workoutRepo != nil {
		if allEx, err := s.workoutRepo.GetAllExercises(); err == nil {
			for _, ex := range allEx {
				exMap[ex.ID] = ex
			}
		} else {
			log.Printf("[SessionService] Advertencia al consultar catálogo de ejercicios: %v", err)
		}
	}

	totalVolume := 0
	pushCount := 0
	pullCount := 0
	legsCount := 0
	coreCount := 0
	todayDetails := make([]models.SessionExerciseDetail, 0, len(req.Exercises))
	exerciseNames := make([]string, 0, len(req.Exercises))

	for i, item := range req.Exercises {
		if item.ExerciseID <= 0 || item.Sets <= 0 || item.Reps <= 0 {
			return nil, &ValidationError{Message: fmt.Sprintf("ejercicio en posición %d inválido: series y repeticiones deben ser mayores a cero", i+1)}
		}

		ex, ok := exMap[item.ExerciseID]
		if !ok && s.workoutRepo != nil {
			found, err := s.workoutRepo.GetExerciseByID(item.ExerciseID)
			if err != nil {
				return nil, fmt.Errorf("error al verificar ejercicio %d: %w", item.ExerciseID, err)
			}
			if found != nil {
				ex = *found
				ok = true
			}
		}
		if !ok {
			return nil, &ValidationError{Message: fmt.Sprintf("el ejercicio con id %d no existe en el catálogo", item.ExerciseID)}
		}

		vol := item.Sets * item.Reps
		totalVolume += vol

		todayDetails = append(todayDetails, models.SessionExerciseDetail{
			ExerciseID:   ex.ID,
			ExerciseName: ex.Name,
			MuscleGroup:  ex.MuscleGroup,
			Sets:         item.Sets,
			Reps:         item.Reps,
			Volume:       vol,
		})
		exerciseNames = append(exerciseNames, ex.Name)

		// Clasificación biomecánica dinámica a partir de muscle_group y nombre en BD
		descriptor := strings.ToLower(ex.MuscleGroup + " " + ex.Name)
		switch {
		case strings.Contains(descriptor, "espalda") || strings.Contains(descriptor, "bíceps") || strings.Contains(descriptor, "biceps") || strings.Contains(descriptor, "dominada") || strings.Contains(descriptor, "tirón"):
			pullCount++
		case strings.Contains(descriptor, "pecho") || strings.Contains(descriptor, "tríceps") || strings.Contains(descriptor, "triceps") || strings.Contains(descriptor, "hombro") || strings.Contains(descriptor, "fondo") || strings.Contains(descriptor, "flexi"):
			pushCount++
		case strings.Contains(descriptor, "pierna") || strings.Contains(descriptor, "cuádriceps") || strings.Contains(descriptor, "cuadriceps") || strings.Contains(descriptor, "sentadilla"):
			legsCount++
		case strings.Contains(descriptor, "core") || strings.Contains(descriptor, "abdomen") || strings.Contains(descriptor, "elevaci"):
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

	// 4. Comparar contra la última sesión previa a esta fecha y cargar historial completo
	volumeDiff := 0
	prevSession, err := s.sessionRepo.GetPreviousDailySessionForUser(userID, sessionDate)
	if err != nil {
		log.Printf("[SessionService] Advertencia al buscar sesión previa: %v", err)
	} else if prevSession != nil {
		volumeDiff = totalVolume - prevSession.TotalVolume
	}

	historySessions, err := s.sessionRepo.GetRecentDailySessionsForUser(userID, 30)
	if err != nil {
		log.Printf("[SessionService] Advertencia al consultar historial de sesiones: %v", err)
		historySessions = nil
	}

	var recentWorkouts []models.WorkoutResponse
	if s.workoutRepo != nil {
		recentWorkouts, err = s.workoutRepo.GetRecentWorkoutsForUser(userID, 20)
		if err != nil {
			log.Printf("[SessionService] Advertencia al consultar workout_logs recientes: %v", err)
		}
	}

	// Combinar el historial existente con la sesión actual (reemplazando cualquier entrada previa de la misma fecha)
	sessionsForCadence := make([]models.DailySessionResponse, 0, len(historySessions)+1)
	for _, hs := range historySessions {
		if hs.SessionDate == sessionDate {
			continue
		}
		sessionsForCadence = append(sessionsForCadence, hs)
	}
	sessionsForCadence = append(sessionsForCadence, models.DailySessionResponse{
		ID:            999999999,
		SessionDate:   sessionDate,
		TotalVolume:   totalVolume,
		VolumeDiff:    volumeDiff,
		BalanceStatus: balanceStatus,
		Notes:         strings.TrimSpace(req.Notes),
		Exercises:     todayDetails,
	})

	cadence := AnalyzeTrainingCadence(sessionsForCadence, recentWorkouts, sessionDate)
	historySummary := FormatFullHistoryForPrompt(sessionsForCadence, recentWorkouts, cadence)

	// 5. Determinar Coach principal según rendimiento, balance, cadencia y señales de dolor/interrupción
	cleanNotes := strings.TrimSpace(req.Notes)
	hasPainAlert, affectedArea := DetectPainOrInjurySignal(cleanNotes)
	coachName := "Goku"
	if hasPainAlert || volumeDiff < -10 || (pushCount > 1 && pullCount == 0) || cadence.NeedsDeload || cadence.ConsecutiveSameGroupWarning {
		coachName = "Vegeta"
	}

	// 6. Consultar base de conocimiento RAG (Top-3 completo, sin truncar a 300 chars)
	var matches []models.ChunkMatch
	var ragContextBuilder strings.Builder
	var ragSources []string
	seenSources := make(map[string]bool)

	if s.retriever != nil {
		signalTags := "hipertrofia RIR supercompensación prevención lesiones"
		if hasPainAlert {
			signalTags = fmt.Sprintf("dolor lesión prevención recuperación biomecánica descanso descarga %s %s", affectedArea, cleanNotes)
		} else if cadence.NeedsDeload || cadence.PlateauDetected {
			signalTags = "descarga deload meseta fatiga recuperación prevención lesiones"
		}
		ragQuery := fmt.Sprintf(
			"ejercicios %s balance %s volumen %d patrón %s %s",
			strings.Join(exerciseNames, " "), balanceStatus, totalVolume, cadence.TrainingPattern, signalTags,
		)
		retrieved, err := s.retriever.Retrieve(ragQuery, 3)
		if err != nil {
			log.Printf("[SessionService] Advertencia al consultar RAG: %v", err)
		} else if len(retrieved) > 0 {
			matches = retrieved
			for _, m := range matches {
				if m.DocName != "" && !seenSources[m.DocName] {
					seenSources[m.DocName] = true
					ragSources = append(ragSources, m.DocName)
				}
				secTitle := m.SectionTitle
				if secTitle == "" {
					secTitle = "General"
				}
				ragContextBuilder.WriteString(fmt.Sprintf("[Fuente: %s | Sección: %s]\n%s\n\n", m.DocName, secTitle, m.Content))
			}
		}
	}

	if len(ragSources) == 0 {
		if hasPainAlert {
			ragSources = []string{
				"02_biomecanica_y_prevencion_lesiones.md",
				"03_fisiologia_recuperacion_y_nutricion.md",
			}
		} else {
			ragSources = []string{
				"01_hipertrofia_y_sobrecarga_progresiva.md",
				"02_biomecanica_y_prevencion_lesiones.md",
			}
		}
	}

	// 7. Generar prescripción estructurada (llama.cpp JSON estricto o fallback determinista)
	coachFeedback, prescription := s.generateCoachDailyPrescription(
		coachName,
		sessionDate,
		totalVolume,
		volumeDiff,
		balanceStatus,
		todayDetails,
		cadence,
		historySummary,
		ragContextBuilder.String(),
		ragSources,
		matches,
		prevSession != nil,
		cleanNotes,
		hasPainAlert,
		affectedArea,
	)

	prescriptionBytes, err := json.Marshal(prescription)
	if err != nil {
		log.Printf("[SessionService] Advertencia al serializar prescription_json: %v", err)
	}

	// 8. Persistir sesión diaria, ejercicios y prescription_json en la base de datos
	record := &models.DailySessionRecord{
		UserID:           userID,
		SessionDate:      sessionDate,
		TotalVolume:      totalVolume,
		VolumeDiff:       volumeDiff,
		CoachName:        coachName,
		CoachFeedback:    coachFeedback,
		BalanceStatus:    balanceStatus,
		Notes:            strings.TrimSpace(req.Notes),
		PrescriptionJSON: string(prescriptionBytes),
	}

	return s.sessionRepo.SaveDailySession(record, req.Exercises)
}

// GetSessionHistory recupera el historial de check-ins diarios (por defecto usuario Mariano ID 3).
func (s *SessionService) GetSessionHistory(limit int) ([]models.DailySessionResponse, error) {
	return s.GetSessionHistoryForUser(3, limit)
}

// GetSessionHistoryForUser recupera el historial de check-ins diarios para un usuario específico.
func (s *SessionService) GetSessionHistoryForUser(userID int, limit int) ([]models.DailySessionResponse, error) {
	if userID <= 0 {
		userID = 3
	}
	if limit <= 0 {
		limit = 15
	}
	return s.sessionRepo.GetRecentDailySessionsForUser(userID, limit)
}

// GetTodaySession recupera el check-in registrado para el día de hoy, si existe (por defecto usuario Mariano ID 3).
func (s *SessionService) GetTodaySession() (*models.DailySessionResponse, error) {
	return s.GetTodaySessionForUser(3)
}

// GetTodaySessionForUser recupera el check-in registrado para el día de hoy para un usuario específico.
func (s *SessionService) GetTodaySessionForUser(userID int) (*models.DailySessionResponse, error) {
	if userID <= 0 {
		userID = 3
	}
	today := time.Now().Format("2006-01-02")
	return s.sessionRepo.GetDailySessionByDateForUser(userID, today)
}

func (s *SessionService) generateCoachDailyPrescription(
	coachName string,
	sessionDate string,
	totalVolume int,
	volumeDiff int,
	balanceStatus string,
	todayExercises []models.SessionExerciseDetail,
	cadence CadenceAnalysis,
	historySummary string,
	ragContext string,
	allowedSources []string,
	matches []models.ChunkMatch,
	hasPrevSession bool,
	notes string,
	hasPainAlert bool,
	affectedArea string,
) (string, models.SessionPrescription) {
	rawContent, err := s.callLlamaDailySession(
		coachName, sessionDate, totalVolume, volumeDiff, balanceStatus,
		todayExercises, cadence, historySummary, ragContext, allowedSources,
		notes, hasPainAlert, affectedArea,
	)
	if err == nil && strings.TrimSpace(rawContent) != "" {
		if feedback, rx, ok := parseSessionPrescriptionJSON(rawContent, allowedSources); ok {
			// Garantizar que los campos deterministas de cadencia y fuentes siempre estén presentes
			rx.TrainingPattern = cadence.TrainingPattern
			rx.RecommendedReturnDays = cadence.RecommendedReturnDays
			rx.RecommendedReturnDate = cadence.RecommendedReturnDate
			if len(rx.RAGSources) == 0 {
				rx.RAGSources = allowedSources
			}
			if strings.TrimSpace(rx.ScientificRationale) == "" {
				rx.ScientificRationale = buildCleanRationaleFromMatches(matches, cadence)
			}
			if strings.TrimSpace(rx.RecommendedAction) == "" {
				rx.RecommendedAction = buildCleanActionFromMatches(matches, cadence)
			}
			return feedback, rx
		}
		log.Printf("[SessionService] Respuesta JSON de llama.cpp inválida o incompleta; activando fallback RAG determinista.")
	} else if err != nil {
		log.Printf("[SessionService] llama.cpp no disponible (%v); activando fallback RAG determinista.", err)
	}

	return BuildDeterministicSessionPrescription(
		coachName, totalVolume, volumeDiff, balanceStatus, todayExercises, cadence, matches, hasPrevSession, notes,
	)
}

// callLlamaDailySession solicita a llama.cpp una prescripción técnica JSON estrictamente anclada al RAG.
func (s *SessionService) callLlamaDailySession(
	coachName string,
	sessionDate string,
	totalVolume int,
	volumeDiff int,
	balanceStatus string,
	todayExercises []models.SessionExerciseDetail,
	cadence CadenceAnalysis,
	historySummary string,
	ragContext string,
	allowedSources []string,
	notes string,
	hasPainAlert bool,
	affectedArea string,
) (string, error) {
	exLines := make([]string, 0, len(todayExercises))
	for _, ex := range todayExercises {
		exLines = append(exLines, fmt.Sprintf("- %s (%s): %d series x %d reps = %d reps",
			ex.ExerciseName, ex.MuscleGroup, ex.Sets, ex.Reps, ex.Volume))
	}

	systemPrompt := `Eres el sistema dual de entrenamiento de Capsule Corp (Coach Goku y Coach Vegeta).
REGLA CRÍTICA ANTI-ALUCINACIÓN:
- Basa TODAS tus recomendaciones técnicas, rangos (RIR, RPE, segundos excéntricos, pausas, descansos, recuperación y prevención) EXCLUSIVAMENTE en el contexto RAG proporcionado y en los datos reales del historial del atleta.
- NO inventes estudios, porcentajes ni archivos que no aparezcan en el contexto RAG.
- Responde ÚNICAMENTE con un objeto JSON válido (sin texto adicional fuera del JSON) con esta estructura exacta:
{
  "coach_feedback": "Evaluación concisa del coach principal asignado sobre la sesión de hoy y su progreso real.",
  "next_routine_suggestion": "Voz de SON GOKU: entusiasta y fraternal, reconoce exactamente los ejercicios/series/reps de hoy, menciona el patrón de frecuencia y propone la rutina concreta para la fecha de retorno sugerida (evitando cualquier zona lesionada o dolorosa si hay alerta).",
  "vegeta_precaution": "Voz de VEGETA: severo y exigente ('¡Escucha, insecto!'), enfocado en biomecánica, salud articular/tendinosa, desbalances y prevención de lesiones/sobreentrenamiento según los ejercicios y notas de hoy.",
  "scientific_rationale": "Explicación científica breve citando los principios recuperados del RAG.",
  "recommended_action": "Acción técnica puntual y medible para hoy y la siguiente sesión.",
  "sources": ["archivo1.md", "archivo2.md"]
}`

	painAlertBlock := ""
	if hasPainAlert {
		zone := affectedArea
		if zone == "" {
			zone = "la zona afectada"
		}
		painAlertBlock = fmt.Sprintf(
			"\nALERTA PRIORITARIA DE DOLOR / INTERRUPCIÓN DE RUTINA:\n- Notas de hoy del atleta: \"%s\"\n- Zona afectada detectada: %s\n- Coach principal OBLIGATORIO: Vegeta.\n- INSTRUCCIÓN OBLIGATORIA PARA VEGETA (en 'coach_feedback' y 'vegeta_precaution'): indica qué hacer AHORA MISMO (detener carga sobre %s, reposo, hidratación y evaluar si el dolor supera 3/10) y cómo adaptar las PRÓXIMAS SESIONES (omitir o regresar ejercicios de %s y entrenar solo cadenas no afectadas o descarga hasta quedar libre de dolor).\n- INSTRUCCIÓN OBLIGATORIA PARA GOKU (en 'next_routine_suggestion'): NO propongas ejercicios que agraven %s; adapta la próxima rutina a recuperación o cadenas no afectadas.\n",
			notes, zone, zone, zone, zone,
		)
	} else if notes != "" {
		painAlertBlock = fmt.Sprintf("\nNotas de hoy del atleta: %s\n", notes)
	}

	userPrompt := fmt.Sprintf(
		"Coach principal asignado hoy: %s\nFecha de sesión: %s\nVolumen total de hoy: %d reps (Diferencia vs sesión previa: %+d reps)\nBalance anatómico: %s%s\n\nEjercicios realizados hoy:\n%s\n\n%s\nFuentes RAG permitidas para citar en 'sources': %s\n\nContexto Técnico Recuperado (RAG):\n%s\nGenera el JSON estructurado.",
		coachName,
		sessionDate,
		totalVolume,
		volumeDiff,
		balanceStatus,
		painAlertBlock,
		strings.Join(exLines, "\n"),
		historySummary,
		strings.Join(allowedSources, ", "),
		ragContext,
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
		Model: getLlamaModelAlias(),
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: 0.4,
		MaxTokens:   550,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 28*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.aiEndpoint, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	applyLlamaAuthHeader(httpReq)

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
