package database

import (
	"os"
	"testing"
)

func TestInitDB(t *testing.T) {
	tempDB := "test_capsule_tracker.db"
	defer os.Remove(tempDB)

	// Inicializar la base de datos de prueba
	db, err := InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar la base de datos: %v", err)
	}
	defer db.Close()

	// 1. Verificar que los 5 ejercicios base existen
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM exercises").Scan(&count)
	if err != nil {
		t.Fatalf("Error al consultar la tabla exercises: %v", err)
	}

	if count != 5 {
		t.Errorf("Se esperaban 5 ejercicios sembrados, se encontraron: %d", count)
	}

	// 2. Verificar que la tabla workout_logs fue creada correctamente
	var logCount int
	err = db.QueryRow("SELECT COUNT(*) FROM workout_logs").Scan(&logCount)
	if err != nil {
		t.Fatalf("Error al consultar la tabla workout_logs: %v", err)
	}

	if logCount != 0 {
		t.Errorf("Se esperaba que workout_logs estuviera vacía inicialmente, se encontraron: %d", logCount)
	}

	// 3. Verificar idempotencia: al volver a llamar InitDB en la misma base, no debe duplicar datos
	db2, err := InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error en segunda llamada a InitDB: %v", err)
	}
	defer db2.Close()

	err = db2.QueryRow("SELECT COUNT(*) FROM exercises").Scan(&count)
	if err != nil {
		t.Fatalf("Error en verificación de idempotencia: %v", err)
	}
	if count != 5 {
		t.Errorf("Idempotencia falló: el conteo de ejercicios cambió a %d (se esperaba 5)", count)
	}

	var userCount int
	if err := db2.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount); err != nil {
		t.Fatalf("Error al verificar tabla users en SQLite: %v", err)
	}
}

func TestInitDB_Firebird(t *testing.T) {
	dsn := "sysdba:MasterKey@127.0.0.1:3050/capsule_db?charset=UTF8"
	db, err := InitDB(dsn)
	if err != nil {
		t.Skipf("Firebird no disponible en %s: %v", dsn, err)
	}
	defer db.Close()

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM exercises").Scan(&count); err != nil {
		t.Fatalf("Error al consultar exercises en Firebird: %v", err)
	}
	if count < 5 {
		t.Errorf("Se esperaban al menos 5 ejercicios en Firebird, obtenidos: %d", count)
	}

	var kcTableCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM RDB$RELATIONS WHERE TRIM(RDB$RELATION_NAME) = 'KNOWLEDGE_CHUNKS'").Scan(&kcTableCount); err != nil {
		t.Fatalf("Error al verificar tabla KNOWLEDGE_CHUNKS en Firebird: %v", err)
	}
	if kcTableCount != 1 {
		t.Errorf("Se esperaba que exista la tabla KNOWLEDGE_CHUNKS en Firebird, conteo: %d", kcTableCount)
	}

	var usersTableCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM RDB$RELATIONS WHERE TRIM(RDB$RELATION_NAME) = 'USERS'").Scan(&usersTableCount); err != nil {
		t.Fatalf("Error al verificar tabla USERS en Firebird: %v", err)
	}
	if usersTableCount != 1 {
		t.Errorf("Se esperaba que exista la tabla USERS en Firebird, conteo: %d", usersTableCount)
	}

	var rxColCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM RDB$RELATION_FIELDS WHERE TRIM(RDB$RELATION_NAME) = 'DAILY_SESSIONS' AND TRIM(RDB$FIELD_NAME) = 'PRESCRIPTION_JSON'").Scan(&rxColCount); err != nil {
		t.Fatalf("Error al verificar columna DAILY_SESSIONS.PRESCRIPTION_JSON en Firebird: %v", err)
	}
	if rxColCount != 1 {
		t.Errorf("Se esperaba que exista DAILY_SESSIONS.PRESCRIPTION_JSON en Firebird, conteo: %d", rxColCount)
	}

	t.Logf("✓ Conexión nativa pure-Go a Firebird 5 verificada exitosamente: %d ejercicios, KNOWLEDGE_CHUNKS y PRESCRIPTION_JSON presentes", count)
}
