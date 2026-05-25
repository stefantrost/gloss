package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/stefantrost/gloss/internal/annotation"
	"github.com/stefantrost/gloss/internal/fileio"
	"github.com/stefantrost/gloss/internal/highlight"
)

// Mode represents the current editor mode.
type Mode int

const (
	ModeNormal Mode = iota
	ModeVisual
	ModeInput
	ModeEdit
)

// Model is the bubbletea model.
type Model struct {
	file         *fileio.File
	cursor       int
	scrollOffset int
	winHeight    int
	winWidth     int
	mode         Mode
	selStart     int
	selEnd       int
	input        textinput.Model
	dirty        bool
	statusMsg    string
	helpVisible  bool
	col          int // column within current line, used by x
	// ZZ needs two Z presses
	lastKey string
	// ]a / [a need a + ] or [ before a
	pendingAnnotJump rune
}

var (
	lineNumStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#555555")).Width(5).Align(lipgloss.Right)
	selectedStyle  = lipgloss.NewStyle().Background(lipgloss.Color("#2a4a6b"))
	helpStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2).BorderForeground(lipgloss.Color("#4D96FF"))
	inputBoxStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1).BorderForeground(lipgloss.Color("#FF9F43"))
	annotatedStyle = lipgloss.NewStyle().Background(lipgloss.Color("#2d1f00"))
)

