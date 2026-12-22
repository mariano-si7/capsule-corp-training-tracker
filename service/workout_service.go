package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
)

// WorkoutService encapsula la lógica de negocio, motor analítico unificado, RAG y llamadas a llama.cpp.
type WorkoutService struct {
	repo         *repository.WorkoutRepository
	sessionRepo  *repository.SessionRepository
	retriever    *rag.Retriever
	aiEndpoint   string
	knowledgeDir string
	httpClient   *http.Client
}

// NewWorkoutService crea una nueva instancia del servicio inyectando el repositorio y el retriever RAG.
func NewWorkoutService(repo *repository.WorkoutRepository, retriever *rag.Retriever, aiEndpoint string) *WorkoutService {
	if aiEndpoint == "" {
		aiEndpoint = "http://127.0.0.1:9090/v1/chat/completions"
	}
	return &WorkoutService{
		repo:       repo,
		retriever:  retriever,
		aiEndpoint: aiEndpoint,
		httpClient: newLlamaHTTPClientForEndpoint(aiEndpoint),
	}
}

// SetSessionRepository inyecta el repositorio de sesiones diarias para unificar analítica y memoria IA.
func (s *WorkoutService) SetSessionRepository(sessionRepo *repository.SessionRepository) {
	s.sessionRepo = sessionRepo
}

// SetKnowledgeDir permite fijar explícitamente el directorio de base de conocimiento para re-indexado.
func (s *WorkoutService) SetKnowledgeDir(dir string) {
	s.knowledgeDir = strings.TrimSpace(dir)
}

func (s *WorkoutService) resolveKnowledgeDir(requested string) string {
	if reqDir := strings.TrimSpace(requested); reqDir != "" {
		return reqDir
	}
	if cfgDir := strings.TrimSpace(s.knowledgeDir); cfgDir != "" {
		return cfgDir
	}
	if envDir := strings.TrimSpace(os.Getenv("KNOWLEDGE_BASE_DIR")); envDir != "" {
		return envDir
	}
	for _, c := range []string{"./knowledge_base", "../knowledge_base"} {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return "./knowledge_base"
}

// ReindexKnowledgeBase limpia, re-chunka y vectoriza todos los documentos Markdown de la biblioteca.
func (s *WorkoutService) ReindexKnowledgeBase(knowledgeDir string) (*models.ReindexResponse, error) {
	if s.retriever == nil {
		return nil, fmt.Errorf("retriever RAG no inicializado")
	}
	dir := s.resolveKnowledgeDir(knowledgeDir)
	start := time.Now()
	resp, err := s.retriever.Reindex(dir)
	if err != nil {
		return nil, err
	}
	elapsed := time.Since(start)
	if resp.DurationMs == 0 {
		resp.DurationMs = elapsed.Milliseconds()
	}
	if strings.TrimSpace(resp.IngestionDuration) == "" {
		resp.IngestionDuration = fmt.Sprintf("%.2fs", elapsed.Seconds())
	}
	return resp, nil
}

// GetAllExercises delega la obtención de los ejercicios al repositorio.
func (s *WorkoutService) GetAllExercises() ([]models.Exercise, error) {
	return s.repo.GetAllExercises()
}

// AddOrDiscoverExercise investiga en la web (Wikipedia/DuckDuckGo) y clasifica biomecánicamente
// el nuevo ejercicio, determinando su grupo muscular y registrándolo en la base de datos.
func (s *WorkoutService) AddOrDiscoverExercise(ctx context.Context, name string) (*models.Exercise, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("el nombre del ejercicio es obligatorio")
	}

	// 1. Si ya existe en la base de datos, lo retornamos inmediatamente
	existing, err := s.repo.GetExerciseByName(name)
	if err == nil && existing != nil {
		return existing, nil
	}

	// 2. Investigar en la web y clasificar biomecánicamente
	investigator := NewExerciseResearchInvestigator(s.aiEndpoint, s.httpClient)
	researchResult, err := investigator.ResearchExercise(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("error al investigar ejercicio: %w", err)
	}

	// 3. Persistir en la base de datos
	savedEx, err := s.repo.SaveExercise(researchResult.Name, researchResult.MuscleGroup)
	if err != nil {
		return nil, fmt.Errorf("error al guardar nuevo ejercicio: %w", err)
	}

	return savedEx, nil
}

