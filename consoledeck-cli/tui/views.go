package tui

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	if m.view == editView {
		return m.viewEdit()
	}
	return m.viewList()
}

func (m Model) viewList() string {
	s := titleStyle.Render("ConsoleDeck") + "\n\n"

	for i := 0; i < 9; i++ {
		key := fmt.Sprintf("BUTTON_%d", i+1)
		btn := m.config[key]

		cursor := "  "
		style := normalStyle
		if i == m.cursor {
			cursor = "› "
			style = selectedStyle
		}

		typeStr := strings.ToUpper(btn.Type)
		line := fmt.Sprintf("%s%d  %s  %s",
			cursor, i+1,
			typeStyle.Render(fmt.Sprintf("%-4s", typeStr)),
			truncate(btn.Value, 40),
		)
		s += style.Render(line) + "\n"
	}

	help := "↑/↓ move  enter edit  t test  q quit"
	if m.status != "" {
		help = m.status + "  •  " + help
	}
	s += "\n" + dimStyle.Render(help)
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
