package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/yoru0/maidata/internal/config"
	"github.com/yoru0/maidata/internal/drive"
)

func newTestModel(t *testing.T) Model {
	t.Helper()
	m := NewModel(&config.Config{ChartsDir: t.TempDir(), MinLevel: "14"})
	return send(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
}

func send(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, cmd := m.Update(msg)
	return settle(t, next.(Model), cmd)
}

func settle(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for cmd != nil {
		if time.Now().After(deadline) {
			t.Fatal("model did not settle")
		}
		msg := cmd()
		if _, quit := msg.(tea.QuitMsg); quit || msg == nil {
			return m
		}
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(Model)
	}
	return m
}

func press(t *testing.T, m Model, keys ...string) Model {
	t.Helper()
	for _, key := range keys {
		m = send(t, m, keyMsg(key))
	}
	return m
}

func keyMsg(key string) tea.KeyPressMsg {
	codes := map[string]rune{
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "backspace": tea.KeyBackspace,
		"up": tea.KeyUp, "down": tea.KeyDown,
	}
	if code, ok := codes[key]; ok {
		return tea.KeyPressMsg{Code: code}
	}
	if key == "space" {
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	return tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
}

func choose(t *testing.T, m Model, a action) Model {
	t.Helper()
	for i, item := range menuItems() {
		if item.action == a {
			m.menu.Select(i)
			return press(t, m, "enter")
		}
	}
	t.Fatalf("action %d is not on the menu", a)
	return m
}

func addSong(t *testing.T, m Model, name, content string) string {
	t.Helper()
	dir := filepath.Join(m.cfg.ChartsDir, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "maidata.txt"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func expectScreen(t *testing.T, m Model, want screen) {
	t.Helper()
	if m.screen != want {
		t.Fatalf("screen = %d, want %d\n%s", m.screen, want, m.View().Content)
	}
}

func expectText(t *testing.T, m Model, want string) {
	t.Helper()
	if content := m.View().Content; !strings.Contains(content, want) {
		t.Errorf("screen does not contain %q:\n%s", want, content)
	}
}

func TestFilterFlowAsksBeforeDeleting(t *testing.T) {
	m := newTestModel(t)
	low := addSong(t, m, "low", "&title=A\n&lv_4=13\n")

	m = choose(t, m, actionFilter)
	expectScreen(t, m, screenForm)
	m = press(t, m, "enter")
	expectScreen(t, m, screenConfirm)
	expectText(t, m, "below 14")
	m = press(t, m, "n")
	expectScreen(t, m, screenMenu)
	if _, err := os.Stat(low); err != nil {
		t.Fatal("song was deleted without confirmation")
	}

	m = choose(t, m, actionFilter)
	m = press(t, m, "enter", "y")
	expectScreen(t, m, screenRunning)
	expectText(t, m, "Finished")
	expectText(t, m, "processed 1, changed 1, errors 0")
	if _, err := os.Stat(low); !os.IsNotExist(err) {
		t.Error("song should be deleted after confirmation")
	}
	expectScreen(t, press(t, m, "enter"), screenMenu)
}

func TestLevelFormRejectsBadInput(t *testing.T) {
	m := choose(t, newTestModel(t), actionStrip)
	m = press(t, m, "backspace", "backspace", "x", "enter")
	expectScreen(t, m, screenForm)
	expectText(t, m, "Enter a level")
	m = press(t, m, "backspace", "1", "3", "+", "enter")
	expectScreen(t, m, screenConfirm)
	expectText(t, m, "13+")
}

func TestEveryMenuItemOpensAScreen(t *testing.T) {
	for _, item := range menuItems() {
		t.Run(item.title, func(t *testing.T) {
			if item.action == actionConstants {
				if len(stepsFor(item.action, "", newTestModel(t).minimum)) != 1 {
					t.Error("add constants has no step")
				}
				return
			}
			if m := choose(t, newTestModel(t), item.action); m.screen == screenMenu {
				t.Error("nothing happened")
			}
		})
	}
}

func TestValidateErrorsCanBeScrolled(t *testing.T) {
	m := newTestModel(t)
	for i := range 60 {
		addSong(t, m, fmt.Sprintf("song %02d", i), "&title=A\n&lv_7=宴\n")
	}
	m = choose(t, m, actionValidate)
	expectText(t, m, "errors 60")
	for range 100 {
		m = press(t, m, "up")
	}
	expectText(t, m, "song 00")
}

func TestDriveNeedsKey(t *testing.T) {
	m := choose(t, newTestModel(t), actionDownload)
	expectScreen(t, m, screenError)
	expectText(t, m, "GDRIVE_API_KEY")
	expectScreen(t, press(t, m, "esc"), screenMenu)
}

func TestDriveFormAcceptsPaste(t *testing.T) {
	m := newTestModel(t)
	m.cfg.DriveAPIKey = "test-key"
	m = choose(t, m, actionDownload)
	expectScreen(t, m, screenForm)
	m = send(t, m, tea.PasteMsg{Content: "abc123\r\n"})
	if m.form.value != "abc123" {
		t.Errorf("form value = %q, want abc123", m.form.value)
	}
}

func TestLoadedPacks(t *testing.T) {
	m := newTestModel(t)
	m.action = actionDownload
	m.screen = screenLoading
	m.request = 2

	stale := send(t, m, loadedMsg{request: 1, err: errors.New("old")})
	expectScreen(t, stale, screenLoading)
	failed := send(t, m, loadedMsg{request: 2, err: errors.New("offline")})
	expectScreen(t, failed, screenError)
	expectText(t, failed, "offline")

	m = send(t, m, loadedMsg{request: 2, packs: []drive.File{{Name: "a.adx"}, {Name: "b.adx"}}})
	expectScreen(t, m, screenPicker)
	m = press(t, m, "enter")
	expectScreen(t, m, screenPicker)
	m = press(t, m, "down", "space")
	if got := m.picker.selected(); len(got) != 1 || got[0].Name != "b.adx" {
		t.Errorf("selected = %v, want b.adx", got)
	}
	m = press(t, m, "a")
	if got := m.picker.selected(); len(got) != 2 {
		t.Errorf("selected = %v, want both", got)
	}
}

func TestPickerScrollsWithCursor(t *testing.T) {
	p := newPicker(make([]drive.File, 30), 10)
	for range 29 {
		p, _, _ = p.handleKey("down")
	}
	if p.cursor != 29 || p.offset != 24 {
		t.Errorf("cursor = %d, offset = %d, want 29 and 24", p.cursor, p.offset)
	}
}

func TestOnlyArchives(t *testing.T) {
	got := onlyArchives([]drive.File{{Name: "a.adx"}, {Name: "folder"}, {Name: "b.zip"}})
	if len(got) != 2 {
		t.Errorf("onlyArchives = %v, want 2 files", got)
	}
}

func TestBrowse(t *testing.T) {
	m := newTestModel(t)
	addSong(t, m, "Song A", "&title=A\n")
	m = choose(t, m, actionBrowse)
	expectScreen(t, m, screenBrowse)
	expectText(t, m, "Song A")
	expectScreen(t, press(t, m, "esc"), screenMenu)
}

func TestMenuFilterNarrowsItems(t *testing.T) {
	next, _ := newTestModel(t).Update(keyMsg("/"))
	next, cmd := next.(Model).Update(keyMsg("v"))
	m := next.(Model)
	if batch, ok := cmd().(tea.BatchMsg); ok {
		for _, c := range batch {
			if c == nil {
				continue
			}
			next, _ = m.Update(c())
			m = next.(Model)
		}
	}
	if got := len(m.menu.VisibleItems()); got == len(menuItems()) {
		t.Errorf("filter left all %d items visible", got)
	}
}

func TestQuitWaitsForRunningWork(t *testing.T) {
	m := newTestModel(t)
	next, _ := m.startAction(actionValidate)
	m = next.(Model)
	ctrlC := tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}

	next, cmd := m.Update(ctrlC)
	m = next.(Model)
	if cmd != nil || !m.quitting {
		t.Fatal("the first ctrl+c should cancel the run and wait")
	}
	expectText(t, m, "Canceling")
	if _, cmd = m.Update(runMsg{done: true}); cmd == nil {
		t.Error("the program should quit once the run stops")
	}
	if _, cmd = m.Update(ctrlC); cmd == nil {
		t.Error("the second ctrl+c should quit at once")
	}
}
