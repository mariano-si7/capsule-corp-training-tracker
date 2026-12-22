package service

import (
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"capsule-corp-training/models"
)

// DetectPainOrInjurySignal analiza las notas o consultas del atleta en busca de señales
// de dolor, lesión, molestia o interrupción de rutina y extrae las zonas corporales afectadas.
func DetectPainOrInjurySignal(text string) (hasAlert bool, affectedArea string) {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" {
		return false, ""
	}

	substringKeywords := []string{
		"dolor", "duele", "lesion", "lesión", "molestia", "interrump",
		"detuve", "suspend", "calambre", "tirón", "tiron", "pinchazo",
		"inflam", "ardor", "mareo", "tendon", "tendón", "articul",
		"pain", "injury", "stopped",
	}
	for _, kw := range substringKeywords {
		if strings.Contains(lower, kw) {
			hasAlert = true
			break
		}
	}

	if !hasAlert && strings.Contains(lower, "sobrecarga") && !strings.Contains(lower, "sobrecarga progresiva") {
		hasAlert = true
	}

	if !hasAlert {
		tokens := strings.FieldsFunc(lower, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		for _, tok := range tokens {
			if tok == "paré" || tok == "pare" {
				hasAlert = true
				break
			}
		}
	}

	if !hasAlert {
		return false, ""
	}

	areaRules := []struct {
		label    string
		keywords []string
	}{
		{"piernas", []string{"pierna", "cuádriceps", "cuadriceps", "femoral", "isquio", "gemelo", "pantorrilla", "leg", "quad"}},
		{"rodillas", []string{"rodilla", "knee"}},
		{"tobillos", []string{"tobillo", "ankle"}},
		{"hombros", []string{"hombro", "manguito", "deltoide", "shoulder"}},
		{"codos", []string{"codo", "epicondil", "epitrocle", "elbow"}},
		{"muñecas", []string{"muñeca", "muneca", "wrist"}},
		{"espalda/lumbar", []string{"espalda", "lumbar", "cervical", "back"}},
		{"pecho", []string{"pecho", "pectoral", "chest"}},
	}

	var areas []string
	for _, rule := range areaRules {
		for _, kw := range rule.keywords {
			if strings.Contains(lower, kw) {
				areas = append(areas, rule.label)
				break
			}
		}
	}

	return true, strings.Join(areas, ", ")
}

const defaultLlamaModelAlias = "my-local-llm"

// CadenceAnalysis resume el patrón de frecuencia de entrenamiento, señales de fatiga/meseta
// y la ventana óptima de retorno para supercompensación.
type CadenceAnalysis struct {
	TrainingPattern             string
	RecommendedReturnDays       int
	RecommendedReturnDate       string
	AverageIntervalDays         float64
	TotalSessionsAnalyzed       int
	NeedsDeload                 bool
	PlateauDetected             bool
	ConsecutiveSameGroupWarning bool
	DeloadReason                string
	LatestSessionDate           string
}

type datedSession struct {
	date    time.Time
	session models.DailySessionResponse
}

