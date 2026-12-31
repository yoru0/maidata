package ops

import "fmt"

type ProgressFunc func(line string)

type Report struct {
	Processed int
	Changed   int
	Errors    []error
}

func (r *Report) Summary() string {
	return fmt.Sprintf("processed %d, changed %d, errors %d", r.Processed, r.Changed, len(r.Errors))
}

func (r *Report) AddError(progress ProgressFunc, err error) {
	r.Errors = append(r.Errors, err)
	emit(progress, "ERROR: "+err.Error())
}

func emit(progress ProgressFunc, line string) {
	if progress != nil {
		progress(line)
	}
}
