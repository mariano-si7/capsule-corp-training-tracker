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

func setupTestService(t *testing.T, aiURL string) (*WorkoutService, *repository.SessionRepository, *repository.WorkoutRepository, func()) {
	mockQdrant := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":true,"status":"ok"}`))
	}))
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

	tempDB := filepath.Join(t.TempDir(), "test_service.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		mockEmbedder.Close()
		mockQdrant.Close()
		t.Fatalf("Error al inicializar base de datos de test: %v", err)
	}

	embedderClient := rag.NewEmbedderClient(mockEmbedder.URL)
	// Ingestar base de conocimiento para pruebas RAG
	_, _ = rag.IngestKnowledgeBase(db, "../knowledge_base", embedderClient)

	retriever := rag.NewRetriever(db, embedderClient)
	_ = retriever.Warmup()

	repo := repository.NewWorkoutRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	svc := NewWorkoutService(repo, retriever, aiURL)

	cleanup := func() {
		db.Close()
		os.Remove(tempDB)
		mockEmbedder.Close()
		mockQdrant.Close()
	}

	return svc, sessionRepo, repo, cleanup
}

func TestWorkoutService_LogicAndFallback(t *testing.T) {
	svc, _, _, cleanup := setupTestService(t, "http://127.0.0.1:54321/v1/chat/completions")
	defer cleanup()

	// CASO 1: Primer entrenamiento -> Coach Goku, Diff 0, Fallback activo
	t.Run("Primer entrenamiento asigna Goku con diff 0 y fallback", func(t *testing.T) {
		req := models.CreateWorkoutRequest{
			ExerciseID: 1, // Dominadas
			Sets:       3,
			Reps:       8, // Total: 24
		}

		res, err := svc.RegisterWorkout(req)
		if err != nil {
			t.Fatalf("RegisterWorkout no debería fallar con fallback: %v", err)
		}

		if res.TotalVolume != 24 {
			t.Errorf("Volumen esperado 24, obtenido: %d", res.TotalVolume)
		}
		if res.VolumeDiff != 0 {
			t.Errorf("Diff esperada 0 en primer entrenamiento, obtenida: %d", res.VolumeDiff)
		}
		if res.CoachName != "Goku" {
			t.Errorf("Coach esperado Goku, obtenido: %s", res.CoachName)
		}
		if res.CoachMessage == "" {
			t.Error("El mensaje del coach no debería estar vacío")
		}
		t.Logf("✓ Primer entreno: Coach %s | Diff: %d | Mensaje: %s", res.CoachName, res.VolumeDiff, res.CoachMessage)
	})

	// CASO 2: Sobrecarga progresiva (sube volumen) -> Coach Goku
	t.Run("Superacion de volumen asigna Coach Goku", func(t *testing.T) {
		req := models.CreateWorkoutRequest{
			ExerciseID: 1, // Dominadas
			Sets:       4,
			Reps:       8, // Total: 32 (anterior fue 24 -> diff +8)
		}

		res, err := svc.RegisterWorkout(req)
		if err != nil {
			t.Fatalf("Error inesperado: %v", err)
		}

		if res.TotalVolume != 32 {
			t.Errorf("Volumen esperado 32, obtenido: %d", res.TotalVolume)
		}
		if res.VolumeDiff != 8 {
			t.Errorf("Diff esperada +8, obtenida: %d", res.VolumeDiff)
		}
		if res.CoachName != "Goku" {
			t.Errorf("Coach esperado Goku, obtenido: %s", res.CoachName)
		}
		t.Logf("✓ Superación (+8): Coach %s | Mensaje: %s", res.CoachName, res.CoachMessage)
	})

	// CASO 3: Estancamiento o bajón de volumen -> Coach Vegeta
	t.Run("Bajon de volumen asigna Coach Vegeta", func(t *testing.T) {
		req := models.CreateWorkoutRequest{
			ExerciseID: 1, // Dominadas
			Sets:       3,
			Reps:       7, // Total: 21 (anterior fue 32 -> diff -11)
		}

		res, err := svc.RegisterWorkout(req)
		if err != nil {
			t.Fatalf("Error inesperado: %v", err)
		}

		if res.TotalVolume != 21 {
			t.Errorf("Volumen esperado 21, obtenido: %d", res.TotalVolume)
		}
		if res.VolumeDiff != -11 {
			t.Errorf("Diff esperada -11, obtenida: %d", res.VolumeDiff)
		}
		if res.CoachName != "Vegeta" {
			t.Errorf("Coach esperado Vegeta, obtenido: %s", res.CoachName)
		}
		t.Logf("✓ Bajón (-11): Coach %s | Mensaje: %s", res.CoachName, res.CoachMessage)
	})
}