// New constructs a fresh Model from a loaded file.
func New(f *fileio.File) Model {
	ti := textinput.New()
	ti.Placeholder = "annotation text…"
	ti.CharLimit = 0
	return Model{
		file:  f,
		input: ti,
		mode:  ModeNormal,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.winHeight = msg.Height
		m.winWidth = msg.Width
		return m, nil

	case tea.KeyMsg:
		m.statusMsg = "" // clear on any key
		switch m.mode {
		case ModeNormal:
			return m.updateNormal(msg)
		case ModeVisual:
			return m.updateVisual(msg)
		case ModeInput:
			return m.updateInput(msg)
		case ModeEdit:
			return m.updateEdit(msg)
		}
	}
	return m, nil
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case matchKey(msg, keys.Down):
		m.moveCursor(1)
		m.lastKey = ""
	case matchKey(msg, keys.Up):
		m.moveCursor(-1)
		m.lastKey = ""
	case matchKey(msg, keys.PageDown):
		m.moveCursor(m.winHeight / 2)
		m.lastKey = ""
	case matchKey(msg, keys.PageUp):
		m.moveCursor(-(m.winHeight / 2))
		m.lastKey = ""
	case matchKey(msg, keys.Top):
		m.cursor = 0
		m.clampScroll()
		m.lastKey = ""
	case matchKey(msg, keys.Bottom):
		m.cursor = len(m.file.Lines) - 1
		m.clampScroll()
		m.lastKey = ""
	case matchKey(msg, keys.Visual):
		m.mode = ModeVisual
		m.selStart = m.cursor
		m.selEnd = m.cursor
		m.lastKey = ""
	case matchKey(msg, keys.Annotate):
		m.selStart = m.cursor
		m.selEnd = m.cursor
		m.startInput()
		m.lastKey = ""
	case matchKey(msg, keys.Save):
		if err := fileio.Write(m.file); err != nil {
			m.statusMsg = "save error: " + err.Error()
		} else {
			m.dirty = false
			m.statusMsg = "saved"
		}
		m.lastKey = ""
	case matchKey(msg, keys.Quit):
		if m.dirty {
			m.statusMsg = "unsaved changes — w to save, Q to force quit"
		} else {
			return m, tea.Quit
		}
		m.lastKey = ""
	case matchKey(msg, keys.ForceQuit):
		return m, tea.Quit
	case matchKey(msg, keys.SaveQuit):
		if m.lastKey == "Z" {
			if err := fileio.Write(m.file); err != nil {
				m.statusMsg = "save error: " + err.Error()
			} else {
				return m, tea.Quit
			}
			m.lastKey = ""
		} else {
			m.lastKey = "Z"
		}
	case matchKey(msg, keys.Help):
		m.helpVisible = !m.helpVisible
		m.lastKey = ""
	case matchKey(msg, keys.NextAnnot):
		if m.lastKey == "]" {
			m.jumpAnnotation(1)
			m.lastKey = ""
		} else {
			m.lastKey = "]"
		}
	case matchKey(msg, keys.PrevAnnot):
		if m.lastKey == "[" {
			m.jumpAnnotation(-1)
			m.lastKey = ""
		} else {
			m.lastKey = "["
		}

	case matchKey(msg, keys.InsertBefore):
		m.input.SetValue(m.file.Lines[m.cursor])
		m.input.SetCursor(0)
		m.mode = ModeEdit
		m.lastKey = ""
		return m, m.input.Focus()

	case matchKey(msg, keys.InsertAfter):
		// 'a' also completes ]a / [a annotation jumps
		if m.lastKey == "]" {
			m.jumpAnnotation(1)
			m.lastKey = ""
		} else if m.lastKey == "[" {
			m.jumpAnnotation(-1)
			m.lastKey = ""
		} else {
			m.input.SetValue(m.file.Lines[m.cursor])
			m.input.CursorEnd()
			m.mode = ModeEdit
			m.lastKey = ""
			return m, m.input.Focus()
		}

	case matchKey(msg, keys.OpenBelow):
		newLines := make([]string, 0, len(m.file.Lines)+1)
		newLines = append(newLines, m.file.Lines[:m.cursor+1]...)
		newLines = append(newLines, "")
		newLines = append(newLines, m.file.Lines[m.cursor+1:]...)
		m.file.Lines = newLines
		m.cursor++
		m.dirty = true
		m.clampScroll()
		m.input.SetValue("")
		m.input.SetCursor(0)
		m.mode = ModeEdit
		m.lastKey = ""
		return m, m.input.Focus()

	case matchKey(msg, keys.OpenAbove):
		newLines := make([]string, 0, len(m.file.Lines)+1)
		newLines = append(newLines, m.file.Lines[:m.cursor]...)
		newLines = append(newLines, "")
		newLines = append(newLines, m.file.Lines[m.cursor:]...)
		m.file.Lines = newLines
		m.dirty = true
		m.clampScroll()
		m.input.SetValue("")
		m.input.SetCursor(0)
		m.mode = ModeEdit
		m.lastKey = ""
		return m, m.input.Focus()

	case matchKey(msg, keys.DeleteChar):
		line := []rune(m.file.Lines[m.cursor])
		if len(line) > 0 {
			col := m.col
			if col >= len(line) {
				col = len(line) - 1
			}
			m.file.Lines[m.cursor] = string(append(line[:col], line[col+1:]...))
			m.dirty = true
			if newLen := len([]rune(m.file.Lines[m.cursor])); newLen > 0 && m.col >= newLen {
				m.col = newLen - 1
			}
		}
		m.lastKey = ""

	case matchKey(msg, keys.DeleteLine):
		if m.lastKey == "d" {
			if annotation.IsStartMarker(m.file.Lines[m.cursor]) || annotation.IsEndMarker(m.file.Lines[m.cursor]) {
				m.statusMsg = "cannot delete annotation marker"
			} else if len(m.file.Lines) == 1 {
				m.file.Lines[0] = ""
				m.dirty = true
			} else {
				m.file.Lines = append(m.file.Lines[:m.cursor], m.file.Lines[m.cursor+1:]...)
				if m.cursor >= len(m.file.Lines) {
					m.cursor = len(m.file.Lines) - 1
				}
				m.dirty = true
			}
			m.lastKey = ""
		} else {
			m.lastKey = "d"
		}

	case matchKey(msg, keys.ChangeLine):
		if m.lastKey == "c" {
			if annotation.IsStartMarker(m.file.Lines[m.cursor]) || annotation.IsEndMarker(m.file.Lines[m.cursor]) {
				m.statusMsg = "cannot change annotation marker"
				m.lastKey = ""
			} else {
				m.file.Lines[m.cursor] = ""
				m.dirty = true
				m.input.SetValue("")
				m.input.SetCursor(0)
				m.mode = ModeEdit
				m.lastKey = ""
				return m, m.input.Focus()
			}
		} else {
			m.lastKey = "c"
		}

	default:
		m.lastKey = ""
	}
	return m, nil
}

