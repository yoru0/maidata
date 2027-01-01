package ops

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yoru0/maidata/internal/chart"
)

var level14 = chart.Level{Base: 14}

type fakeSource map[string]float64

func (s fakeSource) Constant(title string, _ chart.Level) (float64, bool) {
	c, ok := s[title]
	return c, ok
}

func fetchFrom(source ConstantSource) FetchConstants {
	return func(context.Context) (ConstantSource, error) { return source, nil }
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeSongFile(t *testing.T, root, name, content string) string {
	t.Helper()
	path := filepath.Join(root, name, "maidata.txt")
	writeFile(t, path, content)
	return path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func checkReport(t *testing.T, report *Report, err error, processed, changed, failed int) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if report.Processed != processed || report.Changed != changed || len(report.Errors) != failed {
		t.Errorf("report = %s, want processed %d, changed %d, errors %d: %v",
			report.Summary(), processed, changed, failed, report.Errors)
	}
}

func TestFilterSongs(t *testing.T) {
	root := t.TempDir()
	songs := []struct {
		name    string
		content string
		kept    bool
	}{
		{"low", "&title=A\n&lv_4=12\n", false},
		{"plus", "&title=A\n&lv_5=13+\n", false},
		{"high", "&title=A\n&lv_1=3\n&lv_5=14\n", true},
		{"unparseable", "not a chart", true},
		{"only kanji", "&title=A\n&lv_7=宴\n", true},
		{"low and kanji", "&title=A\n&lv_4=12\n&lv_7=宴\n", true},
	}
	for _, song := range songs {
		writeSongFile(t, root, song.name, song.content)
	}

	report, err := FilterSongs(root, level14).Run(context.Background(), nil)
	checkReport(t, report, err, 6, 2, 3)
	for _, song := range songs {
		if got := exists(filepath.Join(root, song.name)); got != song.kept {
			t.Errorf("%s: kept = %t, want %t", song.name, got, song.kept)
		}
	}
}

func TestFilterSongsNeverDeletesTheLibraryOrOtherSongs(t *testing.T) {
	root := t.TempDir()
	writeSongFile(t, root, ".", "&title=Stray\n&lv_4=1\n")
	writeSongFile(t, root, "version", "&title=Stray\n&lv_4=1\n")
	high := writeSongFile(t, root, "version/high", "&title=High\n&lv_5=14\n")

	report, err := FilterSongs(root, level14).Run(context.Background(), nil)
	checkReport(t, report, err, 3, 0, 2)
	if !exists(high) {
		t.Error("a song nested under a deleted folder must survive")
	}
}

func TestStripSlots(t *testing.T) {
	root := t.TempDir()
	mixed := writeSongFile(t, root, "mixed", "&title=A\r\n&lv_3=10\r\n&lv_5=14\r\n&des_3=X\r\n&inote_3=1,\r\nE\r\n&inote_5=2,\r\nE")
	low := writeSongFile(t, root, "low", "&title=A\n&lv_3=10\n&inote_3=1,\n")

	report, err := StripSlots(root, level14).Run(context.Background(), nil)
	checkReport(t, report, err, 2, 1, 1)
	if got, want := readFile(t, mixed), "&title=A\r\n&lv_5=14\r\n&inote_5=2,\r\nE"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if got := readFile(t, low); !strings.Contains(got, "&lv_3=10") {
		t.Errorf("a song must keep at least one slot, got %q", got)
	}
}

func TestRemoveDemoSeek(t *testing.T) {
	root := t.TempDir()
	marked := writeSongFile(t, root, "marked", "&title=A\n&demo_seek=1\n&demo_len=19\n&lv_4=12\n")
	writeSongFile(t, root, "clean", "&title=B\n&lv_4=12\n")

	report, err := RemoveDemoSeek(root).Run(context.Background(), nil)
	checkReport(t, report, err, 2, 1, 0)
	if got, want := readFile(t, marked), "&title=A\n&lv_4=12\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	leftovers, err := filepath.Glob(filepath.Join(root, "marked", "*.tmp"))
	if err != nil || len(leftovers) != 0 {
		t.Errorf("temporary files left behind: %v, %v", leftovers, err)
	}
}

func TestDeleteMP4(t *testing.T) {
	root := t.TempDir()
	video := filepath.Join(root, "song", "track.MP4")
	audio := filepath.Join(root, "song", "track.mp3")
	writeFile(t, video, "video")
	writeFile(t, audio, "audio")

	report, err := DeleteMP4(root).Run(context.Background(), nil)
	checkReport(t, report, err, 1, 1, 0)
	if exists(video) || !exists(audio) {
		t.Errorf("video exists = %t, audio exists = %t", exists(video), exists(audio))
	}
}

func TestAddConstants(t *testing.T) {
	root := t.TempDir()
	known := writeSongFile(t, root, "known", "&title=Known\n&artist=[ABC] Band\n&lv_5=14\n")
	stale := writeSongFile(t, root, "stale", "&title=Known\n&artist=[13.9] Someone\n&lv_5=14\n")
	writeSongFile(t, root, "unknown", "&title=Unknown\n&artist=X\n&lv_5=14\n")
	writeSongFile(t, root, "kanji", "&title=Known\n&artist=X\n&lv_7=宴\n")

	source := fakeSource{"Known": 14.2}
	report, err := AddConstants(root, fetchFrom(source)).Run(context.Background(), nil)
	checkReport(t, report, err, 4, 2, 2)
	if got := readFile(t, known); !strings.Contains(got, "&artist=[14.2] [ABC] Band\n") {
		t.Errorf("known: %q", got)
	}
	if got := readFile(t, stale); !strings.Contains(got, "&artist=[14.2] Someone\n") {
		t.Errorf("stale: %q", got)
	}

	report, err = AddConstants(root, fetchFrom(source)).Run(context.Background(), nil)
	checkReport(t, report, err, 4, 0, 2)
}

func TestValidate(t *testing.T) {
	root := t.TempDir()
	writeSongFile(t, root, "good", "&title=A\n&wholebpm=140\n&lv_4=12\n&inote_4=1,\n")
	writeSongFile(t, root, "no title", "&lv_4=12\n&inote_4=1,\n")
	writeSongFile(t, root, "no notes", "&title=A\n&lv_4=12\n")
	writeSongFile(t, root, "bad bpm", "&title=A\n&wholebpm=fast\n&lv_4=12\n&inote_4=1,\n")
	writeSongFile(t, root, "kanji", "&title=A\n&lv_7=宴\n&inote_7=1,\n")
	writeSongFile(t, root, "no levels", "&title=A\n")

	report, err := Validate(root).Run(context.Background(), nil)
	checkReport(t, report, err, 6, 0, 5)
}

func TestCanceledOperationStopsBeforeChanges(t *testing.T) {
	root := t.TempDir()
	path := writeSongFile(t, root, "low", "&title=A\n&lv_4=1\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := FilterSongs(root, level14).Run(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want canceled", err)
	}
	if !exists(path) {
		t.Error("a canceled run must not delete songs")
	}
}

func TestOperationOnMissingFolder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := Validate(missing).Run(context.Background(), nil); err == nil {
		t.Error("Validate should fail on a missing folder")
	}
	if _, err := DeleteMP4(missing).Run(context.Background(), nil); err == nil {
		t.Error("DeleteMP4 should fail on a missing folder")
	}
}
