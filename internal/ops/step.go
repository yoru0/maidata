package ops

import (
	"context"
	"fmt"
)

type Step struct {
	Name    string
	Deletes bool
	Run     func(ctx context.Context, progress ProgressFunc) (*Report, error)
}

type Result struct {
	Name   string
	Report *Report
	Err    error
}

func Run(ctx context.Context, steps []Step, progress ProgressFunc) []Result {
	var results []Result
	for i, step := range steps {
		if err := ctx.Err(); err != nil {
			return append(results, Result{Name: step.Name, Err: err})
		}
		emit(progress, fmt.Sprintf("step %d/%d: %s", i+1, len(steps), step.Name))
		report, err := step.Run(ctx, progress)
		results = append(results, Result{Name: step.Name, Report: report, Err: err})
		if err != nil {
			return results
		}
	}
	return results
}
