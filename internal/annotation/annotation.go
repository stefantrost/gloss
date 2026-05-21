package annotation

import "strings"

const (
	startMarker = "<!-- ANNOTATION_START -->"
	endPrefix   = "<!-- ANNOTATION_END:"
	endSuffix   = "-->"
)

// Annotation represents a parsed annotation in the file.
type Annotation struct {
	StartLine int // 0-indexed line of ANNOTATION_START
	EndLine   int // 0-indexed line of ANNOTATION_END
	Text      string
}

// Parse scans lines and returns all matched annotation pairs.
// Unpaired markers are ignored.
func Parse(lines []string) []Annotation {
	var annotations []Annotation
	startStack := []int{}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == startMarker {
			startStack = append(startStack, i)
		} else if strings.HasPrefix(trimmed, endPrefix) && strings.HasSuffix(trimmed, endSuffix) {
			if len(startStack) == 0 {
				continue
			}
			startIdx := startStack[len(startStack)-1]
			startStack = startStack[:len(startStack)-1]

			// Extract text between "<!-- ANNOTATION_END:" and "-->"
			inner := strings.TrimPrefix(trimmed, endPrefix)
			inner = strings.TrimSuffix(inner, endSuffix)
			inner = strings.TrimSpace(inner)
			// strip leading colon if present
			inner = strings.TrimPrefix(inner, ":")
			inner = strings.TrimSpace(inner)

			annotations = append(annotations, Annotation{
				StartLine: startIdx,
				EndLine:   i,
				Text:      inner,
			})
		}
	}
	return annotations
}

// Insert inserts an annotation around lines[start:end+1] (0-indexed, inclusive).
// Returns new lines slice.
func Insert(lines []string, start, end int, text string) []string {
	startTag := startMarker
	endTag := endPrefix + " " + text + " " + endSuffix

	result := make([]string, 0, len(lines)+2)
	result = append(result, lines[:start]...)
	result = append(result, startTag)
	result = append(result, lines[start:end+1]...)
	result = append(result, endTag)
	result = append(result, lines[end+1:]...)
	return result
}

// IsStartMarker reports whether a line is an ANNOTATION_START.
func IsStartMarker(line string) bool {
	return strings.TrimSpace(line) == startMarker
}

// IsEndMarker reports whether a line is an ANNOTATION_END.
func IsEndMarker(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, endPrefix) && strings.HasSuffix(t, endSuffix)
}
