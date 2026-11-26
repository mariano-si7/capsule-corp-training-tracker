package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
)

// WorkoutRepository encapsula el acceso a la base de datos para los entrenamientos y ejercicios.
type WorkoutRepository struct {
	db *sql.DB
}

// NewWorkoutRepository es el constructor del repositorio inyectando la conexión.
func NewWorkoutRepository(db *sql.DB) *WorkoutRepository {
	return &WorkoutRepository{db: db}
}

// isFirebird retorna verdadero si el driver actual es Firebird.
func (r *WorkoutRepository) isFirebird() bool {
	return database.DriverName == "firebirdsql"
}

// GetAllExercises consulta la lista de los ejercicios base de calistenia.
func (r *WorkoutRepository) GetAllExercises() ([]models.Exercise, error) {
	query := "SELECT id, name, muscle_group FROM exercises ORDER BY id ASC"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al consultar ejercicios: %w", err)
	}
	defer rows.Close()

	exercises := make([]models.Exercise, 0)
	for rows.Next() {
		var ex models.Exercise
		if err := rows.Scan(&ex.ID, &ex.Name, &ex.MuscleGroup); err != nil {
			return nil, fmt.Errorf("error al escanear fila de ejercicio: %w", err)
		}
		exercises = append(exercises, ex)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error durante la iteración de ejercicios: %w", err)
	}

	return exercises, nil
}

// GetExerciseByID obtiene un ejercicio por su ID primario.
func (r *WorkoutRepository) GetExerciseByID(id int) (*models.Exercise, error) {
	query := "SELECT id, name, muscle_group FROM exercises WHERE id = ?"
	row := r.db.QueryRow(query, id)

	var ex models.Exercise
	if err := row.Scan(&ex.ID, &ex.Name, &ex.MuscleGroup); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error al consultar ejercicio por id %d: %w", id, err)
	}

	return &ex, nil
}

// GetLastWorkoutByExercise consulta el registro más reciente de un ejercicio específico.
func (r *WorkoutRepository) GetLastWorkoutByExercise(exerciseID int) (*models.WorkoutLog, error) {
	var query string
	if r.isFirebird() {
		query = `
			SELECT FIRST 1 id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
			FROM workout_logs
			WHERE exercise_id = ?
			ORDER BY created_at DESC, id DESC
		`
	} else {
		query = `
			SELECT id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
			FROM workout_logs
			WHERE exercise_id = ?
			ORDER BY created_at DESC, id DESC
			LIMIT 1
		`
	}

	row := r.db.QueryRow(query, exerciseID)

	var log models.WorkoutLog
	err := row.Scan(
		&log.ID,
		&log.ExerciseID,
		&log.Sets,
		&log.Reps,
		&log.TotalVolume,
		&log.VolumeDiff,
		&log.CoachName,
		&log.CoachMessage,
		&log.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error al consultar ultimo entrenamiento para exercise_id %d: %w", exerciseID, err)
	}

	return &log, nil
}

// GetWorkoutsByExercise obtiene el historial específico de un ejercicio.
func (r *WorkoutRepository) GetWorkoutsByExercise(exerciseID int, limit int) ([]models.WorkoutLog, error) {
	if limit <= 0 {
		limit = 10
	}

	var query string
	var rows *sql.Rows
	var err error

	if r.isFirebird() {
		query = fmt.Sprintf(`
			SELECT FIRST %d id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
			FROM workout_logs
			WHERE exercise_id = ?
			ORDER BY created_at DESC, id DESC
		`, limit)
		rows, err = r.db.Query(query, exerciseID)
	} else {
		query = `
			SELECT id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
			FROM workout_logs
			WHERE exercise_id = ?
			ORDER BY created_at DESC, id DESC
			LIMIT ?
		`
		rows, err = r.db.Query(query, exerciseID, limit)
	}

	if err != nil {
		return nil, fmt.Errorf("error al consultar historial para exercise_id %d: %w", exerciseID, err)
	}
	defer rows.Close()

	logs := make([]models.WorkoutLog, 0)
	for rows.Next() {
		var log models.WorkoutLog
		err := rows.Scan(
			&log.ID,
			&log.ExerciseID,
			&log.Sets,
			&log.Reps,
			&log.TotalVolume,
			&log.VolumeDiff,
			&log.CoachName,
			&log.CoachMessage,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear log de ejercicio: %w", err)
		}
		logs = append(logs, log)
	}

	return logs, rows.Err()
}

// SaveWorkout inserta un nuevo registro usando RETURNING id (estándar ANSI en Firebird y SQLite).
func (r *WorkoutRepository) SaveWorkout(log *models.WorkoutLog) error {
	query := `
		INSERT INTO workout_logs (exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING id
	`
	err := r.db.QueryRow(
		query,
		log.ExerciseID,
		log.Sets,
		log.Reps,
		log.TotalVolume,
		log.VolumeDiff,
		log.CoachName,
		log.CoachMessage,
	).Scan(&log.ID)

	if err != nil {
		return fmt.Errorf("error al insertar workout_log con RETURNING id: %w", err)
	}

	return nil
}

// GetRecentWorkouts obtiene el historial reciente de entrenamientos con INNER JOIN.
func (r *WorkoutRepository) GetRecentWorkouts(limit int) ([]models.WorkoutResponse, error) {
	if limit <= 0 {
		limit = 10
	}

	var query string
	var rows *sql.Rows
	var err error

	if r.isFirebird() {
		query = fmt.Sprintf(`
			SELECT FIRST %d
				w.id,
				w.exercise_id,
				e.name,
				e.muscle_group,
				w.sets,
				w.reps,
				w.total_volume,
				w.volume_diff,
				w.coach_name,
				w.coach_message,
				w.created_at
			FROM workout_logs w
			INNER JOIN exercises e ON w.exercise_id = e.id
			ORDER BY w.created_at DESC, w.id DESC
		`, limit)
		rows, err = r.db.Query(query)
	} else {
		query = `
			SELECT 
				w.id,
				w.exercise_id,
				e.name,
				e.muscle_group,
				w.sets,
				w.reps,
				w.total_volume,
				w.volume_diff,
				w.coach_name,
				w.coach_message,
				w.created_at
			FROM workout_logs w
			INNER JOIN exercises e ON w.exercise_id = e.id
			ORDER BY w.created_at DESC, w.id DESC
			LIMIT ?
		`
		rows, err = r.db.Query(query, limit)
	}

	if err != nil {
		return nil, fmt.Errorf("error al consultar historial de entrenamientos: %w", err)
	}
	defer rows.Close()

	workouts := make([]models.WorkoutResponse, 0)
	for rows.Next() {
		var w models.WorkoutResponse
		err := rows.Scan(
			&w.ID,
			&w.ExerciseID,
			&w.ExerciseName,
			&w.MuscleGroup,
			&w.Sets,
			&w.Reps,
			&w.TotalVolume,
			&w.VolumeDiff,
			&w.CoachName,
			&w.CoachMessage,
			&w.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear fila de historial: %w", err)
		}
		workouts = append(workouts, w)
	}

	return workouts, rows.Err()
}
