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
	"capsule-corp-training/repository"
)

// WorkoutService encapsula la lógica de negocio, reglas de Dragon Ball e interacción con llama.cpp.
type WorkoutService struct {
	repo       *repository.WorkoutRepository
	aiEndpoint string
	httpClient *http.Client
}

// NewWorkoutService crea una nueva instancia del servicio con un cliente HTTP optimizado.
func NewWorkoutService(repo *repository.WorkoutRepository, aiEndpoint string) *WorkoutService {
	if aiEndpoint == "" {
		aiEndpoint = "http://127.0.0.1:8080/v1/chat/completions"
	}
	return &WorkoutService{
		repo:       repo,
		aiEndpoint: aiEndpoint,
		httpClient: &http.Client{
			// Timeout total de seguridad a nivel de transporte HTTP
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

// RegisterWorkout implementa la lógica central:
// 1. Valida los datos de entrada (series > 0, repeticiones > 0).
// 2. Calcula total_volume = sets * reps.
// 3. Consulta el entrenamiento inmediatamente anterior para calcular volume_diff.
// 4. Asigna el Coach: Goku (superación o inicio) vs Vegeta (estancamiento o bajón).
// 5. Llama a llama.cpp con timeout de 5 segundos y degradación elegante (fallback).
// 6. Guarda el entrenamiento y retorna el WorkoutResponse completo.
func (s *WorkoutService) RegisterWorkout(req models.CreateWorkoutRequest) (*models.WorkoutResponse, error) {
	// Validación defensiva
	if req.ExerciseID <= 0 {
		return nil, fmt.Errorf("exercise_id inválido: debe ser mayor a 0")
	}
	if req.Sets <= 0 || req.Reps <= 0 {
		return nil, fmt.Errorf("las series y repeticiones deben ser mayores a 0")
	}

	// 1. Obtener detalles del ejercicio para enriquecer el prompt y la respuesta
	exercise, err := s.repo.GetExerciseByID(req.ExerciseID)
	if err != nil {
		return nil, fmt.Errorf("error al verificar ejercicio: %w", err)
	}
	if exercise == nil {
		return nil, fmt.Errorf("el ejercicio con id %d no existe", req.ExerciseID)
	}

	// 2. Cálculo de Sobrecarga Progresiva
	totalVolume := req.Sets * req.Reps

	// 3. Consultar registro anterior del mismo ejercicio
	lastWorkout, err := s.repo.GetLastWorkoutByExercise(req.ExerciseID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener historial previo del ejercicio: %w", err)
	}

	var volumeDiff int
	var coachName string
	isFirstWorkout := (lastWorkout == nil)

	if isFirstWorkout {
		// Primer entrenamiento: volumen de diferencia 0, Coach Goku motivador
		volumeDiff = 0
		coachName = "Goku"
	} else {
		volumeDiff = totalVolume - lastWorkout.TotalVolume
		if totalVolume > lastWorkout.TotalVolume {
			// Superó su límite de pelea: Coach Goku entusiasta
			coachName = "Goku"
		} else {
			// Igual o menor volumen: Coach Vegeta arrogante y exigente
			coachName = "Vegeta"
		}
	}

	// 4. Generar comentario con la IA local (con degradación elegante)
	coachMessage := s.generateCoachFeedback(exercise.Name, req.Sets, req.Reps, totalVolume, volumeDiff, coachName, isFirstWorkout)

	// 5. Construir y persistir la entidad en SQLite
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

	// 6. Mapear y devolver el DTO de respuesta para el frontend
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

// generateCoachFeedback intenta conectar con llama.cpp respetando el timeout de 5 segundos.
// Si llama.cpp no está corriendo o tarda más del límite, activa el fallback sin arrojar error.
func (s *WorkoutService) generateCoachFeedback(
	exerciseName string,
	sets, reps, totalVolume, volumeDiff int,
	coachName string,
	isFirstWorkout bool,
) string {
	// Intentamos consultar el modelo local con un contexto con timeout de 5 segundos
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	aiResponse, err := s.callLlamaCpp(ctx, exerciseName, sets, reps, totalVolume, volumeDiff, coachName, isFirstWorkout)
	if err == nil && strings.TrimSpace(aiResponse) != "" {
		return strings.TrimSpace(aiResponse)
	}

	// Degradación Elegante (Fallback): Si llama.cpp falla o está apagado, devolvemos mensajes canónicos de Dragon Ball
	log.Printf("[Service IA] llama.cpp no disponible (%v). Activando respuesta de respaldo para %s.", err, coachName)
	return s.getFallbackMessage(coachName, isFirstWorkout)
}

// Estructuras JSON para la API de llama.cpp (compatible con OpenAI chat completions)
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

// callLlamaCpp envía la petición HTTP POST al endpoint de llama.cpp
func (s *WorkoutService) callLlamaCpp(
	ctx context.Context,
	exerciseName string,
	sets, reps, totalVolume, volumeDiff int,
	coachName string,
	isFirstWorkout bool,
) (string, error) {
	// 1. Armar Prompt según la personalidad del Coach
	var systemPrompt string
	if coachName == "Goku" {
		systemPrompt = "Eres Son Goku de Dragon Ball. Eres un coach de calistenia alegre, humilde y muy motivador. Hablas en español neutro o latino. Responde en MÁXIMO 2 oraciones felicitando al alumno por su progreso o inicio de entrenamiento."
	} else {
		systemPrompt = "Eres el Príncipe Vegeta de Dragon Ball. Eres un coach de calistenia orgulloso, arrogante y muy estricto. Hablas en español neutro o latino y usas expresiones como '¡Insecto!'. Responde en MÁXIMO 2 oraciones regañando al alumno por estancarse o bajar su nivel."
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
		MaxTokens:   75,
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

// getFallbackMessage devuelve mensajes predeterminados fieles al personaje si llama.cpp no está disponible.
func (s *WorkoutService) getFallbackMessage(coachName string, isFirstWorkout bool) string {
	if coachName == "Goku" {
		if isFirstWorkout {
			return "¡Hola, soy Goku! ¡Qué emoción que empieces a entrenar calistenia! ¡Cada repetición te acerca a superar tus límites!"
		}
		return "¡Increíble trabajo! ¡Puedo sentir cómo tu ki aumenta con cada repetición! ¡Sigue entrenando duro para convertirte en Super Saiyajin!"
	}

	// Vegeta Fallback
	return "¡Qué patético, insecto! ¡Un verdadero guerrero saiyajin jamás se conformaría con tan poco esfuerzo! ¡Esfuérzate el doble la próxima vez!"
}
