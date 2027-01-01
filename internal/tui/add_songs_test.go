package tui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yoru0/maidata/internal/drive"
)

type remoteFile struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	MimeType string   `json:"mimeType"`
	Parents  []string `json:"parents"`
	content  string
}

func TestAddNewSongsManually(t *testing.T) {
	m := openVersions(t)
	expectText(t, m, "check every version")
	m = press(t, m, "x")
	expectScreen(t, m, screenMode)
	m = press(t, m, "m")
	expectScreen(t, m, screenPicker)
	expectText(t, m, "01. maimai")
	expectText(t, m, "02. maimai PLUS")
	m = press(t, m, "space", "enter")
	expectScreen(t, m, screenOptions)
	expectText(t, m, "6/6 selected")
	m = press(t, m, "enter")
	expectScreen(t, m, screenForm)
	m = press(t, m, "enter")
	expectScreen(t, m, screenRunning)
	expectText(t, m, "01. maimai: 1 new song, 0 MB")
	expectText(t, m, "y download and add")
	first := filepath.Join(m.cfg.ChartsDir, "01. maimai", "First", "maidata.txt")
	if _, err := os.Stat(first); err == nil {
		t.Fatal("songs should wait for confirmation")
	}
	expectScreen(t, press(t, m, "enter"), screenMenu)

	m = press(t, m, "y")
	expectText(t, m, "01. maimai: processed 1, changed 1, errors 0")
	if strings.Contains(m.View().Content, "y download and add") {
		t.Error("a finished download should not be offered again")
	}
	got, err := os.ReadFile(first)
	if want := "&title=A\n&artist=[14.2] X\n&lv_5=14\n"; err != nil || string(got) != want {
		t.Errorf("chart = %q, %v, want %q", got, err, want)
	}
	if _, err := os.Stat(filepath.Join(m.cfg.ChartsDir, "output", "01. maimai.adx")); err != nil {
		t.Errorf("pack should be created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(m.cfg.ChartsDir, "02. maimai PLUS")); err == nil {
		t.Error("only the picked version should be added")
	}
	expectScreen(t, press(t, m, "y"), screenRunning)
	expectScreen(t, press(t, m, "enter"), screenMenu)
}

func TestAddNewSongsAutomatically(t *testing.T) {
	m := press(t, openVersions(t), "a")
	expectScreen(t, m, screenOptions)
	m = press(t, m, "a", "enter")
	expectScreen(t, m, screenRunning)
	expectText(t, m, "01. maimai: 1 new song")
	expectText(t, m, "02. maimai PLUS: 1 new song")
	m = press(t, m, "y")
	for _, song := range []string{"01. maimai/First", "02. maimai PLUS/Second"} {
		if _, err := os.Stat(filepath.Join(m.cfg.ChartsDir, song, "maidata.txt")); err != nil {
			t.Errorf("%s should be added: %v", song, err)
		}
	}
	m = press(t, press(t, m, "enter"), "esc")
	expectScreen(t, m, screenMenu)
}

func TestAddNewSongsWithNothingNew(t *testing.T) {
	m := openVersions(t)
	addSong(t, m, "01. maimai/First", "&title=A\n")
	addSong(t, m, "02. maimai PLUS/Second", "&title=A\n")
	m = press(t, m, "a", "enter", "enter")
	expectText(t, m, "01. maimai: nothing new")
	if strings.Contains(m.View().Content, "y download and add") {
		t.Error("nothing should be offered")
	}
	expectScreen(t, press(t, m, "y"), screenRunning)
}

func TestAddNewSongsRejectsBadLevel(t *testing.T) {
	m := press(t, openVersions(t), "a", "enter", "x", "enter")
	expectScreen(t, m, screenForm)
	expectText(t, m, "Enter a level")
}

func TestEscapeLeavesEveryAddScreen(t *testing.T) {
	m := openVersions(t)
	for _, keys := range [][]string{nil, {"m"}, {"a"}, {"a", "enter"}} {
		expectScreen(t, press(t, press(t, m, keys...), "esc"), screenMenu)
	}
}

func openVersions(t *testing.T) Model {
	t.Helper()
	const folder = "application/vnd.google-apps.folder"
	const song = "&title=A\n&artist=X\n&demo_seek=1\n&lv_4=13\n&lv_5=14\n"
	server := newFolderServer(t, []remoteFile{
		{ID: "v1", Name: "01. maimai", MimeType: folder, Parents: []string{"root"}},
		{ID: "v2", Name: "02. maimai PLUS", MimeType: folder, Parents: []string{"root"}},
		{ID: "s1", Name: "First", MimeType: folder, Parents: []string{"v1"}},
		{ID: "s2", Name: "Second", MimeType: folder, Parents: []string{"v2"}},
		{ID: "f1", Name: "maidata.txt", Parents: []string{"s1"}, content: song},
		{ID: "f2", Name: "maidata.txt", Parents: []string{"s2"}, content: song},
	})
	client, err := drive.NewClient("test-key", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	m := newTestModel(t)
	m.cfg.DriveAPIKey = "test-key"
	m.cfg.DriveFolderID = "root"
	m = chooseTitle(t, m, "Add new songs")
	expectScreen(t, m, screenForm)
	m.client = client
	m = press(t, m, "enter")
	expectScreen(t, m, screenMode)
	return m
}

func newFolderServer(t *testing.T, files []remoteFile) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("alt") == "media" {
			for _, file := range files {
				if strings.HasSuffix(r.URL.Path, "/"+file.ID) {
					_, _ = w.Write([]byte(file.content))
					return
				}
			}
			http.NotFound(w, r)
			return
		}
		found := []remoteFile{}
		for _, file := range files {
			if strings.Contains(r.URL.Query().Get("q"), "'"+file.Parents[0]+"' in parents") {
				found = append(found, file)
			}
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"files": found}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return server
}
