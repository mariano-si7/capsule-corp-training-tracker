package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

// InitDB inicializa la conexión con SQLite, configura los pragmas de integridad,
// crea las tablas necesarias y siembra los 5 ejercicios base si la base de datos está vacía.
func InitDB(dbPath string) (*sql.DB, error) {
	// 1. Abrir la conexión utilizando el driver puro de Go (sin CGO)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("error al abrir la base de datos sqlite: %w", err)
	}

	// 2. Verificar conectividad inmediata con el archivo
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error al verificar ping a la base de datos: %w", err)
	}

	// 3. Buena práctica SQLite: limitar a 1 conexión abierta para evitar errores de bloqueo ("database is locked")
	db.SetMaxOpenConns(1)

	// 4. Activar el soporte para claves foráneas (en SQLite viene deshabilitado por defecto)
	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		return nil, fmt.Errorf("error al habilitar foreign keys en sqlite: %w", err)
	}

	// 5. Crear las tablas si no existen
	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("error al crear tablas: %w", err)
	}

	// 6. Sembrar datos iniciales si la tabla de ejercicios está vacía
	if err := seedExercises(db); err != nil {
		return nil, fmt.Errorf("error al sembrar ejercicios iniciales: %w", err)
	}

	return db, nil
}

// createTables ejecuta las sentencias DDL para estructurar el esquema relacional.
func createTables(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS exercises (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		muscle_group TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS workout_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		exercise_id INTEGER NOT NULL,
		sets INTEGER NOT NULL,
		reps INTEGER NOT NULL,
		total_volume INTEGER NOT NULL,
		volume_diff INTEGER NOT NULL,
		coach_name TEXT NOT NULL,
		coach_message TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (exercise_id) REFERENCES exercises(id)
	);

	CREATE TABLE IF NOT EXISTS knowledge_chunks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		doc_name TEXT NOT NULL,
		chunk_index INTEGER NOT NULL,
		content TEXT NOT NULL,
		embedding TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_chunks_doc ON knowledge_chunks(doc_name);

	CREATE TABLE IF NOT EXISTS daily_sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session_date TEXT NOT NULL UNIQUE,
		total_volume INTEGER NOT NULL,
		volume_diff INTEGER NOT NULL,
		coach_name TEXT NOT NULL,
		coach_feedback TEXT NOT NULL,
		balance_status TEXT NOT NULL,
		notes TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS session_exercises (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session_id INTEGER NOT NULL,
		exercise_id INTEGER NOT NULL,
		sets INTEGER NOT NULL,
		reps INTEGER NOT NULL,
		volume INTEGER NOT NULL,
		FOREIGN KEY (session_id) REFERENCES daily_sessions(id) ON DELETE CASCADE,
		FOREIGN KEY (exercise_id) REFERENCES exercises(id)
	);

	CREATE INDEX IF NOT EXISTS idx_sessions_date ON daily_sessions(session_date);
	CREATE INDEX IF NOT EXISTS idx_session_ex ON session_exercises(session_id);
	`
	_, err := db.Exec(query)
	return err
}

// seedExercises verifica si existen ejercicios y, si está vacía, inserta los 5 ejercicios canónicos de calistenia.
func seedExercises(db *sql.DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM exercises").Scan(&count)
	if err != nil {
		return fmt.Errorf("error al verificar conteo de ejercicios: %w", err)
	}

	// Si ya existen registros, no duplicamos
	if count > 0 {
		return nil
	}

	// Lista de los 5 ejercicios base de calistenia requeridos para Capsule Corp
	initialExercises := []struct {
		name        string
		muscleGroup string
	}{
		{"Dominadas", "Espalda / Bíceps"},
		{"Fondos en paralelas", "Pecho / Tríceps"},
		{"Flexiones", "Pecho / Hombros"},
		{"Sentadillas", "Piernas / Cuádriceps"},
		{"Elevaciones de piernas", "Core / Abdomen"},
	}

	// Usamos una transacción para garantizar atomicidad (todo o nada)
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("error al iniciar transaccion para seed: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("INSERT INTO exercises (name, muscle_group) VALUES (?, ?)")
	if err != nil {
		return fmt.Errorf("error al preparar statement de insercion: %w", err)
	}
	defer stmt.Close()

	for _, ex := range initialExercises {
		if _, err := stmt.Exec(ex.name, ex.muscleGroup); err != nil {
			return fmt.Errorf("error al insertar ejercicio %s: %w", ex.name, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error al confirmar transaccion de seed: %w", err)
	}

	log.Println("[Database] Semilla completada: 5 ejercicios base de calistenia insertados exitosamente.")
	return nil
}