// AnalyzeTrainingCadence analiza las sesiones diarias (y entrenamientos sueltos si no hay check-ins)
// en orden cronológico ascendente para detectar el patrón de frecuencia y calcular el retorno óptimo.
func AnalyzeTrainingCadence(
	sessions []models.DailySessionResponse,
	workouts []models.WorkoutResponse,
	referenceDate string,
) CadenceAnalysis {
	refDate, err := time.Parse("2006-01-02", strings.TrimSpace(referenceDate))
	if err != nil {
		nowStr := time.Now().Format("2006-01-02")
		refDate, _ = time.Parse("2006-01-02", nowStr)
	}

	// Normalizar y deduplicar sesiones por fecha YYYY-MM-DD (manteniendo la más reciente del mismo día)
	byDate := make(map[string]datedSession)
	for _, s := range sessions {
		dateStr := strings.TrimSpace(s.SessionDate)
		parsed, parseErr := time.Parse("2006-01-02", dateStr)
		if parseErr != nil {
			continue
		}
		existing, exists := byDate[dateStr]
		if !exists || s.ID >= existing.session.ID {
			byDate[dateStr] = datedSession{date: parsed, session: s}
		}
	}

	// Si aún no hay check-ins diarios, usar fechas de workout_logs como respaldo secundario
	if len(byDate) == 0 && len(workouts) > 0 {
		for _, w := range workouts {
			if w.CreatedAt.IsZero() {
				continue
			}
			dateStr := w.CreatedAt.Format("2006-01-02")
			parsed, _ := time.Parse("2006-01-02", dateStr)
			entry, exists := byDate[dateStr]
			if !exists {
				entry = datedSession{
					date: parsed,
					session: models.DailySessionResponse{
						SessionDate: dateStr,
						TotalVolume: 0,
					},
				}
			}
			entry.session.TotalVolume += w.TotalVolume
			byDate[dateStr] = entry
		}
	}

	sorted := make([]datedSession, 0, len(byDate))
	for _, ds := range byDate {
		sorted = append(sorted, ds)
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].date.Before(sorted[j].date)
	})

	result := CadenceAnalysis{
		TotalSessionsAnalyzed: len(sorted),
		RecommendedReturnDays: 2,
	}

	if len(sorted) == 0 {
		result.TrainingPattern = "Sin Historial Suficiente"
		result.RecommendedReturnDays = 2
		result.RecommendedReturnDate = refDate.AddDate(0, 0, 2).Format("2006-01-02")
		return result
	}

	latest := sorted[len(sorted)-1]
	result.LatestSessionDate = latest.session.SessionDate

	baseDate := latest.date
	if !refDate.IsZero() {
		baseDate = refDate
	}

	if len(sorted) == 1 {
		result.TrainingPattern = "Inicial / Sin Patrón"
		result.RecommendedReturnDays = 2
		result.RecommendedReturnDate = baseDate.AddDate(0, 0, 2).Format("2006-01-02")
		return result
	}

	// Calcular intervalos consecutivos entre fechas ordenadas ascendentemente
	intervals := make([]int, 0, len(sorted)-1)
	sumGap := 0
	minGap := math.MaxInt32
	maxGap := 0
	for i := 1; i < len(sorted); i++ {
		gap := int(math.Round(sorted[i].date.Sub(sorted[i-1].date).Hours() / 24.0))
		if gap <= 0 {
			continue
		}
		intervals = append(intervals, gap)
		sumGap += gap
		if gap < minGap {
			minGap = gap
		}
		if gap > maxGap {
			maxGap = gap
		}
	}

	if len(intervals) == 0 {
		result.TrainingPattern = "Inicial / Sin Patrón"
		result.RecommendedReturnDays = 2
		result.RecommendedReturnDate = baseDate.AddDate(0, 0, 2).Format("2006-01-02")
		return result
	}

	avgGap := float64(sumGap) / float64(len(intervals))
	result.AverageIntervalDays = math.Round(avgGap*100) / 100

	if len(intervals) >= 2 && (maxGap-minGap) >= 3 {
		result.TrainingPattern = "Irregular (Frecuencia Variable)"
		result.RecommendedReturnDays = 2
	} else if avgGap <= 1.35 {
		result.TrainingPattern = "Diario (~24h)"
		result.RecommendedReturnDays = 1
	} else if avgGap <= 2.4 {
		result.TrainingPattern = "Cada Tercer Día (~48h)"
		result.RecommendedReturnDays = 2
	} else {
		result.TrainingPattern = "Espaciado (3+ días)"
		days := int(math.Round(avgGap))
		if days < 3 {
			days = 3
		}
		if days > 5 {
			days = 5
		}
		result.RecommendedReturnDays = days
	}

	// Detección de descarga (caída de volumen >= 15% respecto a la sesión previa)
	prev := sorted[len(sorted)-2].session
	curr := latest.session
	if prev.TotalVolume > 0 {
		dropPct := float64(prev.TotalVolume-curr.TotalVolume) / float64(prev.TotalVolume) * 100.0
		if dropPct >= 15.0 {
			result.NeedsDeload = true
			result.DeloadReason = fmt.Sprintf(
				"Caída de volumen del %.1f%% respecto a la sesión previa (%d -> %d reps); posible fatiga del SNC que requiere descarga al 40-50%% de series (RIR 4-5).",
				dropPct, prev.TotalVolume, curr.TotalVolume,
			)
		}
	}

	// Detección de meseta: 3 sesiones consecutivas sin incremento de volumen
	if len(sorted) >= 3 {
		s1 := sorted[len(sorted)-3].session.TotalVolume
		s2 := sorted[len(sorted)-2].session.TotalVolume
		s3 := sorted[len(sorted)-1].session.TotalVolume
		if s3 <= s2 && s2 <= s1 {
			result.PlateauDetected = true
		}
	}

	// Advertencia por entrenar el mismo grupo muscular o Full Body en días consecutivos (gap == 1)
	lastGap := intervals[len(intervals)-1]
	if lastGap == 1 && curr.BalanceStatus != "" && curr.BalanceStatus == prev.BalanceStatus {
		if curr.BalanceStatus == "Rutina Integral (Full Body)" ||
			curr.BalanceStatus == "Dominio de Empuje" ||
			curr.BalanceStatus == "Dominio de Tirón" {
			result.ConsecutiveSameGroupWarning = true
			if curr.BalanceStatus == "Rutina Integral (Full Body)" && result.RecommendedReturnDays < 2 {
				result.RecommendedReturnDays = 2
			}
		}
	}

	result.RecommendedReturnDate = baseDate.AddDate(0, 0, result.RecommendedReturnDays).Format("2006-01-02")
	return result
}

