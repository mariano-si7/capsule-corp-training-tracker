package rag

import (
	"strings"
)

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
