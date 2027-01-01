package drive

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/files/f1" || r.URL.Query().Get("alt") != "media" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Write([]byte("&title=A\n"))
	}))
	defer server.Close()
	client, err := NewClient("test-key", server.URL)
	if err != nil {
		t.Fatal(err)
	}

	got, err := client.ReadFile(t.Context(), File{ID: "f1", Name: "maidata.txt"})
	if err != nil || string(got) != "&title=A\n" {
		t.Errorf("ReadFile = %q, %v", got, err)
	}
	if _, err := client.ReadFile(t.Context(), File{ID: "gone", Name: "maidata.txt"}); err == nil {
		t.Error("ReadFile should fail on 404")
	}
}