// FormatFullHistoryForPrompt construye un resumen cronológico compacto del historial completo
// de sesiones diarias, entrenamientos individuales y análisis de cadencia para memoria de la IA.
func FormatFullHistoryForPrompt(
	sessions []models.DailySessionResponse,
	workouts []models.WorkoutResponse,
	cadence CadenceAnalysis,
) string {
	var sb strings.Builder

	sb.WriteString("=== ANÁLISIS DE CADENCIA Y FRECUENCIA DEL ATLETA ===\n")
	sb.WriteString(fmt.Sprintf("- Patrón detectado: %s (sesiones analizadas: %d, intervalo medio: %.1f días)\n",
		cadence.TrainingPattern, cadence.TotalSessionsAnalyzed, cadence.AverageIntervalDays))
	sb.WriteString(fmt.Sprintf("- Retorno recomendado: %d días (fecha sugerida: %s)\n",
		cadence.RecommendedReturnDays, cadence.RecommendedReturnDate))
	sb.WriteString(fmt.Sprintf("- Señal de descarga (Deload): %v | Meseta detectada: %v | Mismo grupo 24h seguidas: %v\n",
		cadence.NeedsDeload, cadence.PlateauDetected, cadence.ConsecutiveSameGroupWarning))
	if cadence.DeloadReason != "" {
		sb.WriteString(fmt.Sprintf("- Motivo de descarga: %s\n", cadence.DeloadReason))
	}

	// Ordenar sesiones cronológicamente (ascendente)
	ordered := make([]models.DailySessionResponse, len(sessions))
	copy(ordered, sessions)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].SessionDate == ordered[j].SessionDate {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].SessionDate < ordered[j].SessionDate
	})
	if len(ordered) > 30 {
		ordered = ordered[len(ordered)-30:]
	}

	latestByExercise := make(map[string]string)

	sb.WriteString("\n=== HISTORIAL CRONOLÓGICO DE SESIONES DIARIAS ===\n")
	if len(ordered) == 0 {
		sb.WriteString("- Sin sesiones diarias previas registradas.\n")
	} else {
		for _, s := range ordered {
			exParts := make([]string, 0, len(s.Exercises))
			for _, ex := range s.Exercises {
				exSummary := fmt.Sprintf("%s %dx%d (%d)", ex.ExerciseName, ex.Sets, ex.Reps, ex.Volume)
				exParts = append(exParts, exSummary)
				latestByExercise[ex.ExerciseName] = fmt.Sprintf("%s (%s)", exSummary, s.SessionDate)
			}
			exStr := strings.Join(exParts, ", ")
			if exStr == "" {
				exStr = "Sin detalle"
			}
			line := fmt.Sprintf("- %s | Vol: %d reps (%+d) | Balance: %s | Ejercicios: %s",
				s.SessionDate, s.TotalVolume, s.VolumeDiff, s.BalanceStatus, exStr)
			if strings.TrimSpace(s.Notes) != "" {
				line += fmt.Sprintf(" | Notas: %s", strings.TrimSpace(s.Notes))
			}
			sb.WriteString(line + "\n")
		}
	}

	if len(workouts) > 0 {
		sb.WriteString("\n=== REGISTROS INDIVIDUALES RECIENTES (WORKOUT LOGS) ===\n")
		limit := len(workouts)
		if limit > 15 {
			limit = 15
		}
		for i := limit - 1; i >= 0; i-- {
			w := workouts[i]
			dateStr := w.CreatedAt.Format("2006-01-02")
			if w.CreatedAt.IsZero() {
				dateStr = "reciente"
			}
			sb.WriteString(fmt.Sprintf("- %s | %s: %dx%d (%d reps, diff %+d)\n",
				dateStr, w.ExerciseName, w.Sets, w.Reps, w.TotalVolume, w.VolumeDiff))
			if _, ok := latestByExercise[w.ExerciseName]; !ok {
				latestByExercise[w.ExerciseName] = fmt.Sprintf("%s %dx%d (%d, %s)", w.ExerciseName, w.Sets, w.Reps, w.TotalVolume, dateStr)
			}
		}
	}

	if len(latestByExercise) > 0 {
		keys := make([]string, 0, len(latestByExercise))
		for k := range latestByExercise {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		sb.WriteString("\n=== ÚLTIMO VOLUMEN POR EJERCICIO ===\n")
		for _, k := range keys {
			sb.WriteString(fmt.Sprintf("- %s: %s\n", k, latestByExercise[k]))
		}
	}

	return sb.String()
}

func getLlamaModelAlias() string {
	if alias := strings.TrimSpace(os.Getenv("LLAMA_MODEL_ALIAS")); alias != "" {
		return alias
	}
	return defaultLlamaModelAlias
}

func getLlamaAPIKey() string {
	return strings.TrimSpace(os.Getenv("LLAMA_API_KEY"))
}

// applyLlamaAuthHeader añade Authorization: Bearer cuando LLAMA_API_KEY está configurada
// (por ejemplo para APIs externas compatibles con OpenAI como Groq o Gemini).
func applyLlamaAuthHeader(req *http.Request) {
	if req == nil {
		return
	}
	if apiKey := getLlamaAPIKey(); apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
}

func isLocalEndpoint(endpoint string) bool {
	trimmed := strings.TrimSpace(endpoint)
	if trimmed == "" {
		return true
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return true
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "" || host == "127.0.0.1" || host == "localhost" || host == "::1" || host == "host.docker.internal"
}

func newLlamaHTTPClient() *http.Client {
	return newLlamaHTTPClientForEndpoint("")
}

func newLlamaHTTPClientForEndpoint(endpoint string) *http.Client {
	dialTimeout := 400 * time.Millisecond
	if !isLocalEndpoint(endpoint) {
		dialTimeout = 5 * time.Second
	}
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: dialTimeout,
		}).DialContext,
	}
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}
}

