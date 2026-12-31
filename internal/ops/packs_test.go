package ops

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yoru0/maidata/internal/drive"
)

type fakeDownloader struct{}

func (fakeDownloader) DownloadFile(_ context.Context, file drive.File, destDir string) (string, error) {
	if file.Name == "broken.adx" {
		return "", errors.New("connection lost")
	}
	return filepath.Join(destDir, file.Name), nil
}

func TestPackThenExtract(t *testing.T) {
	root := t.TempDir()
	song := writeSongFile(t, root, "01. maimai/Song", "&title=A\n&lv_4=12\n")
	writeFile(t, filepath.Join(root, "notes", "readme.txt"), "no songs here")

	report, err := PackFolders(context.Background(), root, nil)
	checkReport(t, report, err, 1, 1, 0)
	packed := filepath.Join(root, OutputDirName, "01. maimai.adx")
	if !exists(packed) {
		t.Fatal("pack was not created")
	}

	report, err = PackFolders(context.Background(), root, nil)
	checkReport(t, report, err, 1, 0, 0)

	if err := os.RemoveAll(filepath.Join(root, "01. maimai")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(packed, filepath.Join(root, "01. maimai.adx")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "broken.zip"), "not a zip")

	report, err = ExtractArchives(context.Background(), root, nil)
	checkReport(t, report, err, 2, 1, 1)
	if got := readFile(t, song); got != "&title=A\n&lv_4=12\n" {
		t.Errorf("extracted song = %q", got)
	}

	writeFile(t, song, "&title=Edited\n&lv_4=12\n")
	report, err = ExtractArchives(context.Background(), root, nil)
	checkReport(t, report, err, 2, 0, 1)
	if got := readFile(t, song); !strings.Contains(got, "Edited") {
		t.Error("extracting again must not overwrite an existing folder")
	}
}

func TestDownloadPacks(t *testing.T) {
	root := t.TempDir()
	files := []drive.File{{Name: "a.adx"}, {Name: "broken.adx"}, {Name: "b.adx"}}

	paths, report, err := DownloadPacks(context.Background(), fakeDownloader{}, files, root, nil)
	checkReport(t, report, err, 3, 2, 1)
	if len(paths) != 2 || filepath.Base(paths[1]) != "b.adx" {
		t.Errorf("paths = %v", paths)
	}
}

func TestExtractArchivesOnMissingFolder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := ExtractArchives(context.Background(), missing, nil); err == nil {
		t.Error("ExtractArchives should fail on a missing folder")
	}
}
