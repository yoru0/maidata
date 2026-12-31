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

const OutputDirName = "output"

type Downloader interface {
	DownloadFile(ctx context.Context, file drive.File, destDir string) (string, error)
}

func DownloadPacks(ctx context.Context, client Downloader, files []drive.File, chartsDir string, progress ProgressFunc) ([]string, *Report, error) {
	report := &Report{}
	var paths []string
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return paths, report, fmt.Errorf("download: %w", err)
		}
		report.Processed++
		emit(progress, fmt.Sprintf("downloading %s (%d MB)", file.Name, file.ByteSize()/1_000_000))
		path, err := client.DownloadFile(ctx, file, chartsDir)
		if err != nil {
			report.AddError(progress, err)
			continue
		}
		report.Changed++
		paths = append(paths, path)
		emit(progress, "saved "+path)
	}
	return paths, report, ctx.Err()
}

func ExtractArchives(ctx context.Context, chartsDir string, progress ProgressFunc) (*Report, error) {
	entries, err := os.ReadDir(chartsDir)
	if err != nil {
		return nil, fmt.Errorf("extract: %w", err)
	}
	var paths []string
	for _, entry := range entries {
		if !entry.IsDir() && archive.IsArchive(entry.Name()) {
			paths = append(paths, filepath.Join(chartsDir, entry.Name()))
		}
	}
	return ExtractFiles(ctx, paths, chartsDir, progress)
}

func ExtractFiles(ctx context.Context, paths []string, chartsDir string, progress ProgressFunc) (*Report, error) {
	report := &Report{}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return report, fmt.Errorf("extract: %w", err)
		}
		report.Processed++
		dir, err := archive.Extract(ctx, path, chartsDir)
		switch {
		case errors.Is(err, archive.ErrExists):
			emit(progress, "skipped "+err.Error())
		case err != nil:
			report.AddError(progress, err)
		default:
			report.Changed++
			emit(progress, fmt.Sprintf("extracted %s into %s", filepath.Base(path), dir))
		}
	}
	return report, ctx.Err()
}

func PackFolders(ctx context.Context, chartsDir string, progress ProgressFunc) (*Report, error) {
	entries, err := os.ReadDir(chartsDir)
	if err != nil {
		return nil, fmt.Errorf("pack: %w", err)
	}

	report := &Report{}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return report, fmt.Errorf("pack: %w", err)
		}
		if !entry.IsDir() || entry.Name() == OutputDirName || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		dir := filepath.Join(chartsDir, entry.Name())
		songs, err := library.Scan(dir)
		if err != nil {
			report.AddError(progress, err)
			continue
		}
		if len(songs) == 0 {
			continue
		}

		report.Processed++
		dest := filepath.Join(chartsDir, OutputDirName, entry.Name()+".adx")
		err = archive.Pack(ctx, dir, dest)
		switch {
		case errors.Is(err, archive.ErrExists):
			emit(progress, "skipped "+err.Error())
		case err != nil:
			report.AddError(progress, err)
		default:
			report.Changed++
			emit(progress, "created "+dest)
		}
	}
	return report, ctx.Err()
}