// extractJSONObject limpia cercas Markdown (```json ... ```) y extrae el primer objeto JSON válido balanceado,
// ignorando llaves previas en prosa del LLM (ej. "Nota {importante}: {...}").
func extractJSONObject(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	// 1. Verificar primero bloques con cercas Markdown (```json ... ``` o ``` ... ```)
	searchFrom := 0
	for searchFrom < len(trimmed) {
		openRel := strings.Index(trimmed[searchFrom:], "```")
		if openRel == -1 {
			break
		}
		fenceStart := searchFrom + openRel + 3
		contentStart := fenceStart
		for contentStart < len(trimmed) && trimmed[contentStart] != '\n' && trimmed[contentStart] != '\r' && trimmed[contentStart] != '{' {
			contentStart++
		}
		if contentStart < len(trimmed) && (trimmed[contentStart] == '\n' || trimmed[contentStart] == '\r') {
			contentStart++
		}
		closeRel := strings.Index(trimmed[contentStart:], "```")
		if closeRel == -1 {
			break
		}
		inner := strings.TrimSpace(trimmed[contentStart : contentStart+closeRel])
		if candidate := extractBalancedValidJSON(inner); candidate != "" {
			return candidate
		}
		searchFrom = contentStart + closeRel + 3
	}

	// 2. Sin cercas válidas (o cerca sin cerrar): limpiar marcadores y escanear cada candidato '{'
	cleaned := strings.ReplaceAll(trimmed, "```json", "")
	cleaned = strings.ReplaceAll(cleaned, "```JSON", "")
	cleaned = strings.ReplaceAll(cleaned, "```", "")
	cleaned = strings.TrimSpace(cleaned)

	return extractBalancedValidJSON(cleaned)
}

func extractBalancedValidJSON(text string) string {
	for start := 0; start < len(text); start++ {
		if text[start] != '{' {
			continue
		}

		depth := 0
		inString := false
		escaped := false
		for i := start; i < len(text); i++ {
			ch := text[i]
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' && inString {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = !inString
				continue
			}
			if inString {
				continue
			}
			if ch == '{' {
				depth++
			} else if ch == '}' {
				depth--
				if depth == 0 {
					candidate := text[start : i+1]
					if json.Valid([]byte(candidate)) {
						return candidate
					}
					break
				}
			}
		}
	}
	return ""
}

func sanitizeRAGSources(candidateSources []string, allowedSources []string) []string {
	allowedSet := make(map[string]bool, len(allowedSources))
	for _, s := range allowedSources {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			allowedSet[trimmed] = true
		}
	}

	seen := make(map[string]bool)
	result := make([]string, 0, len(candidateSources))
	for _, s := range candidateSources {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		if len(allowedSet) == 0 || allowedSet[trimmed] {
			seen[trimmed] = true
			result = append(result, trimmed)
		}
	}

	if len(result) == 0 {
		for _, s := range allowedSources {
			trimmed := strings.TrimSpace(s)
			if trimmed != "" && !seen[trimmed] {
				seen[trimmed] = true
				result = append(result, trimmed)
			}
		}
	}
	return result
}

type llmSessionPrescriptionDTO struct {
	CoachFeedback         string   `json:"coach_feedback"`
	NextRoutineSuggestion string   `json:"next_routine_suggestion"`
	VegetaPrecaution      string   `json:"vegeta_precaution"`
	ScientificRationale   string   `json:"scientific_rationale"`
	RecommendedAction     string   `json:"recommended_action"`
	Sources               []string `json:"sources"`
}

func parseSessionPrescriptionJSON(raw string, allowedSources []string) (string, models.SessionPrescription, bool) {
	jsonText := extractJSONObject(raw)
	if jsonText == "" {
		return "", models.SessionPrescription{}, false
	}

	var dto llmSessionPrescriptionDTO
	if err := json.Unmarshal([]byte(jsonText), &dto); err != nil {
		return "", models.SessionPrescription{}, false
	}

	feedback := strings.TrimSpace(dto.CoachFeedback)
	nextRoutine := strings.TrimSpace(dto.NextRoutineSuggestion)
	vegetaNote := strings.TrimSpace(dto.VegetaPrecaution)
	rationale := strings.TrimSpace(dto.ScientificRationale)
	action := strings.TrimSpace(dto.RecommendedAction)

	if nextRoutine == "" || vegetaNote == "" {
		return "", models.SessionPrescription{}, false
	}
	if feedback == "" {
		feedback = nextRoutine
	}

	rx := models.SessionPrescription{
		NextRoutineSuggestion: nextRoutine,
		VegetaPrecaution:      vegetaNote,
		ScientificRationale:   rationale,
		RecommendedAction:     action,
		RAGSources:            sanitizeRAGSources(dto.Sources, allowedSources),
	}
	return feedback, rx, true
}

type llmAskCoachDTO struct {
	Answer            string   `json:"answer"`
	RecommendedAction string   `json:"recommended_action"`
	PrecautionNote    string   `json:"precaution_note"`
	Sources           []string `json:"sources"`
}

