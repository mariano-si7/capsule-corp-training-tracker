package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
)

// SessionRepository administra la persistencia relacional de las sesiones diarias y sus ejercicios.
type SessionRepository struct {
	db *sql.DB
}

// NewSessionRepository es el constructor del repositorio inyectando la conexión.
func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// isFirebird retorna verdadero si el driver activo es Firebird.
func (r *SessionRepository) isFirebird() bool {
	return database.DriverName == "firebirdsql"
}

// applyPrescriptionJSON deserializa las recomendaciones estructuradas y el patrón de frecuencia en la respuesta.
func applyPrescriptionJSON(resp *models.DailySessionResponse, rawJSON string) {
	if resp.RAGSources == nil {
		resp.RAGSources = make([]string, 0)
	}
	if rawJSON == "" {
		return
	}
	var p models.SessionPrescription
	if err := json.Unmarshal([]byte(rawJSON), &p); err != nil {
		return
	}
	resp.TrainingPattern = p.TrainingPattern
	resp.RecommendedReturnDays = p.RecommendedReturnDays
	resp.RecommendedReturnDate = p.RecommendedReturnDate
	resp.NextRoutineSuggestion = p.NextRoutineSuggestion
	resp.VegetaPrecaution = p.VegetaPrecaution
	resp.ScientificRationale = p.ScientificRationale
	resp.RecommendedAction = p.RecommendedAction
	if p.RAGSources != nil {
		resp.RAGSources = p.RAGSources
	}
}