// GetRecentWorkouts delega la obtención del historial reciente al repositorio (por defecto usuario Mariano ID 3).
func (s *WorkoutService) GetRecentWorkouts(limit int) ([]models.WorkoutResponse, error) {
	return s.GetRecentWorkoutsForUser(3, limit)
}

// GetRecentWorkoutsForUser delega la obtención del historial reciente al repositorio para un usuario específico.
func (s *WorkoutService) GetRecentWorkoutsForUser(userID int, limit int) ([]models.WorkoutResponse, error) {
	if userID <= 0 {
		userID = 3
	}
	if limit <= 0 {
		limit = 10
	}
	return s.repo.GetRecentWorkoutsForUser(userID, limit)
}

// RegisterWorkout valida la sesión, calcula sobrecarga progresiva, consulta la base de conocimiento
// con RAG, genera el feedback fundamentado con la IA y persiste el entrenamiento (retrocompatibilidad usuario Mariano ID 3).
func (s *WorkoutService) RegisterWorkout(req models.CreateWorkoutRequest) (*models.WorkoutResponse, error) {
	return s.RegisterWorkoutForUser(3, req)
}

// RegisterWorkoutForUser valida la sesión y calcula sobrecarga progresiva de manera aislada para el usuario.
func (s *WorkoutService) RegisterWorkoutForUser(userID int, req models.CreateWorkoutRequest) (*models.WorkoutResponse, error) {
	if userID <= 0 {
		userID = 3
	}
	if req.ExerciseID <= 0 {
		return nil, fmt.Errorf("exercise_id inválido: debe ser mayor a 0")
	}
	if req.Sets <= 0 || req.Reps <= 0 {
		return nil, fmt.Errorf("las series y repeticiones deben ser mayores a 0")
	}

	exercise, err := s.repo.GetExerciseByID(req.ExerciseID)
	if err != nil {
		return nil, fmt.Errorf("error al verificar ejercicio: %w", err)
	}
	if exercise == nil {
		return nil, fmt.Errorf("el ejercicio con id %d no existe", req.ExerciseID)
	}

	totalVolume := req.Sets * req.Reps

	lastWorkout, err := s.repo.GetLastWorkoutByExerciseForUser(userID, req.ExerciseID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener historial previo del ejercicio: %w", err)
	}

	var volumeDiff int
	var coachName string
	isFirstWorkout := (lastWorkout == nil)

	if isFirstWorkout {
		volumeDiff = 0
		coachName = "Goku"
	} else {
		volumeDiff = totalVolume - lastWorkout.TotalVolume
		if totalVolume > lastWorkout.TotalVolume {
			coachName = "Goku"
		} else {
			coachName = "Vegeta"
		}
	}

	// 1. RAG Context Retrieval: Buscar extracto técnico afín a este ejercicio y situación
	var ragContext string
	if s.retriever != nil {
		query := fmt.Sprintf("%s sobrecarga progresiva tecnica calistenia", exercise.Name)
		if volumeDiff <= 0 && !isFirstWorkout {
			query = fmt.Sprintf("%s estancamiento meseta fatiga recuperacion", exercise.Name)
		}
		matches, err := s.retriever.Retrieve(query, 1)
		if err == nil && len(matches) > 0 {
			ragContext = matches[0].Content
		}
	}

	// 2. Generar comentario con la IA local inyectando el contexto RAG (con fallback elegante)
	coachMessage := s.generateCoachFeedback(exercise.Name, req.Sets, req.Reps, totalVolume, volumeDiff, coachName, isFirstWorkout, ragContext)

	newLog := &models.WorkoutLog{
		UserID:       userID,
		ExerciseID:   req.ExerciseID,
		Sets:         req.Sets,
		Reps:         req.Reps,
		TotalVolume:  totalVolume,
		VolumeDiff:   volumeDiff,
		CoachName:    coachName,
		CoachMessage: coachMessage,
	}

	if err := s.repo.SaveWorkout(newLog); err != nil {
		return nil, fmt.Errorf("error al guardar entrenamiento en base de datos: %w", err)
	}

	respCreatedAt := newLog.CreatedAt
	if respCreatedAt.IsZero() {
		respCreatedAt = time.Now()
	}

	response := &models.WorkoutResponse{
		ID:           newLog.ID,
		UserID:       userID,
		ExerciseID:   exercise.ID,
		ExerciseName: exercise.Name,
		MuscleGroup:  exercise.MuscleGroup,
		Sets:         newLog.Sets,
		Reps:         newLog.Reps,
		TotalVolume:  newLog.TotalVolume,
		VolumeDiff:   newLog.VolumeDiff,
		CoachName:    newLog.CoachName,
		CoachMessage: newLog.CoachMessage,
		CreatedAt:    respCreatedAt,
	}

	return response, nil
}

