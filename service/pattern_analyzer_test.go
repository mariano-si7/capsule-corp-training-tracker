package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
)

func TestAnalyzeTrainingCadence_EdgeCases(t *testing.T) {
	t.Run("0 sesiones retorna Sin Historial Suficiente con retorno 2 días", func(t *testing.T) {
		res := AnalyzeTrainingCadence(nil, nil, "2026-11-20")
		if res.TrainingPattern != "Sin Historial Suficiente" {
			t.Errorf("Patrón esperado 'Sin Historial Suficiente', obtenido '%s'", res.TrainingPattern)
		}
		if res.RecommendedReturnDays != 2 {
			t.Errorf("Días esperados 2, obtenidos %d", res.RecommendedReturnDays)
		}
		if res.RecommendedReturnDate != "2026-11-22" {
			t.Errorf("Fecha esperada 2026-11-22, obtenida %s", res.RecommendedReturnDate)
		}
	})

	t.Run("1 sesión retorna Inicial / Sin Patrón con retorno +2 días", func(t *testing.T) {
		sessions := []models.DailySessionResponse{
			{ID: 1, SessionDate: "2026-11-20", TotalVolume: 90, BalanceStatus: "Rutina Integral (Full Body)"},
		}
		res := AnalyzeTrainingCadence(sessions, nil, "2026-11-20")
		if res.TrainingPattern != "Inicial / Sin Patrón" {
			t.Errorf("Patrón esperado 'Inicial / Sin Patrón', obtenido '%s'", res.TrainingPattern)
		}
		if res.RecommendedReturnDays != 2 {
			t.Errorf("Días esperados 2, obtenidos %d", res.RecommendedReturnDays)
		}
		if res.RecommendedReturnDate != "2026-11-22" {
			t.Errorf("Fecha esperada 2026-11-22, obtenida %s", res.RecommendedReturnDate)
		}
	})

	t.Run("Diario con splits rotativos retorna Diario (~24h) y 1 día", func(t *testing.T) {
		sessions := []models.DailySessionResponse{
			{ID: 1, SessionDate: "2026-11-18", TotalVolume: 60, BalanceStatus: "Dominio de Empuje"},
			{ID: 2, SessionDate: "2026-11-19", TotalVolume: 65, BalanceStatus: "Dominio de Tirón"},
			{ID: 3, SessionDate: "2026-11-20", TotalVolume: 70, BalanceStatus: "Enfoque en Piernas"},
		}
		res := AnalyzeTrainingCadence(sessions, nil, "2026-11-20")
		if res.TrainingPattern != "Diario (~24h)" {
			t.Errorf("Patrón esperado 'Diario (~24h)', obtenido '%s'", res.TrainingPattern)
		}
		if res.RecommendedReturnDays != 1 {
			t.Errorf("Días esperados 1, obtenidos %d", res.RecommendedReturnDays)
		}
		if res.RecommendedReturnDate != "2026-11-21" {
			t.Errorf("Fecha esperada 2026-11-21, obtenida %s", res.RecommendedReturnDate)
		}
		if res.ConsecutiveSameGroupWarning {
			t.Errorf("No debería marcar advertencia de mismo grupo en splits rotativos")
		}
	})

	t.Run("Diario Full Body consecutivo activa advertencia y fuerza 48h", func(t *testing.T) {
		sessions := []models.DailySessionResponse{
			{ID: 1, SessionDate: "2026-11-19", TotalVolume: 90, BalanceStatus: "Rutina Integral (Full Body)"},
			{ID: 2, SessionDate: "2026-11-20", TotalVolume: 95, BalanceStatus: "Rutina Integral (Full Body)"},
		}
		res := AnalyzeTrainingCadence(sessions, nil, "2026-11-20")
		if !res.ConsecutiveSameGroupWarning {
			t.Errorf("Se esperaba ConsecutiveSameGroupWarning = true")
		}
		if res.RecommendedReturnDays != 2 {
			t.Errorf("Se esperaba RecommendedReturnDays = 2 por supercompensación Full Body, obtenido %d", res.RecommendedReturnDays)
		}
		if res.RecommendedReturnDate != "2026-11-22" {
			t.Errorf("Fecha esperada 2026-11-22, obtenida %s", res.RecommendedReturnDate)
		}
	})

	t.Run("Cada tercer día desordenado ordena ASC y detecta ~48h", func(t *testing.T) {
		sessions := []models.DailySessionResponse{
			{ID: 3, SessionDate: "2026-11-20", TotalVolume: 100, BalanceStatus: "Rutina Integral (Full Body)"},
			{ID: 1, SessionDate: "2026-11-16", TotalVolume: 80, BalanceStatus: "Rutina Integral (Full Body)"},
			{ID: 2, SessionDate: "2026-11-18", TotalVolume: 90, BalanceStatus: "Rutina Integral (Full Body)"},
		}
		res := AnalyzeTrainingCadence(sessions, nil, "2026-11-20")
		if res.TrainingPattern != "Cada Tercer Día (~48h)" {
			t.Errorf("Patrón esperado 'Cada Tercer Día (~48h)', obtenido '%s'", res.TrainingPattern)
		}
		if res.RecommendedReturnDays != 2 {
			t.Errorf("Días esperados 2, obtenidos %d", res.RecommendedReturnDays)
		}
		if res.RecommendedReturnDate != "2026-11-22" {
			t.Errorf("Fecha esperada 2026-11-22, obtenida %s", res.RecommendedReturnDate)
		}
	})

	t.Run("Espaciado cada 3 días", func(t *testing.T) {
		sessions := []models.DailySessionResponse{
			{ID: 1, SessionDate: "2026-11-10", TotalVolume: 80},
			{ID: 2, SessionDate: "2026-11-13", TotalVolume: 85},
			{ID: 3, SessionDate: "2026-11-16", TotalVolume: 90},
		}
		res := AnalyzeTrainingCadence(sessions, nil, "2026-11-16")
		if res.TrainingPattern != "Espaciado (3+ días)" {
			t.Errorf("Patrón esperado 'Espaciado (3+ días)', obtenido '%s'", res.TrainingPattern)
		}
		if res.RecommendedReturnDays != 3 {
			t.Errorf("Días esperados 3, obtenidos %d", res.RecommendedReturnDays)
		}
		if res.RecommendedReturnDate != "2026-11-19" {
			t.Errorf("Fecha esperada 2026-11-19, obtenida %s", res.RecommendedReturnDate)
		}
	})

	t.Run("Frecuencia irregular (variable)", func(t *testing.T) {
		sessions := []models.DailySessionResponse{
			{ID: 1, SessionDate: "2026-11-01", TotalVolume: 70},
			{ID: 2, SessionDate: "2026-11-02", TotalVolume: 75},
			{ID: 3, SessionDate: "2026-11-09", TotalVolume: 80},
			{ID: 4, SessionDate: "2026-11-10", TotalVolume: 85},
			{ID: 5, SessionDate: "2026-11-18", TotalVolume: 90},
		}
		res := AnalyzeTrainingCadence(sessions, nil, "2026-11-18")
		if res.TrainingPattern != "Irregular (Frecuencia Variable)" {
			t.Errorf("Patrón esperado 'Irregular (Frecuencia Variable)', obtenido '%s'", res.TrainingPattern)
		}
		if res.RecommendedReturnDays != 2 {
			t.Errorf("Días esperados 2, obtenidos %d", res.RecommendedReturnDays)
		}
	})
}

