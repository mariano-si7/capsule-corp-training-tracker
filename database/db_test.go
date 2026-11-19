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
}