func TestWorkoutService_AnalyticsInsights(t *testing.T) {
	svc, _, _, cleanup := setupTestService(t, "http://127.0.0.1:54321/v1/chat/completions")
	defer cleanup()

	// Registrar 3 sesiones para Dominadas (ID: 1) simulando estancamiento
	_, _ = svc.RegisterWorkout(models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 8})
	_, _ = svc.RegisterWorkout(models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 8})
	_, _ = svc.RegisterWorkout(models.CreateWorkoutRequest{ExerciseID: 1, Sets: 3, Reps: 7})

	insights, err := svc.GetAnalyticsInsights()
	if err != nil {
		t.Fatalf("Error en GetAnalyticsInsights: %v", err)
	}

	if len(insights) != 5 {
		t.Fatalf("Se esperaban insights para los 5 ejercicios, obtenidos: %d", len(insights))
	}

	domInsight := insights[0]
	if domInsight.TotalSessions != 3 {
		t.Errorf("Se esperaban 3 sesiones en Dominadas, obtenidas: %d", domInsight.TotalSessions)
	}
	if domInsight.Status != "Meseta / Estancamiento" && domInsight.Status != "Fatiga Detectada" {
		t.Errorf("Se esperaba estado de Meseta o Fatiga, obtenido: %s", domInsight.Status)
	}
	if domInsight.CoachName != "Vegeta" {
		t.Errorf("Para meseta/estancamiento el coach debe ser Vegeta, obtenido: %s", domInsight.CoachName)
	}
	if len(domInsight.KnowledgeSources) == 0 {
		t.Error("Se esperaba al menos una fuente técnica citada")
	}
	for _, ins := range insights {
		for _, src := range ins.KnowledgeSources {
			if src == "sobrecarga_progresiva.md" || src == "progresiones_calistenia.md" {
				t.Errorf("Se detectó nombre de fuente legado inexistente: %s", src)
			}
		}
	}
}

func TestWorkoutService_UnifiedAnalyticsInsights(t *testing.T) {
	svc, sessionRepo, workoutRepo, cleanup := setupTestService(t, "http://127.0.0.1:54321/v1/chat/completions")
	defer cleanup()

	svc.SetSessionRepository(sessionRepo)
	sessionSvc := NewSessionService(sessionRepo, workoutRepo, svc.retriever, "http://127.0.0.1:54321/v1/chat/completions")

	// 1 registro en workout_logs + 2 check-ins en daily_sessions para Fondos (ID: 2)
	_, err := svc.RegisterWorkout(models.CreateWorkoutRequest{ExerciseID: 2, Sets: 3, Reps: 8}) // 24
	if err != nil {
		t.Fatalf("Error en RegisterWorkout: %v", err)
	}
	_, err = sessionSvc.RegisterDailyCheckin(models.DailyCheckinRequest{
		SessionDate: "2026-11-20",
		Exercises:   []models.CheckinExerciseItem{{ExerciseID: 2, Sets: 3, Reps: 10}}, // 30
	})
	if err != nil {
		t.Fatalf("Error en primer check-in: %v", err)
	}
	_, err = sessionSvc.RegisterDailyCheckin(models.DailyCheckinRequest{
		SessionDate: "2026-11-22",
		Exercises:   []models.CheckinExerciseItem{{ExerciseID: 2, Sets: 3, Reps: 12}}, // 36
	})
	if err != nil {
		t.Fatalf("Error en segundo check-in: %v", err)
	}

	insights, err := svc.GetAnalyticsInsights()
	if err != nil {
		t.Fatalf("Error en GetAnalyticsInsights unificado: %v", err)
	}

	var dips *models.AnalyticsInsight
	for i := range insights {
		if insights[i].ExerciseID == 2 {
			dips = &insights[i]
			break
		}
	}
	if dips == nil {
		t.Fatal("No se encontró insight para ExerciseID=2 (Fondos)")
	}
	if dips.TotalSessions != 3 {
		t.Errorf("Se esperaban 3 sesiones unificadas (1 workout + 2 daily_sessions), obtenidas: %d", dips.TotalSessions)
	}
	if len(dips.RecommendedAction) > 260 {
		t.Errorf("RecommendedAction parece contener un dump crudo de chunk (%d chars): %s", len(dips.RecommendedAction), dips.RecommendedAction)
	}
}