func TestAnalyzeTrainingCadence_DeloadAndPlateau(t *testing.T) {
	t.Run("Caída de volumen >= 15% activa NeedsDeload", func(t *testing.T) {
		sessions := []models.DailySessionResponse{
			{ID: 1, SessionDate: "2026-11-18", TotalVolume: 100},
			{ID: 2, SessionDate: "2026-11-20", TotalVolume: 80}, // -20%
		}
		res := AnalyzeTrainingCadence(sessions, nil, "2026-11-20")
		if !res.NeedsDeload {
			t.Errorf("Se esperaba NeedsDeload = true ante caída del 20%%")
		}
		if res.DeloadReason == "" {
			t.Errorf("Se esperaba DeloadReason descriptivo")
		}
	})

	t.Run("3 sesiones consecutivas sin incremento activan PlateauDetected", func(t *testing.T) {
		sessions := []models.DailySessionResponse{
			{ID: 1, SessionDate: "2026-11-16", TotalVolume: 90},
			{ID: 2, SessionDate: "2026-11-18", TotalVolume: 90},
			{ID: 3, SessionDate: "2026-11-20", TotalVolume: 85},
		}
		res := AnalyzeTrainingCadence(sessions, nil, "2026-11-20")
		if !res.PlateauDetected {
			t.Errorf("Se esperaba PlateauDetected = true")
		}
	})
}

