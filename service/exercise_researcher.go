package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
)

// ExerciseResearchResult contiene los datos del ejercicio investigado en la web.
type ExerciseResearchResult struct {
	Name        string `json:"name"`
	MuscleGroup string `json:"muscle_group"`
	Source      string `json:"source"`
	Snippet     string `json:"snippet,omitempty"`
}

// ResearchExerciseInvestigator orquesta la investigación web y clasificación biomecánica de un ejercicio.
type ExerciseResearchInvestigator struct {
	httpClient *http.Client
	aiEndpoint string
}

// NewExerciseResearchInvestigator inicializa el investigador con timeouts seguros.
func NewExerciseResearchInvestigator(aiEndpoint string, client *http.Client) *ExerciseResearchInvestigator {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &ExerciseResearchInvestigator{
		httpClient: client,
		aiEndpoint: aiEndpoint,
	}
}

// FormatExerciseName normaliza el nombre con mayúsculas iniciales saiyajin.
func FormatExerciseName(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	words := strings.Fields(raw)
	for i, w := range words {
		lower := strings.ToLower(w)
		if i > 0 && (lower == "de" || lower == "en" || lower == "con" || lower == "para" || lower == "y" || lower == "a" || lower == "al" || lower == "el" || lower == "la") {
			words[i] = lower
			continue
		}
		runes := []rune(lower)
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
			words[i] = string(runes)
		}
	}
	return strings.Join(words, " ")
}

// ResearchExercise investiga en la web (Wikipedia/DuckDuckGo) y clasifica biomecánicamente el ejercicio.
func (e *ExerciseResearchInvestigator) ResearchExercise(ctx context.Context, rawName string) (*ExerciseResearchResult, error) {
	name := strings.TrimSpace(rawName)
	if name == "" {
		return nil, fmt.Errorf("el nombre del ejercicio no puede estar vacío")
	}

	formattedName := FormatExerciseName(name)
	webSnippet, webSource := e.queryWeb(ctx, name)

	// 1. Si hay IA disponible, intentamos consultar al modelo con el contexto recuperado
	if e.aiEndpoint != "" {
		if aiGroup := e.classifyWithAI(ctx, formattedName, webSnippet); aiGroup != "" {
			return &ExerciseResearchResult{
				Name:        formattedName,
				MuscleGroup: aiGroup,
				Source:      "Investigación Web + IA Capsule Corp",
				Snippet:     webSnippet,
			}, nil
		}
	}

	// 2. Motor de reglas biomecánicas profundo (analiza nombre + snippet web)
	muscleGroup := ClassifyMuscleGroup(formattedName + " " + webSnippet)

	sourceLabel := "Análisis Biomecánico Capsule Corp"
	if webSource != "" {
		sourceLabel = "Investigación Web (" + webSource + ") & Biomecánica"
	}

	return &ExerciseResearchResult{
		Name:        formattedName,
		MuscleGroup: muscleGroup,
		Source:      sourceLabel,
		Snippet:     webSnippet,
	}, nil
}