func TestWorkoutService_AskCoachWithRAG(t *testing.T) {
	svc, _, _, cleanup := setupTestService(t, "http://127.0.0.1:54321/v1/chat/completions")
	defer cleanup()

	req := models.AskRAGRequest{
		Question: "¿Cómo puedo romper un estancamiento en dominadas sin pesas?",
	}

	resp, err := svc.AskCoachWithRAG(req)
	if err != nil {
		t.Fatalf("Error en AskCoachWithRAG: %v", err)
	}

	if resp.Answer == "" {
		t.Error("La respuesta del coach no puede estar vacía")
	}
	if len(resp.Sources) == 0 {
		t.Error("Se esperaba al menos una fuente RAG citada")
	}
	if resp.CoachName != "Vegeta" {
		t.Errorf("Se esperaba Vegeta por 'estancamiento', obtenido: %s", resp.CoachName)
	}
	if resp.DetectedPattern == "" || resp.RecommendedAction == "" || resp.PrecautionNote == "" {
		t.Errorf("Campos estructurados de AskRAGResponse vacíos: %+v", resp)
	}
}

func TestWorkoutService_AskCoachWithRAG_HistoryAndStructuredFields(t *testing.T) {
	var capturedPrompt string
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openAIChatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if len(req.Messages) > 1 {
			capturedPrompt = req.Messages[1].Content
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
					}{
						Content: "{\"answer\":\"¡Escucha, insecto! El dolor en codos al hacer fondos indica sobrecarga tendinosa.\",\"recommended_action\":\"Mantén codos a 45° y baja volumen 30% si el dolor supera 3/10.\",\"precaution_note\":\"Equilibra el ratio Empuje/Tirón 1:1 con Dominadas.\",\"sources\":[\"02_biomecanica_y_prevencion_lesiones.md\"]}",
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockLLM.Close()

	svc, sessionRepo, workoutRepo, cleanup := setupTestService(t, mockLLM.URL)
	defer cleanup()
	svc.SetSessionRepository(sessionRepo)

	sessionSvc := NewSessionService(sessionRepo, workoutRepo, svc.retriever, "http://127.0.0.1:54321/v1/chat/completions")
	for _, dt := range []string{"2026-11-16", "2026-11-18", "2026-11-20"} {
		_, err := sessionSvc.RegisterDailyCheckin(models.DailyCheckinRequest{
			SessionDate: dt,
			Exercises:   []models.CheckinExerciseItem{{ExerciseID: 2, Sets: 3, Reps: 12}},
		})
		if err != nil {
			t.Fatalf("Error sembrando sesión %s: %v", dt, err)
		}
	}

	resp, err := svc.AskCoachWithRAG(models.AskRAGRequest{
		Question: "¿Cómo evitar dolor en los codos al hacer fondos en paralelas?",
	})
	if err != nil {
		t.Fatalf("Error en AskCoachWithRAG: %v", err)
	}

	if resp.CoachName != "Vegeta" {
		t.Errorf("Se esperaba Coach Vegeta por dolor de codo, obtenido: %s", resp.CoachName)
	}
	if resp.DetectedPattern != "Cada Tercer Día (~48h)" {
		t.Errorf("DetectedPattern esperado 'Cada Tercer Día (~48h)', obtenido: '%s'", resp.DetectedPattern)
	}
	if resp.RecommendedAction == "" || resp.PrecautionNote == "" {
		t.Errorf("RecommendedAction o PrecautionNote vacíos: %+v", resp)
	}
	if !strings.Contains(capturedPrompt, "2026-11-16") || !strings.Contains(capturedPrompt, "Cada Tercer Día (~48h)") {
		t.Errorf("Prompt de AskCoachWithRAG no incluyó historial ni cadencia:\n%s", capturedPrompt)
	}
}

func TestWorkoutService_ReindexKnowledgeBase(t *testing.T) {
	// Aislar QDRANT_URL y FastEmbed con servidores mock para evitar carreras en pruebas paralelas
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

	tempDB := filepath.Join(t.TempDir(), "test_reindex_svc.db")
	db, err := database.InitDB(tempDB)
	if err != nil {
		t.Fatalf("Error al inicializar DB: %v", err)
	}
	defer db.Close()

	embedderClient := rag.NewEmbedderClient(mockEmbedder.URL)
	retriever := rag.NewRetriever(db, embedderClient)
	repo := repository.NewWorkoutRepository(db)
	svc := NewWorkoutService(repo, retriever, "http://127.0.0.1:54321/v1/chat/completions")

	resp, err := svc.ReindexKnowledgeBase("../knowledge_base")
	if err != nil {
		t.Fatalf("Error en ReindexKnowledgeBase: %v", err)
	}

	if resp.DocumentsIndexed != 6 {
		t.Errorf("DocumentsIndexed esperado 6, obtenido: %d", resp.DocumentsIndexed)
	}
	if resp.ChunksIndexed <= 25 {
		t.Errorf("Se esperaban >25 chunks indexados, obtenidos: %d", resp.ChunksIndexed)
	}
	if resp.VectorCollection != rag.CollectionKnowledgeBase {
		t.Errorf("VectorCollection esperado '%s', obtenido: '%s'", rag.CollectionKnowledgeBase, resp.VectorCollection)
	}
	if resp.DurationMs < 0 || resp.IngestionDuration == "" {
		t.Errorf("Duración de ingesta inválida: ms=%d, str='%s'", resp.DurationMs, resp.IngestionDuration)
	}
}

func TestWorkoutService_WithMockLlamaServer(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openAIChatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)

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
						Content: "¡Oye, bien hecho! ¡Siento que tu nivel de pelea aumentó bastante hoy!",
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	svc, _, _, cleanup := setupTestService(t, mockServer.URL)
	defer cleanup()

	req := models.CreateWorkoutRequest{
		ExerciseID: 2, // Fondos en paralelas
		Sets:       3,
		Reps:       12, // Total: 36
	}

	res, err := svc.RegisterWorkout(req)
	if err != nil {
		t.Fatalf("Error al registrar con mock IA: %v", err)
	}

	expectedMsg := "¡Oye, bien hecho! ¡Siento que tu nivel de pelea aumentó bastante hoy!"
	if res.CoachMessage != expectedMsg {
		t.Errorf("Mensaje esperado '%s', obtenido '%s'", expectedMsg, res.CoachMessage)
	}
	t.Logf("✓ Respuesta de IA capturada e integrada exitosamente: %s", res.CoachMessage)
}

