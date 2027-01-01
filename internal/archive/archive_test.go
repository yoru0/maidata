package archive

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type entry struct {
	name    string
	content string
	nonUTF8 bool
}

func writeZip(t *testing.T, name string, entries []entry) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	w := zip.NewWriter(out)
	for _, e := range entries {
		f, err := w.CreateHeader(&zip.FileHeader{Name: e.name, NonUTF8: e.nonUTF8, Method: zip.Deflate})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(e.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtractPlacement(t *testing.T) {
	tests := []struct {
		name    string
		archive string
		entries []entry
		want    string
	}{
		{"single top folder", "download.adx", []entry{{name: "22. BUDDiES/"}, {name: "22. BUDDiES/Song/maidata.txt"}}, "22. BUDDiES/Song/maidata.txt"},
		{"loose files", "Song.adx", []entry{{name: "maidata.txt"}, {name: "track.mp3"}}, "Song/maidata.txt"},
		{"several folders", "Pack.zip", []entry{{name: "A/maidata.txt"}, {name: "B/maidata.txt"}}, "Pack/A/maidata.txt"},
		{"windows separators", "Pack.zip", []entry{{name: `V\Song\maidata.txt`}}, "V/Song/maidata.txt"},
		{"code page 437 name", "Pack.zip", []entry{{name: "V/L\x94schen/maidata.txt", nonUTF8: true}}, "V/Löschen/maidata.txt"},
		{"unflagged UTF-8 name", "Pack.zip", []entry{{name: "V/宴/maidata.txt", nonUTF8: true}}, "V/宴/maidata.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dest := t.TempDir()
			if _, err := Extract(context.Background(), writeZip(t, tt.archive, tt.entries), dest); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(tt.want))); err != nil {
				t.Errorf("missing %s: %v", tt.want, err)
			}
		})
	}
}

func TestExtractRejectsEscapingEntries(t *testing.T) {
	for _, name := range []string{"../evil.txt", "a/../../evil.txt", `..\evil.txt`, "/evil.txt"} {
		t.Run(name, func(t *testing.T) {
			parent := t.TempDir()
			dest := filepath.Join(parent, "charts")
			src := writeZip(t, "pack.zip", []entry{{name: "ok/maidata.txt"}, {name: name}})
			if _, err := Extract(context.Background(), src, dest); err == nil {
				t.Error("Extract should reject the archive")
			}
			if _, err := os.Stat(filepath.Join(parent, "evil.txt")); err == nil {
				t.Error("file was written outside the destination")
			}
			if entries, err := os.ReadDir(dest); err == nil && len(entries) != 0 {
				t.Errorf("rejected archive left files behind: %v", entries)
			}
		})
	}
}

func TestExtractKeepsExistingFolder(t *testing.T) {
	dest := t.TempDir()
	if err := os.Mkdir(filepath.Join(dest, "V"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := writeZip(t, "pack.zip", []entry{{name: "V/Song/maidata.txt"}})
	if _, err := Extract(context.Background(), src, dest); !errors.Is(err, ErrExists) {
		t.Errorf("err = %v, want ErrExists", err)
	}
}

func TestExtractFailureLeavesNothingBehind(t *testing.T) {
	dest := t.TempDir()
	src := writeZip(t, "pack.zip", []entry{{name: "V/a"}, {name: "V/a/b"}})
	if _, err := Extract(context.Background(), src, dest); err == nil {
		t.Fatal("Extract should fail when a file is also used as a folder")
	}
	if _, err := os.Stat(filepath.Join(dest, "V")); !os.IsNotExist(err) {
		t.Error("partial folder left behind")
	}
}

func TestExtractEmptyArchive(t *testing.T) {
	if _, err := Extract(context.Background(), writeZip(t, "empty.zip", nil), t.TempDir()); err == nil {
		t.Error("Extract should fail on an empty archive")
	}
}

func TestIsArchive(t *testing.T) {
	for name, want := range map[string]bool{"a.adx": true, "a.ZIP": true, "a.txt": false, "adx": false} {
		if got := IsArchive(name); got != want {
			t.Errorf("IsArchive(%q) = %t, want %t", name, got, want)
		}
	}
}

func TestPackRefusesToOverwrite(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "pack.adx")
	if err := os.WriteFile(dest, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Pack(context.Background(), t.TempDir(), dest); !errors.Is(err, ErrExists) {
		t.Errorf("err = %v, want ErrExists", err)
	}
}

func TestPackCompressesOnlyUncompressedFiles(t *testing.T) {
	parent := t.TempDir()
	src := filepath.Join(parent, "V")
	files := map[string]uint16{
		"maidata.txt": zip.Deflate,
		"track.wav":   zip.Deflate,
		"track.mp3":   zip.Store,
		"track.ogg":   zip.Store,
		"bg.png":      zip.Store,
		"bg.jpg":      zip.Store,
		"bg.jpeg":     zip.Store,
		"pv.mp4":      zip.Store,
		"LOUD.MP3":    zip.Store,
	}
	content := strings.Repeat("same text ", 200)
	if err := os.Mkdir(src, 0o755); err != nil {
		t.Fatal(err)
	}
	for name := range files {
		if err := os.WriteFile(filepath.Join(src, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	dest := filepath.Join(parent, "pack.adx")
	if err := Pack(t.Context(), src, dest); err != nil {
		t.Fatal(err)
	}

	reader, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if len(reader.File) != len(files) {
		t.Errorf("pack has %d files, want %d", len(reader.File), len(files))
	}
	for _, file := range reader.File {
		if want := files[filepath.Base(file.Name)]; file.Method != want {
			t.Errorf("%s: method = %d, want %d", file.Name, file.Method, want)
		}
	}

	extracted := t.TempDir()
	if _, err := Extract(t.Context(), dest, extracted); err != nil {
		t.Fatal(err)
	}
	for name := range files {
		got, err := os.ReadFile(filepath.Join(extracted, "V", name))
		if err != nil || string(got) != content {
			t.Errorf("%s changed after packing and extracting: %v", name, err)
		}
	}
}

func TestSongFolders(t *testing.T) {
	tests := []struct {
		name    string
		entries []entry
		want    []string
	}{
		{"one top folder", []entry{{name: "V/"}, {name: "V/A/"}, {name: "V/A/maidata.txt"}, {name: "V/B/maidata.txt"}, {name: "V/notes.txt"}}, []string{"A", "B"}},
		{"several folders", []entry{{name: "A/maidata.txt"}, {name: "B/maidata.txt"}}, []string{"A", "B"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SongFolders(writeZip(t, "Pack.adx", tt.entries))
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("SongFolders() = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
	if _, err := SongFolders(filepath.Join(t.TempDir(), "none.adx")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("err = %v, want not exist", err)
	}
}

func TestRepackReplacesOnlyWhenComplete(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "V", "New")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "maidata.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "output", "V.adx")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("old pack"), 0o644); err != nil {
		t.Fatal(err)
	}

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Repack(canceled, filepath.Join(root, "V"), dest); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want canceled", err)
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != "old pack" {
		t.Errorf("pack = %q, %v, want the old pack", got, err)
	}

	if err := Repack(t.Context(), filepath.Join(root, "V"), dest); err != nil {
		t.Fatal(err)
	}
	if got, err := SongFolders(dest); err != nil || !slices.Equal(got, []string{"New"}) {
		t.Errorf("songs = %q, %v, want New", got, err)
	}
	if files, err := os.ReadDir(filepath.Dir(dest)); err != nil || len(files) != 1 {
		t.Errorf("output has %d files, %v, want only the pack", len(files), err)
	}
}
