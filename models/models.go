package models

import "time"

// Exercise representa la entidad de base de datos para los ejercicios de calistenia.
type Exercise struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	MuscleGroup string `json:"muscle_group"`
}

// WorkoutLog representa el registro en la base de datos de cada sesión de entrenamiento.
type WorkoutLog struct {
	ID           int       `json:"id"`
	UserID       int       `json:"user_id"`
	ExerciseID   int       `json:"exercise_id"`
	Sets         int       `json:"sets"`
	Reps         int       `json:"reps"`
	TotalVolume  int       `json:"total_volume"`
	VolumeDiff   int       `json:"volume_diff"`
	CoachName    string    `json:"coach_name"`
	CoachMessage string    `json:"coach_message"`
	CreatedAt    time.Time `json:"created_at"`
}

// CreateWorkoutRequest es el DTO recibido desde el Frontend al registrar un ejercicio.
type CreateWorkoutRequest struct {
	ExerciseID int `json:"exercise_id"`
	Sets       int `json:"sets"`
	Reps       int `json:"reps"`
}

// WorkoutResponse es el DTO que el Backend devuelve al Frontend.
// Incluye datos del ejercicio (ExerciseName, MuscleGroup) gracias al INNER JOIN con la tabla exercises.
type WorkoutResponse struct {
	ID           int       `json:"id"`
	UserID       int       `json:"user_id"`
	ExerciseID   int       `json:"exercise_id"`
	ExerciseName string    `json:"exercise_name"`
	MuscleGroup  string    `json:"muscle_group"`
	Sets         int       `json:"sets"`
	Reps         int       `json:"reps"`
	TotalVolume  int       `json:"total_volume"`
	VolumeDiff   int       `json:"volume_diff"`
	CoachName    string    `json:"coach_name"`
	CoachMessage string    `json:"coach_message"`
	CreatedAt    time.Time `json:"created_at"`
}

// KnowledgeChunk representa un fragmento de texto indexado en el vector store.
type KnowledgeChunk struct {
	ID         int       `json:"id"`
	DocName    string    `json:"doc_name"`
	ChunkIndex int       `json:"chunk_index"`
	Content    string    `json:"content"`
	Embedding  []float32 `json:"embedding"`
	CreatedAt  time.Time `json:"created_at"`
}

// ChunkMatch representa una coincidencia recuperada mediante similitud coseno y re-ranking.
type ChunkMatch struct {
	DocName      string  `json:"doc_name"`
	SectionTitle string  `json:"section_title,omitempty"`
	Category     string  `json:"category,omitempty"`
	Content      string  `json:"content"`
	Score        float32 `json:"score"`
}

// ReindexResponse representa el resultado de re-indexar la base de conocimiento vectorial.
type ReindexResponse struct {
	DocumentsIndexed  int    `json:"documents_indexed"`
	ChunksIndexed     int    `json:"chunks_indexed"`
	VectorCollection  string `json:"vector_collection"`
	DurationMs        int64  `json:"duration_ms"`
	IngestionDuration string `json:"ingestion_duration"`
	Message           string `json:"message"`
}

// AskRAGRequest es la solicitud del usuario para consultar a la base de conocimiento.
type AskRAGRequest struct {
	Question string `json:"question"`
}

// AskRAGResponse es la respuesta generada con citas de los documentos recuperados,
// consciente del historial reciente y patrón de frecuencia del atleta.
type AskRAGResponse struct {
	Answer            string   `json:"answer"`
	CoachName         string   `json:"coach_name"`
	Sources           []string `json:"sources"`
	DetectedPattern   string   `json:"detected_pattern,omitempty"`
	RecommendedAction string   `json:"recommended_action,omitempty"`
	PrecautionNote    string   `json:"precaution_note,omitempty"`
}

// AnalyticsInsight representa el análisis de patrones, tendencias y predicciones por ejercicio.
type AnalyticsInsight struct {
	ExerciseID          int      `json:"exercise_id"`
	ExerciseName        string   `json:"exercise_name"`
	TotalSessions       int      `json:"total_sessions"`
	AverageVolume       float64  `json:"average_volume"`
	VolumeTrend         string   `json:"volume_trend"`       // "Ascendente", "Estancado", "Descendente"
	WeeklyGrowthRate    float64  `json:"weekly_growth_rate"` // % de cambio promedio por sesión
	PredictedNextVolume int      `json:"predicted_next_volume"`
	Status              string   `json:"status"` // "Sobrecarga Óptima", "Meseta / Estancamiento", "Fatiga Detectada"
	CoachName           string   `json:"coach_name"`
	CoachPrediction     string   `json:"coach_prediction"`
	RecommendedAction   string   `json:"recommended_action"`
	KnowledgeSources    []string `json:"knowledge_sources"`
}