func TestWorkoutService_AskCoachWithRAG_RemembersRecentPainInterruption(t *testing.T) {
	var capturedPrompt string
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openAIChatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if len(req.Messages) > 1 {
			capturedPrompt = req.Messages[1].Content
		}
		w.WriteHeader(http.StatusInternalServerError) // Forzar también verificación del fallback determinista
	}))
	defer mockLLM.Close()

	svc, sessionRepo, workoutRepo, cleanup := setupTestService(t, mockLLM.URL)
	defer cleanup()
	svc.SetSessionRepository(sessionRepo)

	sessionSvc := NewSessionService(sessionRepo, workoutRepo, svc.retriever, "http://127.0.0.1:54321/v1/chat/completions")
	_, err := sessionSvc.RegisterDailyCheckin(models.DailyCheckinRequest{
		SessionDate: "2026-11-24",
		Notes:       "Sentí un dolor en las piernas, tuve que interrumpir rutina",
		Exercises: []models.CheckinExerciseItem{
			{ExerciseID: 1, Sets: 3, Reps: 10},
			{ExerciseID: 4, Sets: 3, Reps: 10},
		},
	})
	if err != nil {
		t.Fatalf("Error sembrando sesión con dolor: %v", err)
	}

	// Pregunta genérica sin mencionar dolor explícitamente
	resp, err := svc.AskCoachWithRAG(models.AskRAGRequest{
		Question: "¿Qué debo entrenar en mi próxima sesión?",
	})
	if err != nil {
		t.Fatalf("Error en AskCoachWithRAG: %v", err)
	}

	if resp.CoachName != "Vegeta" {
		t.Errorf("Se esperaba Vegeta por antecedente reciente de dolor/interrupción, obtenido: %s", resp.CoachName)
	}
	if !strings.Contains(strings.ToLower(resp.Answer), "piernas") || !strings.Contains(strings.ToLower(resp.PrecautionNote), "piernas") {
		t.Errorf("AskCoachWithRAG debe recordar el dolor en piernas: answer=%q precaution=%q", resp.Answer, resp.PrecautionNote)
	}
	if !strings.Contains(capturedPrompt, "ALERTA DE SESIÓN RECIENTE") || !strings.Contains(capturedPrompt, "Sentí un dolor en las piernas, tuve que interrumpir rutina") {
		t.Errorf("Prompt de AskCoachWithRAG no incluyó alerta de sesión reciente con dolor:\n%s", capturedPrompt)
	}
}

