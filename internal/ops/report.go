package ops

import "fmt"

// ProgressFunc is a function that reports progress of an operation.
type ProgressFunc func(line string)

// Report is a summary of the results of an operation.
type Report struct {
	Processed int
	Changed   int
	Errors    []error
}

// Summary returns the report.
func (r *Report) Summary() string {
	return fmt.Sprintf("processed %d, changed %d, errors %d", r.Processed, r.Changed, len(r.Errors))
}

// AddError records a per-item failure and reports it as progress.
func (r *Report) AddError(progress ProgressFunc, err error) {
	r.Errors = append(r.Errors, err)
	emit(progress, "ERROR: "+err.Error())
}

// emit calls progress if it is not nil.
func emit(progress ProgressFunc, line string) {
	if progress != nil {
		progress(line)
	}
}
