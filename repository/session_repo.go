package repository

import (
	"database/sql"
	"fmt"

	"capsule-corp-training/models"
)

// SessionRepository administra la persistencia relacional de las sesiones diarias y sus ejercicios.
type SessionRepository struct {
	db *sql.DB
}

// NewSessionRepository es el constructor del repositorio inyectando la conexión SQLite.
func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// SaveDailySession persiste un check-in diario y todos sus ejercicios en una transacción atómica.
// Si ya existe un registro para esa fecha (session_date), actualiza los datos y reemplaza los ejercicios.
func (r *SessionRepository) SaveDailySession(record *models.DailySessionRecord, items []models.CheckinExerciseItem) (*models.DailySessionResponse, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("error al iniciar transacción de sesión: %w", err)
	}
	defer tx.Rollback()

	var sessionID int
	checkQuery := `SELECT id FROM daily_sessions WHERE session_date = ?`
	err = tx.QueryRow(checkQuery, record.SessionDate).Scan(&sessionID)

	if err == sql.ErrNoRows {
		// Inserción de nueva sesión
		insertQuery := `
		INSERT INTO daily_sessions (session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		`
		res, err := tx.Exec(insertQuery, record.SessionDate, record.TotalVolume, record.VolumeDiff, record.CoachName, record.CoachFeedback, record.BalanceStatus, record.Notes)
		if err != nil {
			return nil, fmt.Errorf("error al insertar daily_session: %w", err)
		}
		id64, err := res.LastInsertId()
		if err != nil {
			return nil, fmt.Errorf("error al obtener id de sesión insertada: %w", err)
		}
		sessionID = int(id64)
	} else if err != nil {
		return nil, fmt.Errorf("error al verificar existencia de sesión: %w", err)
	} else {
		// Actualización de sesión existente para la misma fecha
		updateQuery := `
		UPDATE daily_sessions
		SET total_volume = ?, volume_diff = ?, coach_name = ?, coach_feedback = ?, balance_status = ?, notes = ?, created_at = CURRENT_TIMESTAMP
		WHERE id = ?
		`
		if _, err := tx.Exec(updateQuery, record.TotalVolume, record.VolumeDiff, record.CoachName, record.CoachFeedback, record.BalanceStatus, record.Notes, sessionID); err != nil {
			return nil, fmt.Errorf("error al actualizar daily_session: %w", err)
		}

		// Limpiar ejercicios antiguos de esa fecha para reinsertar los actualizados
		if _, err := tx.Exec("DELETE FROM session_exercises WHERE session_id = ?", sessionID); err != nil {
			return nil, fmt.Errorf("error al limpiar ejercicios previos de la sesión: %w", err)
		}
	}

	// Inserción de los ejercicios de la sesión
	insertExerciseQuery := `
	INSERT INTO session_exercises (session_id, exercise_id, sets, reps, volume)
	VALUES (?, ?, ?, ?, ?)
	`
	stmt, err := tx.Prepare(insertExerciseQuery)
	if err != nil {
		return nil, fmt.Errorf("error al preparar inserción de session_exercises: %w", err)
	}
	defer stmt.Close()

	for _, item := range items {
		volume := item.Sets * item.Reps
		if _, err := stmt.Exec(sessionID, item.ExerciseID, item.Sets, item.Reps, volume); err != nil {
			return nil, fmt.Errorf("error al insertar ejercicio en sesión: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("error al confirmar transacción de sesión: %w", err)
	}

	return r.GetDailySessionByID(sessionID)
}

// GetDailySessionByID recupera una sesión completa con sus ejercicios correspondientes.
func (r *SessionRepository) GetDailySessionByID(sessionID int) (*models.DailySessionResponse, error) {
	query := `
	SELECT id, session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), created_at
	FROM daily_sessions
	WHERE id = ?
	`
	var resp models.DailySessionResponse
	err := r.db.QueryRow(query, sessionID).Scan(
		&resp.ID,
		&resp.SessionDate,
		&resp.TotalVolume,
		&resp.VolumeDiff,
		&resp.CoachName,
		&resp.CoachFeedback,
		&resp.BalanceStatus,
		&resp.Notes,
		&resp.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error al consultar sesión por id: %w", err)
	}

	exercises, err := r.getExercisesForSession(sessionID)
	if err != nil {
		return nil, err
	}
	resp.Exercises = exercises

	return &resp, nil
}

// GetDailySessionByDate busca una sesión por su fecha YYYY-MM-DD. Retorna nil, nil si no existe.
func (r *SessionRepository) GetDailySessionByDate(date string) (*models.DailySessionResponse, error) {
	query := `
	SELECT id, session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), created_at
	FROM daily_sessions
	WHERE session_date = ?
	`
	var resp models.DailySessionResponse
	err := r.db.QueryRow(query, date).Scan(
		&resp.ID,
		&resp.SessionDate,
		&resp.TotalVolume,
		&resp.VolumeDiff,
		&resp.CoachName,
		&resp.CoachFeedback,
		&resp.BalanceStatus,
		&resp.Notes,
		&resp.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error al consultar sesión por fecha: %w", err)
	}

	exercises, err := r.getExercisesForSession(resp.ID)
	if err != nil {
		return nil, err
	}
	resp.Exercises = exercises

	return &resp, nil
}

// GetPreviousDailySession busca la última sesión registrada anterior a la fecha especificada.
func (r *SessionRepository) GetPreviousDailySession(currentDate string) (*models.DailySessionResponse, error) {
	query := `
	SELECT id, session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), created_at
	FROM daily_sessions
	WHERE session_date < ?
	ORDER BY session_date DESC, id DESC
	LIMIT 1
	`
	var resp models.DailySessionResponse
	err := r.db.QueryRow(query, currentDate).Scan(
		&resp.ID,
		&resp.SessionDate,
		&resp.TotalVolume,
		&resp.VolumeDiff,
		&resp.CoachName,
		&resp.CoachFeedback,
		&resp.BalanceStatus,
		&resp.Notes,
		&resp.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error al consultar sesión previa: %w", err)
	}

	exercises, err := r.getExercisesForSession(resp.ID)
	if err != nil {
		return nil, err
	}
	resp.Exercises = exercises

	return &resp, nil
}

// GetRecentDailySessions retorna el historial de sesiones ordenadas cronológicamente de forma descendente.
func (r *SessionRepository) GetRecentDailySessions(limit int) ([]models.DailySessionResponse, error) {
	if limit <= 0 {
		limit = 15
	}

	query := `
	SELECT id, session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), created_at
	FROM daily_sessions
	ORDER BY session_date DESC, id DESC
	LIMIT ?
	`
	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("error al consultar sesiones recientes: %w", err)
	}

	sessions := make([]models.DailySessionResponse, 0)
	for rows.Next() {
		var s models.DailySessionResponse
		err := rows.Scan(
			&s.ID,
			&s.SessionDate,
			&s.TotalVolume,
			&s.VolumeDiff,
			&s.CoachName,
			&s.CoachFeedback,
			&s.BalanceStatus,
			&s.Notes,
			&s.CreatedAt,
		)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("error al escanear daily_session: %w", err)
		}
		sessions = append(sessions, s)
	}
	rows.Close()

	// Ahora que la conexión única de SQLite está liberada, cargar los ejercicios de cada sesión
	for i := range sessions {
		exs, err := r.getExercisesForSession(sessions[i].ID)
		if err != nil {
			return nil, err
		}
		sessions[i].Exercises = exs
	}

	return sessions, nil
}

// getExercisesForSession es una función auxiliar privada para recuperar los ejercicios asociados a una sesión con INNER JOIN.
func (r *SessionRepository) getExercisesForSession(sessionID int) ([]models.SessionExerciseDetail, error) {
	query := `
	SELECT se.exercise_id, e.name, e.muscle_group, se.sets, se.reps, se.volume
	FROM session_exercises se
	INNER JOIN exercises e ON se.exercise_id = e.id
	WHERE se.session_id = ?
	ORDER BY se.id ASC
	`
	rows, err := r.db.Query(query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("error al consultar ejercicios de sesión: %w", err)
	}
	defer rows.Close()

	details := make([]models.SessionExerciseDetail, 0)
	for rows.Next() {
		var d models.SessionExerciseDetail
		if err := rows.Scan(&d.ExerciseID, &d.ExerciseName, &d.MuscleGroup, &d.Sets, &d.Reps, &d.Volume); err != nil {
			return nil, fmt.Errorf("error al escanear detalle de ejercicio: %w", err)
		}
		details = append(details, d)
	}

	return details, nil
}
