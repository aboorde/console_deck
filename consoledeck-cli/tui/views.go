package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.view == editView {
		return m.viewEdit()
	}
	return m.viewList()
}

func (m Model) viewList() string {
	s := titleStyle.Render("ConsoleDeck") + "\n\n"

	// Build 3x3 grid
	var rows []string
	for row := 0; row < 3; row++ {
		var buttons []string
		for col := 0; col < 3; col++ {
			i := row*3 + col
			key := fmt.Sprintf("BUTTON_%d", i+1)
			btn := m.config[key]

			// Button content
			typeStr := strings.ToUpper(btn.Type)
			if typeStr == "" {
				typeStr = "NONE"
			}
			content := fmt.Sprintf("%d\n%s\n%s",
				i+1,
				typeStyle.Render(typeStr),
				truncate(btn.Value, 18),
			)

			// Apply style based on selection
			style := buttonStyle
			if i == m.cursor {
				style = selectedButtonStyle
			}
			buttons = append(buttons, style.Render(content))
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, buttons...))
	}

	s += lipgloss.JoinVertical(lipgloss.Left, rows...)

	help := "\n\n←/→/↑/↓ move  enter edit  t test  q quit"
	if m.status != "" {
		help = "\n\n" + m.status + "  •  " + "←/→/↑/↓ move  enter edit  t test  q quit"
	}
	s += dimStyle.Render(help)
	return boxStyle.Render(s)
}

func (m Model) viewEdit() string {
	s := titleStyle.Render(fmt.Sprintf("Configure Button %d", m.cursor+1)) + "\n\n"

	// Type selector
	s += "Type: "
	for i, t := range types {
		label := strings.ToUpper(t)
		if i == m.editType {
			s += selectedStyle.Render("› "+label) + "  "
		} else {
			s += dimStyle.Render("  "+label) + "  "
		}
	}
	s += "\n\n"

	// Value input (hidden for "none" type)
	if m.editType != 2 {
		label := "URL: "
		if m.editType == 1 {
			label = "Path: "
		}
		s += label + m.textInput.View() + "\n"
	}

	s += "\n" + dimStyle.Render("tab cycle type  enter save  esc cancel")
	return boxStyle.Render(s)
}