func parseAskCoachJSON(raw string, allowedSources []string) (string, string, string, []string, bool) {
	jsonText := extractJSONObject(raw)
	if jsonText == "" {
		return "", "", "", nil, false
	}

	var dto llmAskCoachDTO
	if err := json.Unmarshal([]byte(jsonText), &dto); err != nil {
		return "", "", "", nil, false
	}

	answer := strings.TrimSpace(dto.Answer)
	if answer == "" {
		return "", "", "", nil, false
	}

	return answer,
		strings.TrimSpace(dto.RecommendedAction),
		strings.TrimSpace(dto.PrecautionNote),
		sanitizeRAGSources(dto.Sources, allowedSources),
		true
}

// BuildDeterministicSessionPrescription construye una prescripción técnica estructurada
// con voces diferenciadas de Goku y Vegeta, anclada exclusivamente en la cadencia, notas de alerta y fragmentos RAG.
func BuildDeterministicSessionPrescription(
	coachName string,
	totalVolume int,
	volumeDiff int,
	balanceStatus string,
	todayExercises []models.SessionExerciseDetail,
	cadence CadenceAnalysis,
	matches []models.ChunkMatch,
	hasPrevSession bool,
	notes string,
) (string, models.SessionPrescription) {
	hasPainAlert, affectedArea := DetectPainOrInjurySignal(notes)
	zoneLabel := affectedArea
	if zoneLabel == "" {
		zoneLabel = "la zona afectada"
	}

	sources := extractMatchSources(matches)
	if len(sources) == 0 {
		if hasPainAlert {
			sources = []string{"02_biomecanica_y_prevencion_lesiones.md", "03_fisiologia_recuperacion_y_nutricion.md"}
		} else {
			sources = []string{"01_hipertrofia_y_sobrecarga_progresiva.md", "02_biomecanica_y_prevencion_lesiones.md"}
		}
	}

	exNames := make([]string, 0, len(todayExercises))
	hasPull, hasPush, hasLegs, hasCore := false, false, false, false
	for _, ex := range todayExercises {
		exNames = append(exNames, fmt.Sprintf("%s (%dx%d)", ex.ExerciseName, ex.Sets, ex.Reps))
		lower := strings.ToLower(ex.ExerciseName + " " + ex.MuscleGroup)
		if strings.Contains(lower, "espalda") || strings.Contains(lower, "dominada") || strings.Contains(lower, "bíceps") {
			hasPull = true
		}
		if strings.Contains(lower, "pecho") || strings.Contains(lower, "tríceps") || strings.Contains(lower, "hombro") || strings.Contains(lower, "fondo") || strings.Contains(lower, "flexi") {
			hasPush = true
		}
		if strings.Contains(lower, "pierna") || strings.Contains(lower, "cuádriceps") || strings.Contains(lower, "sentadilla") {
			hasLegs = true
		}
		if strings.Contains(lower, "core") || strings.Contains(lower, "abdomen") || strings.Contains(lower, "elevaci") {
			hasCore = true
		}
	}
	todaySummary := strings.Join(exNames, ", ")
	if todaySummary == "" {
		todaySummary = fmt.Sprintf("%d repeticiones totales", totalVolume)
	}

	// Voz de Goku: Entusiasmo + próxima rutina según cadencia, balance y alertas de dolor/lesión
	var nextRoutine string
	if hasPainAlert {
		lowerArea := strings.ToLower(affectedArea)
		isLowerBodyPain := strings.Contains(lowerArea, "pierna") || strings.Contains(lowerArea, "rodilla") || strings.Contains(lowerArea, "tobillo")
		isUpperBodyPain := strings.Contains(lowerArea, "hombro") || strings.Contains(lowerArea, "codo") || strings.Contains(lowerArea, "muñeca") || strings.Contains(lowerArea, "pecho")
		switch {
		case isLowerBodyPain:
			nextRoutine = fmt.Sprintf(
				"¡Oye, escucha bien a Vegeta con tu molestia en %s! Hiciste lo correcto al detener la rutina hoy (%s). Para tu regreso el %s (en %d días, patrón '%s'), evita por completo Sentadillas y cualquier carga en %s; si estás sin dolor en reposo, trabaja únicamente tren superior controlado (Dominadas o Flexiones técnicas a RIR 3-4) o haz descarga activa.",
				zoneLabel, todaySummary, cadence.RecommendedReturnDate, cadence.RecommendedReturnDays, cadence.TrainingPattern, zoneLabel,
			)
		case isUpperBodyPain:
			nextRoutine = fmt.Sprintf(
				"¡Oye, cuidemos primero tu recuperación de %s! Qué bueno que paraste hoy (%s). Para el %s (en %d días, patrón '%s'), evita ejercicios de empuje o tirón que carguen %s y prioriza cadenas no afectadas como Sentadillas controladas y movilidad suave hasta estar 100%% libre de dolor.",
				zoneLabel, todaySummary, cadence.RecommendedReturnDate, cadence.RecommendedReturnDays, cadence.TrainingPattern, zoneLabel,
			)
		default:
			nextRoutine = fmt.Sprintf(
				"¡Oye, la seguridad es primero ante tu alerta en %s! Hiciste bien en frenar hoy (%s). Para tu retorno el %s (en %d días, patrón '%s'), evita agravar %s y realiza solo movilidad sin dolor o descarga activa al 40-50%% (RIR 4-5) en cadenas no afectadas.",
				zoneLabel, todaySummary, cadence.RecommendedReturnDate, cadence.RecommendedReturnDays, cadence.TrainingPattern, zoneLabel,
			)
		}
	} else {
		switch {
		case cadence.NeedsDeload:
			nextRoutine = fmt.Sprintf(
				"¡Hola, soy Goku! Hoy completaste %s (%d reps). Tu patrón es '%s', pero detectamos caída de volumen. Para tu regreso el %s (en %d días), te sugiero una sesión de descarga activa al 40-50%% de tus series habituales con RIR 4-5 para recargar tu ki al máximo.",
				todaySummary, totalVolume, cadence.TrainingPattern, cadence.RecommendedReturnDate, cadence.RecommendedReturnDays,
			)
		case hasPush && !hasPull:
			nextRoutine = fmt.Sprintf(
				"¡Increíble esfuerzo hoy con %s! Detecté tu patrón '%s', así que te espero el %s (en %d días) para equilibrar tu ki con una sesión enfocada en Tirón y Tren Inferior: Dominadas (3-4 series a RIR 2), Sentadillas controladas y Elevaciones de piernas.",
				todaySummary, cadence.TrainingPattern, cadence.RecommendedReturnDate, cadence.RecommendedReturnDays,
			)
		case hasPull && !hasPush:
			nextRoutine = fmt.Sprintf(
				"¡Genial trabajo de tirón hoy con %s! Según tu ritmo '%s', vuelve el %s (en %d días) para atacar Empuje y Core: Fondos en paralelas, Flexiones a 45° y Elevaciones de piernas manteniendo 1-2s de pausa isométrica.",
				todaySummary, cadence.TrainingPattern, cadence.RecommendedReturnDate, cadence.RecommendedReturnDays,
			)
		case !hasLegs || !hasCore:
			nextRoutine = fmt.Sprintf(
				"¡Qué gran sesión hoy (%s)! Manteniendo tu cadencia '%s', tu próximo entrenamiento ideal será el %s (en %d días) priorizando Sentadillas profundas y Elevaciones de piernas con excéntrica de 3 segundos para completar tu armadura Saiyajin.",
				todaySummary, cadence.TrainingPattern, cadence.RecommendedReturnDate, cadence.RecommendedReturnDays,
			)
		default:
			nextRoutine = fmt.Sprintf(
				"¡Oye, gran sesión integral con %s! Con tu patrón '%s', regresa el %s (en %d días) tras completar la supercompensación para buscar +1 repetición por serie o 3 segundos de fase excéntrica en Dominadas, Fondos y Sentadillas.",
				todaySummary, cadence.TrainingPattern, cadence.RecommendedReturnDate, cadence.RecommendedReturnDays,
			)
		}
	}

	// Voz de Vegeta: Biomecánica, prevención de lesiones y disciplina articular
	var precautionParts []string
	if hasPainAlert {
		precautionParts = append(precautionParts,
			fmt.Sprintf("alerta activa por dolor/interrupción en %s: DETÉN AHORA MISMO cualquier ejercicio sobre %s, reposa, hidrátate y evalúa si el dolor supera 3/10 (si persiste, consulta especialista)", zoneLabel, zoneLabel),
			fmt.Sprintf("en futuras sesiones omite o regresa la carga de %s y entrena solo cadenas no afectadas o descarga al 40-50%% (RIR 4-5) hasta entrenar sin dolor", zoneLabel),
		)
	}
	if hasPush {
		precautionParts = append(precautionParts, "en Fondos y Flexiones mantén los codos a 45° respecto al torso con depresión escapular para evitar epicondilitis y pinzamiento de hombro; respeta el ratio Empuje/Tirón 1:1")
	}
	if hasPull {
		precautionParts = append(precautionParts, "en Dominadas inicia con depresión y retracción escapular y cambia a agarre neutro si sientes tensión medial en el codo")
	}
	if hasLegs {
		precautionParts = append(precautionParts, "en Sentadillas alinea las rodillas sobre la punta de los pies sin colapso en valgo")
	}
	if hasCore {
		precautionParts = append(precautionParts, "en Elevaciones de piernas bloquea la zona lumbar L4-L5-S1 en hollow body sin balanceo")
	}
	if cadence.ConsecutiveSameGroupWarning {
		precautionParts = append(precautionParts, "entrenaste el mismo patrón en 24h; respeta 48h reales antes de repetir grupos musculares o destruirás tu tejido conectivo")
	}
	if cadence.NeedsDeload {
		precautionParts = append(precautionParts, "tu caída >=15% indica fatiga del SNC: reduce 40-50% de series hasta recuperar fuerza")
	}
	if len(precautionParts) == 0 {
		precautionParts = append(precautionParts, "realiza calentamiento articular CARs previo, controla 3s la fase excéntrica y detén el volumen si notas molestia tendinosa >3/10")
	}
	vegetaPrecaution := fmt.Sprintf("¡Escucha, insecto! %s.", capitalizeFirst(strings.Join(precautionParts, "; ")))

	// Fundamento científico y acción concreta extraídos limpiamente del RAG
	rationale := buildCleanRationaleFromMatches(matches, cadence)
	recommendedAction := buildCleanActionFromMatches(matches, cadence)
	if hasPainAlert {
		recommendedAction = fmt.Sprintf(
			"Acción inmediata: suspender carga en %s, reposar/hidratarse y evaluar molestia (>3/10 = descanso completo). Próximas sesiones (%s): omitir o regresar ejercicios de %s hasta desaparecer el dolor.",
			zoneLabel, cadence.RecommendedReturnDate, zoneLabel,
		)
	}

	var coachFeedback string
	if hasPainAlert {
		coachFeedback = fmt.Sprintf(
			"¡Detente de inmediato, insecto! Detecté tu alerta en notas (\"%s\") afectando %s tras %d reps (%+d vs la sesión previa). Ahora mismo suspende toda carga sobre %s, descansa e hidrátate; para las próximas sesiones (retorno condicional %s), omitiremos %s o aplicaremos regresión hasta recuperar movilidad sin dolor.",
			strings.TrimSpace(notes), zoneLabel, totalVolume, volumeDiff, zoneLabel, cadence.RecommendedReturnDate, zoneLabel,
		)
	} else if coachName == "Vegeta" {
		if volumeDiff < 0 {
			coachFeedback = fmt.Sprintf(
				"¡Atención, insecto! Hoy registraste %d reps (%+d vs la sesión anterior) con balance '%s'. Tu patrón actual es '%s'; corrige la fatiga y vuelve el %s sin excusas.",
				totalVolume, volumeDiff, balanceStatus, cadence.TrainingPattern, cadence.RecommendedReturnDate,
			)
		} else {
			coachFeedback = fmt.Sprintf(
				"¡Escucha bien! Sumaste %d reps con '%s'. No descuides tus cadenas antagonistas ni la recuperación (%s -> próximo turno %s).",
				totalVolume, balanceStatus, cadence.TrainingPattern, cadence.RecommendedReturnDate,
			)
		}
	} else {
		if !hasPrevSession {
			coachFeedback = fmt.Sprintf(
				"¡Hola, soy Goku! Primer check-in completado con %d repeticiones (%s). Tu patrón inicia como '%s' y nos vemos el %s para seguir subiendo tu ki.",
				totalVolume, balanceStatus, cadence.TrainingPattern, cadence.RecommendedReturnDate,
			)
		} else {
			coachFeedback = fmt.Sprintf(
				"¡Increíble trabajo! Hoy completaste %d reps (%+d vs la previa) en estado '%s'. Con tu cadencia '%s', te espero el %s con toda tu energía recuperada.",
				totalVolume, volumeDiff, balanceStatus, cadence.TrainingPattern, cadence.RecommendedReturnDate,
			)
		}
	}

	rx := models.SessionPrescription{
		TrainingPattern:       cadence.TrainingPattern,
		RecommendedReturnDays: cadence.RecommendedReturnDays,
		RecommendedReturnDate: cadence.RecommendedReturnDate,
		NextRoutineSuggestion: nextRoutine,
		VegetaPrecaution:      vegetaPrecaution,
		ScientificRationale:   rationale,
		RecommendedAction:     recommendedAction,
		RAGSources:            sources,
	}
	return coachFeedback, rx
}

