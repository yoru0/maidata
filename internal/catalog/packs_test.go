package catalog

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/yoru0/maidata/internal/drive"
)

type fakeLister struct {
	files []drive.File
	err   error
}

func (f fakeLister) ListFolder(context.Context, string) ([]drive.File, error) {
	return f.files, f.err
}

func TestListPacksKeepsOnlyArchives(t *testing.T) {
	lister := fakeLister{files: []drive.File{{Name: "a.adx"}, {Name: "folder"}, {Name: "b.zip"}, {Name: "notes.txt"}}}
	got, err := ListPacks(context.Background(), lister, "folder-id")
	if err != nil {
		t.Fatal(err)
	}
	if want := []drive.File{{Name: "a.adx"}, {Name: "b.zip"}}; !slices.Equal(got, want) {
		t.Errorf("packs = %v, want %v", got, want)
	}
}

func TestListPacksWithoutArchives(t *testing.T) {
	for _, files := range [][]drive.File{nil, {{Name: "notes.txt"}}} {
		_, err := ListPacks(context.Background(), fakeLister{files: files}, "folder-id")
		if want := "drive folder folder-id has no .adx or .zip files"; err == nil || err.Error() != want {
			t.Errorf("err = %v, want %q", err, want)
		}
	}
}

func TestListPacksReportsClientError(t *testing.T) {
	offline := errors.New("offline")
	if _, err := ListPacks(context.Background(), fakeLister{err: offline}, "folder-id"); err != offline {
		t.Errorf("err = %v, want offline unchanged", err)
	}
}