// SaveDailySession persiste un check-in diario y todos sus ejercicios en una transacción atómica.
func (r *SessionRepository) SaveDailySession(record *models.DailySessionRecord, items []models.CheckinExerciseItem) (*models.DailySessionResponse, error) {
	if record.UserID <= 0 {
		record.UserID = 3
	}
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("error al iniciar transacción de sesión: %w", err)
	}
	defer tx.Rollback()

	var sessionID int
	checkQuery := `SELECT id FROM daily_sessions WHERE user_id = ? AND session_date = ?`
	err = tx.QueryRow(checkQuery, record.UserID, record.SessionDate).Scan(&sessionID)

	if err == sql.ErrNoRows {
		insertQuery := `
		INSERT INTO daily_sessions (user_id, session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, notes, prescription_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id
		`
		if err := tx.QueryRow(insertQuery, record.UserID, record.SessionDate, record.TotalVolume, record.VolumeDiff, record.CoachName, record.CoachFeedback, record.BalanceStatus, record.Notes, record.PrescriptionJSON).Scan(&sessionID); err != nil {
			return nil, fmt.Errorf("error al insertar daily_session con RETURNING id: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("error al verificar existencia de sesión: %w", err)
	} else {
		updateQuery := `
		UPDATE daily_sessions
		SET total_volume = ?, volume_diff = ?, coach_name = ?, coach_feedback = ?, balance_status = ?, notes = ?, prescription_json = ?, created_at = CURRENT_TIMESTAMP
		WHERE id = ? AND user_id = ?
		`
		if _, err := tx.Exec(updateQuery, record.TotalVolume, record.VolumeDiff, record.CoachName, record.CoachFeedback, record.BalanceStatus, record.Notes, record.PrescriptionJSON, sessionID, record.UserID); err != nil {
			return nil, fmt.Errorf("error al actualizar daily_session: %w", err)
		}

		if _, err := tx.Exec("DELETE FROM session_exercises WHERE session_id = ?", sessionID); err != nil {
			return nil, fmt.Errorf("error al limpiar ejercicios previos de la sesión: %w", err)
		}
	}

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
	SELECT id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
	FROM daily_sessions
	WHERE id = ?
	`
	var resp models.DailySessionResponse
	var prescriptionJSON string
	err := r.db.QueryRow(query, sessionID).Scan(
		&resp.ID,
		&resp.UserID,
		&resp.SessionDate,
		&resp.TotalVolume,
		&resp.VolumeDiff,
		&resp.CoachName,
		&resp.CoachFeedback,
		&resp.BalanceStatus,
		&resp.Notes,
		&prescriptionJSON,
		&resp.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error al consultar sesión por id: %w", err)
	}

	applyPrescriptionJSON(&resp, prescriptionJSON)

	exercises, err := r.getExercisesForSession(sessionID)
	if err != nil {
		return nil, err
	}
	resp.Exercises = exercises

	return &resp, nil
}

// GetDailySessionByDateForUser busca una sesión por su fecha YYYY-MM-DD y usuario.
func (r *SessionRepository) GetDailySessionByDateForUser(userID int, date string) (*models.DailySessionResponse, error) {
	var query string
	var row *sql.Row

	if userID > 0 {
		query = `
		SELECT id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
		FROM daily_sessions
		WHERE user_id = ? AND session_date = ?
		`
		row = r.db.QueryRow(query, userID, date)
	} else {
		query = `
		SELECT id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
		FROM daily_sessions
		WHERE session_date = ?
		`
		row = r.db.QueryRow(query, date)
	}

	var resp models.DailySessionResponse
	var prescriptionJSON string
	err := row.Scan(
		&resp.ID,
		&resp.UserID,
		&resp.SessionDate,
		&resp.TotalVolume,
		&resp.VolumeDiff,
		&resp.CoachName,
		&resp.CoachFeedback,
		&resp.BalanceStatus,
		&resp.Notes,
		&prescriptionJSON,
		&resp.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error al consultar sesión por fecha: %w", err)
	}

	applyPrescriptionJSON(&resp, prescriptionJSON)

	exercises, err := r.getExercisesForSession(resp.ID)
	if err != nil {
		return nil, err
	}
	resp.Exercises = exercises

	return &resp, nil
}

// GetDailySessionByDate busca una sesión por su fecha YYYY-MM-DD.
func (r *SessionRepository) GetDailySessionByDate(date string) (*models.DailySessionResponse, error) {
	return r.GetDailySessionByDateForUser(0, date)
}

// GetPreviousDailySessionForUser busca la última sesión registrada anterior a la fecha especificada para un usuario.
func (r *SessionRepository) GetPreviousDailySessionForUser(userID int, currentDate string) (*models.DailySessionResponse, error) {
	var query string
	var row *sql.Row

	if userID > 0 {
		if r.isFirebird() {
			query = `
			SELECT FIRST 1 id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
			FROM daily_sessions
			WHERE user_id = ? AND session_date < ?
			ORDER BY session_date DESC, id DESC
			`
		} else {
			query = `
			SELECT id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
			FROM daily_sessions
			WHERE user_id = ? AND session_date < ?
			ORDER BY session_date DESC, id DESC
			LIMIT 1
			`
		}
		row = r.db.QueryRow(query, userID, currentDate)
	} else {
		if r.isFirebird() {
			query = `
			SELECT FIRST 1 id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
			FROM daily_sessions
			WHERE session_date < ?
			ORDER BY session_date DESC, id DESC
			`
		} else {
			query = `
			SELECT id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
			FROM daily_sessions
			WHERE session_date < ?
			ORDER BY session_date DESC, id DESC
			LIMIT 1
			`
		}
		row = r.db.QueryRow(query, currentDate)
	}

	var resp models.DailySessionResponse
	var prescriptionJSON string
	err := row.Scan(
		&resp.ID,
		&resp.UserID,
		&resp.SessionDate,
		&resp.TotalVolume,
		&resp.VolumeDiff,
		&resp.CoachName,
		&resp.CoachFeedback,
		&resp.BalanceStatus,
		&resp.Notes,
		&prescriptionJSON,
		&resp.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error al consultar sesión previa: %w", err)
	}

	applyPrescriptionJSON(&resp, prescriptionJSON)

	exercises, err := r.getExercisesForSession(resp.ID)
	if err != nil {
		return nil, err
	}
	resp.Exercises = exercises

	return &resp, nil
}

// GetPreviousDailySession busca la última sesión registrada anterior a la fecha especificada.
func (r *SessionRepository) GetPreviousDailySession(currentDate string) (*models.DailySessionResponse, error) {
	return r.GetPreviousDailySessionForUser(0, currentDate)
}

// GetRecentDailySessionsForUser retorna el historial de sesiones ordenadas cronológicamente filtrado por usuario.
func (r *SessionRepository) GetRecentDailySessionsForUser(userID int, limit int) ([]models.DailySessionResponse, error) {
	if limit <= 0 {
		limit = 15
	}

	var query string
	var rows *sql.Rows
	var err error

	if userID > 0 {
		if r.isFirebird() {
			query = fmt.Sprintf(`
			SELECT FIRST %d id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
			FROM daily_sessions
			WHERE user_id = ?
			ORDER BY session_date DESC, id DESC
			`, limit)
			rows, err = r.db.Query(query, userID)
		} else {
			query = `
			SELECT id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
			FROM daily_sessions
			WHERE user_id = ?
			ORDER BY session_date DESC, id DESC
			LIMIT ?
			`
			rows, err = r.db.Query(query, userID, limit)
		}
	} else {
		if r.isFirebird() {
			query = fmt.Sprintf(`
			SELECT FIRST %d id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
			FROM daily_sessions
			ORDER BY session_date DESC, id DESC
			`, limit)
			rows, err = r.db.Query(query)
		} else {
			query = `
			SELECT id, COALESCE(user_id, 1), session_date, total_volume, volume_diff, coach_name, coach_feedback, balance_status, COALESCE(notes, ''), COALESCE(prescription_json, ''), created_at
			FROM daily_sessions
			ORDER BY session_date DESC, id DESC
			LIMIT ?
			`
			rows, err = r.db.Query(query, limit)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("error al consultar sesiones recientes: %w", err)
	}

	sessions := make([]models.DailySessionResponse, 0)
	for rows.Next() {
		var s models.DailySessionResponse
		var prescriptionJSON string
		err := rows.Scan(
			&s.ID,
			&s.UserID,
			&s.SessionDate,
			&s.TotalVolume,
			&s.VolumeDiff,
			&s.CoachName,
			&s.CoachFeedback,
			&s.BalanceStatus,
			&s.Notes,
			&prescriptionJSON,
			&s.CreatedAt,
		)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("error al escanear daily_session: %w", err)
		}
		applyPrescriptionJSON(&s, prescriptionJSON)
		sessions = append(sessions, s)
	}
	rows.Close()

	if len(sessions) == 0 {
		return sessions, nil
	}

	// Carga en lote optimizada de todos los ejercicios de las sesiones en 1 sola consulta
	sessionIDs := make([]interface{}, len(sessions))
	placeholders := make([]string, len(sessions))
	sessionIndexMap := make(map[int]int, len(sessions))
	for i, s := range sessions {
		sessionIDs[i] = s.ID
		placeholders[i] = "?"
		sessionIndexMap[s.ID] = i
	}

	batchQuery := fmt.Sprintf(`
	SELECT se.session_id, se.exercise_id, e.name, e.muscle_group, se.sets, se.reps, se.volume
	FROM session_exercises se
	INNER JOIN exercises e ON se.exercise_id = e.id
	WHERE se.session_id IN (%s)
	ORDER BY se.id ASC
	`, strings.Join(placeholders, ","))

	exRows, err := r.db.Query(batchQuery, sessionIDs...)
	if err != nil {
		return nil, fmt.Errorf("error al consultar ejercicios de sesiones en lote: %w", err)
	}
	defer exRows.Close()

	for exRows.Next() {
		var sID int
		var d models.SessionExerciseDetail
		if err := exRows.Scan(&sID, &d.ExerciseID, &d.ExerciseName, &d.MuscleGroup, &d.Sets, &d.Reps, &d.Volume); err != nil {
			return nil, fmt.Errorf("error al escanear detalle de ejercicio en lote: %w", err)
		}
		if idx, ok := sessionIndexMap[sID]; ok {
			sessions[idx].Exercises = append(sessions[idx].Exercises, d)
		}
	}

	return sessions, nil
}

// GetRecentDailySessions retorna el historial de sesiones ordenadas cronológicamente.
func (r *SessionRepository) GetRecentDailySessions(limit int) ([]models.DailySessionResponse, error) {
	return r.GetRecentDailySessionsForUser(0, limit)
}

// GetExerciseHistoryFromSessionsForUser obtiene el historial de un ejercicio registrado en check-ins diarios para un usuario.
func (r *SessionRepository) GetExerciseHistoryFromSessionsForUser(userID int, exerciseID int, limit int) ([]models.WorkoutLog, error) {
	if limit <= 0 {
		limit = 10
	}

	var query string
	var rows *sql.Rows
	var err error

	if userID > 0 {
		if r.isFirebird() {
			query = fmt.Sprintf(`
			SELECT FIRST %d se.id, ds.user_id, se.exercise_id, se.sets, se.reps, se.volume, 0, ds.coach_name, ds.coach_feedback, ds.created_at
			FROM session_exercises se
			INNER JOIN daily_sessions ds ON se.session_id = ds.id
			WHERE ds.user_id = ? AND se.exercise_id = ?
			ORDER BY ds.session_date DESC, se.id DESC
			`, limit)
			rows, err = r.db.Query(query, userID, exerciseID)
		} else {
			query = `
			SELECT se.id, ds.user_id, se.exercise_id, se.sets, se.reps, se.volume, 0, ds.coach_name, ds.coach_feedback, ds.created_at
			FROM session_exercises se
			INNER JOIN daily_sessions ds ON se.session_id = ds.id
			WHERE ds.user_id = ? AND se.exercise_id = ?
			ORDER BY ds.session_date DESC, se.id DESC
			LIMIT ?
			`
			rows, err = r.db.Query(query, userID, exerciseID, limit)
		}
	} else {
		if r.isFirebird() {
			query = fmt.Sprintf(`
			SELECT FIRST %d se.id, ds.user_id, se.exercise_id, se.sets, se.reps, se.volume, 0, ds.coach_name, ds.coach_feedback, ds.created_at
			FROM session_exercises se
			INNER JOIN daily_sessions ds ON se.session_id = ds.id
			WHERE se.exercise_id = ?
			ORDER BY ds.session_date DESC, se.id DESC
			`, limit)
			rows, err = r.db.Query(query, exerciseID)
		} else {
			query = `
			SELECT se.id, ds.user_id, se.exercise_id, se.sets, se.reps, se.volume, 0, ds.coach_name, ds.coach_feedback, ds.created_at
			FROM session_exercises se
			INNER JOIN daily_sessions ds ON se.session_id = ds.id
			WHERE se.exercise_id = ?
			ORDER BY ds.session_date DESC, se.id DESC
			LIMIT ?
			`
			rows, err = r.db.Query(query, exerciseID, limit)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("error al consultar historial de ejercicio en sesiones diarias: %w", err)
	}
	defer rows.Close()

	logs := make([]models.WorkoutLog, 0)
	for rows.Next() {
		var l models.WorkoutLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.ExerciseID, &l.Sets, &l.Reps, &l.TotalVolume, &l.VolumeDiff, &l.CoachName, &l.CoachMessage, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("error al escanear session_exercise: %w", err)
		}
		logs = append(logs, l)
	}
	return logs, nil
}

// GetExerciseHistoryFromSessions obtiene el historial de un ejercicio registrado en check-ins diarios.
func (r *SessionRepository) GetExerciseHistoryFromSessions(exerciseID int, limit int) ([]models.WorkoutLog, error) {
	return r.GetExerciseHistoryFromSessionsForUser(0, exerciseID, limit)
}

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
