package tui

import (
	"archive/zip"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/yoru0/maidata/internal/catalog"
	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/config"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/ops"
)

func TestMain(m *testing.M) {
	http.DefaultTransport = loopbackOnly{next: http.DefaultTransport}
	os.Exit(m.Run())
}

func TestMenuContents(t *testing.T) {
	want := [][2]string{
		{"Download and extract maidata", "download .adx packs from google drive and unpack them"},
		{"Clean maidata", "filter songs, delete .mp4, remove demo seek, strip slots, add constants"},
		{"Download maidata", "download .adx packs from google drive"},
		{"Extract maidata", "unpack .adx/.zip archives in the charts folder"},
		{"Convert to .adx", "pack each version folder into charts/output"},
		{"Filter songs", "delete song folders below a minimum level"},
		{"Delete .mp4", "remove background-video files"},
		{"Remove demo seek", "strip &demo_seek / &demo_len preview markers"},
		{"Strip diff slots", "drop difficulty slots below a minimum level"},
		{"Add constants", "prefix &artist with internal level constants from zetaraku"},
		{"Validate maidata", "check every maidata.txt parses and is well-formed"},
		{"Browse / list", "view the songs in the library"},
	}
	var got [][2]string
	for _, listItem := range newTestModel(t).menu.Items() {
		item := listItem.(menuItem)
		got = append(got, [2]string{item.Title(), item.Description()})
	}
	if !slices.Equal(got, want) {
		t.Errorf("menu = %q\nwant %q", got, want)
	}
}

func TestDeletingOperationsWaitForConfirmation(t *testing.T) {
	tests := []struct {
		title      string
		needsLevel bool
		warning    string
	}{
		{"Clean maidata", true, "This deletes songs, difficulty slots below 14, and all .mp4 files, then edits the remaining songs. You cannot undo it here."},
		{"Filter songs", true, "This deletes every song whose highest level is below 14. You cannot undo it here."},
		{"Strip diff slots", true, "This deletes every difficulty slot below 14. You cannot undo it here."},
		{"Delete .mp4", false, "This deletes every .mp4 file. You cannot undo it here."},
	}
	for _, tt := range tests {
		for _, refusal := range []string{"n", "esc"} {
			t.Run(tt.title+" "+refusal, func(t *testing.T) {
				m := newTestModel(t)
				content := "&title=A\n&demo_seek=1\n&lv_3=10\n&lv_4=13\n"
				dir := addSong(t, m, "song", content)
				video := filepath.Join(dir, "track.mp4")
				if err := os.WriteFile(video, []byte("video"), 0o644); err != nil {
					t.Fatal(err)
				}

				m = chooseTitle(t, m, tt.title)
				if tt.needsLevel {
					expectScreen(t, m, screenForm)
					m = press(t, m, "enter")
				}
				expectScreen(t, m, screenConfirm)
				expectWrappedText(t, m, tt.warning)
				m = press(t, m, "x", "enter")
				expectScreen(t, m, screenConfirm)
				expectScreen(t, press(t, m, refusal), screenMenu)

				got, err := os.ReadFile(filepath.Join(dir, "maidata.txt"))
				if err != nil || string(got) != content {
					t.Errorf("chart = %q, %v, want it unchanged", got, err)
				}
				if _, err := os.Stat(video); err != nil {
					t.Errorf("video should be kept: %v", err)
				}
			})
		}
	}
}

func TestConfirmedOperationsRun(t *testing.T) {
	tests := []struct {
		title string
		keys  []string
		want  string
	}{
		{"Filter songs", []string{"enter", "y"}, "filter songs: processed 1, changed 0, errors 0"},
		{"Strip diff slots", []string{"enter", "y"}, "strip slots: processed 1, changed 1, errors 0"},
		{"Delete .mp4", []string{"y"}, "delete mp4: processed 0, changed 0, errors 0"},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			m := newTestModel(t)
			addSong(t, m, "version/song", "&title=A\n&lv_4=13\n&lv_5=14\n")
			m = press(t, chooseTitle(t, m, tt.title), tt.keys...)
			expectText(t, m, "Finished")
			expectText(t, m, tt.want)
		})
	}
}

