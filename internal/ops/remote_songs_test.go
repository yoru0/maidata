package ops

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yoru0/maidata/internal/archive"
	"github.com/yoru0/maidata/internal/drive"
)

const folderType = "application/vnd.google-apps.folder"

var levelOptions = AddOptions{Minimum: level14, RemoveSongs: true}

var version1 = drive.File{ID: "v1", Name: "01. maimai", MimeType: folderType}

type fakeDrive struct {
	folders  map[string][]drive.File
	contents map[string]string
	delay    time.Duration

	mu      sync.Mutex
	read    []string
	blocks  bool
	allowed int
}

func (d *fakeDrive) blockAfter(requests int) {
	d.blocks = true
	d.allowed = requests
}

func (d *fakeDrive) ListFolders(ctx context.Context, ids []string) (map[string][]drive.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	found := make(map[string][]drive.File)
	for _, id := range ids {
		found[id] = d.folders[id]
	}
	return found, nil
}

func (d *fakeDrive) ReadFile(ctx context.Context, file drive.File) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	time.Sleep(d.delay)
	d.mu.Lock()
	d.read = append(d.read, file.ID)
	blocked := d.blocks && len(d.read) > d.allowed
	d.mu.Unlock()
	if blocked {
		return nil, fmt.Errorf("read %s: %w", file.Name, drive.ErrBlocked)
	}
	content, ok := d.contents[file.ID]
	if !ok {
		return nil, errors.New("connection lost")
	}
	return []byte(content), nil
}

func (d *fakeDrive) DownloadFile(ctx context.Context, file drive.File, destDir string) (string, error) {
	data, err := d.ReadFile(ctx, file)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	dest := filepath.Join(destDir, file.Name)
	return dest, os.WriteFile(dest, data, 0o644)
}

func (d *fakeDrive) addSong(version, name, content string) {
	id := version + "/" + name
	d.folders[version] = append(d.folders[version], drive.File{ID: id, Name: name, MimeType: folderType})
	d.folders[id] = []drive.File{{ID: id + "/maidata", Name: "maidata.txt"}, {ID: id + "/track", Name: "track.mp3"}}
	d.contents[id+"/track"] = "music"
	d.contents[id+"/maidata"] = content
}

func TestFindMissingSongs(t *testing.T) {
	source := newFakeDrive()
	for _, name := range []string{"Owned", "New", "AC/DC: Live?", "Trailing.", "..", "CAN'T GET BACK", "Love's Theme", "Twin", "twin"} {
		source.addSong("v1", name, "&title=A\n&lv_5=14\n")
	}
	source.folders["v1"] = append(source.folders["v1"],
		drive.File{ID: "loose", Name: "notes.txt"},
		drive.File{ID: "bare", Name: "No chart", MimeType: folderType})
	source.folders["bare"] = []drive.File{{ID: "x", Name: "track.mp3"}}
	chartsDir := t.TempDir()
	versionDir := filepath.Join(chartsDir, "01. maimai")
	writeSongFile(t, versionDir, "Owned", "&title=A\n")
	writeSongFile(t, versionDir, "CAN_T GET BACK", "&title=A\n")
	writeSongFile(t, versionDir, "Love's Theme", "&title=A\n")

	songs, report, err := FindMissingSongs(t.Context(), source, chartsDir, version1, nil)
	checkReport(t, report, err, 10, 4, 3)
	if got, want := songNames(songs), []string{"AC_DC_ Live_", "New", "Trailing", "Twin"}; !slices.Equal(got, want) {
		t.Errorf("songs = %q, want %q", got, want)
	}
	for _, song := range songs {
		if len(song.Files) != 2 {
			t.Errorf("%s has %d files, want 2", song.Name, len(song.Files))
		}
	}
	if len(source.read) != 0 {
		t.Errorf("finding songs should not read files, read %v", source.read)
	}
}

func TestFindMissingSongsInNewVersion(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "New", "&title=A\n")
	songs, report, err := FindMissingSongs(t.Context(), source, filepath.Join(t.TempDir(), "none"), version1, nil)
	checkReport(t, report, err, 1, 1, 0)
	if got := songNames(songs); !slices.Equal(got, []string{"New"}) {
		t.Errorf("songs = %q, want New", got)
	}
}

func TestFindMissingSongsInPackedVersion(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "Packed", "&title=A\n")
	source.addSong("v1", "New", "&title=A\n")
	chartsDir := packedLibrary(t, "01. maimai", "Packed")
	songs, report, err := FindMissingSongs(t.Context(), source, chartsDir, version1, nil)
	checkReport(t, report, err, 2, 1, 0)
	if got := songNames(songs); !slices.Equal(got, []string{"New"}) {
		t.Errorf("songs = %q, want New", got)
	}
}

