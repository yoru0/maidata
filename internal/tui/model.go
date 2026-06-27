package tui

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

type Model struct {
	list list.Model
}

func InitialModel() Model {
	items := []list.Item{
		item{title: "Filter songs", description: "delete folder by min lv"},
		item{title: "Strip diff slots", description: "drop slot below lv"},
		item{title: "Remove demo seek", description: ""},
		item{title: "Add constants", description: "from zetaraku"},
		item{title: "Unzip folder", description: "unzip .adx files"},
		item{title: "Convert to .adx", description: "convert folder to .adx"},
		item{title: "Delete .mp4", description: "delete .mp4 files in folder"},
		item{title: "Validate maidata", description: ""},
		item{title: "Browse / list", description: ""},
	}

	model := Model{list: list.New(items, list.NewDefaultDelegate(), 0, 0)}
	model.list.Title = "maidata"

	return model
}

func (model Model) Init() tea.Cmd {
	return nil
}

func (model Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.KeyPressMsg:
		if message.String() == "ctrl+c" {
			return model, tea.Quit
		}
	case tea.WindowSizeMsg:
		width, height := DocStyle.GetFrameSize()
		model.list.SetSize(message.Width-width, message.Height-height)
	}

	var cmd tea.Cmd
	model.list, cmd = model.list.Update(message)

	return model, cmd
}

func (model Model) View() tea.View {
	view := tea.NewView(DocStyle.Render(model.list.View()))
	view.AltScreen = true

	return view
}
