package highlight

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	styleH1         = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF6B6B"))
	styleH2         = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD93D"))
	styleH3         = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#6BCB77"))
	styleH4plus     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#4D96FF"))
	styleCodeFence  = lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")).Background(lipgloss.Color("#1a1a1a"))
	styleListBullet = lipgloss.NewStyle().Foreground(lipgloss.Color("#AAAAAA"))
	styleAnnotStart = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF9F43")).Background(lipgloss.Color("#2d1f00"))
	styleAnnotEnd   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF9F43")).Background(lipgloss.Color("#2d1f00"))
	stylePlain      = lipgloss.NewStyle()
)

// Line returns a syntax-highlighted version of a raw markdown line.
// It does not add line numbers — the caller handles that.
func Line(line string) string {
	trimmed := strings.TrimSpace(line)

	// Annotation markers
	if trimmed == "<!-- ANNOTATION_START -->" {
		return styleAnnotStart.Render(line)
	}
	if strings.HasPrefix(trimmed, "<!-- ANNOTATION_END:") && strings.HasSuffix(trimmed, "-->") {
		return styleAnnotEnd.Render(line)
	}

	// Headings
	if strings.HasPrefix(line, "#### ") || strings.HasPrefix(line, "##### ") || strings.HasPrefix(line, "###### ") {
		return styleH4plus.Render(line)
	}
	if strings.HasPrefix(line, "### ") {
		return styleH3.Render(line)
	}
	if strings.HasPrefix(line, "## ") {
		return styleH2.Render(line)
	}
	if strings.HasPrefix(line, "# ") {
		return styleH1.Render(line)
	}

	// Code fences
	if strings.HasPrefix(trimmed, "```") {
		return styleCodeFence.Render(line)
	}

	// List items (-, *, +, numbered)
	if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ ") {
		return styleListBullet.Render(line)
	}

	return stylePlain.Render(line)
}
