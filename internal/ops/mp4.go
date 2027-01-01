package ops

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/yoru0/maidata/internal/library"
)

func DeleteMP4(chartsDir string) Step {
	const name = "delete mp4"
	return Step{Name: name, Deletes: true, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
		if _, err := os.ReadDir(chartsDir); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		report := &Report{}
		err := filepath.WalkDir(chartsDir, func(path string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				report.addError(progress, err)
				return nil
			}
			if d.IsDir() && d.Name() == library.IncomingDirName {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".mp4") {
				return nil
			}
			report.Processed++
			if err := os.Remove(path); err != nil {
				report.addError(progress, err)
				return nil
			}
			report.Changed++
			emit(progress, "deleted "+strings.TrimPrefix(path, chartsDir+string(filepath.Separator)))
			return nil
		})
		if err != nil {
			return report, fmt.Errorf("%s: %w", name, err)
		}
		return report, nil
	}}
}