func TestFormatFullHistoryForPrompt(t *testing.T) {
	sessions := []models.DailySessionResponse{
		{
			ID:            1,
			SessionDate:   "2026-11-18",
			TotalVolume:   60,
			BalanceStatus: "Equilibrado (Empuje y Tirón)",
			Exercises: []models.SessionExerciseDetail{
				{ExerciseID: 1, ExerciseName: "Dominadas", Sets: 3, Reps: 10, Volume: 30},
				{ExerciseID: 2, ExerciseName: "Fondos en paralelas", Sets: 3, Reps: 10, Volume: 30},
			},
		},
		{
			ID:            2,
			SessionDate:   "2026-11-20",
			TotalVolume:   72,
			VolumeDiff:    12,
			BalanceStatus: "Equilibrado (Empuje y Tirón)",
			Exercises: []models.SessionExerciseDetail{
				{ExerciseID: 1, ExerciseName: "Dominadas", Sets: 3, Reps: 12, Volume: 36},
				{ExerciseID: 2, ExerciseName: "Fondos en paralelas", Sets: 3, Reps: 12, Volume: 36},
			},
		},
	}
	workouts := []models.WorkoutResponse{
		{
			ID:           10,
			ExerciseName: "Sentadillas",
			Sets:         4,
			Reps:         15,
			TotalVolume:  60,
			CreatedAt:    time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC),
		},
	}

	cadence := AnalyzeTrainingCadence(sessions, workouts, "2026-11-20")
	out := FormatFullHistoryForPrompt(sessions, workouts, cadence)

	requiredSubstrings := []string{
		"2026-11-18",
		"2026-11-20",
		"Dominadas 3x12",
		"Fondos en paralelas 3x12",
		"Sentadillas: 4x15",
		"Cada Tercer Día (~48h)",
		"2026-11-22",
	}
	for _, sub := range requiredSubstrings {
		if !strings.Contains(out, sub) {
			t.Errorf("El resumen histórico no contiene '%s'. Output:\n%s", sub, out)
		}
	}
}

func TestParseCoachJSON_FencedAndMalformed(t *testing.T) {
	allowed := []string{"01_hipertrofia_y_sobrecarga_progresiva.md", "02_biomecanica_y_prevencion_lesiones.md"}

	fenced := "Aquí tienes el dictamen:\n```json\n{\"coach_feedback\":\"¡Gran sesión!\",\"next_routine_suggestion\":\"¡Hola, soy Goku! Mañana haz Dominadas.\",\"vegeta_precaution\":\"¡Escucha, insecto! Cuida los codos a 45 grados.\",\"scientific_rationale\":\"RIR 1-3 optimiza tensión mecánica.\",\"recommended_action\":\"Añadir 1 rep.\",\"sources\":[\"01_hipertrofia_y_sobrecarga_progresiva.md\",\"inventado.md\"]}\n```"

	fb, rx, ok := parseSessionPrescriptionJSON(fenced, allowed)
	if !ok {
		t.Fatalf("Se esperaba parseo exitoso de JSON con cercas Markdown")
	}
	if fb != "¡Gran sesión!" {
		t.Errorf("CoachFeedback inesperado: %s", fb)
	}
	if !strings.Contains(rx.NextRoutineSuggestion, "Goku") {
		t.Errorf("NextRoutineSuggestion inesperado: %s", rx.NextRoutineSuggestion)
	}
	if !strings.Contains(rx.VegetaPrecaution, "insecto") {
		t.Errorf("VegetaPrecaution inesperado: %s", rx.VegetaPrecaution)
	}
	if len(rx.RAGSources) != 1 || rx.RAGSources[0] != "01_hipertrofia_y_sobrecarga_progresiva.md" {
		t.Errorf("Se esperaba sanitizar fuentes a las permitidas, obtenido: %v", rx.RAGSources)
	}

	_, _, badOK := parseSessionPrescriptionJSON("Respuesta libre sin llaves JSON válidas {incompleto", allowed)
	if badOK {
		t.Errorf("JSON malformado debe retornar ok = false")
	}

	_, _, _, _, badAskOK := parseAskCoachJSON("{\"answer\":\"\"}", allowed)
	if badAskOK {
		t.Errorf("AskJSON con answer vacío debe retornar ok = false")
	}
}

