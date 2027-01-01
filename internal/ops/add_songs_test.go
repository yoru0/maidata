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
	"github.com/yoru0/maidata/internal/library"
)

const messySong = "&title=A\n&artist=X\n&demo_seek=1\n&lv_4=13\n&lv_5=14\n"

func TestAddNewSongs(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "Owned", messySong)
	source.addSong("v1", "New", messySong)
	source.addSong("v1", "Low", "&title=B\n&lv_5=13\n")
	source.folders["v1/New"] = append(source.folders["v1/New"], drive.File{ID: "video", Name: "pv.MP4", Size: "9000000"})
	root := t.TempDir()
	owned := writeSongFile(t, filepath.Join(root, "01. maimai"), "Owned", messySong)
	pack := filepath.Join(root, outputDirName, "01. maimai.adx")
	writeFile(t, pack, "old pack")
	writeFile(t, filepath.Join(root, library.IncomingDirName, "leftover", "maidata.txt"), messySong)

	var events []Event
	plan := checkVersions(t, root, source, allOptions(), &events, version1)
	if want := (Event{Message: "01. maimai: 1 new song, 0 MB"}); !slices.Contains(events, want) {
		t.Errorf("events = %v, want %v", events, want)
	}
	if exists(filepath.Join(root, "01. maimai", "New")) {
		t.Fatal("checking should not download songs")
	}

	results := Run(t.Context(), AddNewSongs(plan, source, allOptions(), fetchFrom(fakeSource{"A": 14.2})), nil)
	if len(results) != 2 || results[0].Name != "get exact levels" || results[1].Name != "01. maimai" {
		t.Fatalf("results = %+v", results)
	}
	checkReport(t, results[1].Report, results[1].Err, 1, 1, 0)
	added := filepath.Join(root, "01. maimai", "New")
	if got, want := readFile(t, filepath.Join(added, "maidata.txt")), "&title=A\n&artist=[14.2] X\n&lv_5=14\n"; got != want {
		t.Errorf("chart = %q, want %q", got, want)
	}
	if readFile(t, filepath.Join(added, "track.mp3")) != "music" || exists(filepath.Join(added, "pv.MP4")) {
		t.Error("the music should be downloaded and the video left out")
	}
	if slices.Contains(source.read, "video") {
		t.Error("the video should not be downloaded")
	}
	if readFile(t, owned) != messySong {
		t.Error("an existing song should not be changed")
	}
	expectPackedSongs(t, pack, "New", "Owned")
	expectNoLeftovers(t, root)
}

func TestAddNewSongsWithoutOptions(t *testing.T) {
	source := newFakeDrive()
	low := "&title=A\n&demo_seek=1\n&lv_5=3\n"
	source.addSong("v1", "Low", low)
	source.folders["v1/Low"] = append(source.folders["v1/Low"], drive.File{ID: "video", Name: "pv.mp4"})
	source.contents["video"] = "video"
	root := t.TempDir()
	plan := checkVersions(t, root, source, AddOptions{}, nil, version1)
	steps := AddNewSongs(plan, source, AddOptions{}, func(context.Context) (ConstantSource, error) {
		t.Error("exact levels should not be fetched")
		return nil, errors.New("unexpected")
	})
	results := Run(t.Context(), steps, nil)
	checkReport(t, results[0].Report, results[0].Err, 1, 1, 0)
	song := filepath.Join(root, "01. maimai", "Low")
	if readFile(t, filepath.Join(song, "maidata.txt")) != low || !exists(filepath.Join(song, "pv.mp4")) {
		t.Error("the song should be added as it is")
	}
	if exists(filepath.Join(root, outputDirName)) {
		t.Error("no pack should be created")
	}
}

func TestAddNewSongsExtractsPackedVersion(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "New", messySong)
	root := packedLibrary(t, "01. maimai", "Packed")
	plan := checkVersions(t, root, source, allOptions(), nil, version1)
	results := Run(t.Context(), AddNewSongs(plan, source, allOptions(), fetchFrom(fakeSource{"A": 14.2})), nil)
	checkReport(t, results[1].Report, results[1].Err, 1, 1, 0)
	if got := readFile(t, filepath.Join(root, "01. maimai", "Packed", "maidata.txt")); got != "&title=Packed\n&lv_5=14\n" {
		t.Errorf("packed song = %q, want it unchanged", got)
	}
	expectPackedSongs(t, filepath.Join(root, outputDirName, "01. maimai.adx"), "New", "Packed")
}

func TestAddNewSongsLeavesCompleteVersionsAlone(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "Packed", messySong)
	root := packedLibrary(t, "01. maimai", "Packed")
	plan := checkVersions(t, root, source, allOptions(), nil, version1)
	if steps := AddNewSongs(plan, source, allOptions(), fetchFrom(nil)); len(steps) != 0 {
		t.Errorf("got %d steps, want none", len(steps))
	}
	if exists(filepath.Join(root, "01. maimai")) {
		t.Error("a complete pack should stay packed")
	}
}

func TestAddNewSongsSkipsIncompleteSongs(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "Good", messySong)
	source.addSong("v1", "Broken", messySong)
	delete(source.contents, "v1/Broken/track")
	root := t.TempDir()
	plan := checkVersions(t, root, source, allOptions(), nil, version1)
	results := Run(t.Context(), AddNewSongs(plan, source, allOptions(), fetchFrom(fakeSource{"A": 14.2})), nil)
	checkReport(t, results[1].Report, results[1].Err, 2, 1, 1)
	if exists(filepath.Join(root, "01. maimai", "Broken")) {
		t.Error("an incomplete song should not be added")
	}
	expectPackedSongs(t, filepath.Join(root, outputDirName, "01. maimai.adx"), "Good")
	expectNoLeftovers(t, root)
}

