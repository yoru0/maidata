package ops

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestRunTimesEachStep(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		boom := errors.New("boom")
		results := Run(t.Context(), []Step{
			slowStep("one", 2*time.Second, nil),
			slowStep("two", 3*time.Second, boom),
		}, nil)

		if len(results) != 2 {
			t.Fatalf("got %d results, want 2", len(results))
		}
		for i, want := range []time.Duration{2 * time.Second, 3 * time.Second} {
			if !results[i].Started || results[i].Elapsed != want {
				t.Errorf("%s: started = %t, elapsed = %v, want true and %v", results[i].Name, results[i].Started, results[i].Elapsed, want)
			}
		}
		if got, want := TotalElapsed(results), 5*time.Second; got != want {
			t.Errorf("TotalElapsed = %v, want %v", got, want)
		}
	})
}

func TestRunLeavesSkippedStepUntimed(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	canceling := Step{Name: "one", Run: func(context.Context, ProgressFunc) (*Report, error) {
		cancel()
		return &Report{}, nil
	}}

	results := Run(ctx, []Step{canceling, slowStep("two", time.Second, nil)}, nil)

	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if !results[0].Started {
		t.Error("the first step should be marked as started")
	}
	if results[1].Started || results[1].Elapsed != 0 {
		t.Errorf("skipped step: started = %t, elapsed = %v, want false and 0", results[1].Started, results[1].Elapsed)
	}
}

func TestFormatElapsed(t *testing.T) {
	tests := []struct {
		elapsed time.Duration
		want    string
	}{
		{0, "<1ms"},
		{999 * time.Microsecond, "<1ms"},
		{85*time.Millisecond + 400*time.Microsecond, "85ms"},
		{999*time.Millisecond + 600*time.Microsecond, "1s"},
		{1234 * time.Millisecond, "1.2s"},
		{72*time.Second + 340*time.Millisecond, "1m12.3s"},
	}
	for _, tt := range tests {
		if got := FormatElapsed(tt.elapsed); got != tt.want {
			t.Errorf("FormatElapsed(%v) = %q, want %q", tt.elapsed, got, tt.want)
		}
	}
}

func slowStep(name string, duration time.Duration, err error) Step {
	return Step{Name: name, Run: func(context.Context, ProgressFunc) (*Report, error) {
		time.Sleep(duration)
		return &Report{}, err
	}}
}