// BuildDeterministicAskFallback genera una respuesta estructurada y anclada al RAG para AskCoachWithRAG
// cuando llama.cpp no está disponible o devuelve un formato inválido.
func BuildDeterministicAskFallback(
	question string,
	coachName string,
	cadence CadenceAnalysis,
	matches []models.ChunkMatch,
	recentPainNote string,
) *models.AskRAGResponse {
	qHasPain, qArea := DetectPainOrInjurySignal(question)
	rHasPain, rArea := DetectPainOrInjurySignal(recentPainNote)
	hasPainAlert := qHasPain || rHasPain
	affectedArea := qArea
	if affectedArea == "" {
		affectedArea = rArea
	}
	zoneLabel := affectedArea
	if zoneLabel == "" {
		zoneLabel = "la zona afectada"
	}

	sources := extractMatchSources(matches)
	if len(sources) == 0 {
		if hasPainAlert {
			sources = []string{"02_biomecanica_y_prevencion_lesiones.md", "03_fisiologia_recuperacion_y_nutricion.md"}
		} else {
			sources = []string{"01_hipertrofia_y_sobrecarga_progresiva.md"}
		}
	}

	rationale := buildCleanRationaleFromMatches(matches, cadence)
	action := buildCleanActionFromMatches(matches, cadence)
	if hasPainAlert {
		action = fmt.Sprintf("Suspender carga en %s si persiste dolor >3/10 y entrenar solo cadenas no afectadas o descarga activa hasta recuperar movilidad (%s).", zoneLabel, cadence.RecommendedReturnDate)
	}

	var precaution string
	if hasPainAlert {
		precaution = fmt.Sprintf(
			"¡Atención con %s, insecto! Ante el antecedente de dolor/interrupción, detén de inmediato cualquier ejercicio que agrave %s, descansa e hidrátate, y en próximas sesiones omite o regresa esa zona hasta entrenar sin molestias (>3/10 = reposo).",
			zoneLabel, zoneLabel,
		)
	} else if coachName == "Vegeta" || cadence.NeedsDeload || cadence.ConsecutiveSameGroupWarning {
		precaution = fmt.Sprintf(
			"¡No seas descuidado, insecto! Con patrón '%s' (retorno sugerido %s), prioriza control excéntrico de 3s, depresión escapular y detén la sobrecarga si aparece molestia articular >3/10.",
			cadence.TrainingPattern, cadence.RecommendedReturnDate,
		)
	} else {
		precaution = fmt.Sprintf(
			"Respeta tu ventana de supercompensación (%d días, regreso %s), calienta tus articulaciones antes de las series efectivas y mantén técnica estricta en RIR 1-3.",
			cadence.RecommendedReturnDays, cadence.RecommendedReturnDate,
		)
	}

	var answer string
	if coachName == "Vegeta" {
		if rHasPain && strings.TrimSpace(recentPainNote) != "" {
			answer = fmt.Sprintf(
				"¡Escucha con atención, insecto! Recuerdo perfectamente que interrumpiste una sesión reciente por molestias en %s (\"%s\"). Con tu patrón '%s', protege esa zona ahora y en las próximas sesiones: %s",
				zoneLabel, strings.TrimSpace(recentPainNote), cadence.TrainingPattern, rationale,
			)
		} else {
			answer = fmt.Sprintf(
				"¡Escucha con atención, insecto! Sobre tu consulta (\"%s\") y considerando tu patrón '%s': %s",
				question, cadence.TrainingPattern, rationale,
			)
		}
	} else {
		answer = fmt.Sprintf(
			"¡Qué buena pregunta! Analizando tu historial con patrón '%s' (próxima sesión sugerida: %s), los manuales de Capsule Corp indican: %s",
			cadence.TrainingPattern, cadence.RecommendedReturnDate, rationale,
		)
	}

	return &models.AskRAGResponse{
		Answer:            answer,
		CoachName:         coachName,
		Sources:           sources,
		DetectedPattern:   cadence.TrainingPattern,
		RecommendedAction: action,
		PrecautionNote:    precaution,
	}
}