func TestAddNewSongsTakesSongsBackWhenPackingFails(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "New", messySong)
	root := t.TempDir()
	plan := checkVersions(t, root, source, allOptions(), nil, version1)
	writeFile(t, filepath.Join(root, outputDirName), "a file where the folder should be")
	results := Run(t.Context(), AddNewSongs(plan, source, allOptions(), fetchFrom(fakeSource{"A": 14.2})), nil)
	checkReport(t, results[1].Report, results[1].Err, 1, 0, 1)
	if exists(filepath.Join(root, "01. maimai")) {
		t.Error("the song should be taken back so that the next run tries again")
	}
	expectNoLeftovers(t, root)
}

func TestAddNewSongsStopsBeforeDownloadingWithoutExactLevels(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "New", messySong)
	root := t.TempDir()
	plan := checkVersions(t, root, source, allOptions(), nil, version1)
	offline := errors.New("offline")
	results := Run(t.Context(), AddNewSongs(plan, source, allOptions(), func(context.Context) (ConstantSource, error) { return nil, offline }), nil)
	if len(results) != 1 || !errors.Is(results[0].Err, offline) || exists(filepath.Join(root, "01. maimai")) {
		t.Errorf("results = %+v, want it to stop at the first step", results)
	}
}

func TestAddNewSongsCanceled(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "First", messySong)
	source.addSong("v2", "Second", messySong)
	root := t.TempDir()
	version2 := drive.File{ID: "v2", Name: "02. maimai PLUS", MimeType: folderType}
	plan := checkVersions(t, root, source, allOptions(), nil, version1, version2)
	ctx, cancel := context.WithCancel(t.Context())
	progress := func(event Event) {
		if strings.HasPrefix(event.Message, "downloaded Second") {
			cancel()
		}
	}
	results := Run(ctx, AddNewSongs(plan, source, allOptions(), fetchFrom(fakeSource{"A": 14.2})), progress)
	if last := results[len(results)-1]; last.Name != "02. maimai PLUS" || !errors.Is(last.Err, context.Canceled) {
		t.Errorf("last result = %+v, want the second version canceled", last)
	}
	if !exists(filepath.Join(root, "01. maimai", "First")) || exists(filepath.Join(root, "02. maimai PLUS")) {
		t.Error("only the finished version should be added")
	}
	expectNoLeftovers(t, root)
}

func TestCheckContinuesAfterAFailedVersion(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "New", messySong)
	unusable := drive.File{ID: "bad", Name: "..", MimeType: folderType}
	plan := &AddPlan{}
	report, err := CheckNewSongs(t.TempDir(), source, []drive.File{unusable, version1}, allOptions(), plan).Run(t.Context(), nil)
	checkReport(t, report, err, 1, 0, 1)
	if plan.IsEmpty() {
		t.Error("the other version should still be checked")
	}
}

func TestCanceledCheckPlansNothing(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "New", messySong)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	plan := &AddPlan{}
	_, err := CheckNewSongs(t.TempDir(), source, []drive.File{version1}, allOptions(), plan).Run(ctx, nil)
	if !errors.Is(err, context.Canceled) || !plan.IsEmpty() {
		t.Errorf("err = %v, empty = %t, want canceled and empty", err, plan.IsEmpty())
	}
}

func TestOtherOperationsIgnoreUnfinishedDownloads(t *testing.T) {
	root := t.TempDir()
	video := filepath.Join(root, library.IncomingDirName, "song", "pv.mp4")
	writeFile(t, video, "video")
	report, err := DeleteMP4(root).Run(t.Context(), nil)
	checkReport(t, report, err, 0, 0, 0)
	if !exists(video) {
		t.Error("an unfinished download should be left alone")
	}
}

func allOptions() AddOptions {
	return AddOptions{Minimum: level14, RemoveSongs: true, RemoveSlots: true, DeleteMP4: true, RemoveDemoSeek: true, AddConstants: true, Pack: true}
}

func checkVersions(t *testing.T, root string, source SongSource, options AddOptions, events *[]Event, versions ...drive.File) *AddPlan {
	t.Helper()
	plan := &AddPlan{}
	var progress ProgressFunc
	if events != nil {
		progress = recordEvents(events)
	}
	report, err := CheckNewSongs(root, source, versions, options, plan).Run(t.Context(), progress)
	if err != nil || len(report.Errors) != 0 {
		t.Fatalf("check failed: %v, %+v", err, report)
	}
	return plan
}

func expectPackedSongs(t *testing.T, pack string, want ...string) {
	t.Helper()
	if got, err := archive.SongFolders(pack); err != nil || !slices.Equal(got, want) {
		t.Errorf("packed songs = %q, %v, want %q", got, err, want)
	}
}

func expectNoLeftovers(t *testing.T, root string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(root, library.IncomingDirName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("unfinished downloads should be cleared: %v", err)
	}
}

func TestCheckNewSongsSkipsUtageWithoutOptions(t *testing.T) {
	source := newFakeDrive()
	source.addSong("v1", "low", "&title=A\n&lv_5=1\n")
	source.addSong("v1", "utage", "&title=A\n&lv_7=宴\n")
	var plan AddPlan
	report, err := CheckNewSongs(t.TempDir(), source, []drive.File{version1}, AddOptions{}, &plan).Run(t.Context(), nil)
	checkReport(t, report, err, 2, 0, 0)
	if len(plan.versions) != 1 || !slices.Equal(songNames(plan.versions[0].songs), []string{"low"}) {
		t.Errorf("plan = %v, want only low", plan.versions)
	}
}
