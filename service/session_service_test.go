package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"capsule-corp-training/database"
	"capsule-corp-training/models"
	"capsule-corp-training/rag"
	"capsule-corp-training/repository"
)

func TestSessionService(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_session_service.db")
	defer os.Remove(tempDB)

	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar base de datos: %v", err)
	}
	defer db.Close()

	sessionRepo := repository.NewSessionRepository(db)
	workoutRepo := repository.NewWorkoutRepository(db)
	embedderClient := rag.NewEmbedderClient("")
	_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	retriever := rag.NewRetriever(db, embedderClient)
	_ = retriever.Warmup()

	svc := NewSessionService(sessionRepo, workoutRepo, retriever, "http://127.0.0.1:54321/v1/chat/completions")

	t.Run("Primer Check-in Diario exitoso asigna Coach Goku y genera SessionPrescription", func(t *testing.T) {
		req := models.DailyCheckinRequest{
			SessionDate: "2026-11-20",
			Notes:       "Primer día en la cámara de gravedad",
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 1, Sets: 3, Reps: 10}, // Dominadas: 30
				{ExerciseID: 2, Sets: 3, Reps: 10}, // Fondos: 30
				{ExerciseID: 4, Sets: 3, Reps: 10}, // Sentadillas: 30
			},
		}

		resp, err := svc.RegisterDailyCheckin(req)
		if err != nil {
			t.Fatalf("Fallo al registrar check-in: %v", err)
		}

		if resp.TotalVolume != 90 {
			t.Errorf("Volumen esperado 90, obtenido: %d", resp.TotalVolume)
		}
		if resp.CoachName != "Goku" {
			t.Errorf("Coach esperado Goku, obtenido: %s", resp.CoachName)
		}
		if resp.BalanceStatus != "Rutina Integral (Full Body)" {
			t.Errorf("Estado de balance esperado 'Rutina Integral (Full Body)', obtenido: '%s'", resp.BalanceStatus)
		}
		if len(resp.Exercises) != 3 {
			t.Fatalf("Se esperaban 3 ejercicios en la sesión, obtenidos: %d", len(resp.Exercises))
		}
		if resp.TrainingPattern != "Inicial / Sin Patrón" {
			t.Errorf("TrainingPattern esperado 'Inicial / Sin Patrón', obtenido: '%s'", resp.TrainingPattern)
		}
		if resp.RecommendedReturnDays != 2 || resp.RecommendedReturnDate != "2026-11-22" {
			t.Errorf("Retorno esperado 2 días / 2026-11-22, obtenido: %d / %s", resp.RecommendedReturnDays, resp.RecommendedReturnDate)
		}
		if strings.TrimSpace(resp.NextRoutineSuggestion) == "" {
			t.Errorf("Se esperaba NextRoutineSuggestion de Goku poblado")
		}
		if strings.TrimSpace(resp.VegetaPrecaution) == "" {
			t.Errorf("Se esperaba VegetaPrecaution de Vegeta poblado")
		}
		if strings.TrimSpace(resp.ScientificRationale) == "" || strings.TrimSpace(resp.RecommendedAction) == "" {
			t.Errorf("Se esperaban ScientificRationale y RecommendedAction poblados")
		}
		if len(resp.RAGSources) == 0 {
			t.Errorf("Se esperaban RAGSources pobladas")
		}
	})

	t.Run("Segundo Check-in con bajada severa de volumen asigna Coach Vegeta y persiste PrescriptionJSON", func(t *testing.T) {
		req := models.DailyCheckinRequest{
			SessionDate: "2026-11-21",
			Notes:       "Poco tiempo hoy",
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 3, Sets: 3, Reps: 10}, // Flexiones: 30 reps (bajada de 90 a 30 -> diff = -60)
			},
		}

		resp, err := svc.RegisterDailyCheckin(req)
		if err != nil {
			t.Fatalf("Fallo al registrar segundo check-in: %v", err)
		}

		if resp.TotalVolume != 30 {
			t.Errorf("Volumen esperado 30, obtenido: %d", resp.TotalVolume)
		}
		if resp.VolumeDiff != -60 {
			t.Errorf("VolumeDiff esperado -60, obtenido: %d", resp.VolumeDiff)
		}
		if resp.CoachName != "Vegeta" {
			t.Errorf("Coach esperado Vegeta ante bajón severo, obtenido: %s", resp.CoachName)
		}
		if resp.TrainingPattern != "Diario (~24h)" {
			t.Errorf("TrainingPattern esperado 'Diario (~24h)', obtenido: '%s'", resp.TrainingPattern)
		}
		if resp.RecommendedReturnDate == "" || resp.RecommendedReturnDays <= 0 {
			t.Errorf("Retorno inválido: %d / %s", resp.RecommendedReturnDays, resp.RecommendedReturnDate)
		}

		// Verificar round-trip de persistencia vía GetSessionHistory
		history, err := svc.GetSessionHistory(10)
		if err != nil {
			t.Fatalf("Error al consultar historial: %v", err)
		}
		if len(history) != 2 {
			t.Fatalf("Se esperaban 2 sesiones en historial, obtenidas: %d", len(history))
		}
		if history[0].VegetaPrecaution == "" || history[0].NextRoutineSuggestion == "" {
			t.Errorf("PrescriptionJSON no se deserializó correctamente en GetSessionHistory: %+v", history[0])
		}
	})

	t.Run("Validación de datos vacíos o incorrectos", func(t *testing.T) {
		_, err := svc.RegisterDailyCheckin(models.DailyCheckinRequest{Exercises: []models.CheckinExerciseItem{}})
		if err == nil {
			t.Error("Se esperaba error al registrar sesión sin ejercicios")
		}

		badReq := models.DailyCheckinRequest{
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 1, Sets: 0, Reps: 10},
			},
		}
		_, err = svc.RegisterDailyCheckin(badReq)
		if err == nil {
			t.Error("Se esperaba error al registrar ejercicio con series = 0")
		}

		unknownReq := models.DailyCheckinRequest{
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 999, Sets: 3, Reps: 10},
			},
		}
		_, err = svc.RegisterDailyCheckin(unknownReq)
		if err == nil {
			t.Error("Se esperaba error al registrar ejercicio inexistente en catálogo")
		}

		invalidDateReq := models.DailyCheckinRequest{
			SessionDate: "invalid-date",
			Exercises: []models.CheckinExerciseItem{
				{ExerciseID: 1, Sets: 3, Reps: 10},
			},
		}
		_, err = svc.RegisterDailyCheckin(invalidDateReq)
		if err == nil {
			t.Fatal("Se esperaba error al registrar check-in con session_date inválido")
		}
		if !strings.Contains(err.Error(), "YYYY-MM-DD") {
			t.Errorf("Mensaje de error esperado con formato YYYY-MM-DD, obtenido: %v", err)
		}
	})
}

