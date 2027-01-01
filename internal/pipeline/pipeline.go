package pipeline

import (
	"context"
	"fmt"

	"github.com/yoru0/maidata/internal/ops"
)

type Step struct {
	Name string
	Run  func(ctx context.Context, progress ops.ProgressFunc) (*ops.Report, error)
}

type Result struct {
	Name   string
	Report *ops.Report
	Err    error
}

func Run(ctx context.Context, steps []Step, progress ops.ProgressFunc) []Result {
	var results []Result
	for i, step := range steps {
		if err := ctx.Err(); err != nil {
			return append(results, Result{Name: step.Name, Err: err})
		}
		if progress != nil {
			progress(ops.Event{Message: fmt.Sprintf("step %d/%d: %s", i+1, len(steps), step.Name)})
		}
		report, err := step.Run(ctx, progress)
		results = append(results, Result{Name: step.Name, Report: report, Err: err})
		if err != nil {
			return results
		}
	}
	return results
}
