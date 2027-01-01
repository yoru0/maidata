package ops

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yoru0/maidata/internal/drive"
)

func TestSongProgressMessages(t *testing.T) {
	tests := []struct {
		name    string
		content string
		run     func(root string, progress ProgressFunc) (*Report, error)
		want    string
	}{
		{"filter", "&title=A\n&lv_4=12\n", func(root string, progress ProgressFunc) (*Report, error) {
			return FilterSongs(context.Background(), root, level14, progress)
		}, "song: deleted, highest level 12 is below 14"},
		{"filter unreadable", "&title=A\n&lv_7=宴\n", func(root string, progress ProgressFunc) (*Report, error) {
			return FilterSongs(context.Background(), root, level14, progress)
		}, "ERROR: song: kept: cannot read the level of slots [7]"},
		{"strip", "&title=A\n&lv_3=9\n&lv_4=12+\n&lv_5=14\n", func(root string, progress ProgressFunc) (*Report, error) {
			return StripSlots(context.Background(), root, level14, progress)
		}, "song: dropped levels 9, 12+"},
		{"strip all", "&title=A\n&lv_4=12\n", func(root string, progress ProgressFunc) (*Report, error) {
			return StripSlots(context.Background(), root, level14, progress)
		}, "ERROR: song: unchanged: every level is below 14"},
		{"demo seek", "&title=A\n&demo_len=1\n", func(root string, progress ProgressFunc) (*Report, error) {
			return RemoveDemoSeek(context.Background(), root, progress)
		}, "song: removed demo markers"},
		{"constants", "&title=A\n&artist=X\n&lv_5=14\n", func(root string, progress ProgressFunc) (*Report, error) {
			return AddConstants(context.Background(), root, fakeSource{"A": 14.2}, progress)
		}, "song: artist is now [14.2] X"},
		{"constants unknown", "&title=B\n&lv_5=14\n", func(root string, progress ProgressFunc) (*Report, error) {
			return AddConstants(context.Background(), root, fakeSource{"A": 14.2}, progress)
		}, `ERROR: song: no constant found for "B" level 14`},
		{"validate", "&title=A\n&lv_7=宴\n&lv_4=12\n", func(root string, progress ProgressFunc) (*Report, error) {
			return Validate(context.Background(), root, progress)
		}, `ERROR: song: slot 7 has unreadable level "宴"; slot 4 has no notes`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeSongFile(t, root, "song", tt.content)
			var lines []string
			if _, err := tt.run(root, recordLines(&lines)); err != nil {
				t.Fatal(err)
			}
			checkLines(t, lines, tt.want)
		})
	}
}

func TestFileProgressMessages(t *testing.T) {
	root := t.TempDir()
	song := filepath.Join("version", "song")
	writeSongFile(t, root, song, "&title=A\n")
	writeFile(t, filepath.Join(root, song, "track.mp4"), "video")
	pack := filepath.Join(root, OutputDirName, "version.adx")

	var lines []string
	progress := recordLines(&lines)
	if _, err := DeleteMP4(context.Background(), root, progress); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := PackFolders(context.Background(), root, progress); err != nil {
			t.Fatal(err)
		}
	}
	folder := filepath.Join(root, "version")
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := ExtractFiles(context.Background(), []string{pack}, root, progress); err != nil {
			t.Fatal(err)
		}
	}
	files := []drive.File{{Name: "a.adx", Size: "3000000"}, {Name: "broken.adx"}}
	if _, _, err := DownloadPacks(context.Background(), fakeDownloader{}, files, root, progress); err != nil {
		t.Fatal(err)
	}

	checkLines(t, lines,
		"deleted "+filepath.Join(song, "track.mp4"),
		"created "+pack,
		"skipped "+pack+" already exists",
		"extracted version.adx into "+folder,
		"skipped version.adx: folder "+folder+" already exists",
		"downloading a.adx (3 MB)",
		"saved "+filepath.Join(root, "a.adx"),
		"downloading broken.adx (0 MB)",
		"ERROR: connection lost",
	)
}

func TestReportSummary(t *testing.T) {
	report := &Report{Processed: 3, Changed: 2, Errors: []error{errors.New("bad")}}
	if got, want := report.Summary(), "processed 3, changed 2, errors 1"; got != want {
		t.Errorf("Summary() = %q, want %q", got, want)
	}
}

func TestStripSlotsKeepsUnreadableSlots(t *testing.T) {
	root := t.TempDir()
	path := writeSongFile(t, root, "song", "&title=A\n&lv_4=12\n&lv_7=宴\n")
	report, err := StripSlots(context.Background(), root, level14, nil)
	checkReport(t, report, err, 1, 1, 0)
	if got, want := readFile(t, path), "&title=A\n&lv_7=宴\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCanceledFileOperationsChangeNothing(t *testing.T) {
	root := t.TempDir()
	video := filepath.Join(root, "version", "track.mp4")
	writeFile(t, video, "video")
	writeSongFile(t, root, "version", "&title=A\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := DeleteMP4(ctx, root, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("DeleteMP4 err = %v, want canceled", err)
	}
	if _, err := PackFolders(ctx, root, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("PackFolders err = %v, want canceled", err)
	}
	if _, err := ExtractFiles(ctx, []string{"pack.adx"}, root, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("ExtractFiles err = %v, want canceled", err)
	}
	if _, _, err := DownloadPacks(ctx, fakeDownloader{}, []drive.File{{Name: "a.adx"}}, root, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("DownloadPacks err = %v, want canceled", err)
	}
	if !exists(video) || exists(filepath.Join(root, OutputDirName)) {
		t.Error("a canceled run must not delete videos or create packs")
	}
}

func recordLines(lines *[]string) ProgressFunc {
	return func(line string) { *lines = append(*lines, line) }
}

func checkLines(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("progress = %q\nwant %q", got, want)
	}
}
