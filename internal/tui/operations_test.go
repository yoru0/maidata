package tui

import (
	"archive/zip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yoru0/maidata/internal/drive"
)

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
	for _, item := range menuItems() {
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

func chooseTitle(t *testing.T, m Model, title string) Model {
	t.Helper()
	for i, item := range menuItems() {
		if item.Title() == title {
			m.menu.Select(i)
			return press(t, m, "enter")
		}
	}
	t.Fatalf("%q is not on the menu", title)
	return m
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
