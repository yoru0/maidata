package drive

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var parentPattern = regexp.MustCompile(`'([^']+)' in parents`)

func TestListFoldersGroupsFilesByFolder(t *testing.T) {
	children := map[string][]File{
		"song1": {{ID: "a", Name: "maidata.txt"}, {ID: "b", Name: "track.mp3"}, {ID: "c", Name: "bg.png"}},
		"song2": {{ID: "d", Name: "maidata.txt"}},
	}
	server := newFolderServer(t, children, 2)

	got, err := server.client.ListFolders(t.Context(), []string{"song1", "song2", "empty"})
	if err != nil {
		t.Fatal(err)
	}

	for id, want := range map[string]string{"song1": "maidata.txt track.mp3 bg.png", "song2": "maidata.txt", "empty": ""} {
		if names := fileNames(got[id]); names != want {
			t.Errorf("%s has files %q, want %q", id, names, want)
		}
	}
	if requests := server.requests.Load(); requests != 4 {
		t.Errorf("made %d requests, want 2 pages for song1 and 1 for each other folder", requests)
	}
}

func TestListFoldersSearchesSeveralFoldersAtOnce(t *testing.T) {
	children := make(map[string][]File)
	var ids []string
	for i := range 5 * parallelSearches {
		id := fmt.Sprintf("song%d", i)
		ids = append(ids, id)
		children[id] = []File{{ID: "file" + id, Name: "maidata.txt"}}
	}
	server := newFolderServer(t, children, 1000)
	server.delay = 5 * time.Millisecond

	got, err := server.client.ListFolders(t.Context(), ids)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if len(got[id]) != 1 {
			t.Errorf("%s has %d files, want 1", id, len(got[id]))
		}
	}
	if most := server.mostActive.Load(); most < 2 || most > parallelSearches {
		t.Errorf("ran up to %d searches at once, want 2 to %d", most, parallelSearches)
	}
}

func TestListFoldersStopsAfterAnError(t *testing.T) {
	ids := []string{"private"}
	for i := range 20 * parallelSearches {
		ids = append(ids, fmt.Sprintf("song%d", i))
	}
	server := newFolderServer(t, nil, 1000)
	server.delay = 5 * time.Millisecond

	_, err := server.client.ListFolders(t.Context(), ids)
	if err == nil || !strings.Contains(err.Error(), "private") || !strings.Contains(err.Error(), "403") {
		t.Errorf("got error %v, want the refusal of the private folder", err)
	}
	if requests := server.requests.Load(); requests > int64(len(ids)/2) {
		t.Errorf("made %d requests for %d folders, want it to stop early", requests, len(ids))
	}
}

func TestListFoldersRejectsBadID(t *testing.T) {
	server := newFolderServer(t, nil, 1000)
	if _, err := server.client.ListFolders(t.Context(), []string{"good", "bad' or '1"}); err == nil {
		t.Error("ListFolders should reject an ID with a quote")
	}
	if requests := server.requests.Load(); requests != 0 {
		t.Errorf("made %d requests, want none", requests)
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

type folderServer struct {
	client     *Client
	children   map[string][]File
	pageSize   int
	delay      time.Duration
	requests   atomic.Int64
	active     atomic.Int64
	mostActive atomic.Int64
}

func newFolderServer(t *testing.T, children map[string][]File, pageSize int) *folderServer {
	t.Helper()
	folders := &folderServer{children: children, pageSize: pageSize}
	server := httptest.NewServer(folders)
	t.Cleanup(server.Close)
	client, err := NewClient("test-key", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	folders.client = client
	return folders
}

func (s *folderServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.requests.Add(1)
	active := s.active.Add(1)
	defer s.active.Add(-1)
	for most := s.mostActive.Load(); active > most && !s.mostActive.CompareAndSwap(most, active); most = s.mostActive.Load() {
	}

	query := r.URL.Query()
	parents := parentPattern.FindAllStringSubmatch(query.Get("q"), -1)
	if len(parents) != 1 || parents[0][1] == "private" || !strings.Contains(query.Get("q"), "trashed = false") {
		http.Error(w, `{"error": {"errors": [{"reason": "insufficientFilePermissions"}]}}`, http.StatusForbidden)
		return
	}
	time.Sleep(s.delay)

	files := s.children[parents[0][1]]
	start := 0
	fmt.Sscan(query.Get("pageToken"), &start)
	end := min(start+s.pageSize, len(files))
	page := map[string]any{"files": files[start:end]}
	if end < len(files) {
		page["nextPageToken"] = fmt.Sprint(end)
	}
	json.NewEncoder(w).Encode(page)
}

func fileNames(files []File) string {
	names := make([]string, len(files))
	for i, file := range files {
		names[i] = file.Name
	}
	return strings.Join(names, " ")
}