type analyticsSample struct {
	id          int
	source      string // "workout" o "session"
	totalVolume int
	timestamp   time.Time
}

// GetAnalyticsInsights procesa matemáticamente el historial unificado (workout_logs + daily_sessions)
// de cada ejercicio (retrocompatibilidad por defecto usuario Mariano ID 3).
func (s *WorkoutService) GetAnalyticsInsights() ([]models.AnalyticsInsight, error) {
	return s.GetAnalyticsInsightsForUser(3)
}

// GetAnalyticsInsightsForUser procesa matemáticamente el historial unificado de forma aislada por usuario.
func (s *WorkoutService) GetAnalyticsInsightsForUser(userID int) ([]models.AnalyticsInsight, error) {
	if userID <= 0 {
		userID = 3
	}
	exercises, err := s.repo.GetAllExercises()
	if err != nil {
		return nil, fmt.Errorf("error al consultar ejercicios para insights: %w", err)
	}

	// Cargar sesiones diarias una sola vez si sessionRepo está conectado
	sessionSamplesByEx := make(map[int][]analyticsSample)
	if s.sessionRepo != nil {
		recentSessions, sessErr := s.sessionRepo.GetRecentDailySessionsForUser(userID, 30)
		if sessErr != nil {
			log.Printf("[WorkoutService] Advertencia al consultar daily_sessions para analytics: %v", sessErr)
		} else {
			for _, sess := range recentSessions {
				ts := sess.CreatedAt
				if parsed, pErr := time.Parse("2006-01-02", strings.TrimSpace(sess.SessionDate)); pErr == nil {
					ts = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 0, time.UTC)
				}
				for _, exDetail := range sess.Exercises {
					sessionSamplesByEx[exDetail.ExerciseID] = append(sessionSamplesByEx[exDetail.ExerciseID], analyticsSample{
						id:          sess.ID,
						source:      "session",
						totalVolume: exDetail.Volume,
						timestamp:   ts,
					})
				}
			}
		}
	}

	insights := make([]models.AnalyticsInsight, 0, len(exercises))
	ragCache := make(map[string]struct{ doc, section string })

	for _, ex := range exercises {
		workoutLogs, err := s.repo.GetWorkoutsByExerciseForUser(userID, ex.ID, 15)
		if err != nil {
			return nil, fmt.Errorf("error al consultar historial de ejercicio %s: %w", ex.Name, err)
		}

		samples := make([]analyticsSample, 0, len(workoutLogs)+len(sessionSamplesByEx[ex.ID]))
		for _, w := range workoutLogs {
			samples = append(samples, analyticsSample{
				id:          w.ID,
				source:      "workout",
				totalVolume: w.TotalVolume,
				timestamp:   w.CreatedAt,
			})
		}
		samples = append(samples, sessionSamplesByEx[ex.ID]...)

		// Ordenar descendente (más reciente primero) evitando colisión de IDs entre tablas
		sort.SliceStable(samples, func(i, j int) bool {
			if !samples[i].timestamp.Equal(samples[j].timestamp) {
				return samples[i].timestamp.After(samples[j].timestamp)
			}
			if samples[i].source != samples[j].source {
				return samples[i].source > samples[j].source
			}
			return samples[i].id > samples[j].id
		})

		if len(samples) > 15 {
			samples = samples[:15]
		}

		if len(samples) == 0 {
			insights = append(insights, models.AnalyticsInsight{
				ExerciseID:          ex.ID,
				ExerciseName:        ex.Name,
				TotalSessions:       0,
				AverageVolume:       0,
				VolumeTrend:         "Sin Datos",
				WeeklyGrowthRate:    0,
				PredictedNextVolume: 0,
				Status:              "Sin Registros",
				CoachName:           "Goku",
				CoachPrediction:     "¡Aún no has entrenado este ejercicio! Comienza hoy mismo con una serie moderada para medir tu poder de pelea.",
				RecommendedAction:   "Registrar tu primera sesión de referencia (baseline).",
				KnowledgeSources:    []string{"05_progresiones_calistenia_avanzada.md"},
			})
			continue
		}

		// Cálculo matemático de métricas
		totalSessions := len(samples)
		var sumVol int
		for _, l := range samples {
			sumVol += l.totalVolume
		}
		avgVolume := math.Round((float64(sumVol)/float64(totalSessions))*10) / 10

		latestVol := samples[0].totalVolume
		var trend string
		var status string
		var growthRate float64
		var coachName string
		var recommendedAction string

		if totalSessions == 1 {
			trend = "Inicial"
			status = "Nivel Base Registrado"
			growthRate = 0
			coachName = "Goku"
			recommendedAction = "Intenta sumar 2 repeticiones en tu próxima sesión respetando la técnica estricta."
		} else {
			prevVol := samples[1].totalVolume
			diff := latestVol - prevVol
			if prevVol > 0 {
				growthRate = math.Round((float64(diff)/float64(prevVol))*1000) / 10
			}

			// Detección de meseta: 2 o más sesiones estancado o decreciente
			if latestVol <= prevVol {
				if totalSessions >= 3 && samples[1].totalVolume <= samples[2].totalVolume {
					status = "Meseta / Estancamiento"
					trend = "Estancado"
					coachName = "Vegeta"
					recommendedAction = "Aplica pausas isométricas de 1-2s en la contracción o reduce el descanso entre series a 60-75s."
				} else if diff < -5 {
					status = "Fatiga Detectada"
					trend = "Descendente"
					coachName = "Vegeta"
					recommendedAction = "Programa una sesión de descarga activa (deload) al 40-50% de series a RIR 4-5 para recuperación neuromuscular."
				} else {
					status = "Variación Ligera"
					trend = "Neutro"
					coachName = "Vegeta"
					recommendedAction = "Concéntrate en la fase excéntrica lenta (3-4 segundos) para forzar la adaptación."
				}
			} else {
				status = "Sobrecarga Óptima"
				trend = "Ascendente"
				coachName = "Goku"
				recommendedAction = "¡Excelente progresión! Mantén el rango RIR 1-3 e intenta agregar 1 repetición o 1s de pausa isométrica."
			}
		}

		// Predicción matemática del próximo volumen
		var predictedNextVolume int
		switch status {
		case "Sobrecarga Óptima":
			predictedNextVolume = latestVol + int(math.Max(2, math.Round(float64(latestVol)*0.05)))
		case "Meseta / Estancamiento":
			predictedNextVolume = latestVol
		case "Fatiga Detectada":
			predictedNextVolume = int(float64(latestVol) * 0.75)
		default:
			predictedNextVolume = latestVol + 2
		}

		// RAG: Recuperar fragmento técnico de la base de conocimiento para fundamentar la predicción
		var sourceDoc string
		var sectionTitle string
		if s.retriever != nil {
			cacheKey := fmt.Sprintf("%s %s sobrecarga calistenia", ex.Name, status)
			if cached, ok := ragCache[cacheKey]; ok {
				sourceDoc = cached.doc
				sectionTitle = cached.section
			} else {
				matches, err := s.retriever.Retrieve(cacheKey, 1)
				if err == nil && len(matches) > 0 {
					sourceDoc = matches[0].DocName
					sectionTitle = matches[0].SectionTitle
				}
				ragCache[cacheKey] = struct{ doc, section string }{doc: sourceDoc, section: sectionTitle}
			}
		}
		if sourceDoc == "" {
			sourceDoc = "01_hipertrofia_y_sobrecarga_progresiva.md"
		}

		// Redacción de la predicción fundamentada por el Coach
		var coachPrediction string
		if coachName == "Goku" {
			coachPrediction = fmt.Sprintf("¡Tu ki está creciendo de forma estable! Con tu ritmo actual de %+0.1f%% por sesión, calculo que tu próximo volumen alcanzará las %d repeticiones. ¡Sigue superando tus límites!", growthRate, predictedNextVolume)
		} else {
			coachPrediction = fmt.Sprintf("¡Atención, insecto! Has caído en una fase de %s (%+0.1f%%). Según los registros de la gravedad, tu objetivo para la próxima sesión debe fijarse en %d repeticiones estrictas. ¡No bajes la guardia!", strings.ToLower(status), growthRate, predictedNextVolume)
		}

		if sectionTitle != "" {
			recommendedAction = fmt.Sprintf("%s (Ref: %s — %s)", recommendedAction, sourceDoc, sectionTitle)
		} else {
			recommendedAction = fmt.Sprintf("%s (Ref: %s)", recommendedAction, sourceDoc)
		}

		insights = append(insights, models.AnalyticsInsight{
			ExerciseID:          ex.ID,
			ExerciseName:        ex.Name,
			TotalSessions:       totalSessions,
			AverageVolume:       avgVolume,
			VolumeTrend:         trend,
			WeeklyGrowthRate:    growthRate,
			PredictedNextVolume: predictedNextVolume,
			Status:              status,
			CoachName:           coachName,
			CoachPrediction:     coachPrediction,
			RecommendedAction:   recommendedAction,
			KnowledgeSources:    []string{sourceDoc},
		})
	}

	return insights, nil
}

