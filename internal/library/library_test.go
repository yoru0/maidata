package library

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanFindsNestedSongs(t *testing.T) {
	root := t.TempDir()

	// Versioned layout: charts/01. maimai/Song A/maidata.txt
	songA := filepath.Join(root, "01. maimai", "Song A")
	if err := os.MkdirAll(songA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(songA, "maidata.txt"), []byte("&title=A\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Flat layout: charts/Song B/maidata.txt
	songB := filepath.Join(root, "Song B")
	if err := os.MkdirAll(songB, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(songB, "maidata.txt"), []byte("&title=B\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// A folder without maidata.txt is not a song.
	if err := os.MkdirAll(filepath.Join(root, "not-a-song"), 0o755); err != nil {
		t.Fatal(err)
	}

	songs, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(songs) != 2 {
		t.Fatalf("found %d songs, want 2: %+v", len(songs), songs)
	}
	// Sorted by relative path: "01. maimai\Song A" < "Song B".
	if songs[0].Dir != songA || songs[1].Dir != songB {
		t.Errorf("unexpected order: %+v", songs)
	}
	if songs[0].MaidataPath != filepath.Join(songA, "maidata.txt") {
		t.Errorf("MaidataPath = %s", songs[0].MaidataPath)
	}
}

func TestScanErrors(t *testing.T) {
	if _, err := Scan(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("Scan of missing dir should fail")
	}

	file := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Scan(file); err == nil {
		t.Error("Scan of a file should fail")
	}
}