func (m Model) updateVisual(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case matchKey(msg, keys.Down):
		m.moveCursor(1)
		m.selEnd = m.cursor
	case matchKey(msg, keys.Up):
		m.moveCursor(-1)
		m.selEnd = m.cursor
	case matchKey(msg, keys.Cancel):
		m.mode = ModeNormal
	case matchKey(msg, keys.Annotate):
		lo, hi := selBounds(m.selStart, m.selEnd)
		m.selStart = lo
		m.selEnd = hi
		m.startInput()
	}
	return m, nil
}

func (m Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case matchKey(msg, keys.Confirm):
		text := strings.TrimSpace(m.input.Value())
		if text == "" {
			m.mode = ModeNormal
			m.input.Reset()
			return m, nil
		}
		lo, hi := selBounds(m.selStart, m.selEnd)
		m.file.Lines = annotation.Insert(m.file.Lines, lo, hi, text)
		// adjust cursor: two lines inserted before/after region
		m.cursor = hi + 2 // land on ANNOTATION_END line
		m.dirty = true
		m.mode = ModeNormal
		m.input.Reset()
		m.clampScroll()
	case matchKey(msg, keys.Cancel):
		m.mode = ModeNormal
		m.input.Reset()
	default:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) updateEdit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case matchKey(msg, keys.Cancel):
		m.file.Lines[m.cursor] = m.input.Value()
		m.dirty = true
		m.input.Reset()
		m.mode = ModeNormal
		return m, nil
	case matchKey(msg, keys.Confirm):
		col := m.input.Position()
		full := []rune(m.input.Value())
		before := string(full[:col])
		after := string(full[col:])

		m.file.Lines[m.cursor] = before
		newLines := make([]string, 0, len(m.file.Lines)+1)
		newLines = append(newLines, m.file.Lines[:m.cursor+1]...)
		newLines = append(newLines, after)
		newLines = append(newLines, m.file.Lines[m.cursor+1:]...)
		m.file.Lines = newLines
		m.cursor++
		m.dirty = true
		m.clampScroll()

		m.input.SetValue(after)
		m.input.SetCursor(0)
		return m, m.input.Focus()
	default:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
}

func (m Model) View() string {
	if m.winHeight == 0 {
		return ""
	}

	if m.helpVisible {
		return m.renderHelp()
	}

	statusHeight := 1
	inputHeight := 0
	if m.mode == ModeInput {
		inputHeight = 3
	}
	// ModeEdit renders inline; no extra height needed
	viewportHeight := m.winHeight - statusHeight - inputHeight

	// annotations set for background coloring
	annotSet := buildAnnotSet(m.file.Lines)

	var sb strings.Builder
	for i := 0; i < viewportHeight; i++ {
		lineIdx := m.scrollOffset + i
		if lineIdx >= len(m.file.Lines) {
			sb.WriteString("\n")
			continue
		}
		lineNum := lineNumStyle.Render(fmt.Sprintf("%d", lineIdx+1))

		cursorIndicator := "  "
		if lineIdx == m.cursor {
			cursorIndicator = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD93D")).Bold(true).Render("▶ ")
		}

		if m.mode == ModeEdit && lineIdx == m.cursor {
			sb.WriteString(lineNum + " " + cursorIndicator + m.input.View() + "\n")
			continue
		}

		raw := m.file.Lines[lineIdx]
		rendered := highlight.Line(raw)

		// selection background
		lo, hi := selBounds(m.selStart, m.selEnd)
		inSel := m.mode == ModeVisual && lineIdx >= lo && lineIdx <= hi
		inAnnot := annotSet[lineIdx]

		var lineContent string
		if inSel {
			lineContent = selectedStyle.Render(rendered)
		} else if inAnnot {
			lineContent = annotatedStyle.Render(rendered)
		} else {
			lineContent = rendered
		}

		sb.WriteString(lineNum + " " + cursorIndicator + lineContent + "\n")
	}

	status := renderStatusBar(&m, m.winWidth)
	sb.WriteString(status)

	if m.mode == ModeInput {
		sb.WriteString("\n")
		prompt := inputBoxStyle.Width(m.winWidth - 4).Render(
			lipgloss.NewStyle().Foreground(lipgloss.Color("#FF9F43")).Render("Annotation: ") + m.input.View(),
		)
		sb.WriteString(prompt)
	}

	return sb.String()
}