// queryWeb consulta Wikipedia en español y DuckDuckGo para obtener contexto técnico del ejercicio.
func (e *ExerciseResearchInvestigator) queryWeb(ctx context.Context, query string) (snippet string, source string) {
	// 1. Intentar Wikipedia API en español
	wikiURL := fmt.Sprintf("https://es.wikipedia.org/w/api.php?action=query&list=search&srsearch=%s+ejercicio&format=json&utf8=1", url.QueryEscape(query))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wikiURL, nil)
	if err == nil {
		req.Header.Set("User-Agent", "CapsuleCorpTrainingTracker/1.0")
		if resp, err := e.httpClient.Do(req); err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var data struct {
					Query struct {
						Search []struct {
							Title   string `json:"title"`
							Snippet string `json:"snippet"`
						} `json:"search"`
					} `json:"query"`
				}
				if json.NewDecoder(resp.Body).Decode(&data) == nil && len(data.Query.Search) > 0 {
					cleanSnippet := stripHTMLTags(data.Query.Search[0].Snippet)
					if cleanSnippet != "" {
						return cleanSnippet, "Wikipedia"
					}
				}
			}
		}
	}

	// 2. Intentar DuckDuckGo Instant Answer API
	ddgURL := fmt.Sprintf("https://api.duckduckgo.com/?q=%s+exercise+muscles&format=json&no_html=1&skip_disambig=1", url.QueryEscape(query))
	reqDDG, err := http.NewRequestWithContext(ctx, http.MethodGet, ddgURL, nil)
	if err == nil {
		reqDDG.Header.Set("User-Agent", "CapsuleCorpTrainingTracker/1.0")
		if resp, err := e.httpClient.Do(reqDDG); err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var ddgData struct {
					AbstractText string `json:"AbstractText"`
					Heading      string `json:"Heading"`
				}
				if json.NewDecoder(resp.Body).Decode(&ddgData) == nil && ddgData.AbstractText != "" {
					return ddgData.AbstractText, "DuckDuckGo"
				}
			}
		}
	}

	return "", ""
}

// stripHTMLTags remueve etiquetas HTML como <span class="searchmatch"> devueltas por APIs web.
func stripHTMLTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// classifyWithAI consulta el endpoint de inferencia local con timeout corto.
func (e *ExerciseResearchInvestigator) classifyWithAI(ctx context.Context, name, snippet string) string {
	type Message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}

	prompt := fmt.Sprintf(`Eres un fisioterapeuta y entrenador biomecánico experto de Capsule Corp.
Clasifica el ejercicio '%s' en su grupo muscular principal exacto.
Contexto recuperado de la web: %s

Responde ÚNICAMENTE con una de estas categorías exactas (sin explicaciones adicionales ni puntos):
- Hombros / Deltoides
- Pecho / Pectorales
- Espalda / Dorsales
- Piernas / Cuádriceps
- Piernas / Isquiosurales y Glúteos
- Brazos / Bíceps
- Brazos / Tríceps
- Core / Abdominales
- Calistenia / Acondicionamiento General`, name, snippet)

	payload := struct {
		Model       string    `json:"model"`
		Messages    []Message `json:"messages"`
		Temperature float64   `json:"temperature"`
		MaxTokens   int       `json:"max_tokens"`
	}{
		Model: getLlamaModelAlias(),
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.1,
		MaxTokens:   30,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return ""
	}

	subCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(subCtx, http.MethodPost, e.aiEndpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return ""
	}
	req.Header.Set("Content-Type", "application/json")
	applyLlamaAuthHeader(req)

	resp, err := e.httpClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return ""
	}
	defer resp.Body.Close()

	var aiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	body, _ := io.ReadAll(resp.Body)
	if json.Unmarshal(body, &aiResp) == nil && len(aiResp.Choices) > 0 {
		ans := strings.TrimSpace(aiResp.Choices[0].Message.Content)
		for _, valid := range []string{
			"Hombros / Deltoides",
			"Pecho / Pectorales",
			"Espalda / Dorsales",
			"Piernas / Cuádriceps",
			"Piernas / Isquiosurales y Glúteos",
			"Brazos / Bíceps",
			"Brazos / Tríceps",
			"Core / Abdominales",
			"Calistenia / Acondicionamiento General",
		} {
			if strings.EqualFold(ans, valid) || strings.Contains(strings.ToLower(ans), strings.ToLower(valid)) {
				return valid
			}
		}
	}

	return ""
}

