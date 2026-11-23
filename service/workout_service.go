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
	"strings"
	"time"

	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
)

// WorkoutService encapsula la lógica de negocio, motor analítico, RAG y llamadas a llama.cpp.
type WorkoutService struct {
	repo       *repository.WorkoutRepository
	retriever  *rag.Retriever
	aiEndpoint string
	httpClient *http.Client
}

// NewWorkoutService crea una nueva instancia del servicio inyectando el repositorio y el retriever RAG.
func NewWorkoutService(repo *repository.WorkoutRepository, retriever *rag.Retriever, aiEndpoint string) *WorkoutService {
	if aiEndpoint == "" {
		aiEndpoint = "http://127.0.0.1:8080/v1/chat/completions"
	}
	return &WorkoutService{
		repo:       repo,
		retriever:  retriever,
		aiEndpoint: aiEndpoint,
		httpClient: &http.Client{
			Timeout: 6 * time.Second,
		},
	}
}

// GetAllExercises delega la obtención de los 5 ejercicios al repositorio.
func (s *WorkoutService) GetAllExercises() ([]models.Exercise, error) {
	return s.repo.GetAllExercises()
}

// GetRecentWorkouts delega la obtención del historial reciente al repositorio.
func (s *WorkoutService) GetRecentWorkouts(limit int) ([]models.WorkoutResponse, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.GetRecentWorkouts(limit)
}

// RegisterWorkout valida la sesión, calcula sobrecarga progresiva, consulta la base de conocimiento
// con RAG, genera el feedback fundamentado con la IA y persiste el entrenamiento.
func (s *WorkoutService) RegisterWorkout(req models.CreateWorkoutRequest) (*models.WorkoutResponse, error) {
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

	lastWorkout, err := s.repo.GetLastWorkoutByExercise(req.ExerciseID)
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

	response := &models.WorkoutResponse{
		ID:           newLog.ID,
		ExerciseID:   exercise.ID,
		ExerciseName: exercise.Name,
		MuscleGroup:  exercise.MuscleGroup,
		Sets:         newLog.Sets,
		Reps:         newLog.Reps,
		TotalVolume:  newLog.TotalVolume,
		VolumeDiff:   newLog.VolumeDiff,
		CoachName:    newLog.CoachName,
		CoachMessage: newLog.CoachMessage,
		CreatedAt:    time.Now(),
	}

	return response, nil
}