func extractMatchSources(matches []models.ChunkMatch) []string {
	seen := make(map[string]bool)
	sources := make([]string, 0, len(matches))
	for _, m := range matches {
		name := strings.TrimSpace(m.DocName)
		if name != "" && !seen[name] {
			seen[name] = true
			sources = append(sources, name)
		}
	}
	return sources
}

func stripChunkHeader(content string) string {
	trimmed := strings.TrimSpace(content)
	if strings.HasPrefix(trimmed, "[") {
		if idx := strings.Index(trimmed, "]"); idx != -1 && idx+1 < len(trimmed) {
			return strings.TrimSpace(trimmed[idx+1:])
		}
	}
	return trimmed
}

func truncateAtWord(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	cut := s[:maxLen]
	if lastSpace := strings.LastIndex(cut, " "); lastSpace > maxLen/2 {
		cut = cut[:lastSpace]
	}
	return strings.TrimSpace(cut) + "..."
}

func buildCleanRationaleFromMatches(matches []models.ChunkMatch, cadence CadenceAnalysis) string {
	if len(matches) == 0 {
		return fmt.Sprintf("Supercompensación estándar de 48h adaptada a tu patrón '%s' (retorno en %d días, %s).",
			cadence.TrainingPattern, cadence.RecommendedReturnDays, cadence.RecommendedReturnDate)
	}
	parts := make([]string, 0, len(matches))
	limit := len(matches)
	if limit > 2 {
		limit = 2
	}
	for i := 0; i < limit; i++ {
		m := matches[i]
		excerpt := truncateAtWord(stripChunkHeader(m.Content), 180)
		label := m.DocName
		if m.SectionTitle != "" {
			label = fmt.Sprintf("%s > %s", m.DocName, m.SectionTitle)
		}
		parts = append(parts, fmt.Sprintf("[%s]: %s", label, excerpt))
	}
	return strings.Join(parts, " ")
}

