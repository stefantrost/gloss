package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	barStyle      = lipgloss.NewStyle().Background(lipgloss.Color("#333333")).Foreground(lipgloss.Color("#FFFFFF"))
	modeNormal    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#6BCB77")).Padding(0, 1)
	modeVisual    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD93D")).Padding(0, 1)
	modeInput     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF9F43")).Padding(0, 1)
	modeEdit      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#4D96FF")).Padding(0, 1)
	dirtyStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Bold(true)
	posStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#AAAAAA"))
	filenameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Bold(true)
)

func renderStatusBar(m *Model, width int) string {
	var modeStr string
	switch m.mode {
	case ModeNormal:
		modeStr = modeNormal.Render("NORMAL")
	case ModeVisual:
		modeStr = modeVisual.Render("VISUAL")
	case ModeInput:
		modeStr = modeInput.Render("ANNOTATE")
	case ModeEdit:
		modeStr = modeEdit.Render("INSERT")
	}

	dirty := ""
	if m.dirty {
		dirty = dirtyStyle.Render(" [+]")
	}

	filename := filenameStyle.Render(m.file.Path)
	pos := posStyle.Render(fmt.Sprintf("  %d/%d", m.cursor+1, len(m.file.Lines)))

	msg := ""
	if m.statusMsg != "" {
		msg = "  " + m.statusMsg
	}

	left := modeStr + "  " + filename + dirty + msg
	right := pos + "  "

	// Pad to full width
	leftLen := lipgloss.Width(left)
	rightLen := lipgloss.Width(right)
	pad := width - leftLen - rightLen
	if pad < 0 {
		pad = 0
	}

	bar := left + strings.Repeat(" ", pad) + right
	return barStyle.Width(width).Render(bar)
}
