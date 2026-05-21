package picker

import (
	"fmt"
	"path/filepath"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FileSelected is emitted when the user picks a file.
type FileSelected struct{ Path string }

// item implements list.Item for a file path.
type item struct{ path string }

func (i item) Title() string       { return filepath.Base(i.path) }
func (i item) Description() string { return filepath.Dir(i.path) }
func (i item) FilterValue() string { return i.path }

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF9F43")).
			Padding(0, 1)

	docStyle = lipgloss.NewStyle().Margin(1, 2)
)

// Model is the file picker bubbletea model.
type Model struct {
	list   list.Model
	chosen string
	width  int
	height int
}

// New creates a picker from a list of relative file paths.
func New(files []string) Model {
	items := make([]list.Item, len(files))
	for i, f := range files {
		items[i] = item{path: f}
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(lipgloss.Color("#FF9F43")).
		BorderLeftForeground(lipgloss.Color("#FF9F43"))
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(lipgloss.Color("#cc7a2a")).
		BorderLeftForeground(lipgloss.Color("#FF9F43"))

	l := list.New(items, delegate, 0, 0)
	l.Title = "gloss — choose a file"
	l.Styles.Title = titleStyle
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)

	return Model{list: l}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)

	case tea.KeyMsg:
		// Don't intercept these when filtering is active
		if m.list.SettingFilter() {
			break
		}
		switch msg.String() {
		case "enter":
			if i, ok := m.list.SelectedItem().(item); ok {
				m.chosen = i.path
				return m, func() tea.Msg { return FileSelected{Path: i.path} }
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.width == 0 {
		return "loading…"
	}
	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#555555")).
		Render(fmt.Sprintf("  %d files", len(m.list.Items())))
	return docStyle.Render(m.list.View()) + "\n" + footer
}
