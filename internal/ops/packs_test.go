package ops

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yoru0/maidata/internal/archive"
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

	report, err := PackFolders(root).Run(context.Background(), nil)
	checkReport(t, report, err, 1, 1, 0)
	packed := filepath.Join(root, outputDirName, "01. maimai.adx")
	if !exists(packed) {
		t.Fatal("pack was not created")
	}

	report, err = PackFolders(root).Run(context.Background(), nil)
	checkReport(t, report, err, 1, 0, 0)

	if err := os.RemoveAll(filepath.Join(root, "01. maimai")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(packed, filepath.Join(root, "01. maimai.adx")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "broken.zip"), "not a zip")

	report, err = ExtractArchives(root).Run(context.Background(), nil)
	checkReport(t, report, err, 2, 1, 1)
	if got := readFile(t, song); got != "&title=A\n&lv_4=12\n" {
		t.Errorf("extracted song = %q", got)
	}

	writeFile(t, song, "&title=Edited\n&lv_4=12\n")
	report, err = ExtractArchives(root).Run(context.Background(), nil)
	checkReport(t, report, err, 2, 0, 1)
	if got := readFile(t, song); !strings.Contains(got, "Edited") {
		t.Error("extracting again must not overwrite an existing folder")
	}
}

func TestDownloadPacks(t *testing.T) {
	root := t.TempDir()
	files := []drive.File{{Name: "a.adx"}, {Name: "broken.adx"}, {Name: "b.adx"}}

	paths, report, err := downloadPacks(context.Background(), fakeDownloader{}, files, root, nil)
	checkReport(t, report, err, 3, 2, 1)
	if len(paths) != 2 || filepath.Base(paths[1]) != "b.adx" {
		t.Errorf("paths = %v", paths)
	}
}

func TestExtractArchivesOnMissingFolder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := ExtractArchives(missing).Run(context.Background(), nil); err == nil {
		t.Error("ExtractArchives should fail on a missing folder")
	}
}

type copyDownloader struct {
	source string
}

func (d copyDownloader) DownloadFile(_ context.Context, file drive.File, destDir string) (string, error) {
	dest := filepath.Join(destDir, file.Name)
	data, err := os.ReadFile(d.source)
	if err != nil {
		return "", err
	}
	return dest, os.WriteFile(dest, data, 0o644)
}

func TestDownloadExtractsOnlyTheNewPacks(t *testing.T) {
	root := t.TempDir()
	fresh := buildPack(t, "fresh")
	writeFile(t, filepath.Join(root, "old.adx"), readFile(t, buildPack(t, "old")))

	steps := Download(root, copyDownloader{source: fresh}, []drive.File{{Name: "fresh.adx"}}, true)
	results := Run(context.Background(), steps, nil)
	if len(results) != 2 || results[0].Name != "download" || results[1].Name != "extract" {
		t.Fatalf("results = %+v, want download then extract", results)
	}
	for _, r := range results {
		if r.Err != nil || r.Report.Changed != 1 || len(r.Report.Errors) != 0 {
			t.Errorf("%s: %v %+v", r.Name, r.Err, r.Report)
		}
	}
	if !exists(filepath.Join(root, "fresh", "maidata.txt")) {
		t.Error("the new pack should be extracted")
	}
	if exists(filepath.Join(root, "old")) {
		t.Error("a pack that was already there should stay packed")
	}
}

func TestDownloadSkipsPacksAlreadyInTheFolder(t *testing.T) {
	root := t.TempDir()
	owned := filepath.Join(root, "owned.adx")
	original := readFile(t, buildPack(t, "owned"))
	writeFile(t, owned, original)
	var messages []string
	progress := func(event Event) { messages = append(messages, event.Message) }

	client := copyDownloader{source: buildPack(t, "other")}
	results := Run(context.Background(), Download(root, client, []drive.File{{Name: "owned.adx"}}, true), progress)
	if len(results) != 2 {
		t.Fatalf("results = %+v, want download then extract", results)
	}
	checkReport(t, results[0].Report, results[0].Err, 1, 0, 0)
	checkReport(t, results[1].Report, results[1].Err, 1, 1, 0)
	if readFile(t, owned) != original {
		t.Error("the local pack should not be replaced")
	}
	if want := "skipped " + owned + " already exists"; !slices.Contains(messages, want) {
		t.Errorf("messages = %q, want %q", messages, want)
	}
	if !exists(filepath.Join(root, "owned", "maidata.txt")) {
		t.Error("the local pack should be extracted")
	}
}

func buildPack(t *testing.T, name string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, name)
	writeFile(t, filepath.Join(dir, "maidata.txt"), "&title=A\n")
	dest := filepath.Join(root, name+".adx")
	if err := archive.Pack(context.Background(), dir, dest); err != nil {
		t.Fatal(err)
	}
	return dest
}
