package tui

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/yoru0/maidata/internal/config"
)

type screen int

const (
	screenMenu screen = iota
	screenForm
	screenPicker
	screenRunning
	screenBrowse
	screenError
)

// Model is the root Bubble Tea model.
type Model struct {
	cfg *config.Config

	screen screen
	action action

	menu   list.Model
	browse list.Model
}

// NewModel builds the root model for the given configuration.
func NewModel(cfg *config.Config) Model {
	items := menuItems()
	listItems := make([]list.Item, len(items))
	for i, it := range items {
		listItems[i] = it
	}

	menu := list.New(listItems, list.NewDefaultDelegate(), 0, 0)
	menu.Title = "maidata - " + cfg.ChartsDir

	browse := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	browse.Title = "charts"

	return Model{cfg: cfg, menu: menu, browse: browse}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		return m.handleKey(msg)
	case tea.WindowSizeMsg:
		w, h := docStyle.GetFrameSize()
		m.menu.SetSize(msg.Width-w, msg.Height-h)
		m.browse.SetSize(msg.Width-w, msg.Height-h)
		return m, nil
	}

	return m, nil
}

func (m Model) View() tea.View {
	var content string
	switch m.screen {
	case screenMenu:
		content = m.menu.View()
	case screenBrowse:
		content = m.browse.View()
	}

	view := tea.NewView(docStyle.Render(content))
	view.AltScreen = true
	return view
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch m.screen {
	case screenMenu:
		if m.menu.FilterState() != list.Filtering {
			switch key {
			case "enter":
				// TODO: handle menu selection
			case "q":
				return m, tea.Quit
			}
		}
		return m.updateActiveList(msg)
	}

	return m, nil
}

func (m Model) updateActiveList(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m.screen {
	case screenMenu:
		m.menu, cmd = m.menu.Update(msg)
	case screenBrowse:
		m.browse, cmd = m.browse.Update(msg)
	}
	return m, cmd
}