// --- helpers ---

func (m *Model) moveCursor(delta int) {
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.file.Lines) {
		m.cursor = len(m.file.Lines) - 1
	}
	m.clampScroll()
}

func (m *Model) clampScroll() {
	if m.winHeight == 0 {
		return
	}
	viewH := m.winHeight - 1
	if m.cursor < m.scrollOffset {
		m.scrollOffset = m.cursor
	}
	if m.cursor >= m.scrollOffset+viewH {
		m.scrollOffset = m.cursor - viewH + 1
	}
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
}

func (m *Model) startInput() {
	m.mode = ModeInput
	m.input.Focus()
}

func (m *Model) jumpAnnotation(dir int) {
	annotations := annotation.Parse(m.file.Lines)
	if len(annotations) == 0 {
		m.statusMsg = "no annotations"
		return
	}
	if dir > 0 {
		for _, a := range annotations {
			if a.StartLine > m.cursor {
				m.cursor = a.StartLine
				m.clampScroll()
				return
			}
		}
		m.statusMsg = "no next annotation"
	} else {
		for i := len(annotations) - 1; i >= 0; i-- {
			a := annotations[i]
			if a.StartLine < m.cursor {
				m.cursor = a.StartLine
				m.clampScroll()
				return
			}
		}
		m.statusMsg = "no previous annotation"
	}
}

func (m Model) renderHelp() string {
	help := `
  GLOSS — keybindings

  NORMAL MODE
    j / k / ↑ / ↓   move cursor
    ctrl+d / ctrl+u  page down / page up
    g                jump to top
    G                jump to bottom
    i                insert at start of line
    a                insert at end of line
    o / O            open new line below / above
    x                delete character
    dd               delete line
    cc               change line (clear + insert)
    v                enter visual mode
    ctrl+a           annotate current line
    ]a / [a          next / previous annotation
    w                save file
    q                quit (warns if unsaved)
    Q                force quit
    ZZ               save and quit
    ?                toggle this help

  VISUAL MODE
    j / k            extend selection
    ctrl+a           annotate selection
    Esc              cancel, back to normal

  INSERT MODE
    type             edit line
    Enter            split line at cursor
    Esc              commit edit, return to normal

  ANNOTATE MODE
    type             enter annotation text
    Enter            confirm
    Esc              cancel
`
	return helpStyle.Render(help)
}

// matchKey checks if a KeyMsg matches a binding.
func matchKey(msg tea.KeyMsg, b interface{ Keys() []string }) bool {
	k := msg.String()
	for _, bound := range b.Keys() {
		if k == bound {
			return true
		}
	}
	return false
}

// selBounds returns (lo, hi) regardless of selection direction.
func selBounds(a, b int) (int, int) {
	if a <= b {
		return a, b
	}
	return b, a
}

// buildAnnotSet returns a set of line indices that are between any
// ANNOTATION_START and ANNOTATION_END pair (inclusive), for background coloring.
func buildAnnotSet(lines []string) map[int]bool {
	set := map[int]bool{}
	annotations := annotation.Parse(lines)
	for _, a := range annotations {
		for i := a.StartLine; i <= a.EndLine; i++ {
			set[i] = true
		}
	}
	return set
}
