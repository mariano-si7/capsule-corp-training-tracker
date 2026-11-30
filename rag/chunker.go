package rag

import (
	"strings"
)

// SemanticChunk representa un fragmento Markdown enriquecido con metadatos de sección, categoría y ejercicios.
type SemanticChunk struct {
	DocName      string
	Category     string
	SectionTitle string
	ExerciseTags []string
	Content      string
}

// ChunkText divide un texto largo en fragmentos (chunks) respetando un tamaño máximo
// en palabras y un solapamiento (overlap) para mantener la coherencia contextual entre cortes.
func ChunkText(text string, maxWords int, overlapWords int) []string {
	if maxWords <= 0 {
		maxWords = 180
	}
	if overlapWords < 0 || overlapWords >= maxWords {
		overlapWords = 30
	}

	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}

	if len(words) <= maxWords {
		return []string{strings.Join(words, " ")}
	}

	var chunks []string
	step := maxWords - overlapWords

	for i := 0; i < len(words); i += step {
		end := i + maxWords
		if end > len(words) {
			end = len(words)
		}

		chunk := strings.Join(words[i:end], " ")
		chunks = append(chunks, chunk)

		if end == len(words) {
			break
		}
	}

	return chunks
}

// ChunkMarkdownDocument divide un archivo Markdown respetando su jerarquía de títulos (# y ##),
// inyectando contexto de documento/sección y extrayendo categoría y etiquetas de ejercicios para Qdrant.
func ChunkMarkdownDocument(docName string, content string) []SemanticChunk {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	category := inferCategory(docName)

	docTitle := docName
	currentSection := "Introducción"
	var sectionBuf strings.Builder
	var chunks []SemanticChunk

	flushSection := func() {
		body := strings.TrimSpace(sectionBuf.String())
		if body == "" {
			sectionBuf.Reset()
			return
		}

		prefix := "[" + docName + " | " + docTitle + " > " + currentSection + "] "
		subChunks := ChunkText(body, 150, 25)
		for _, sub := range subChunks {
			fullText := prefix + sub
			chunks = append(chunks, SemanticChunk{
				DocName:      docName,
				Category:     category,
				SectionTitle: currentSection,
				ExerciseTags: extractExerciseTags(currentSection + " " + sub),
				Content:      fullText,
			})
		}
		sectionBuf.Reset()
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			flushSection()
			docTitle = strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
			currentSection = "Visión General"
			continue
		}
		if strings.HasPrefix(trimmed, "## ") {
			flushSection()
			currentSection = strings.TrimSpace(strings.TrimPrefix(trimmed, "## "))
			continue
		}
		sectionBuf.WriteString(line)
		sectionBuf.WriteString("\n")
	}
	flushSection()

	// Respaldo si el archivo no tuviera encabezados estándar
	if len(chunks) == 0 && strings.TrimSpace(content) != "" {
		for _, sub := range ChunkText(content, 150, 25) {
			chunks = append(chunks, SemanticChunk{
				DocName:      docName,
				Category:     category,
				SectionTitle: "General",
				ExerciseTags: extractExerciseTags(sub),
				Content:      "[" + docName + "] " + sub,
			})
		}
	}

	return chunks
}

func inferCategory(docName string) string {
	lower := strings.ToLower(docName)
	switch {
	case strings.Contains(lower, "hipertrofia") || strings.Contains(lower, "sobrecarga"):
		return "hipertrofia"
	case strings.Contains(lower, "biomecanica") || strings.Contains(lower, "lesiones"):
		return "biomecanica_lesiones"
	case strings.Contains(lower, "recuperacion") || strings.Contains(lower, "nutricion"):
		return "recuperacion_nutricion"
	case strings.Contains(lower, "periodizacion") || strings.Contains(lower, "descarga"):
		return "periodizacion"
	case strings.Contains(lower, "progresiones"):
		return "progresiones"
	case strings.Contains(lower, "doctrina") || strings.Contains(lower, "saiyajin") || strings.Contains(lower, "gravedad"):
		return "doctrina_saiyajin"
	default:
		return "general"
	}
}

func extractExerciseTags(text string) []string {
	lower := strings.ToLower(text)
	var tags []string

	if strings.Contains(lower, "dominada") || strings.Contains(lower, "pull-up") || strings.Contains(lower, "espalda") || strings.Contains(lower, "dorsal") {
		tags = append(tags, "dominadas")
	}
	if strings.Contains(lower, "fondo") || strings.Contains(lower, "dip") || strings.Contains(lower, "paralela") {
		tags = append(tags, "fondos")
	}
	if strings.Contains(lower, "flexi") || strings.Contains(lower, "push-up") || strings.Contains(lower, "pectoral") {
		tags = append(tags, "flexiones")
	}
	if strings.Contains(lower, "sentadilla") || strings.Contains(lower, "squat") || strings.Contains(lower, "cuádriceps") || strings.Contains(lower, "pierna") {
		tags = append(tags, "sentadillas")
	}
	if strings.Contains(lower, "elevaci") || strings.Contains(lower, "leg raise") || strings.Contains(lower, "abdom") || strings.Contains(lower, "core") {
		tags = append(tags, "elevaciones_piernas")
	}
	if len(tags) == 0 {
		tags = append(tags, "global")
	}

	return tags
}