func buildCleanActionFromMatches(matches []models.ChunkMatch, cadence CadenceAnalysis) string {
	if cadence.NeedsDeload {
		return fmt.Sprintf("Aplicar descarga activa (40-50%% del volumen a RIR 4-5) y reevaluar el %s (Ref: 04_periodizacion_y_descarga.md).", cadence.RecommendedReturnDate)
	}
	if cadence.PlateauDetected {
		return fmt.Sprintf("Romper meseta añadiendo pausa isométrica de 1-2s y excéntrica de 3s en tu próxima sesión del %s (Ref: 01_hipertrofia_y_sobrecarga_progresiva.md).", cadence.RecommendedReturnDate)
	}
	if len(matches) > 0 {
		ref := matches[0].DocName
		if matches[0].SectionTitle != "" {
			ref = fmt.Sprintf("%s — %s", matches[0].DocName, matches[0].SectionTitle)
		}
		return fmt.Sprintf("Mantener RIR 1-3 con técnica estricta y planificar la siguiente sesión para el %s (Ref: %s).", cadence.RecommendedReturnDate, ref)
	}
	return fmt.Sprintf("Mantener RIR 1-3 con control excéntrico de 3s y retornar el %s.", cadence.RecommendedReturnDate)
}

func capitalizeFirst(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError && size <= 1 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}
