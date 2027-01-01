package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yoru0/maidata/internal/ops"
)

func TestResultsShowElapsedTime(t *testing.T) {
	report := &ops.Report{Processed: 1}
	problems := &ops.Report{Processed: 1, Errors: []error{errors.New("bad")}}
	tests := []struct {
		name   string
		result ops.Result
		want   string
	}{
		{"success", ops.Result{Report: report, Started: true, Elapsed: 1200 * time.Millisecond}, "errors 0 (1.2s)"},
		{"item errors", ops.Result{Report: problems, Started: true, Elapsed: 2 * time.Second}, "errors 1 (2s)"},
		{"failure", ops.Result{Err: errors.New("offline"), Started: true, Elapsed: 85 * time.Millisecond}, "offline (85ms)"},
		{"canceled", ops.Result{Report: report, Err: context.Canceled, Started: true, Elapsed: 3 * time.Second}, "errors 0 (3s)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resultLine(tt.result); !strings.Contains(got, tt.want) {
				t.Errorf("result line = %q, want it to contain %q", got, tt.want)
			}
		})
	}
	skipped := resultLine(ops.Result{Name: "two", Err: context.Canceled})
	if strings.Contains(skipped, "(") {
		t.Errorf("a step that never started shows a time: %q", skipped)
	}
}

func TestTotalTimeNeedsSeveralSteps(t *testing.T) {
	results := []ops.Result{
		{Name: "one", Report: &ops.Report{}, Started: true, Elapsed: time.Second},
		{Name: "two", Report: &ops.Report{}, Started: true, Elapsed: 2 * time.Second},
	}
	if got := finishedLines(results); !strings.Contains(got, "Total: 3s") {
		t.Errorf("results do not show the total:\n%s", got)
	}
	if got := finishedLines(results[:1]); strings.Contains(got, "Total") {
		t.Errorf("one step should not show a total:\n%s", got)
	}
}

func finishedLines(results []ops.Result) string {
	r, _ := runState{cancel: func() {}}.apply(runMsg{results: results, done: true})
	return strings.Join(r.lines, "\n")
}
