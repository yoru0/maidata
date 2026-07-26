package drive

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewClientRequiresKey(t *testing.T) {
	if _, err := NewClient("", ""); err == nil {
		t.Error("NewClient should fail without key")
	}
}

func TestListFolderPaginates(t *testing.T) {
	pages := []map[string]any{
		{
			"nextPageToken": "page2",
			"files":         []File{{ID: "f1", Name: "pack1.adx", Size: "1024"}},
		},
		{
			"files": []File{{ID: "f2", Name: "pack2.adx", Size: "2048"}},
		},
	}
	call := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "test-key" {
			t.Errorf("missing api key in request: %s", r.URL)
		}
		if call == 1 && r.URL.Query().Get("pageToken") != "page2" {
			t.Errorf("second call missing pageToken: %s", r.URL)
		}
		json.NewEncoder(w).Encode(pages[call])
		call++
	}))
	defer server.Close()

	client, err := NewClient("test-key", server.URL)
	if err != nil {
		t.Fatal(err)
	}

	files, err := client.ListFolder(context.Background(), "folder123")
	if err != nil {
		t.Fatalf("ListFolder: %v", err)
	}

	if len(files) != 2 {
		t.Fatalf("got %d files, want 2", len(files))
	}

	if files[1].ByteSize() != 2048 {
		t.Errorf("ByteSize = %d, want 2048", files[1].ByteSize())
	}
}

func TestListFolderEmptyID(t *testing.T) {
	client, err := NewClient("test-key", "http://unused.invalid")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.ListFolder(context.Background(), ""); err == nil {
		t.Error("empty folder ID should fail")
	}
}

func TestDownload(t *testing.T) {
	content := "archive-bytes"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("alt") != "media" {
			t.Errorf("download must use alt=media: %s", r.URL)
		}
		w.Write([]byte(content))
	}))
	defer server.Close()

	client, err := NewClient("test-key", server.URL)
	if err != nil {
		t.Fatal(err)
	}

	dest := t.TempDir()
	path, err := client.DownloadFile(context.Background(), File{ID: "f1", Name: "../pack.adx"}, dest)
	if err != nil {
		t.Fatalf("Download: %v", err)
	}

	if filepath.Dir(path) != dest {
		t.Errorf("download escaped dest dir: %s", path)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != content {
		t.Errorf("content = %q, want %q", got, content)
	}
}

func TestDownloadHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	client, err := NewClient("test-key", server.URL)
	if err != nil {
		t.Fatal(err)
	}

	dest := t.TempDir()
	if _, err := client.DownloadFile(context.Background(), File{ID: "f1", Name: "pack.adx"}, dest); err == nil {
		t.Error("Download should fail on 404")
	}

	if _, err := os.Stat(filepath.Join(dest, "pack.adx")); !os.IsNotExist(err) {
		t.Error("failed download must not leave a file behind")
	}
}
