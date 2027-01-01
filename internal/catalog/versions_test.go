package catalog

import (
	"errors"
	"slices"
	"testing"

	"github.com/yoru0/maidata/internal/drive"
)

func TestListVersionsKeepsOnlyUsableFolders(t *testing.T) {
	const folder = "application/vnd.google-apps.folder"
	lister := fakeLister{files: []drive.File{
		{Name: "02. maimai PLUS", MimeType: folder},
		{Name: "pack.adx"},
		{Name: "legacy_maidata (Do Not Download)", MimeType: folder},
		{Name: "01. maimai", MimeType: folder},
	}}
	got, err := ListVersions(t.Context(), lister, "folder-id")
	if err != nil {
		t.Fatal(err)
	}
	if want := []drive.File{{Name: "01. maimai", MimeType: folder}, {Name: "02. maimai PLUS", MimeType: folder}}; !slices.Equal(got, want) {
		t.Errorf("versions = %v, want %v", got, want)
	}
}

func TestListVersionsErrors(t *testing.T) {
	_, err := ListVersions(t.Context(), fakeLister{files: []drive.File{{Name: "a.adx"}}}, "folder-id")
	if want := "drive folder folder-id has no version folders"; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	offline := errors.New("offline")
	if _, err := ListVersions(t.Context(), fakeLister{err: offline}, "folder-id"); err != offline {
		t.Errorf("err = %v, want offline unchanged", err)
	}
}
