package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/yoru0/maidata/internal/archive"
	"github.com/yoru0/maidata/internal/drive"
)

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
	old, err := os.ReadFile(buildPack(t, "old"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "old.adx"), old, 0o644); err != nil {
		t.Fatal(err)
	}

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
	if _, err := os.Stat(filepath.Join(root, "fresh", "maidata.txt")); err != nil {
		t.Errorf("the new pack should be extracted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "old")); !os.IsNotExist(err) {
		t.Error("a pack that was already there should stay packed")
	}
}

func buildPack(t *testing.T, name string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "maidata.txt"), []byte("&title=A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, name+".adx")
	if err := archive.Pack(context.Background(), dir, dest); err != nil {
		t.Fatal(err)
	}
	return dest
}