func TestFindMissingSongsChecksFiles(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "extras", "&title=A\n")
	source.folders["v1/extras"] = append(source.folders["v1/extras"],
		drive.File{ID: "sub", Name: "old", MimeType: folderType},
		drive.File{ID: "doc", Name: "notes", MimeType: "application/vnd.google-apps.document"})
	source.addSong("v1", "twins", "&title=A\n")
	source.folders["v1/twins"] = append(source.folders["v1/twins"], drive.File{ID: "again", Name: "TRACK.mp3"})
	songs, report, err := FindMissingSongs(t.Context(), source, t.TempDir(), version1, nil)
	checkReport(t, report, err, 2, 1, 3)
	if got := songNames(songs); !slices.Equal(got, []string{"extras"}) {
		t.Fatalf("songs = %q, want extras", got)
	}
	if len(songs[0].Files) != 2 {
		t.Errorf("files = %v, want only the 2 that can be downloaded", songs[0].Files)
	}
}

func TestSelectSongsReadsOnlyLevels(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "high", "&title=A\n&lv_5=14\n")
	source.addSong("v1", "kanji", "&title=A\n&lv_5=宴\n")
	source.addSong("v1", "utage", "&title=A\n&lv_7=宴\n")
	source.addSong("v1", "low", "&title=A\n&lv_5=13+\n")
	source.addSong("v1", "offline", "")
	source.addSong("v1", "unparseable", "not a chart")
	delete(source.contents, "v1/offline/maidata")
	songs, _, err := FindMissingSongs(t.Context(), source, t.TempDir(), version1, nil)
	if err != nil {
		t.Fatal(err)
	}

	var events []Event
	kept, report, err := SelectSongs(t.Context(), source, songs, levelOptions, recordEvents(&events))
	checkReport(t, report, err, 6, 3, 3)
	if got, want := songNames(kept), []string{"high", "kanji", "unparseable"}; !slices.Equal(got, want) {
		t.Errorf("kept = %q, want %q", got, want)
	}
	for _, message := range []string{"skipped low: highest level 13+ is below 14", "skipped utage: utage song"} {
		if want := (Event{Message: message}); !slices.Contains(events, want) {
			t.Errorf("events = %v, want %v", events, want)
		}
	}
	for _, id := range source.read {
		if filepath.Base(id) != "maidata" {
			t.Errorf("read %s, want only maidata files", id)
		}
	}
}

func TestSelectSongsSkipsUtageAtAnyLevel(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "low", "&title=A\n&lv_5=1\n")
	source.addSong("v1", "utage", "&title=A\n&lv_7=宴\n")
	songs, _, err := FindMissingSongs(t.Context(), source, t.TempDir(), version1, nil)
	if err != nil {
		t.Fatal(err)
	}
	kept, report, err := SelectSongs(t.Context(), source, songs, AddOptions{}, nil)
	checkReport(t, report, err, 2, 1, 0)
	if got := songNames(kept); !slices.Equal(got, []string{"low"}) {
		t.Errorf("kept = %q, want low", got)
	}
}

func TestSelectSongsReadsSeveralAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := newFakeDrive()
		source.delay = time.Second
		for i := range 2 * parallelRequests {
			source.addSong("v1", string(rune('a'+i)), "&title=A\n&lv_5=14\n")
		}
		songs, _, err := FindMissingSongs(t.Context(), source, t.TempDir(), version1, nil)
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		if _, _, err := SelectSongs(t.Context(), source, songs, levelOptions, nil); err != nil {
			t.Fatal(err)
		}
		if got := time.Since(start); got != 2*time.Second {
			t.Errorf("took %v, want 2s", got)
		}
	})
}

func TestSelectSongsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	songs := []RemoteSong{{Name: "a", Files: []drive.File{{ID: "x", Name: "maidata.txt"}}}}
	if kept, _, err := SelectSongs(ctx, newFakeDrive(), songs, levelOptions, nil); !errors.Is(err, context.Canceled) || len(kept) != 0 {
		t.Errorf("kept = %v, err = %v, want canceled", kept, err)
	}
}

func newFakeDrive() *fakeDrive {
	return &fakeDrive{folders: map[string][]drive.File{}, contents: map[string]string{}}
}

func packedLibrary(t *testing.T, version string, songs ...string) string {
	t.Helper()
	chartsDir := t.TempDir()
	source := filepath.Join(t.TempDir(), version)
	for _, song := range songs {
		writeSongFile(t, source, song, "&title=Packed\n&lv_5=14\n")
	}
	if err := archive.Pack(t.Context(), source, filepath.Join(chartsDir, outputDirName, version+".adx")); err != nil {
		t.Fatal(err)
	}
	return chartsDir
}

func songNames(songs []RemoteSong) []string {
	var names []string
	for _, song := range songs {
		names = append(names, song.Name)
	}
	return names
}
