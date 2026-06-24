package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

type Model struct {
	cursor  int
	choices []string
}

func InitialModel() Model {
	return Model{
		choices: []string{
			"Filter songs (delete folder by min lv)",
			"Strip diff slots (drop slot below lv)",
			"Remove demo seek",
			"Add constants (from zetaraku)",
			"Validate maidata",
			"Browse / list",
		},
	}
}

func (model Model) Init() tea.Cmd {
	return nil
}

func (model Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.KeyPressMsg:
		switch message.String() {
		case "q", "esc", "ctrl+c":
			return model, tea.Quit
		case "up", "k", "w":
			if model.cursor > 0 {
				model.cursor--
			}
		case "down", "j", "s":
			if model.cursor < len(model.choices)-1 {
				model.cursor++
			}
		case "enter":
			// TODO: Handle selection logic here
		}
	}

	return model, nil
}

func (model Model) View() tea.View {
	var stringBuilder strings.Builder

	stringBuilder.WriteString(TitleStyle.Render("Maidata"))
	stringBuilder.WriteString("\n\n")

	for index, choice := range model.choices {
		cursor := "  "
		row := choice
		if index == model.cursor {
			cursor = CursorStyle.Render("> ")
			row = CursorStyle.Render(choice)
		}
		stringBuilder.WriteString(cursor)
		stringBuilder.WriteString(row)
		stringBuilder.WriteString("\n")
	}

	stringBuilder.WriteString("\n")
	stringBuilder.WriteString(HelpStyle.Render("↑/↓: Navigate • Enter: Select • q: Quit"))

	view := tea.NewView(stringBuilder.String())

	return view
}
