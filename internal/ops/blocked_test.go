package ops

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yoru0/maidata/internal/drive"
)

var version2 = drive.File{ID: "v2", Name: "02. maimai PLUS", MimeType: folderType}

func TestCheckStopsWhenBlocked(t *testing.T) {
	source := newFakeDrive()
	for i := range 20 * parallelRequests {
		source.addSong("v1", fmt.Sprintf("song %d", i), messySong)
	}
	source.addSong("v2", "Other", messySong)
	source.blockAfter(0)

	plan := &AddPlan{}
	report, err := CheckNewSongs(t.TempDir(), source, []drive.File{version1, version2}, allOptions(), plan).Run(t.Context(), nil)
	if !errors.Is(err, drive.ErrBlocked) || !strings.Contains(err.Error(), version1.Name) {
		t.Errorf("err = %v, want blocked at %s", err, version1.Name)
	}
	if len(report.Errors) != 0 {
		t.Errorf("errors = %v, want the block reported once", report.Errors)
	}
	if !plan.IsEmpty() {
		t.Error("a blocked check should not offer a download")
	}
	if len(source.read) > parallelRequests {
		t.Errorf("sent %d requests, want at most %d", len(source.read), parallelRequests)
	}
}

func TestAddNewSongsStopsWhenBlocked(t *testing.T) {
	source := newFakeDrive()
	for i := range 10 * parallelRequests {
		source.addSong("v1", fmt.Sprintf("song %02d", i), messySong)
	}
	source.addSong("v2", "Other", messySong)
	root := t.TempDir()
	plan := checkVersions(t, root, source, allOptions(), nil, version1, version2)
	checked := len(source.read)
	const allowed = 4 * parallelRequests
	source.blockAfter(checked + allowed)

	var events []Event
	results := Run(t.Context(), AddNewSongs(plan, source, allOptions(), fetchFrom(fakeSource{"A": 14.2})), recordEvents(&events))
	last := results[len(results)-1]
	if last.Name != version1.Name || !errors.Is(last.Err, drive.ErrBlocked) {
		t.Fatalf("last result = %+v, want blocked at %s", last, version1.Name)
	}
	if last.Report.Changed == 0 || len(last.Report.Errors) != 0 {
		t.Errorf("changed %d, errors %v, want finished songs added and no errors", last.Report.Changed, last.Report.Errors)
	}
	folders, err := songFolders(filepath.Join(root, version1.Name))
	if err != nil || len(folders) != last.Report.Changed {
		t.Errorf("added folders = %q, %v, want %d", folders, err, last.Report.Changed)
	}
	for _, folder := range folders {
		if !exists(filepath.Join(root, version1.Name, folder, "track.mp3")) || !exists(filepath.Join(root, version1.Name, folder, "maidata.txt")) {
			t.Errorf("%s is incomplete", folder)
		}
	}
	expectPackedSongs(t, packPath(root, version1.Name), folders...)
	want := Event{Message: fmt.Sprintf("%d songs not downloaded", 10*parallelRequests-last.Report.Changed)}
	if !slices.Contains(events, want) {
		t.Errorf("events = %v, want %v", events, want)
	}
	if sent := len(source.read) - checked; sent > allowed+parallelRequests {
		t.Errorf("sent %d requests, want at most %d", sent, allowed+parallelRequests)
	}
	expectNoLeftovers(t, root)
}

func TestAddNewSongsStopsWhenBlockedFromTheStart(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "New", messySong)
	source.addSong("v2", "Other", messySong)
	root := t.TempDir()
	plan := checkVersions(t, root, source, allOptions(), nil, version1, version2)
	source.blockAfter(0)
	results := Run(t.Context(), AddNewSongs(plan, source, allOptions(), fetchFrom(fakeSource{"A": 14.2})), nil)
	if last := results[len(results)-1]; last.Name != version1.Name || !errors.Is(last.Err, drive.ErrBlocked) {
		t.Errorf("last result = %+v, want blocked at %s", last, version1.Name)
	}
	if exists(filepath.Join(root, version1.Name)) {
		t.Error("no version folder should be created")
	}
	expectNoLeftovers(t, root)
}

func TestDownloadPacksStopsWhenBlocked(t *testing.T) {
	client := &blockedDownloader{}
	_, report, err := downloadPacks(t.Context(), client, []drive.File{{Name: "a.adx"}, {Name: "b.adx"}}, t.TempDir(), nil)
	if !errors.Is(err, drive.ErrBlocked) || client.calls != 1 || len(report.Errors) != 0 {
		t.Errorf("err = %v after %d requests, errors %v, want blocked after 1", err, client.calls, report.Errors)
	}
}

type blockedDownloader struct {
	calls int
}

func (d *blockedDownloader) DownloadFile(context.Context, drive.File, string) (string, error) {
	d.calls++
	return "", fmt.Errorf("download: %w", drive.ErrBlocked)
}
