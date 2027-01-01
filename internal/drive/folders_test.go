package drive

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var parentPattern = regexp.MustCompile(`'([^']+)' in parents`)

func TestListFoldersGroupsFilesByFolder(t *testing.T) {
	children := map[string][]File{
		"song1": {{ID: "a", Name: "maidata.txt"}, {ID: "b", Name: "track.mp3"}},
		"song2": {{ID: "c", Name: "maidata.txt"}},
	}
	client, requests := newFolderServer(t, children, 2)

	got, err := client.ListFolders(t.Context(), []string{"song1", "song2", "empty"})
	if err != nil {
		t.Fatal(err)
	}

	for id, want := range map[string]string{"song1": "maidata.txt track.mp3", "song2": "maidata.txt", "empty": ""} {
		if names := fileNames(got[id]); names != want {
			t.Errorf("%s has files %q, want %q", id, names, want)
		}
	}
	if *requests != 2 {
		t.Errorf("made %d requests, want 2 pages of one search", *requests)
	}
}

func TestListFoldersSplitsLongSearches(t *testing.T) {
	children := make(map[string][]File)
	var ids []string
	for i := range 2*foldersPerSearch + 1 {
		id := fmt.Sprintf("song%d", i)
		ids = append(ids, id)
		children[id] = []File{{ID: "file" + id, Name: "maidata.txt"}}
	}
	client, requests := newFolderServer(t, children, 1000)

	got, err := client.ListFolders(t.Context(), ids)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if len(got[id]) != 1 {
			t.Errorf("%s has %d files, want 1", id, len(got[id]))
		}
	}
	if *requests != 3 {
		t.Errorf("made %d requests, want 3", *requests)
	}
}

func TestListFoldersRejectsBadID(t *testing.T) {
	client, requests := newFolderServer(t, nil, 1000)
	if _, err := client.ListFolders(t.Context(), []string{"good", "bad' or '1"}); err == nil {
		t.Error("ListFolders should reject an ID with a quote")
	}
	if *requests != 0 {
		t.Errorf("made %d requests, want none", *requests)
	}
}

func TestIsFolder(t *testing.T) {
	if !(File{MimeType: "application/vnd.google-apps.folder"}).IsFolder() {
		t.Error("a Drive folder should be a folder")
	}
	if (File{MimeType: "audio/mpeg"}).IsFolder() {
		t.Error("an MP3 should not be a folder")
	}
}

func newFolderServer(t *testing.T, children map[string][]File, pageSize int) (*Client, *int) {
	t.Helper()
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		query := r.URL.Query()
		if !strings.Contains(query.Get("q"), "trashed = false") || !strings.Contains(query.Get("fields"), "parents") {
			t.Errorf("search must skip the trash and ask for parents: %s", r.URL)
		}
		var files []listedFile
		for _, match := range parentPattern.FindAllStringSubmatch(query.Get("q"), -1) {
			for _, file := range children[match[1]] {
				files = append(files, listedFile{File: file, Parents: []string{match[1]}})
			}
		}
		start := 0
		fmt.Sscan(query.Get("pageToken"), &start)
		end := min(start+pageSize, len(files))
		page := map[string]any{"files": files[start:end]}
		if end < len(files) {
			page["nextPageToken"] = fmt.Sprint(end)
		}
		json.NewEncoder(w).Encode(page)
	}))
	t.Cleanup(server.Close)
	client, err := NewClient("test-key", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return client, &requests
}

func fileNames(files []File) string {
	names := make([]string, len(files))
	for i, file := range files {
		names[i] = file.Name
	}
	return strings.Join(names, " ")
}

func TestListFoldersReportsFilesWithoutFolder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"files": []File{{ID: "a", Name: "maidata.txt"}}})
	}))
	defer server.Close()
	client, err := NewClient("test-key", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListFolders(t.Context(), []string{"song1", "song2"}); err == nil {
		t.Error("ListFolders should fail when Drive does not say where a file belongs")
	}
}
