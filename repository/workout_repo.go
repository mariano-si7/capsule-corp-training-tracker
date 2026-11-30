package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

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

// GetExerciseByName consulta un ejercicio por coincidencia exacta (case-insensitive).
func (r *WorkoutRepository) GetExerciseByName(name string) (*models.Exercise, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	query := "SELECT id, name, muscle_group FROM exercises WHERE LOWER(name) = LOWER(?)"
	row := r.db.QueryRow(query, name)

	var ex models.Exercise
	if err := row.Scan(&ex.ID, &ex.Name, &ex.MuscleGroup); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error al consultar ejercicio por nombre '%s': %w", name, err)
	}
	return &ex, nil
}

// SaveExercise inserta un nuevo tipo de ejercicio y retorna la entidad con su ID generado.
func (r *WorkoutRepository) SaveExercise(name, muscleGroup string) (*models.Exercise, error) {
	name = strings.TrimSpace(name)
	muscleGroup = strings.TrimSpace(muscleGroup)
	if name == "" {
		return nil, fmt.Errorf("el nombre del ejercicio no puede estar vacío")
	}
	if muscleGroup == "" {
		muscleGroup = "Calistenia / Acondicionamiento General"
	}

	// Si ya existe previamente, retornamos el existente
	existing, err := r.GetExerciseByName(name)
	if err == nil && existing != nil {
		return existing, nil
	}

	query := "INSERT INTO exercises (name, muscle_group) VALUES (?, ?) RETURNING id"
	var newID int
	scanErr := r.db.QueryRow(query, name, muscleGroup).Scan(&newID)
	if scanErr != nil {
		res, execErr := r.db.Exec("INSERT INTO exercises (name, muscle_group) VALUES (?, ?)", name, muscleGroup)
		if execErr != nil {
			return nil, fmt.Errorf("error al insertar ejercicio en la base de datos: %w", execErr)
		}
		lastID, idErr := res.LastInsertId()
		if idErr != nil {
			return nil, fmt.Errorf("error al obtener id generado del ejercicio: %w", idErr)
		}
		newID = int(lastID)
	}

	return &models.Exercise{
		ID:          newID,
		Name:        name,
		MuscleGroup: muscleGroup,
	}, nil
}

