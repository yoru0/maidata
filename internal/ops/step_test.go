package ops

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yoru0/maidata/internal/chart"
)

func step(name string, err error, ran *[]string) Step {
	return Step{Name: name, Run: func(context.Context, ProgressFunc) (*Report, error) {
		*ran = append(*ran, name)
		return &Report{}, err
	}}
}

func TestRunStopsAfterFailedStep(t *testing.T) {
	var ran []string
	boom := errors.New("boom")
	results := Run(context.Background(), []Step{
		step("one", nil, &ran), step("two", boom, &ran), step("three", nil, &ran),
	}, nil)

	if !slices.Equal(ran, []string{"one", "two"}) {
		t.Errorf("ran = %v", ran)
	}
	if len(results) != 2 || !errors.Is(results[1].Err, boom) {
		t.Errorf("results = %+v", results)
	}
}

func TestRunCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var ran []string
	results := Run(ctx, []Step{step("one", nil, &ran)}, nil)
	if len(ran) != 0 || len(results) != 1 || !errors.Is(results[0].Err, context.Canceled) {
		t.Errorf("ran = %v, results = %+v", ran, results)
	}
}

func TestClean(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"high/maidata.txt": "&title=High\n&artist=X\n&demo_seek=1\n&lv_4=12\n&inote_4=1,\n&lv_5=14\n&inote_5=2,\n",
		"high/track.mp4":   "video",
		"low/maidata.txt":  "&title=Low\n&artist=Y\n&lv_4=12\n&inote_4=1,\n",
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	fetch := fetchFrom(fakeSource{"High": 14.2})
	var events []Event
	results := Run(context.Background(), Clean(root, chart.Level{Base: 14}, fetch), recordEvents(&events))

	if len(results) != 5 {
		t.Fatalf("got %d results, want 5", len(results))
	}
	for _, r := range results {
		if r.Err != nil || len(r.Report.Errors) != 0 {
			t.Errorf("%s: %v %+v", r.Name, r.Err, r.Report)
		}
	}
	got, err := os.ReadFile(filepath.Join(root, "high", "maidata.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "&title=High\n&artist=[14.2] X\n&lv_5=14\n&inote_5=2,\n"; string(got) != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	for _, gone := range []string{"low", "high/track.mp4"} {
		if _, err := os.Stat(filepath.Join(root, gone)); !os.IsNotExist(err) {
			t.Errorf("%s should be gone", gone)
		}
	}
	if !slices.Contains(events, Event{Message: "step 5/5: add constants"}) {
		t.Errorf("progress is missing the step header: %v", events)
	}
}

func TestConstantsStepReportsFetchFailure(t *testing.T) {
	offline := errors.New("offline")
	fetch := func(context.Context) (ConstantSource, error) { return nil, offline }
	results := Run(context.Background(), []Step{AddConstants(t.TempDir(), fetch)}, nil)
	if !errors.Is(results[0].Err, offline) {
		t.Errorf("err = %v, want offline", results[0].Err)
	}
}

func TestOnlyDeletingStepsAreMarked(t *testing.T) {
	root := t.TempDir()
	fetch := fetchFrom(fakeSource{})
	steps := []Step{
		FilterSongs(root, level14),
		StripSlots(root, level14),
		DeleteMP4(root),
		RemoveDemoSeek(root),
		AddConstants(root, fetch),
		Validate(root),
		ExtractArchives(root),
		PackFolders(root),
	}
	steps = append(steps, Download(root, fakeDownloader{}, nil, true)...)

	var names, deleting []string
	for _, s := range steps {
		names = append(names, s.Name)
		if s.Deletes {
			deleting = append(deleting, s.Name)
		}
	}
	wantNames := []string{
		"filter songs", "strip slots", "delete mp4", "remove demo seek", "add constants",
		"validate", "extract", "pack", "download", "extract",
	}
	if !slices.Equal(names, wantNames) {
		t.Errorf("names = %q, want %q", names, wantNames)
	}
	if want := []string{"filter songs", "strip slots", "delete mp4"}; !slices.Equal(deleting, want) {
		t.Errorf("deleting steps = %q, want %q", deleting, want)
	}
}