func TestConfirmedCleanRuns(t *testing.T) {
	m := newTestModel(t)
	dir := addSong(t, m, "high", "&title=A\n&artist=X\n&demo_seek=1\n&lv_4=13\n&lv_5=14\n")
	low := addSong(t, m, "low", "&title=B\n&lv_4=13\n")
	if err := os.WriteFile(filepath.Join(dir, "track.mp4"), []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}

	m = press(t, chooseTitle(t, m, "Clean maidata"), "enter", "y")
	expectText(t, m, "Finished")
	for _, want := range []string{
		"filter songs: processed 2, changed 1, errors 0",
		"delete mp4: processed 1, changed 1, errors 0",
		"remove demo seek: processed 1, changed 1, errors 0",
		"strip slots: processed 1, changed 1, errors 0",
		"add constants: processed 1, changed 1, errors 0",
	} {
		expectText(t, m, want)
	}

	got, err := os.ReadFile(filepath.Join(dir, "maidata.txt"))
	if want := "&title=A\n&artist=[14.2] X\n&lv_5=14\n"; err != nil || string(got) != want {
		t.Errorf("chart = %q, %v, want %q", got, err, want)
	}
	if _, err := os.Stat(low); !os.IsNotExist(err) {
		t.Error("the low song should be deleted")
	}
}

func TestAddConstantsRuns(t *testing.T) {
	m := newTestModel(t)
	dir := addSong(t, m, "song", "&title=A\n&artist=X\n&lv_5=14\n")
	m = chooseTitle(t, m, "Add constants")
	expectScreen(t, m, screenRunning)
	expectText(t, m, "Finished")
	expectText(t, m, "add constants: processed 1, changed 1, errors 0")
	got, err := os.ReadFile(filepath.Join(dir, "maidata.txt"))
	if want := "&title=A\n&artist=[14.2] X\n&lv_5=14\n"; err != nil || string(got) != want {
		t.Errorf("chart = %q, %v, want %q", got, err, want)
	}
}

func TestDeletingOperationWithoutWarningStillAsks(t *testing.T) {
	ran := false
	steps := func(catalog.Request) []ops.Step {
		return []ops.Step{{Name: "wipe", Deletes: true, Run: func(context.Context, ops.ProgressFunc) (*ops.Report, error) {
			ran = true
			return &ops.Report{}, nil
		}}}
	}
	expectAsks := func(t *testing.T, m Model) {
		t.Helper()
		expectScreen(t, m, screenConfirm)
		expectWrappedText(t, m, "This deletes files or data in the charts folder. You cannot undo it here.")
		expectScreen(t, press(t, m, "n"), screenMenu)
		if ran {
			t.Fatal("the step ran without confirmation")
		}
		expectText(t, press(t, m, "y"), "wipe: processed 0, changed 0, errors 0")
		if !ran {
			t.Error("the step should run after confirmation")
		}
	}

	t.Run("from the menu", func(t *testing.T) {
		ran = false
		m := newModelWith(t, catalog.Operation{Title: "Wipe", Steps: steps})
		expectAsks(t, chooseTitle(t, m, "Wipe"))
	})
	t.Run("after the pack picker", func(t *testing.T) {
		ran = false
		m := newModelWith(t, catalog.Operation{Title: "Wipe", Input: catalog.InputFolder, Steps: steps})
		m.operation = operationTitled(t, m, "Wipe")
		m.screen = screenLoading
		m = send(t, m, loadedMsg{packs: []drive.File{{Name: "a.adx"}}})
		expectScreen(t, m, screenPicker)
		expectAsks(t, press(t, m, "space", "enter"))
	})
}

func TestFilteredMenuStartsTheSelectedOperation(t *testing.T) {
	m := newTestModel(t)
	m.menu.SetFilterText("Validate")
	m = press(t, m, "enter")
	expectText(t, m, "validate: processed 0, changed 0, errors 0")
}

func TestOtherOperationsRunWithoutConfirmation(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{"Extract maidata", "extract: processed 0, changed 0, errors 0"},
		{"Convert to .adx", "pack: processed 1, changed 1, errors 0"},
		{"Remove demo seek", "remove demo seek: processed 1, changed 1, errors 0"},
		{"Validate maidata", "validate: processed 1, changed 0, errors 0"},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			m := newTestModel(t)
			addSong(t, m, "version/song", "&title=A\n&demo_seek=1\n&lv_4=13\n&inote_4=1,\n")
			m = chooseTitle(t, m, tt.title)
			expectScreen(t, m, screenRunning)
			expectText(t, m, "Finished")
			expectText(t, m, tt.want)
		})
	}
}

