package tui

import (
	"fmt"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/yoru0/maidata/internal/catalog"
	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/config"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/library"
	"github.com/yoru0/maidata/internal/ops"
)

type screen int

const (
	screenMenu screen = iota
	screenForm
	screenConfirm
	screenLoading
	screenMode
	screenPicker
	screenOptions
	screenRunning
	screenBrowse
	screenError
)

type Model struct {
	cfg *config.Config

	screen  screen
	width   int
	height  int
	request int

	operation catalog.Operation
	pending   catalog.Request
	warning   string

	menu     list.Model
	browse   list.Model
	form     form
	files    []drive.File
	picker   picker
	options  picker
	run      runState
	client   *drive.Client
	err      error
	quitting bool
}

func NewModel(cfg *config.Config, operations []catalog.Operation) Model {
	items := make([]list.Item, len(operations))
	for i, operation := range operations {
		items[i] = menuItem{operation: operation}
	}
	return Model{
		cfg:    cfg,
		menu:   newList("maidata - "+cfg.ChartsDir, items),
		browse: newList("charts", nil),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m.quit()
		}
		return m.handleKey(msg)
	case tea.PasteMsg:
		if m.screen == screenForm {
			m.form = m.form.insert(msg.Content)
			return m, nil
		}
	case tea.WindowSizeMsg:
		return m.resize(msg), nil
	case runMsg:
		var cmd tea.Cmd
		m.run, cmd = m.run.apply(msg)
		if msg.done && m.quitting {
			return m, tea.Quit
		}
		if msg.done && m.operation.Next != nil {
			m.run.next = m.operation.Next(m.pending)
		}
		return m, cmd
	case loadedMsg:
		return m.showLoaded(msg)
	}
	return m.updateActiveList(msg)
}

func (m Model) View() tea.View {
	var content string
	switch m.screen {
	case screenMenu:
		content = m.menu.View()
	case screenForm:
		content = m.form.view()
	case screenConfirm:
		content = m.confirmView()
	case screenLoading:
		content = "Loading...\n\n" + helpStyle.Render("esc back")
	case screenMode:
		content = titleStyle.Render("Which versions?") + "\n\na  Auto: check every version for new songs\nm  Manual: pick the versions yourself\n\n" +
			helpStyle.Render("a auto · m manual · esc back")
	case screenPicker:
		content = m.picker.view()
	case screenOptions:
		content = m.options.view()
	case screenRunning:
		content = m.run.view()
	case screenBrowse:
		content = m.browse.View()
	case screenError:
		message := lipgloss.NewStyle().Width(m.width).Render("Error: " + m.err.Error())
		content = errorStyle.Render(message) + "\n\n" + helpStyle.Render("enter/esc back to menu")
	}

	view := tea.NewView(docStyle.Render(content))
	view.AltScreen = true
	return view
}

func newList(title string, items []list.Item) list.Model {
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = title
	l.DisableQuitKeybindings()
	return l
}

func (m Model) resize(msg tea.WindowSizeMsg) Model {
	w, h := docStyle.GetFrameSize()
	m.width, m.height = msg.Width-w, msg.Height-h
	m.menu.SetSize(m.width, m.height)
	m.browse.SetSize(m.width, m.height)
	m.picker = m.picker.resize(m.height)
	m.options = m.options.resize(m.height)
	m.run = m.run.resize(m.width, m.height)
	return m
}

func (m Model) quit() (tea.Model, tea.Cmd) {
	if m.screen != screenRunning || m.run.done || m.quitting {
		return m, tea.Quit
	}
	m.quitting = true
	m.run = m.run.stop()
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch m.screen {
	case screenMenu:
		return m.handleMenuKey(msg)
	case screenForm:
		next, submitted, canceled := m.form.handleKey(key)
		m.form = next
		if canceled {
			return m.backToMenu(), nil
		}
		if submitted {
			return m.submitForm()
		}
	case screenConfirm:
		switch key {
		case "y":
			return m.startSteps()
		case "n", "esc":
			return m.backToMenu(), nil
		}
	case screenMode:
		switch key {
		case "a":
			m.pending.Versions = m.files
			return m.askOptions(), nil
		case "m":
			m.picker = newVersionPicker(m.files, m.height)
			m.screen = screenPicker
		case "esc":
			return m.backToMenu(), nil
		}
	case screenPicker:
		next, confirmed, canceled := m.picker.handleKey(key)
		m.picker = next
		if canceled {
			return m.backToMenu(), nil
		}
		if confirmed {
			if m.operation.Input == catalog.InputVersions {
				m.pending.Versions = m.pickedFiles()
				return m.askOptions(), nil
			}
			m.pending.Packs = m.pickedFiles()
			return m.confirmOrStart()
		}
	case screenOptions:
		next, confirmed, canceled := m.options.handleKey(key)
		m.options = next
		if canceled {
			return m.backToMenu(), nil
		}
		if confirmed {
			m.pending.Options = catalog.AddOptions(m.options.selected())
			if m.pending.Options.NeedsLevel() {
				return m.askLevel(), nil
			}
			return m.confirmOrStart()
		}
	case screenRunning:
		return m.handleRunKey(msg)
	case screenBrowse:
		if key == "esc" && m.browse.FilterState() == list.Unfiltered {
			return m.backToMenu(), nil
		}
		return m.updateActiveList(msg)
	case screenLoading, screenError:
		if key == "esc" || (key == "enter" && m.screen == screenError) {
			return m.backToMenu(), nil
		}
	}
	return m, nil
}