// GetAnalyticsInsights procesa matemáticamente el historial de cada ejercicio para detectar
// patrones, volumen medio, tasa de crecimiento, mesetas/fatiga y predicción para la siguiente sesión.
func (s *WorkoutService) GetAnalyticsInsights() ([]models.AnalyticsInsight, error) {
	exercises, err := s.repo.GetAllExercises()
	if err != nil {
		return nil, fmt.Errorf("error al consultar ejercicios para insights: %w", err)
	}

	insights := make([]models.AnalyticsInsight, 0)

	for _, ex := range exercises {
		logs, err := s.repo.GetWorkoutsByExercise(ex.ID, 10)
		if err != nil {
			return nil, fmt.Errorf("error al consultar historial de ejercicio %s: %w", ex.Name, err)
		}

		if len(logs) == 0 {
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
				KnowledgeSources:    []string{"progresiones_calistenia.md"},
			})
			continue
		}

		// Cálculo matemático de métricas
		totalSessions := len(logs)
		var sumVol int
		for _, l := range logs {
			sumVol += l.TotalVolume
		}
		avgVolume := math.Round((float64(sumVol)/float64(totalSessions))*10) / 10

		// Detección de patrones y mesetas (los logs vienen ordenados DESC: logs[0] es el más reciente)
		latestVol := logs[0].TotalVolume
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
			prevVol := logs[1].TotalVolume
			diff := latestVol - prevVol
			growthRate = math.Round((float64(diff)/float64(prevVol))*1000) / 10

			// Detección de meseta: 2 o más sesiones estancado o decreciente
			if latestVol <= prevVol {
				if totalSessions >= 3 && logs[1].TotalVolume <= logs[2].TotalVolume {
					status = "Meseta / Estancamiento"
					trend = "Estancado"
					coachName = "Vegeta"
					recommendedAction = "Aplica pausas isométricas de 2s en la contracción o reduce el descanso a 60s."
				} else if diff < -5 {
					status = "Fatiga Detectada"
					trend = "Descendente"
					coachName = "Vegeta"
					recommendedAction = "Programa una sesión de descarga activa (deload) al 70% de volumen para recuperación neuromuscular."
				} else {
					status = "Variación Ligera"
					trend = "Neutro"
					coachName = "Vegeta"
					recommendedAction = "Concéntrate en la fase excéntrica lenta (3 segundos) para forzar la adaptación."
				}
			} else {
				status = "Sobrecarga Óptima"
				trend = "Ascendente"
				coachName = "Goku"
				recommendedAction = "¡Excelente progresión! Mantén el mismo número de series e intenta agregar 1 repetición más."
			}
		}

		// Predicción matemática del próximo volumen
		var predictedNextVolume int
		if status == "Sobrecarga Óptima" {
			predictedNextVolume = latestVol + int(math.Max(2, math.Round(float64(latestVol)*0.05)))
		} else if status == "Meseta / Estancamiento" {
			predictedNextVolume = latestVol // Romper meseta mediante densidad/técnica antes de subir reps
		} else if status == "Fatiga Detectada" {
			predictedNextVolume = int(float64(latestVol) * 0.75) // Descarga
		} else {
			predictedNextVolume = latestVol + 2
		}

		// RAG: Recuperar fragmento técnico de la base de conocimiento para fundamentar la predicción
		var sourceDoc string
		var ragSnippet string
		if s.retriever != nil {
			matches, err := s.retriever.Retrieve(fmt.Sprintf("%s %s sobrecarga calistenia", ex.Name, status), 1)
			if err == nil && len(matches) > 0 {
				sourceDoc = matches[0].DocName
				ragSnippet = matches[0].Content
			}
		}
		if sourceDoc == "" {
			sourceDoc = "sobrecarga_progresiva.md"
		}

		// Redacción de la predicción fundamentada por el Coach
		var coachPrediction string
		if coachName == "Goku" {
			coachPrediction = fmt.Sprintf("¡Tu ki está creciendo de forma estable! Con tu ritmo actual de %+0.1f%% por sesión, calculo que tu próximo volumen alcanzará las %d repeticiones. ¡Sigue superando tus límites!", growthRate, predictedNextVolume)
		} else {
			coachPrediction = fmt.Sprintf("¡Atención, insecto! Has caído en una fase de %s (%+0.1f%%). Según los registros de la gravedad, tu objetivo para la próxima sesión debe fijarse en %d repeticiones estrictas. ¡No bajes la guardia!", strings.ToLower(status), growthRate, predictedNextVolume)
		}

		if ragSnippet != "" {
			// Enriquecer recomendación si hay fragmento RAG
			firstLine := strings.Split(strings.TrimSpace(ragSnippet), "\n")[0]
			recommendedAction = fmt.Sprintf("%s (Ref: %s)", recommendedAction, firstLine)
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

// AskCoachWithRAG responde consultas abiertas del usuario sobre técnica, anatomía y rutinas,
// recuperando fragmentos relevantes de los archivos Markdown y citando las fuentes.
func (s *WorkoutService) AskCoachWithRAG(req models.AskRAGRequest) (*models.AskRAGResponse, error) {
	question := strings.TrimSpace(req.Question)
	if question == "" {
		return nil, fmt.Errorf("la pregunta no puede estar vacía")
	}

	// 1. RAG Retrieval: Extraer los 2 fragmentos más relevantes
	sources := make([]string, 0)
	var ragContextBuilder strings.Builder

	if s.retriever != nil {
		matches, err := s.retriever.Retrieve(question, 2)
		if err == nil {
			for _, m := range matches {
				sources = append(sources, m.DocName)
				ragContextBuilder.WriteString(fmt.Sprintf("\n--- DOCUMENTO: %s ---\n%s\n", m.DocName, m.Content))
			}
		}
	}

	if len(sources) == 0 {
		sources = append(sources, "sobrecarga_progresiva.md")
	}

	// 2. Determinar Coach asignado según tono de la pregunta
	coachName := "Goku"
	if strings.Contains(strings.ToLower(question), "fallo") ||
		strings.Contains(strings.ToLower(question), "estanc") ||
		strings.Contains(strings.ToLower(question), "disciplina") ||
		strings.Contains(strings.ToLower(question), "dolor") {
		coachName = "Vegeta"
	}

	// 3. Consultar modelo local o fallback estructurado
	answer := s.generateRAGAnswer(question, coachName, ragContextBuilder.String())

	return &models.AskRAGResponse{
		Answer:    answer,
		CoachName: coachName,
		Sources:   sources,
	}, nil
}

// generateCoachFeedback construye el prompt para peticiones de entrenamiento y llama a llama.cpp
func (s *WorkoutService) generateCoachFeedback(
	exerciseName string,
	sets, reps, totalVolume, volumeDiff int,
	coachName string,
	isFirstWorkout bool,
	ragContext string,
) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	aiResponse, err := s.callLlamaCpp(ctx, exerciseName, sets, reps, totalVolume, volumeDiff, coachName, isFirstWorkout, ragContext)
	if err == nil && strings.TrimSpace(aiResponse) != "" {
		return strings.TrimSpace(aiResponse)
	}

	log.Printf("[Service IA] llama.cpp no disponible (%v). Activando respuesta de respaldo para %s.", err, coachName)
	return s.getFallbackMessage(coachName, isFirstWorkout)
}