// AskCoachWithRAG responde consultas abiertas del usuario sobre técnica, anatomía, cadencia y rutinas (retrocompatibilidad usuario Mariano ID 3).
func (s *WorkoutService) AskCoachWithRAG(req models.AskRAGRequest) (*models.AskRAGResponse, error) {
	return s.AskCoachWithRAGForUser(3, req)
}

// AskCoachWithRAGForUser responde consultas abiertas del usuario aislando el historial y contexto de dicho usuario.
func (s *WorkoutService) AskCoachWithRAGForUser(userID int, req models.AskRAGRequest) (*models.AskRAGResponse, error) {
	if userID <= 0 {
		userID = 3
	}
	question := strings.TrimSpace(req.Question)
	if question == "" {
		return nil, fmt.Errorf("la pregunta no puede estar vacía")
	}

	// 1. Cargar historial completo del atleta para memoria y detección de cadencia
	var sessions []models.DailySessionResponse
	if s.sessionRepo != nil {
		var err error
		sessions, err = s.sessionRepo.GetRecentDailySessionsForUser(userID, 30)
		if err != nil {
			log.Printf("[WorkoutService] Advertencia al consultar sesiones para AskCoach: %v", err)
		}
	}

	var workouts []models.WorkoutResponse
	if s.repo != nil {
		var err error
		workouts, err = s.repo.GetRecentWorkoutsForUser(userID, 20)
		if err != nil {
			log.Printf("[WorkoutService] Advertencia al consultar workouts para AskCoach: %v", err)
		}
	}

	cadence := AnalyzeTrainingCadence(sessions, workouts, time.Now().Format("2006-01-02"))
	historySummary := FormatFullHistoryForPrompt(sessions, workouts, cadence)

	// Detectar señales de dolor/lesión/interrupción tanto en la pregunta como en notas recientes
	qHasPain, qArea := DetectPainOrInjurySignal(question)
	var recentPainNote, recentPainDate, recentPainArea string
	recentHasPain := false
	scanLimit := len(sessions)
	if scanLimit > 3 {
		scanLimit = 3
	}
	for i := 0; i < scanLimit; i++ {
		if ok, area := DetectPainOrInjurySignal(sessions[i].Notes); ok {
			recentHasPain = true
			recentPainNote = strings.TrimSpace(sessions[i].Notes)
			recentPainDate = sessions[i].SessionDate
			recentPainArea = area
			break
		}
	}
	hasPainAlert := qHasPain || recentHasPain
	affectedArea := qArea
	if affectedArea == "" {
		affectedArea = recentPainArea
	}

	// 2. RAG Retrieval: Extraer los 3 fragmentos más relevantes
	sources := make([]string, 0)
	seenSources := make(map[string]bool)
	var matches []models.ChunkMatch
	var ragContextBuilder strings.Builder

	if s.retriever != nil {
		ragQuery := question
		if hasPainAlert {
			ragQuery = fmt.Sprintf("%s prevención lesiones dolor recuperación descarga %s %s", question, affectedArea, recentPainNote)
		}
		retrieved, err := s.retriever.Retrieve(ragQuery, 3)
		if err != nil {
			log.Printf("[WorkoutService] Advertencia al recuperar RAG en AskCoach: %v", err)
		} else {
			matches = retrieved
			for _, m := range matches {
				if m.DocName != "" && !seenSources[m.DocName] {
					seenSources[m.DocName] = true
					sources = append(sources, m.DocName)
				}
				secTitle := m.SectionTitle
				if secTitle == "" {
					secTitle = "General"
				}
				ragContextBuilder.WriteString(fmt.Sprintf("\n--- FUENTE: %s | SECCIÓN: %s ---\n%s\n", m.DocName, secTitle, m.Content))
			}
		}
	}

	if len(sources) == 0 {
		if hasPainAlert {
			sources = append(sources, "02_biomecanica_y_prevencion_lesiones.md", "03_fisiologia_recuperacion_y_nutricion.md")
		} else {
			sources = append(sources, "01_hipertrofia_y_sobrecarga_progresiva.md")
		}
	}

	// 3. Determinar Coach asignado según tema técnico, lesiones/dolor reciente o mención explícita
	lowerQ := strings.ToLower(question)
	explicitGoku := strings.Contains(lowerQ, "goku") && !strings.Contains(lowerQ, "vegeta")
	coachName := "Goku"
	if !explicitGoku && (hasPainAlert ||
		strings.Contains(lowerQ, "fallo") ||
		strings.Contains(lowerQ, "estanc") ||
		strings.Contains(lowerQ, "disciplina") ||
		strings.Contains(lowerQ, "dolor") ||
		strings.Contains(lowerQ, "lesion") ||
		strings.Contains(lowerQ, "lesión") ||
		strings.Contains(lowerQ, "codo") ||
		strings.Contains(lowerQ, "hombro") ||
		strings.Contains(lowerQ, "descarga") ||
		strings.Contains(lowerQ, "deload") ||
		strings.Contains(lowerQ, "fatiga") ||
		strings.Contains(lowerQ, "precaucion") ||
		strings.Contains(lowerQ, "precaución") ||
		strings.Contains(lowerQ, "sobreentrenamiento") ||
		strings.Contains(lowerQ, "vegeta")) {
		coachName = "Vegeta"
	}

	// 4. Consultar modelo local con prompt estricto RAG-only o fallback estructurado
	return s.generateRAGAnswer(question, coachName, cadence, historySummary, ragContextBuilder.String(), sources, matches, recentPainNote, recentPainDate, affectedArea), nil
}