func TestWorkoutService_ExternalLlamaAPIKeyHeader(t *testing.T) {
	var capturedAuth string
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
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
						Content: "¡Excelente entrenamiento con API externa!",
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	svc, _, _, cleanup := setupTestService(t, mockServer.URL)
	defer cleanup()

	// 1. Con LLAMA_API_KEY configurada debe enviar Authorization: Bearer <key>
	t.Setenv("LLAMA_API_KEY", "gsk_test_secret_123")
	_, err := svc.RegisterWorkout(models.CreateWorkoutRequest{
		ExerciseID: 1,
		Sets:       3,
		Reps:       10,
	})
	if err != nil {
		t.Fatalf("RegisterWorkout con LLAMA_API_KEY falló: %v", err)
	}
	if capturedAuth != "Bearer gsk_test_secret_123" {
		t.Errorf("Header Authorization esperado 'Bearer gsk_test_secret_123', obtenido %q", capturedAuth)
	}

	// 2. Sin LLAMA_API_KEY no debe enviar header Authorization
	capturedAuth = "stale"
	t.Setenv("LLAMA_API_KEY", "")
	_, err = svc.RegisterWorkout(models.CreateWorkoutRequest{
		ExerciseID: 1,
		Sets:       3,
		Reps:       12,
	})
	if err != nil {
		t.Fatalf("RegisterWorkout sin LLAMA_API_KEY falló: %v", err)
	}
	if capturedAuth != "" {
		t.Errorf("No se esperaba header Authorization sin LLAMA_API_KEY, obtenido %q", capturedAuth)
	}
}
