package tui

import (
	"fmt"
	"os/exec"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/pkg/browser"

	"deck/config"
)

type view int

const (
	listView view = iota
	editView
)

var types = []string{"link", "exe", "none"}

type Model struct {
	config    config.Config
	cursor    int
	view      view
	editType  int             // 0=link, 1=exe, 2=none
	textInput textinput.Model // For URL/path input
	status    string          // Status message
}

func NewModel(cfg config.Config) Model {
	ti := textinput.New()
	ti.Placeholder = "Enter value..."
	ti.CharLimit = 256
	ti.Width = 50

	return Model{
		config:    cfg,
		cursor:    0,
		view:      listView,
		textInput: ti,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.view {
		case listView:
			return m.updateList(msg)
		case editView:
			return m.updateEdit(msg)
		}
	}
	return m, nil
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		// Move up one row (subtract 3)
		if m.cursor >= 3 {
			m.cursor -= 3
		}
	case "down", "j":
		// Move down one row (add 3)
		if m.cursor <= 5 {
			m.cursor += 3
		}
	case "left", "h":
		// Move left in row
		if m.cursor%3 != 0 {
			m.cursor--
		}
	case "right", "l":
		// Move right in row
		if m.cursor%3 != 2 {
			m.cursor++
		}
	case "enter":
		m.view = editView
		btn := m.config[fmt.Sprintf("BUTTON_%d", m.cursor+1)]
		m.textInput.SetValue(btn.Value)
		m.textInput.Focus()
		m.editType = typeIndex(btn.Type)
		m.status = ""
	case "t":
		m.testAction()
	}
	return m, nil
}

func (m Model) updateEdit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.view = listView
		m.textInput.Blur()
	case "enter":
		key := fmt.Sprintf("BUTTON_%d", m.cursor+1)
		val := ""
		if m.editType != 2 { // not "none"
			val = m.textInput.Value()
		}
		m.config[key] = config.Button{Type: types[m.editType], Value: val}
		if err := config.Save(m.config); err != nil {
			m.status = "Error saving!"
		} else {
			m.status = "Saved!"
		}
		m.view = listView
		m.textInput.Blur()
	case "tab":
		m.editType = (m.editType + 1) % 3
	default:
		// Forward to text input if not "none" type
		if m.editType != 2 {
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m *Model) testAction() {
	key := fmt.Sprintf("BUTTON_%d", m.cursor+1)
	btn := m.config[key]

	switch btn.Type {
	case "link":
		if btn.Value != "" {
			browser.OpenURL(btn.Value)
			m.status = "Opened in browser"
		}
	case "exe":
		if btn.Value != "" {
			exec.Command(btn.Value).Start()
			m.status = "Launched"
		}
	default:
		m.status = "No action configured"
	}
}

func typeIndex(t string) int {
	for i, v := range types {
		if v == t {
			return i
		}
	}
	return 2 // default to "none"
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max-3] + "..."
	}
	if s == "" {
		return "-"
	}
	return s
}