// generateCoachFeedback construye el prompt para peticiones de entrenamiento y llama a llama.cpp
func (s *WorkoutService) generateCoachFeedback(
	exerciseName string,
	sets, reps, totalVolume, volumeDiff int,
	coachName string,
	isFirstWorkout bool,
	ragContext string,
) string {
	ctx, cancel := context.WithTimeout(context.Background(), 28*time.Second)
	defer cancel()

	aiResponse, err := s.callLlamaCpp(ctx, exerciseName, sets, reps, totalVolume, volumeDiff, coachName, isFirstWorkout, ragContext)
	if err == nil && strings.TrimSpace(aiResponse) != "" {
		return strings.TrimSpace(aiResponse)
	}

	log.Printf("[Service IA] llama.cpp no disponible (%v). Activando respuesta de respaldo para %s.", err, coachName)
	return s.getFallbackMessage(coachName, isFirstWorkout)
}

// generateRAGAnswer responde una consulta abierta inyectando historial completo, cadencia y contexto documental.
func (s *WorkoutService) generateRAGAnswer(
	question string,
	coachName string,
	cadence CadenceAnalysis,
	historySummary string,
	ragContext string,
	allowedSources []string,
	matches []models.ChunkMatch,
	recentPainNote string,
	recentPainDate string,
	affectedArea string,
) *models.AskRAGResponse {
	ctx, cancel := context.WithTimeout(context.Background(), 28*time.Second)
	defer cancel()

	var personaInstruction string
	if coachName == "Goku" {
		personaInstruction = "Eres Son Goku de Dragon Ball. Eres entusiasta, fraternal y motivador; conoces el historial exacto del atleta y sugieres progresiones o próximas rutinas alineadas a su cadencia."
	} else {
		personaInstruction = "Eres el Príncipe Vegeta de Dragon Ball. Eres orgulloso, severo y exigente ('¡Insecto!'); priorizas la biomecánica estricta, salud articular/tendinosa y prevención de lesiones o fatiga del SNC."
	}

	systemPrompt := fmt.Sprintf(`%s
REGLA CRÍTICA ANTI-ALUCINACIÓN:
- Basa tu respuesta EXCLUSIVAMENTE en los fragmentos RAG proporcionados y en el historial real del atleta.
- NO inventes datos, cifras ni archivos que no estén en el contexto RAG.
- Responde ÚNICAMENTE con un objeto JSON válido con esta estructura exacta:
{
  "answer": "Respuesta directa en personaje (3-5 oraciones) integrando el historial del atleta y el fundamento RAG.",
  "recommended_action": "Acción técnica puntual para la siguiente sesión.",
  "precaution_note": "Nota biomecánica de precaución articular/tendinosa o de recuperación.",
  "sources": ["archivo.md"]
}`, personaInstruction)

	painReminder := ""
	if recentPainNote != "" {
		zone := affectedArea
		if zone == "" {
			zone = "la zona afectada"
		}
		painReminder = fmt.Sprintf(
			"\nALERTA DE SESIÓN RECIENTE (%s): El atleta reportó dolor/interrupción en sus notas: \"%s\" (zona: %s). Tenlo en cuenta explícitamente para proteger %s.\n",
			recentPainDate, recentPainNote, zone, zone,
		)
	}

	userPrompt := fmt.Sprintf(
		"%s%s\n\nFuentes RAG permitidas: %s\n\nContexto Técnico de la Base de Conocimiento (RAG):%s\n\nPregunta del atleta: %s\nGenera el JSON estructurado.",
		historySummary, painReminder, strings.Join(allowedSources, ", "), ragContext, question,
	)

	payload := openAIChatRequest{
		Model: getLlamaModelAlias(),
		Messages: []openAIChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		MaxTokens:   450,
		Temperature: 0.4,
	}

	bodyBytes, err := json.Marshal(payload)
	if err == nil {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, s.aiEndpoint, bytes.NewBuffer(bodyBytes))
		if reqErr == nil {
			req.Header.Set("Content-Type", "application/json")
			applyLlamaAuthHeader(req)
			resp, doErr := s.httpClient.Do(req)
			if doErr == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var chatResp openAIChatResponse
					if decErr := json.NewDecoder(resp.Body).Decode(&chatResp); decErr == nil && len(chatResp.Choices) > 0 {
						raw := chatResp.Choices[0].Message.Content
						if answer, action, precaution, parsedSources, ok := parseAskCoachJSON(raw, allowedSources); ok {
							if action == "" {
								action = buildCleanActionFromMatches(matches, cadence)
							}
							if precaution == "" {
								precaution = BuildDeterministicAskFallback(question, coachName, cadence, matches, recentPainNote).PrecautionNote
							}
							return &models.AskRAGResponse{
								Answer:            answer,
								CoachName:         coachName,
								Sources:           parsedSources,
								DetectedPattern:   cadence.TrainingPattern,
								RecommendedAction: action,
								PrecautionNote:    precaution,
							}
						}
					}
				}
			}
		}
	}

	return BuildDeterministicAskFallback(question, coachName, cadence, matches, recentPainNote)
}