// generateRAGAnswer responde una consulta abierta inyectando el contexto documental
func (s *WorkoutService) generateRAGAnswer(question, coachName, ragContext string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var systemPrompt string
	if coachName == "Goku" {
		systemPrompt = "Eres Son Goku de Dragon Ball. Eres un coach de calistenia humilde, alegre y motivador. Responde a la pregunta del alumno en MÁXIMO 2 o 3 oraciones, apoyándote en el siguiente contexto de la Base de Conocimiento de Capsule Corp."
	} else {
		systemPrompt = "Eres el Príncipe Vegeta de Dragon Ball. Eres un coach orgulloso, severo y exigente. Responde a la pregunta del alumno en MÁXIMO 2 o 3 oraciones usando expresiones como '¡Insecto!', apoyándote en el siguiente contexto de la Base de Conocimiento de Capsule Corp."
	}

	userPrompt := fmt.Sprintf("Contexto Técnico de la Base de Conocimiento:%s\nPregunta del alumno: %s\nResponde como %s fundamentando brevemente tu consejo.", ragContext, question, coachName)

	payload := openAIChatRequest{
		Model: "local",
		Messages: []openAIChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		MaxTokens:   100,
		Temperature: 0.7,
	}

	bodyBytes, err := json.Marshal(payload)
	if err == nil {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.aiEndpoint, bytes.NewBuffer(bodyBytes))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			resp, err := s.httpClient.Do(req)
			if err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var chatResp openAIChatResponse
					if err := json.NewDecoder(resp.Body).Decode(&chatResp); err == nil && len(chatResp.Choices) > 0 {
						return strings.TrimSpace(chatResp.Choices[0].Message.Content)
					}
				}
			}
		}
	}

	// Fallback RAG si llama.cpp no responde a tiempo
	if coachName == "Goku" {
		return "¡Buena pregunta! Según los manuales de Capsule Corp, la clave está en cuidar la técnica estricta y permitir que tus músculos completen la supercompensación de 48 horas. ¡Descansa bien y vuelve con todo tu ki!"
	}
	return "¡Escucha con atención, insecto! La ciencia del entrenamiento dice que para romper cualquier límite debes controlar la fase excéntrica y no inventar excusas. ¡Aplica intensidad en la gravedad y entrena con disciplina!"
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
		Model: "local",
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