// ClassifyMuscleGroup clasifica exhaustivamente cualquier ejercicio físico en su grupo muscular correspondiente.
func ClassifyMuscleGroup(text string) string {
	lower := strings.ToLower(text)

	// 1. Hombros / Deltoides
	shoulderKeywords := []string{
		"pike", "militar", "overhead", "handstand", "pino", "deltoid", "elevaciones laterales",
		"lateral raise", "front raise", "elevacion frontal", "face pull", "vuelo", "arnold press",
		"push press", "hombro", "deltoides", "shoulder", "trapecio", "shrug", "encogimiento",
	}
	for _, kw := range shoulderKeywords {
		if strings.Contains(lower, kw) {
			return "Hombros / Deltoides"
		}
	}

	// 2. Bíceps
	bicepKeywords := []string{
		"curl de bíceps", "curl de biceps", "bicep", "bíceps", "curl martillo", "hammer curl",
		"curl concentrado", "curl predicador", "chin up", "chin-up", "curl con mancuerna", "curl en barra",
	}
	for _, kw := range bicepKeywords {
		if strings.Contains(lower, kw) {
			return "Brazos / Bíceps"
		}
	}

	// 3. Tríceps
	tricepKeywords := []string{
		"tricep", "tríceps", "fondos en banco", "bench dip", "copa de triceps", "patada de triceps",
		"extension de triceps", "skull crusher", "press frances", "fondos en paralelas", "dip", "dips",
	}
	for _, kw := range tricepKeywords {
		if strings.Contains(lower, kw) {
			// Si son fondos, verificamos si es tríceps o pecho
			if strings.Contains(lower, "fondo") || strings.Contains(lower, "dip") {
				return "Pecho & Tríceps (Empuje)"
			}
			return "Brazos / Tríceps"
		}
	}

	// 4. Pecho / Pectorales
	chestKeywords := []string{
		"flexion", "flexión", "push up", "push-up", "lagartija", "press banca", "bench press",
		"pecho", "chest", "apertura", "cruce de polea", "pec deck", "incline press", "decline press",
	}
	for _, kw := range chestKeywords {
		if strings.Contains(lower, kw) {
			return "Pecho / Pectorales"
		}
	}

	// 5. Espalda / Dorsales
	backKeywords := []string{
		"dominada", "pull up", "pull-up", "remo", "row", "jalon", "jalón", "lat pulldown",
		"dorsal", "espalda", "back", "australian", "muscle up", "t-bar", "pullover",
	}
	for _, kw := range backKeywords {
		if strings.Contains(lower, kw) {
			return "Espalda / Dorsales"
		}
	}

	// 6. Piernas / Isquiosurales y Glúteos
	hamstringKeywords := []string{
		"curl femoral", "isquio", "isquiosural", "peso muerto", "deadlift", "rdl", "rumano",
		"hip thrust", "puente de gluteo", "glute bridge", "nordic", "patada de gluteo",
		"gemelo", "pantorrilla", "calf raise", "elevacion de talon",
	}
	for _, kw := range hamstringKeywords {
		if strings.Contains(lower, kw) {
			return "Piernas / Isquiosurales y Glúteos"
		}
	}

	// 7. Piernas / Cuádriceps
	quadKeywords := []string{
		"sentadilla", "squat", "pistol", "bulgara", "bulgarian", "zancada", "lunge",
		"estocada", "prensa", "leg press", "extension de pierna", "leg extension",
		"cuadricep", "cuádriceps", "pierna", "sissy", "gemelos", "pantorrillas",
	}
	for _, kw := range quadKeywords {
		if strings.Contains(lower, kw) {
			return "Piernas / Cuádriceps"
		}
	}

	// 8. Core / Abdominales
	coreKeywords := []string{
		"plancha", "plank", "crunch", "elevacion de pierna", "leg raise", "hollow",
		"l-sit", "v-sit", "abdomin", "core", "rueda abdominal", "ab wheel", "dragon flag",
		"sit up", "sit-up", "russian twist", "giro ruso", "oblicuo", "mountain climber",
	}
	for _, kw := range coreKeywords {
		if strings.Contains(lower, kw) {
			return "Core / Abdominales"
		}
	}

	return "Calistenia / Acondicionamiento General"
}