// Estructuras JSON para la API de llama.cpp
type openAIChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIChatRequest struct {
	Model       string              `json:"model"`
	Messages    []openAIChatMessage `json:"messages"`
	MaxTokens   int                 `json:"max_tokens"`
	Temperature float64             `json:"temperature"`
}

type openAIChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// callLlamaCpp envía la petición HTTP POST con contexto RAG inyectado
func (s *WorkoutService) callLlamaCpp(
	ctx context.Context,
	exerciseName string,
	sets, reps, totalVolume, volumeDiff int,
	coachName string,
	isFirstWorkout bool,
	ragContext string,
) (string, error) {
	var systemPrompt string
	if coachName == "Goku" {
		systemPrompt = "Eres Son Goku de Dragon Ball. Eres un coach de calistenia alegre, humilde y muy motivador. Responde en MÁXIMO 2 oraciones felicitando al alumno por su progreso o inicio de entrenamiento."
	} else {
		systemPrompt = "Eres el Príncipe Vegeta de Dragon Ball. Eres un coach de calistenia orgulloso, arrogante y muy estricto. Responde en MÁXIMO 2 oraciones usando '¡Insecto!' regañando al alumno por estancarse o bajar su nivel."
	}

	if ragContext != "" {
		systemPrompt += fmt.Sprintf(" Basa tu consejo en este principio técnico de calistenia: %s", ragContext)
	}

	var userPrompt string
	if isFirstWorkout {
		userPrompt = fmt.Sprintf("Hoy comencé a entrenar con %s: hice %d series de %d repeticiones (volumen total: %d). ¿Qué opinas?", exerciseName, sets, reps, totalVolume)
	} else {
		userPrompt = fmt.Sprintf("Entrené %s: %d series de %d repeticiones. Mi volumen fue de %d repeticiones (diferencia: %+d respecto a la última vez). ¿Qué opinas?", exerciseName, sets, reps, totalVolume, volumeDiff)
	}

	payload := openAIChatRequest{
		Model: getLlamaModelAlias(),
		Messages: []openAIChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		MaxTokens:   85,
		Temperature: 0.7,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("error al serializar payload para llama.cpp: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.aiEndpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("error al crear request HTTP con contexto: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	applyLlamaAuthHeader(httpReq)

	httpResp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("error al contactar servidor llama.cpp: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(httpResp.Body)
		return "", fmt.Errorf("llama.cpp respondió con código %d: %s", httpResp.StatusCode, string(respBody))
	}

	var chatResp openAIChatResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("error al decodificar respuesta JSON de llama.cpp: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("respuesta vacía de llama.cpp (choices length 0)")
	}

	return chatResp.Choices[0].Message.Content, nil
}

func (s *WorkoutService) getFallbackMessage(coachName string, isFirstWorkout bool) string {
	if coachName == "Goku" {
		if isFirstWorkout {
			return "¡Hola, soy Goku! ¡Qué emoción que empieces a entrenar calistenia! ¡Cada repetición te acerca a superar tus límites!"
		}
		return "¡Increíble trabajo! ¡Puedo sentir cómo tu ki aumenta con cada repetición! ¡Sigue entrenando duro para convertirte en Super Saiyajin!"
	}
	return "¡Qué patético, insecto! ¡Un verdadero guerrero saiyajin jamás se conformaría con tan poco esfuerzo! ¡Esfuérzate el doble la próxima vez!"
}