func (m Model) handleMenuKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.menu.FilterState() != list.Filtering {
		switch msg.String() {
		case "enter":
			if item, ok := m.menu.SelectedItem().(menuItem); ok {
				return m.startOperation(item.operation)
			}
			return m, nil
		case "q":
			return m, tea.Quit
		}
	}
	return m.updateActiveList(msg)
}

func (m Model) handleRunKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.run.done && (key == "enter" || key == "esc") {
		return m.backToMenu(), nil
	}
	if m.run.done && key == "y" && len(m.run.next) > 0 {
		m.operation.Next = nil
		return m.runSteps(m.run.next)
	}
	if key == "esc" {
		m.run = m.run.stop()
		return m, nil
	}
	var cmd tea.Cmd
	m.run.log, cmd = m.run.log.Update(msg)
	return m, cmd
}

func (m Model) backToMenu() Model {
	m.screen = screenMenu
	m.request++
	return m
}

func (m Model) startOperation(operation catalog.Operation) (tea.Model, tea.Cmd) {
	m.operation = operation
	m.pending = catalog.Request{ChartsDir: m.cfg.ChartsDir, Plan: &ops.AddPlan{}}
	if operation.Browse {
		m.screen = screenLoading
		m.request++
		return m, scanLibrary(m.request, m.cfg.ChartsDir)
	}
	switch operation.Input {
	case catalog.InputLevel:
		return m.askLevel(), nil
	case catalog.InputFolder, catalog.InputVersions:
		client, err := drive.NewClient(m.cfg.DriveAPIKey, "")
		if err != nil {
			return m.showError(err), nil
		}
		m.client = client
		m.form = form{kind: formFolder, prompt: "Google Drive folder link or ID", value: m.cfg.DriveFolderID}
		m.screen = screenForm
		return m, nil
	}
	return m.confirmOrStart()
}

func (m Model) askLevel() Model {
	m.form = form{kind: formLevel, prompt: "Lowest level to keep, for example 14 or 13+", value: m.cfg.MinLevel}
	m.screen = screenForm
	return m
}

func (m Model) askOptions() Model {
	m.options = newOptionPicker(m.height)
	m.screen = screenOptions
	return m
}

func (m Model) pickedFiles() []drive.File {
	var files []drive.File
	for _, i := range m.picker.selected() {
		files = append(files, m.files[i])
	}
	return files
}

func (m Model) submitForm() (tea.Model, tea.Cmd) {
	if m.form.kind == formFolder {
		folderID := drive.FolderID(m.form.value)
		if folderID == "" {
			m.form.problem = "Enter a folder link or ID."
			return m, nil
		}
		m.pending.Client = m.client
		m.screen = screenLoading
		m.request++
		if m.operation.Input == catalog.InputVersions {
			return m, listVersions(m.request, m.client, folderID)
		}
		return m, listPacks(m.request, m.client, folderID)
	}

	minimum, err := chart.ParseLevel(m.form.value)
	if err != nil {
		m.form.problem = "Enter a level from 1 to 15, with or without a plus."
		return m, nil
	}
	m.pending.Minimum = minimum
	m.pending.Options.Minimum = minimum
	return m.confirmOrStart()
}

func (m Model) confirmOrStart() (tea.Model, tea.Cmd) {
	if warning, needed := m.operation.Confirmation(m.pending); needed {
		m.warning = warning
		m.screen = screenConfirm
		return m, nil
	}
	return m.startSteps()
}

func (m Model) startSteps() (tea.Model, tea.Cmd) {
	return m.runSteps(m.operation.Steps(m.pending))
}

func (m Model) runSteps(steps []ops.Step) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.run, cmd = startRun(steps, m.width, m.height)
	m.screen = screenRunning
	return m, cmd
}

func (m Model) showLoaded(msg loadedMsg) (tea.Model, tea.Cmd) {
	if m.screen != screenLoading || msg.request != m.request {
		return m, nil
	}
	if msg.err != nil {
		return m.showError(msg.err), nil
	}
	if m.operation.Browse {
		return m.showSongs(msg.songs)
	}
	m.files = msg.files
	if m.operation.Input == catalog.InputVersions {
		m.screen = screenMode
		return m, nil
	}
	m.picker = newPackPicker(msg.files, m.height)
	m.screen = screenPicker
	return m, nil
}

func (m Model) showSongs(songs []library.Song) (tea.Model, tea.Cmd) {
	items := make([]list.Item, len(songs))
	for i, song := range songs {
		items[i] = browseItem{title: song.Rel, description: song.Dir}
	}
	m.browse = newList(fmt.Sprintf("charts - %d songs", len(songs)), items)
	m.browse.SetSize(m.width, m.height)
	m.screen = screenBrowse
	return m, nil
}

func (m Model) showError(err error) Model {
	m.err = err
	m.screen = screenError
	return m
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

func (m Model) confirmView() string {
	body := lipgloss.NewStyle().Width(m.width).Render(m.warning + "\n\nFolder: " + m.cfg.ChartsDir)
	return titleStyle.Render("Are you sure?") + "\n\n" + body + "\n\n" + helpStyle.Render("y continue · n/esc back")
}
