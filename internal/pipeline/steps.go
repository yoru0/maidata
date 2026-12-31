package pipeline

import (
	"context"

	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/ops"
)

type FetchConstants func(ctx context.Context) (ops.ConstantSource, error)

func Clean(chartsDir string, minimum chart.Level, fetch FetchConstants) []Step {
	return []Step{
		FilterSongs(chartsDir, minimum),
		DeleteMP4(chartsDir),
		RemoveDemoSeek(chartsDir),
		StripSlots(chartsDir, minimum),
		AddConstants(chartsDir, fetch),
	}
}

func Download(chartsDir string, client ops.Downloader, files []drive.File, extract bool) []Step {
	var paths []string
	steps := []Step{{Name: "download", Run: func(ctx context.Context, progress ops.ProgressFunc) (*ops.Report, error) {
		saved, report, err := ops.DownloadPacks(ctx, client, files, chartsDir, progress)
		paths = saved
		return report, err
	}}}
	if extract {
		steps = append(steps, Step{Name: "extract", Run: func(ctx context.Context, progress ops.ProgressFunc) (*ops.Report, error) {
			return ops.ExtractFiles(ctx, paths, chartsDir, progress)
		}})
	}
	return steps
}

func FilterSongs(chartsDir string, minimum chart.Level) Step {
	return Step{Name: "filter songs", Run: func(ctx context.Context, progress ops.ProgressFunc) (*ops.Report, error) {
		return ops.FilterSongs(ctx, chartsDir, minimum, progress)
	}}
}

func StripSlots(chartsDir string, minimum chart.Level) Step {
	return Step{Name: "strip slots", Run: func(ctx context.Context, progress ops.ProgressFunc) (*ops.Report, error) {
		return ops.StripSlots(ctx, chartsDir, minimum, progress)
	}}
}

func AddConstants(chartsDir string, fetch FetchConstants) Step {
	return Step{Name: "add constants", Run: func(ctx context.Context, progress ops.ProgressFunc) (*ops.Report, error) {
		source, err := fetch(ctx)
		if err != nil {
			return nil, err
		}
		return ops.AddConstants(ctx, chartsDir, source, progress)
	}}
}

func DeleteMP4(chartsDir string) Step {
	return folderStep("delete mp4", chartsDir, ops.DeleteMP4)
}

func RemoveDemoSeek(chartsDir string) Step {
	return folderStep("remove demo seek", chartsDir, ops.RemoveDemoSeek)
}

func Validate(chartsDir string) Step {
	return folderStep("validate", chartsDir, ops.Validate)
}

func Extract(chartsDir string) Step {
	return folderStep("extract", chartsDir, ops.ExtractArchives)
}

func Pack(chartsDir string) Step {
	return folderStep("pack", chartsDir, ops.PackFolders)
}

func folderStep(name, chartsDir string, run func(context.Context, string, ops.ProgressFunc) (*ops.Report, error)) Step {
	return Step{Name: name, Run: func(ctx context.Context, progress ops.ProgressFunc) (*ops.Report, error) {
		return run(ctx, chartsDir, progress)
	}}
}
