package ops

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yoru0/maidata/internal/archive"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/library"
)

const outputDirName = "output"

const (
	downloadName = "download"
	extractName  = "extract"
)

type Downloader interface {
	DownloadFile(ctx context.Context, file drive.File, destDir string) (string, error)
}

func Download(chartsDir string, client Downloader, files []drive.File, extract bool) []Step {
	var paths []string
	steps := []Step{{Name: downloadName, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
		saved, report, err := downloadPacks(ctx, client, files, chartsDir, progress)
		paths = saved
		return report, err
	}}}
	if extract {
		steps = append(steps, Step{Name: extractName, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
			return extractFiles(ctx, paths, chartsDir, progress)
		}})
	}
	return steps
}

func ExtractArchives(chartsDir string) Step {
	return Step{Name: extractName, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
		entries, err := os.ReadDir(chartsDir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", extractName, err)
		}
		var paths []string
		for _, entry := range entries {
			if !entry.IsDir() && archive.IsArchive(entry.Name()) {
				paths = append(paths, filepath.Join(chartsDir, entry.Name()))
			}
		}
		return extractFiles(ctx, paths, chartsDir, progress)
	}}
}

func PackFolders(chartsDir string) Step {
	const name = "pack"
	return Step{Name: name, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
		entries, err := os.ReadDir(chartsDir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		report := &Report{}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return report, fmt.Errorf("%s: %w", name, err)
			}
			if !entry.IsDir() || entry.Name() == outputDirName || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			dir := filepath.Join(chartsDir, entry.Name())
			songs, err := library.Scan(dir)
			if err != nil {
				report.addError(progress, err)
				continue
			}
			if len(songs) == 0 {
				continue
			}

			report.Processed++
			dest := packPath(chartsDir, entry.Name())
			err = archive.Pack(ctx, dir, dest)
			switch {
			case errors.Is(err, archive.ErrExists):
				emit(progress, "skipped "+err.Error())
			case err != nil:
				report.addError(progress, err)
			default:
				report.Changed++
				emit(progress, "created "+dest)
			}
		}
		return report, ctx.Err()
	}}
}

func downloadPacks(ctx context.Context, client Downloader, files []drive.File, chartsDir string, progress ProgressFunc) ([]string, *Report, error) {
	report := &Report{}
	var paths []string
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return paths, report, fmt.Errorf("%s: %w", downloadName, err)
		}
		report.Processed++
		dest := filepath.Join(chartsDir, filepath.Base(file.Name))
		_, err := os.Stat(dest)
		if err == nil {
			paths = append(paths, dest)
			emit(progress, "skipped "+dest+" already exists")
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			report.addError(progress, err)
			continue
		}
		emit(progress, fmt.Sprintf("downloading %s (%d MB)", file.Name, file.ByteSize()/1_000_000))
		path, err := client.DownloadFile(ctx, file, chartsDir)
		if errors.Is(err, drive.ErrBlocked) {
			return paths, report, err
		}
		if err != nil {
			report.addError(progress, err)
			continue
		}
		report.Changed++
		paths = append(paths, path)
		emit(progress, "saved "+path)
	}
	return paths, report, ctx.Err()
}

func extractFiles(ctx context.Context, paths []string, chartsDir string, progress ProgressFunc) (*Report, error) {
	report := &Report{}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return report, fmt.Errorf("%s: %w", extractName, err)
		}
		report.Processed++
		dir, err := archive.Extract(ctx, path, chartsDir)
		switch {
		case errors.Is(err, archive.ErrExists):
			emit(progress, "skipped "+err.Error())
		case err != nil:
			report.addError(progress, err)
		default:
			report.Changed++
			emit(progress, fmt.Sprintf("extracted %s into %s", filepath.Base(path), dir))
		}
	}
	return report, ctx.Err()
}