// CheckinExerciseItem representa un ejercicio individual dentro de un check-in diario.
type CheckinExerciseItem struct {
	ExerciseID int `json:"exercise_id"`
	Sets       int `json:"sets"`
	Reps       int `json:"reps"`
}

// DailyCheckinRequest es el DTO recibido al completar el check-in diario con múltiples ejercicios.
type DailyCheckinRequest struct {
	SessionDate string                `json:"session_date"` // YYYY-MM-DD (opcional, defaults a hoy)
	Notes       string                `json:"notes"`
	Exercises   []CheckinExerciseItem `json:"exercises"`
}

// SessionExerciseDetail es el detalle enriquecido de un ejercicio en la sesión diaria.
type SessionExerciseDetail struct {
	ExerciseID   int    `json:"exercise_id"`
	ExerciseName string `json:"exercise_name"`
	MuscleGroup  string `json:"muscle_group"`
	Sets         int    `json:"sets"`
	Reps         int    `json:"reps"`
	Volume       int    `json:"volume"`
}

// SessionPrescription encapsula las recomendaciones técnicas, patrón de frecuencia y cuidados.
type SessionPrescription struct {
	TrainingPattern       string   `json:"training_pattern"`
	RecommendedReturnDays int      `json:"recommended_return_days"`
	RecommendedReturnDate string   `json:"recommended_return_date"`
	NextRoutineSuggestion string   `json:"next_routine_suggestion"`
	VegetaPrecaution      string   `json:"vegeta_precaution"`
	ScientificRationale   string   `json:"scientific_rationale"`
	RecommendedAction     string   `json:"recommended_action"`
	RAGSources            []string `json:"rag_sources"`
}

// DailySessionResponse es el DTO devuelto con la evaluación holística de la jornada de entrenamiento.
type DailySessionResponse struct {
	ID                    int                     `json:"id"`
	UserID                int                     `json:"user_id"`
	SessionDate           string                  `json:"session_date"`
	TotalVolume           int                     `json:"total_volume"`
	VolumeDiff            int                     `json:"volume_diff"`
	CoachName             string                  `json:"coach_name"`
	CoachFeedback         string                  `json:"coach_feedback"`
	BalanceStatus         string                  `json:"balance_status"`
	Notes                 string                  `json:"notes"`
	TrainingPattern       string                  `json:"training_pattern"`
	RecommendedReturnDays int                     `json:"recommended_return_days"`
	RecommendedReturnDate string                  `json:"recommended_return_date"`
	NextRoutineSuggestion string                  `json:"next_routine_suggestion"`
	VegetaPrecaution      string                  `json:"vegeta_precaution"`
	ScientificRationale   string                  `json:"scientific_rationale"`
	RecommendedAction     string                  `json:"recommended_action"`
	RAGSources            []string                `json:"rag_sources"`
	Exercises             []SessionExerciseDetail `json:"exercises"`
	CreatedAt             time.Time               `json:"created_at"`
}

// DailySessionRecord es la entidad interna para la tabla daily_sessions.
type DailySessionRecord struct {
	ID               int
	UserID           int
	SessionDate      string
	TotalVolume      int
	VolumeDiff       int
	CoachName        string
	CoachFeedback    string
	BalanceStatus    string
	Notes            string
	PrescriptionJSON string
	CreatedAt        time.Time
}

// User representa la cuenta de un guerrero en Capsule Corp Training Tracker.
type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	DisplayName  string    `json:"display_name"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// RegisterRequest es el DTO para crear una nueva cuenta de guerrero.
type RegisterRequest struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

// LoginRequest es el DTO para iniciar sesión en la cámara de gravedad.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// CoachWelcome contiene los mensajes personalizados de bienvenida de Goku y Vegeta.
type CoachWelcome struct {
	GokuMessage   string `json:"goku_message"`
	VegetaMessage string `json:"vegeta_message"`
}

// AuthResponse es el DTO devuelto al registrarse o iniciar sesión.
type AuthResponse struct {
	Token   string       `json:"token"`
	User    User         `json:"user"`
	IsNew   bool         `json:"is_new"`
	Welcome CoachWelcome `json:"welcome"`
}