func TestErrorLinesAreHighlighted(t *testing.T) {
	m := newTestModel(t)
	addSong(t, m, "song", "&title=A\n")
	m = chooseTitle(t, m, "Validate maidata")
	expectText(t, m, errorStyle.Render("ERROR: song: no levels"))
	expectText(t, m, errorStyle.Render("!")+" validate: processed 1, changed 0, errors 1")
}

func TestFailedStepIsReported(t *testing.T) {
	m := newTestModel(t)
	m.cfg.ChartsDir = filepath.Join(m.cfg.ChartsDir, "missing")
	m = chooseTitle(t, m, "Validate maidata")
	expectText(t, m, "Finished")
	expectText(t, m, "✗ validate: validate: scan charts dir:")
}

func TestDownloadFlow(t *testing.T) {
	tests := []struct {
		title     string
		extracted bool
	}{
		{"Download maidata", false},
		{"Download and extract maidata", true},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			server := newDriveServer(t)
			client, err := drive.NewClient("test-key", server.URL)
			if err != nil {
				t.Fatal(err)
			}
			m := newTestModel(t)
			m.cfg.DriveAPIKey = "test-key"
			m.cfg.DriveFolderID = "folder"
			m = chooseTitle(t, m, tt.title)
			expectScreen(t, m, screenForm)
			m.client = client

			m = press(t, m, "enter")
			expectScreen(t, m, screenPicker)
			expectText(t, m, "pack.adx")
			expectText(t, m, "3 MB")
			expectText(t, m, "0/1 selected")
			m = press(t, m, "space", "enter")
			expectScreen(t, m, screenRunning)
			expectText(t, m, "download: processed 1, changed 1, errors 0")

			if _, err := os.Stat(filepath.Join(m.cfg.ChartsDir, "pack.adx")); err != nil {
				t.Errorf("pack should be saved: %v", err)
			}
			_, err = os.Stat(filepath.Join(m.cfg.ChartsDir, "version", "song", "maidata.txt"))
			if extracted := err == nil; extracted != tt.extracted {
				t.Errorf("extracted = %t, want %t", extracted, tt.extracted)
			}
		})
	}
}

type loopbackOnly struct {
	next http.RoundTripper
}

func (l loopbackOnly) RoundTrip(request *http.Request) (*http.Response, error) {
	if !net.ParseIP(request.URL.Hostname()).IsLoopback() {
		return nil, fmt.Errorf("test tried to reach %s", request.URL.Host)
	}
	return l.next.RoundTrip(request)
}

type fakeSource map[string]float64

func (f fakeSource) Constant(title string, _ chart.Level) (float64, bool) {
	constant, ok := f[title]
	return constant, ok
}

func fakeConstants(context.Context) (ops.ConstantSource, error) {
	return fakeSource{"A": 14.2}, nil
}

func newModelWith(t *testing.T, operations ...catalog.Operation) Model {
	t.Helper()
	m := NewModel(&config.Config{ChartsDir: t.TempDir(), MinLevel: "14"}, operations)
	return send(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
}

func chooseTitle(t *testing.T, m Model, title string) Model {
	t.Helper()
	for i, item := range m.menu.Items() {
		if item.(menuItem).Title() == title {
			m.menu.Select(i)
			return press(t, m, "enter")
		}
	}
	t.Fatalf("%q is not on the menu", title)
	return m
}

func operationTitled(t *testing.T, m Model, title string) catalog.Operation {
	t.Helper()
	for _, item := range m.menu.Items() {
		if operation := item.(menuItem).operation; operation.Title == title {
			return operation
		}
	}
	t.Fatalf("%q is not on the menu", title)
	return catalog.Operation{}
}

func expectWrappedText(t *testing.T, m Model, want string) {
	t.Helper()
	if content := strings.Join(strings.Fields(m.View().Content), " "); !strings.Contains(content, want) {
		t.Errorf("screen does not contain %q:\n%s", want, content)
	}
}

func newDriveServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("alt") != "media" {
			_, _ = w.Write([]byte(`{"files":[{"id":"1","name":"pack.adx","size":"3000000"},{"id":"2","name":"notes.txt","size":"1"}]}`))
			return
		}
		archive := zip.NewWriter(w)
		entry, err := archive.Create("version/song/maidata.txt")
		if err != nil {
			t.Error(err)
			return
		}
		if _, err := entry.Write([]byte("&title=A\n&lv_4=12\n")); err != nil {
			t.Error(err)
		}
		if err := archive.Close(); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return server
}