func TestExtractJSONObject_ProseWithBracesAndUTF8Capitalize(t *testing.T) {
	allowed := []string{"01_hipertrofia_y_sobrecarga_progresiva.md", "02_biomecanica_y_prevencion_lesiones.md"}

	// 1. Prosa con llaves {importante} antes de JSON válido en parseAskCoachJSON
	rawAsk := `Nota {importante}: aquí tienes el análisis {RIR 1-3}:
{"answer":"RESPUESTA_REAL_CON_LLAVES_PREVIAS","recommended_action":"Mantener codos a 45 grados","precaution_note":"Evita bloqueo articular","sources":["02_biomecanica_y_prevencion_lesiones.md"]}`
	ans, act, prec, srcs, ok := parseAskCoachJSON(rawAsk, allowed)
	if !ok {
		t.Fatalf("parseAskCoachJSON falló cuando la prosa previa tenía llaves {...}")
	}
	if ans != "RESPUESTA_REAL_CON_LLAVES_PREVIAS" {
		t.Errorf("Answer inesperado: %s", ans)
	}
	if act != "Mantener codos a 45 grados" || prec != "Evita bloqueo articular" {
		t.Errorf("Campos inesperados: action=%q, precaution=%q", act, prec)
	}
	if len(srcs) != 1 || srcs[0] != "02_biomecanica_y_prevencion_lesiones.md" {
		t.Errorf("Sources inesperadas: %v", srcs)
	}

	// 2. Prosa con llaves antes de JSON válido en parseSessionPrescriptionJSON
	rawSession := `Recordatorio {RIR 1-3} y {3s excéntrica}:
{"coach_feedback":"Buen trabajo","next_routine_suggestion":"¡Hola, soy Goku! Vuelve en 48h con Dominadas.","vegeta_precaution":"¡Escucha, insecto! Protege los codos.","scientific_rationale":"Tensión mecánica controlada.","recommended_action":"Sumar 1 rep por serie.","sources":["01_hipertrofia_y_sobrecarga_progresiva.md"]}`
	fb, rx, ok := parseSessionPrescriptionJSON(rawSession, allowed)
	if !ok {
		t.Fatalf("parseSessionPrescriptionJSON falló con llaves previas en prosa")
	}
	if fb != "Buen trabajo" || !strings.Contains(rx.NextRoutineSuggestion, "Goku") || !strings.Contains(rx.VegetaPrecaution, "insecto") {
		t.Errorf("Prescripción parseada inesperada: fb=%q rx=%+v", fb, rx)
	}

	// 3. Bloque cercado no-JSON seguido por JSON válido con llaves anidadas en string
	mixedFence := "```text\n{solo texto}\n```\nNota {extra}:\n{\"answer\":\"JSON_TRAS_CERCA_NO_JSON {llave_interna}\",\"recommended_action\":\"A\",\"precaution_note\":\"B\",\"sources\":[\"01_hipertrofia_y_sobrecarga_progresiva.md\"]}"
	ans2, _, _, _, ok2 := parseAskCoachJSON(mixedFence, allowed)
	if !ok2 || ans2 != "JSON_TRAS_CERCA_NO_JSON {llave_interna}" {
		t.Errorf("Fallo con cerca no-JSON + llaves internas: ok=%v, ans=%q", ok2, ans2)
	}

	// 4. End-to-end AskCoachWithRAG con mock LLM devolviendo prosa con {importante} antes de JSON
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := openAIChatResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{
				{
					Message: struct {
						Content string `json:"content"`
					}{
						Content: "Nota {importante}: aquí tienes el análisis:\n{\"answer\":\"RESPUESTA_REAL_CON_LLAVES_PREVIAS\",\"recommended_action\":\"Controla 3s excéntricos\",\"precaution_note\":\"Cuida los tendones del codo\",\"sources\":[\"02_biomecanica_y_prevencion_lesiones.md\"]}",
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockLLM.Close()

	mockQdrant := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":true,"status":"ok"}`))
	}))
	defer mockQdrant.Close()
	t.Setenv("QDRANT_URL", mockQdrant.URL)

	localEmbedder := rag.NewEmbedder("")
	mockEmbedder := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Texts []string `json:"texts"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		vecs := make([][]float32, len(req.Texts))
		for i, txt := range req.Texts {
			vec, _ := localEmbedder.Embed(txt)
			vecs[i] = vec
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"embeddings": vecs})
	}))
	defer mockEmbedder.Close()

	tempDB := filepath.Join(t.TempDir(), "test_prose_braces.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error inicializando DB: %v", err)
	}
	defer db.Close()

	embedderClient := rag.NewEmbedderClient(mockEmbedder.URL)
	_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	retriever := rag.NewRetriever(db, embedderClient)
	_ = retriever.Warmup()

	svc := NewWorkoutService(repository.NewWorkoutRepository(db), retriever, mockLLM.URL)
	askResp, err := svc.AskCoachWithRAG(models.AskRAGRequest{
		Question: "¿Cómo evito dolor de codos en fondos?",
	})
	if err != nil {
		t.Fatalf("Error en AskCoachWithRAG: %v", err)
	}
	if askResp.Answer != "RESPUESTA_REAL_CON_LLAVES_PREVIAS" {
		t.Errorf("Se esperaba respuesta real del LLM sin caer a fallback, obtenido: %q", askResp.Answer)
	}

	// 5. capitalizeFirst UTF-8 rune-safe
	if got := capitalizeFirst("área lumbar"); got != "Área lumbar" {
		t.Errorf("capitalizeFirst('área lumbar') = %q, esperado 'Área lumbar'", got)
	}
	if got := capitalizeFirst("ñoño"); got != "Ñoño" {
		t.Errorf("capitalizeFirst('ñoño') = %q, esperado 'Ñoño'", got)
	}
	if got := capitalizeFirst("  éxito"); got != "Éxito" {
		t.Errorf("capitalizeFirst('  éxito') = %q, esperado 'Éxito'", got)
	}
}

func TestDetectPainOrInjurySignal(t *testing.T) {
	cases := []struct {
		text         string
		wantAlert    bool
		wantAreaPart string
	}{
		{"Sesión normal con buena energía", false, ""},
		{"Fondos en paralelas con sobrecarga progresiva", false, ""},
		{"Sentí un dolor en las piernas, tuve que interrumpir rutina", true, "piernas"},
		{"Molestia en el codo y hombro izquierdo", true, "codos"},
		{"Paré por calambre lumbar", true, "espalda/lumbar"},
		{"Stopped due to knee pain", true, "rodillas"},
	}

	for _, tc := range cases {
		gotAlert, gotArea := DetectPainOrInjurySignal(tc.text)
		if gotAlert != tc.wantAlert {
			t.Errorf("DetectPainOrInjurySignal(%q) alert = %v, esperado %v", tc.text, gotAlert, tc.wantAlert)
		}
		if tc.wantAreaPart != "" && !strings.Contains(gotArea, tc.wantAreaPart) {
			t.Errorf("DetectPainOrInjurySignal(%q) area = %q, esperaba contener %q", tc.text, gotArea, tc.wantAreaPart)
		}
	}
}
