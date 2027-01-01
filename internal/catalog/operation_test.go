package catalog

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/ops"
)

func TestOperations(t *testing.T) {
	want := []struct {
		title       string
		description string
		input       Input
		browse      bool
		steps       []string
	}{
		{"Add new songs", "download missing songs from google drive, clean them, and pack them", InputVersions, false, []string{"check for new songs"}},
		{"Download and extract maidata", "download .adx packs from google drive and unpack them", InputFolder, false, []string{"download", "extract"}},
		{"Clean maidata", "filter songs, delete .mp4, remove demo seek, strip slots, add constants", InputLevel, false, []string{"filter songs", "delete mp4", "remove demo seek", "strip slots", "add constants"}},
		{"Download maidata", "download .adx packs from google drive", InputFolder, false, []string{"download"}},
		{"Extract maidata", "unpack .adx/.zip archives in the charts folder", InputNone, false, []string{"extract"}},
		{"Convert to .adx", "pack each version folder into charts/output", InputNone, false, []string{"pack"}},
		{"Filter songs", "delete song folders below a minimum level", InputLevel, false, []string{"filter songs"}},
		{"Delete .mp4", "remove background-video files", InputNone, false, []string{"delete mp4"}},
		{"Remove demo seek", "strip &demo_seek / &demo_len preview markers", InputNone, false, []string{"remove demo seek"}},
		{"Strip diff slots", "drop difficulty slots below a minimum level", InputLevel, false, []string{"strip slots"}},
		{"Add constants", "prefix &artist with internal level constants from zetaraku", InputNone, false, []string{"add constants"}},
		{"Validate maidata", "check every maidata.txt parses and is well-formed", InputNone, false, []string{"validate"}},
		{"Browse / list", "view the songs in the library", InputNone, true, nil},
	}
	operations := testOperations()
	if len(operations) != len(want) {
		t.Fatalf("got %d operations, want %d", len(operations), len(want))
	}
	for i, tt := range want {
		t.Run(tt.title, func(t *testing.T) {
			got := operations[i]
			if got.Title != tt.title || got.Description != tt.description {
				t.Errorf("texts = %q, %q, want %q, %q", got.Title, got.Description, tt.title, tt.description)
			}
			if got.Input != tt.input || got.Browse != tt.browse {
				t.Errorf("input = %d, browse = %t, want %d, %t", got.Input, got.Browse, tt.input, tt.browse)
			}
			if (got.Steps == nil) != tt.browse {
				t.Fatalf("has steps = %t, want %t", got.Steps != nil, !tt.browse)
			}
			if tt.browse {
				return
			}
			var names []string
			for _, step := range got.Steps(testRequest(t)) {
				names = append(names, step.Name)
			}
			if !slices.Equal(names, tt.steps) {
				t.Errorf("steps = %q, want %q", names, tt.steps)
			}
		})
	}
}

func TestConfirmationOfOperations(t *testing.T) {
	want := map[string]string{
		"Clean maidata":    "This deletes songs, difficulty slots below 13+, and all .mp4 files, then edits the remaining songs. You cannot undo it here.",
		"Filter songs":     "This deletes every song whose highest level is below 13+. You cannot undo it here.",
		"Strip diff slots": "This deletes every difficulty slot below 13+. You cannot undo it here.",
		"Delete .mp4":      "This deletes every .mp4 file. You cannot undo it here.",
	}
	for _, operation := range testOperations() {
		t.Run(operation.Title, func(t *testing.T) {
			wantWarning, wantNeeded := want[operation.Title]
			warning, needed := operation.Confirmation(testRequest(t))
			if needed != wantNeeded || warning != wantWarning {
				t.Errorf("Confirmation() = %q, %t, want %q, %t", warning, needed, wantWarning, wantNeeded)
			}
			if (operation.Warning != nil) != wantNeeded {
				t.Errorf("has its own warning = %t, want %t", operation.Warning != nil, wantNeeded)
			}
		})
	}
}

func TestConfirmationWithoutWording(t *testing.T) {
	const general = "This deletes files or data in the charts folder. You cannot undo it here."
	deleting := []ops.Step{{Name: "keep"}, {Name: "delete", Deletes: true}}
	tests := []struct {
		name        string
		warning     func(chart.Level) string
		steps       []ops.Step
		wantWarning string
		wantNeeded  bool
	}{
		{"no warning", nil, deleting, general, true},
		{"empty warning", func(chart.Level) string { return "" }, deleting, general, true},
		{"nothing deleted", func(chart.Level) string { return "unused" }, []ops.Step{{Name: "keep"}}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			operation := Operation{Warning: tt.warning, Steps: func(Request) []ops.Step { return tt.steps }}
			warning, needed := operation.Confirmation(testRequest(t))
			if warning != tt.wantWarning || needed != tt.wantNeeded {
				t.Errorf("Confirmation() = %q, %t, want %q, %t", warning, needed, tt.wantWarning, tt.wantNeeded)
			}
		})
	}
}

func TestConfirmationUsesTheRequest(t *testing.T) {
	operation := Operation{Steps: func(request Request) []ops.Step {
		return []ops.Step{{Name: "maybe", Deletes: len(request.Packs) > 0}}
	}}
	if _, needed := operation.Confirmation(Request{}); needed {
		t.Error("a request that deletes nothing should not need confirmation")
	}
	if _, needed := operation.Confirmation(testRequest(t)); !needed {
		t.Error("a request that deletes should need confirmation")
	}
}

func testOperations() []Operation {
	return Operations(func(context.Context) (ops.ConstantSource, error) {
		return nil, errors.New("no source in this test")
	})
}

func testRequest(t *testing.T) Request {
	t.Helper()
	return Request{
		ChartsDir: t.TempDir(),
		Minimum:   chart.Level{Base: 13, Plus: true},
		Packs:     []drive.File{{Name: "a.adx"}},
		Plan:      &ops.AddPlan{},
	}
}
