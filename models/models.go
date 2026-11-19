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
// El usuario solo envía el ejercicio, series y repeticiones.
type CreateWorkoutRequest struct {
	ExerciseID int `json:"exercise_id"`
	Sets       int `json:"sets"`
	Reps       int `json:"reps"`
}

// WorkoutResponse es el DTO que el Backend devuelve al Frontend.
// Incluye datos del ejercicio (ExerciseName, MuscleGroup) gracias al INNER JOIN con la tabla exercises.
type WorkoutResponse struct {
	ID           int       `json:"id"`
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
