package ops

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func DeleteMP4(ctx context.Context, chartsDir string, progress ProgressFunc) (*Report, error) {
	if _, err := os.ReadDir(chartsDir); err != nil {
		return nil, fmt.Errorf("delete mp4: %w", err)
	}

	report := &Report{}
	err := filepath.WalkDir(chartsDir, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			report.AddError(progress, err)
			return nil
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".mp4") {
			return nil
		}
		report.Processed++
		if err := os.Remove(path); err != nil {
			report.AddError(progress, err)
			return nil
		}
		report.Changed++
		emit(progress, "deleted "+strings.TrimPrefix(path, chartsDir+string(filepath.Separator)))
		return nil
	})
	if err != nil {
		return report, fmt.Errorf("delete mp4: %w", err)
	}
	return report, nil
}