func TestSessionService_WithMockLlamaAndFullHistory(t *testing.T) {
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

	tempDB := filepath.Join(t.TempDir(), "test_session_mock_llm.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar DB: %v", err)
	}
	defer db.Close()

	sessionRepo := repository.NewSessionRepository(db)
	workoutRepo := repository.NewWorkoutRepository(db)
	embedderClient := rag.NewEmbedderClient(mockEmbedder.URL)
	_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	retriever := rag.NewRetriever(db, embedderClient)
	_ = retriever.Warmup()

	var capturedPrompt string
	var capturedModel string
	returnMalformed := false

	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openAIChatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		capturedModel = req.Model
		if len(req.Messages) > 1 {
			capturedPrompt = req.Messages[1].Content
		}

		content := "```json\n{\"coach_feedback\":\"¡Excelente constancia cada tercer día!\",\"next_routine_suggestion\":\"¡Hola, soy Goku! Como entrenas cada tercer día, regresa el 2026-11-22 para trabajar Sentadillas y Elevaciones de piernas.\",\"vegeta_precaution\":\"¡Escucha, insecto! Mantén depresión escapular en Dominadas y codos a 45° en Fondos.\",\"scientific_rationale\":\"La ventana de supercompensación de 48h optimiza la síntesis proteica.\",\"recommended_action\":\"Mantener RIR 1-3 con pausa isométrica de 1-2s.\",\"sources\":[\"03_fisiologia_recuperacion_y_nutricion.md\"]}\n```"
		if returnMalformed {
			content = "Texto libre sin JSON válido"
		}

		resp := openAIChatResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{
				{
					Message: struct {
						Content string `json:"content"`
					}{Content: content},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockLLM.Close()

	svc := NewSessionService(sessionRepo, workoutRepo, retriever, mockLLM.URL)

	// Sembrar sesión previa (2026-11-18)
	_, err = svc.RegisterDailyCheckin(models.DailyCheckinRequest{
		SessionDate: "2026-11-18",
		Notes:       "Sesión base",
		Exercises: []models.CheckinExerciseItem{
			{ExerciseID: 1, Sets: 3, Reps: 8},
		},
	})
	if err != nil {
		t.Fatalf("Error en check-in inicial: %v", err)
	}

	// Segundo check-in (2026-11-20) -> verifica prompt + parseo JSON estructurado
	resp, err := svc.RegisterDailyCheckin(models.DailyCheckinRequest{
		SessionDate: "2026-11-20",
		Notes:       "Subiendo carga",
		Exercises: []models.CheckinExerciseItem{
			{ExerciseID: 1, Sets: 3, Reps: 10},
			{ExerciseID: 2, Sets: 3, Reps: 10},
		},
	})
	if err != nil {
		t.Fatalf("Error en segundo check-in: %v", err)
	}

	if capturedModel != "my-local-llm" {
		t.Errorf("Modelo esperado 'my-local-llm', enviado: '%s'", capturedModel)
	}
	if !strings.Contains(capturedPrompt, "2026-11-18") || !strings.Contains(capturedPrompt, "Dominadas 3x8") {
		t.Errorf("El prompt no inyectó el historial previo completo:\n%s", capturedPrompt)
	}
	if !strings.Contains(capturedPrompt, "Cada Tercer Día (~48h)") {
		t.Errorf("El prompt no inyectó la cadencia detectada:\n%s", capturedPrompt)
	}
	if len(capturedPrompt) < 600 {
		t.Errorf("El prompt parece demasiado corto (posible truncado RAG): len=%d", len(capturedPrompt))
	}
	if !strings.Contains(resp.NextRoutineSuggestion, "Goku") {
		t.Errorf("NextRoutineSuggestion esperado de Goku, obtenido: %s", resp.NextRoutineSuggestion)
	}
	if !strings.Contains(resp.VegetaPrecaution, "insecto") {
		t.Errorf("VegetaPrecaution esperado de Vegeta, obtenido: %s", resp.VegetaPrecaution)
	}

	// Probar fallback determinista cuando el LLM devuelve texto malformado
	returnMalformed = true
	fallbackResp, err := svc.RegisterDailyCheckin(models.DailyCheckinRequest{
		SessionDate: "2026-11-22",
		Exercises: []models.CheckinExerciseItem{
			{ExerciseID: 4, Sets: 4, Reps: 12},
		},
	})
	if err != nil {
		t.Fatalf("Error con fallback ante respuesta malformada: %v", err)
	}
	if fallbackResp.NextRoutineSuggestion == "" || fallbackResp.VegetaPrecaution == "" || len(fallbackResp.RAGSources) == 0 {
		t.Errorf("Fallback determinista incompleto: %+v", fallbackResp)
	}
}

func TestSessionService_PainOrInjuryInterruptionTriggersVegeta(t *testing.T) {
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

	tempDB := filepath.Join(t.TempDir(), "test_session_pain_alert.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar DB: %v", err)
	}
	defer db.Close()

	sessionRepo := repository.NewSessionRepository(db)
	workoutRepo := repository.NewWorkoutRepository(db)
	embedderClient := rag.NewEmbedderClient(mockEmbedder.URL)
	_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)
	retriever := rag.NewRetriever(db, embedderClient)
	_ = retriever.Warmup()

	// 1. Offline deterministic fallback test (Rutina Integral, diff = -10)
	svc := NewSessionService(sessionRepo, workoutRepo, retriever, "http://127.0.0.1:54321/v1/chat/completions")

	// Sesión previa con volumen 120
	_, err = svc.RegisterDailyCheckin(models.DailyCheckinRequest{
		SessionDate: "2026-11-20",
		Notes:       "Sesión base completa",
		Exercises: []models.CheckinExerciseItem{
			{ExerciseID: 1, Sets: 3, Reps: 10}, // 30
			{ExerciseID: 2, Sets: 3, Reps: 10}, // 30
			{ExerciseID: 4, Sets: 4, Reps: 15}, // 60
		},
	})
	if err != nil {
		t.Fatalf("Error sembrando sesión previa: %v", err)
	}

	// Check-in con dolor en piernas e interrupción (volumen 110 -> diff = -10, sin activar diff < -10 ni deload >= 15%)
	resp, err := svc.RegisterDailyCheckin(models.DailyCheckinRequest{
		SessionDate: "2026-11-22",
		Notes:       "Sentí un dolor en las piernas, tuve que interrumpir rutina",
		Exercises: []models.CheckinExerciseItem{
			{ExerciseID: 1, Sets: 3, Reps: 10}, // 30
			{ExerciseID: 2, Sets: 3, Reps: 10}, // 30
			{ExerciseID: 4, Sets: 5, Reps: 10}, // 50 -> total 110 (diff -10)
		},
	})
	if err != nil {
		t.Fatalf("Error en RegisterDailyCheckin con dolor: %v", err)
	}

	if resp.CoachName != "Vegeta" {
		t.Errorf("Se esperaba CoachName == 'Vegeta' ante dolor/interrupción, obtenido: %q", resp.CoachName)
	}
	if resp.BalanceStatus != "Rutina Integral (Full Body)" {
		t.Errorf("BalanceStatus esperado 'Rutina Integral (Full Body)', obtenido: %q", resp.BalanceStatus)
	}
	if resp.VolumeDiff != -10 {
		t.Errorf("VolumeDiff esperado -10, obtenido: %d", resp.VolumeDiff)
	}

	lowerFeedback := strings.ToLower(resp.CoachFeedback)
	lowerPrecaution := strings.ToLower(resp.VegetaPrecaution)
	if !strings.Contains(lowerFeedback, "piernas") || !strings.Contains(lowerFeedback, "ahora mismo") || !strings.Contains(lowerFeedback, "próximas sesiones") {
		t.Errorf("CoachFeedback debe abordar dolor en piernas, acción inmediata y futuras sesiones: %s", resp.CoachFeedback)
	}
	if !strings.Contains(lowerPrecaution, "piernas") || !strings.Contains(lowerPrecaution, "detén") || !strings.Contains(lowerPrecaution, "futuras sesiones") {
		t.Errorf("VegetaPrecaution debe abordar dolor en piernas, acción inmediata y futuras sesiones: %s", resp.VegetaPrecaution)
	}

	lowerNext := strings.ToLower(resp.NextRoutineSuggestion)
	if !strings.Contains(lowerNext, "evita") || !strings.Contains(lowerNext, "piernas") {
		t.Errorf("NextRoutineSuggestion de Goku debe evitar agravar las piernas: %s", resp.NextRoutineSuggestion)
	}

	hasInjuryOrRecoverySource := false
	for _, src := range resp.RAGSources {
		if src == "02_biomecanica_y_prevencion_lesiones.md" || src == "03_fisiologia_recuperacion_y_nutricion.md" {
			hasInjuryOrRecoverySource = true
			break
		}
	}
	if !hasInjuryOrRecoverySource {
		t.Errorf("Se esperaba al menos una fuente de lesiones/recuperación en RAGSources, obtenido: %v", resp.RAGSources)
	}

	// 2. Verificar que callLlamaDailySession inyecta la alerta prioritaria y las notas en el prompt
	var capturedPrompt string
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openAIChatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if len(req.Messages) > 1 {
			capturedPrompt = req.Messages[1].Content
		}
		respPayload := openAIChatResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{
				{
					Message: struct {
						Content string `json:"content"`
					}{
						Content: `{"coach_feedback":"¡Detente, insecto! Suspende sentadillas hoy y evita cargar piernas en la próxima sesión.","next_routine_suggestion":"¡Oye, cuidemos tus piernas! Vuelve el 2026-11-26 solo con tren superior suave.","vegeta_precaution":"¡Escucha, insecto! Detén carga en piernas ahora y omite piernas hasta cero dolor.","scientific_rationale":"Prevención tendinosa y descanso articular.","recommended_action":"Suspender carga en piernas hoy y regresar en tren superior.","sources":["02_biomecanica_y_prevencion_lesiones.md"]}`,
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(respPayload)
	}))
	defer mockLLM.Close()

	svcMock := NewSessionService(sessionRepo, workoutRepo, retriever, mockLLM.URL)
	mockResp, err := svcMock.RegisterDailyCheckin(models.DailyCheckinRequest{
		SessionDate: "2026-11-24",
		Notes:       "Sentí un dolor en las piernas, tuve que interrumpir rutina",
		Exercises: []models.CheckinExerciseItem{
			{ExerciseID: 1, Sets: 3, Reps: 10},
			{ExerciseID: 2, Sets: 3, Reps: 10},
			{ExerciseID: 4, Sets: 5, Reps: 10},
		},
	})
	if err != nil {
		t.Fatalf("Error en check-in con mockLLM: %v", err)
	}
	if mockResp.CoachName != "Vegeta" {
		t.Errorf("Con mockLLM se esperaba CoachName == 'Vegeta', obtenido: %q", mockResp.CoachName)
	}
	if !strings.Contains(capturedPrompt, "ALERTA PRIORITARIA DE DOLOR") || !strings.Contains(capturedPrompt, "Sentí un dolor en las piernas, tuve que interrumpir rutina") {
		t.Errorf("El prompt de callLlamaDailySession no destacó la alerta de dolor/interrupción:\n%s", capturedPrompt)
	}
}
