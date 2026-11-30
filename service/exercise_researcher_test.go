package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"capsule-corp-training/database"
	"capsule-corp-training/repository"
)

func TestClassifyMuscleGroup(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Pike push ups", "Hombros / Deltoides"},
		{"Press militar con barra", "Hombros / Deltoides"},
		{"Elevaciones laterales con mancuernas", "Hombros / Deltoides"},
		{"Flexiones diamante", "Pecho / Pectorales"},
		{"Dominadas pronas", "Espalda / Dorsales"},
		{"Remo con barra", "Espalda / Dorsales"},
		{"Sentadilla búlgara", "Piernas / Cuádriceps"},
		{"Pistol squat", "Piernas / Cuádriceps"},
		{"Curl femoral tumbado", "Piernas / Isquiosurales y Glúteos"},
		{"Peso muerto rumano", "Piernas / Isquiosurales y Glúteos"},
		{"Curl martillo", "Brazos / Bíceps"},
		{"Patada de tríceps en polea", "Brazos / Tríceps"},
		{"Plancha abdominal isométrica", "Core / Abdominales"},
		{"Dragon flag", "Core / Abdominales"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ClassifyMuscleGroup(tt.input)
			if got != tt.expected {
				t.Errorf("Para '%s', esperado '%s', obtenido '%s'", tt.input, tt.expected, got)
			}
		})
	}
}

func TestFormatExerciseName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"pike push ups", "Pike Push Ups"},
		{"curl de biceps con mancuerna", "Curl de Biceps con Mancuerna"},
		{"FONDOS EN PARALELAS", "Fondos en Paralelas"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := FormatExerciseName(tt.input)
			if got != tt.expected {
				t.Errorf("Para '%s', esperado '%s', obtenido '%s'", tt.input, tt.expected, got)
			}
		})
	}
}

func TestAddOrDiscoverExercise(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_exercise_discover.db")
	defer os.Remove(tempDB)

	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar base de datos: %v", err)
	}
	defer db.Close()

	repo := repository.NewWorkoutRepository(db)
	svc := NewWorkoutService(repo, nil, "")

	ctx := context.Background()

	// 1. Insertar nuevo ejercicio investigado
	ex, err := svc.AddOrDiscoverExercise(ctx, "Pike Push Ups")
	if err != nil {
		t.Fatalf("Fallo al descubrir ejercicio: %v", err)
	}

	if ex.ID <= 0 {
		t.Errorf("ID esperado > 0, obtenido %d", ex.ID)
	}
	if ex.Name != "Pike Push Ups" {
		t.Errorf("Nombre esperado 'Pike Push Ups', obtenido '%s'", ex.Name)
	}
	if ex.MuscleGroup != "Hombros / Deltoides" {
		t.Errorf("Grupo muscular esperado 'Hombros / Deltoides', obtenido '%s'", ex.MuscleGroup)
	}

	// 2. Si se vuelve a solicitar, debe retornar el existente sin duplicar
	ex2, err := svc.AddOrDiscoverExercise(ctx, "pike push ups")
	if err != nil {
		t.Fatalf("Fallo al re-consultar ejercicio: %v", err)
	}
	if ex2.ID != ex.ID {
		t.Errorf("Se esperaba el mismo ID (%d), obtenido %d", ex.ID, ex2.ID)
	}

	// 3. Validar que aparece en GetAllExercises
	all, err := svc.GetAllExercises()
	if err != nil {
		t.Fatalf("Error en GetAllExercises: %v", err)
	}
	found := false
	for _, item := range all {
		if item.ID == ex.ID {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("El nuevo ejercicio no fue encontrado en GetAllExercises")
	}
}