// GetLastWorkoutByExerciseForUser consulta el registro más reciente de un ejercicio para un usuario específico.
func (r *WorkoutRepository) GetLastWorkoutByExerciseForUser(userID int, exerciseID int) (*models.WorkoutLog, error) {
	var query string
	var row *sql.Row

	if userID > 0 {
		if r.isFirebird() {
			query = `
				SELECT FIRST 1 id, user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
				FROM workout_logs
				WHERE user_id = ? AND exercise_id = ?
				ORDER BY created_at DESC, id DESC
			`
		} else {
			query = `
				SELECT id, user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
				FROM workout_logs
				WHERE user_id = ? AND exercise_id = ?
				ORDER BY created_at DESC, id DESC
				LIMIT 1
			`
		}
		row = r.db.QueryRow(query, userID, exerciseID)
	} else {
		if r.isFirebird() {
			query = `
				SELECT FIRST 1 id, user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
				FROM workout_logs
				WHERE exercise_id = ?
				ORDER BY created_at DESC, id DESC
			`
		} else {
			query = `
				SELECT id, user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
				FROM workout_logs
				WHERE exercise_id = ?
				ORDER BY created_at DESC, id DESC
				LIMIT 1
			`
		}
		row = r.db.QueryRow(query, exerciseID)
	}

	var log models.WorkoutLog
	err := row.Scan(
		&log.ID,
		&log.UserID,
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

// GetLastWorkoutByExercise consulta el registro más reciente de un ejercicio específico.
func (r *WorkoutRepository) GetLastWorkoutByExercise(exerciseID int) (*models.WorkoutLog, error) {
	return r.GetLastWorkoutByExerciseForUser(0, exerciseID)
}

// GetWorkoutsByExerciseForUser obtiene el historial específico de un ejercicio para un usuario.
func (r *WorkoutRepository) GetWorkoutsByExerciseForUser(userID int, exerciseID int, limit int) ([]models.WorkoutLog, error) {
	if limit <= 0 {
		limit = 10
	}

	var query string
	var rows *sql.Rows
	var err error

	if userID > 0 {
		if r.isFirebird() {
			query = fmt.Sprintf(`
				SELECT FIRST %d id, user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
				FROM workout_logs
				WHERE user_id = ? AND exercise_id = ?
				ORDER BY created_at DESC, id DESC
			`, limit)
			rows, err = r.db.Query(query, userID, exerciseID)
		} else {
			query = `
				SELECT id, user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
				FROM workout_logs
				WHERE user_id = ? AND exercise_id = ?
				ORDER BY created_at DESC, id DESC
				LIMIT ?
			`
			rows, err = r.db.Query(query, userID, exerciseID, limit)
		}
	} else {
		if r.isFirebird() {
			query = fmt.Sprintf(`
				SELECT FIRST %d id, user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
				FROM workout_logs
				WHERE exercise_id = ?
				ORDER BY created_at DESC, id DESC
			`, limit)
			rows, err = r.db.Query(query, exerciseID)
		} else {
			query = `
				SELECT id, user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message, created_at
				FROM workout_logs
				WHERE exercise_id = ?
				ORDER BY created_at DESC, id DESC
				LIMIT ?
			`
			rows, err = r.db.Query(query, exerciseID, limit)
		}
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
			&log.UserID,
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

// GetWorkoutsByExercise obtiene el historial específico de un ejercicio.
func (r *WorkoutRepository) GetWorkoutsByExercise(exerciseID int, limit int) ([]models.WorkoutLog, error) {
	return r.GetWorkoutsByExerciseForUser(0, exerciseID, limit)
}

// SaveWorkout inserta un nuevo registro usando RETURNING id, created_at para sincronización precisa con la BD.
func (r *WorkoutRepository) SaveWorkout(log *models.WorkoutLog) error {
	if log.UserID <= 0 {
		log.UserID = 3
	}
	query := `
		INSERT INTO workout_logs (user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id, created_at
	`
	err := r.db.QueryRow(
		query,
		log.UserID,
		log.ExerciseID,
		log.Sets,
		log.Reps,
		log.TotalVolume,
		log.VolumeDiff,
		log.CoachName,
		log.CoachMessage,
	).Scan(&log.ID, &log.CreatedAt)

	if err != nil {
		// Fallback para SQLite/Firebird si RETURNING created_at difiere de tipo scan
		err = r.db.QueryRow(
			`INSERT INTO workout_logs (user_id, exercise_id, sets, reps, total_volume, volume_diff, coach_name, coach_message)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			RETURNING id`,
			log.UserID,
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
		if log.CreatedAt.IsZero() {
			log.CreatedAt = time.Now()
		}
	}

	return nil
}

// GetRecentWorkoutsForUser obtiene el historial reciente de entrenamientos filtrado por usuario.
func (r *WorkoutRepository) GetRecentWorkoutsForUser(userID int, limit int) ([]models.WorkoutResponse, error) {
	if limit <= 0 {
		limit = 10
	}

	var query string
	var rows *sql.Rows
	var err error

	if userID > 0 {
		if r.isFirebird() {
			query = fmt.Sprintf(`
				SELECT FIRST %d
					w.id,
					w.user_id,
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
				WHERE w.user_id = ?
				ORDER BY w.created_at DESC, w.id DESC
			`, limit)
			rows, err = r.db.Query(query, userID)
		} else {
			query = `
				SELECT 
					w.id,
					w.user_id,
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
				WHERE w.user_id = ?
				ORDER BY w.created_at DESC, w.id DESC
				LIMIT ?
			`
			rows, err = r.db.Query(query, userID, limit)
		}
	} else {
		if r.isFirebird() {
			query = fmt.Sprintf(`
				SELECT FIRST %d
					w.id,
					w.user_id,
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
					w.user_id,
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
			&w.UserID,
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

// GetRecentWorkouts obtiene el historial reciente de entrenamientos con INNER JOIN.
func (r *WorkoutRepository) GetRecentWorkouts(limit int) ([]models.WorkoutResponse, error) {
	return r.GetRecentWorkoutsForUser(0, limit)
}
