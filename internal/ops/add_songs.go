package ops

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/yoru0/maidata/internal/archive"
	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/library"
)

type AddOptions struct {
	Minimum        chart.Level
	RemoveSongs    bool
	RemoveSlots    bool
	DeleteMP4      bool
	RemoveDemoSeek bool
	AddConstants   bool
	Pack           bool
}

type AddPlan struct {
	chartsDir string
	versions  []versionPlan
}

type versionPlan struct {
	name  string
	songs []RemoteSong
}

func (o AddOptions) NeedsLevel() bool {
	return o.RemoveSongs || o.RemoveSlots
}

func (p *AddPlan) IsEmpty() bool {
	return len(p.versions) == 0
}

func CheckNewSongs(chartsDir string, source SongSource, versions []drive.File, options AddOptions, plan *AddPlan) Step {
	const name = "check for new songs"
	return Step{Name: name, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
		report := &Report{}
		found := AddPlan{chartsDir: chartsDir}
		var summaries []string
		for _, version := range versions {
			emit(progress, "checking "+version.Name)
			songs, err := planVersion(ctx, chartsDir, source, version, options, report, prefixed(progress, version.Name))
			if ctx.Err() != nil {
				return report, fmt.Errorf("%s: %w", name, ctx.Err())
			}
			if errors.Is(err, drive.ErrBlocked) {
				return report, fmt.Errorf("%s: %w", version.Name, err)
			}
			if err != nil {
				report.addError(progress, fmt.Errorf("%s: %w", version.Name, err))
				continue
			}
			summaries = append(summaries, version.Name+": "+describeSongs(songs))
			if len(songs) > 0 {
				found.versions = append(found.versions, versionPlan{name: version.Name, songs: songs})
			}
		}
		for _, summary := range summaries {
			emit(progress, summary)
		}
		*plan = found
		return report, nil
	}}
}

func AddNewSongs(plan *AddPlan, client Downloader, options AddOptions, fetch FetchConstants) []Step {
	if plan.IsEmpty() {
		return nil
	}
	var steps []Step
	var constants ConstantSource
	if options.AddConstants {
		steps = append(steps, Step{Name: "get exact levels", Run: func(ctx context.Context, _ ProgressFunc) (*Report, error) {
			source, err := fetch(ctx)
			if err != nil {
				return nil, err
			}
			constants = source
			return &Report{}, nil
		}})
	}
	for _, version := range plan.versions {
		steps = append(steps, Step{Name: version.name, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
			return addVersion(ctx, plan.chartsDir, client, version, options, constants, progress)
		}})
	}
	return steps
}

func planVersion(ctx context.Context, chartsDir string, source SongSource, version drive.File, options AddOptions, report *Report, progress ProgressFunc) ([]RemoteSong, error) {
	songs, found, err := FindMissingSongs(ctx, source, chartsDir, version, progress)
	if found != nil {
		report.Processed += found.Processed
		report.Errors = append(report.Errors, found.Errors...)
	}
	if err != nil {
		return nil, err
	}
	songs, selected, err := SelectSongs(ctx, source, songs, options, progress)
	report.Errors = append(report.Errors, selected.Errors...)
	if err != nil {
		return nil, err
	}
	if options.DeleteMP4 {
		for i, song := range songs {
			songs[i] = song.withoutVideos()
		}
	}
	return songs, nil
}

func addVersion(ctx context.Context, chartsDir string, client Downloader, version versionPlan, options AddOptions, constants ConstantSource, progress ProgressFunc) (report *Report, err error) {
	report = &Report{Processed: len(version.songs)}
	incoming := filepath.Join(chartsDir, library.IncomingDirName)
	if err := os.RemoveAll(incoming); err != nil {
		return report, fmt.Errorf("clear unfinished downloads: %w", err)
	}
	defer func() {
		if removeErr := os.RemoveAll(incoming); removeErr != nil {
			report.addError(progress, fmt.Errorf("clear unfinished downloads: %w", removeErr))
		}
	}()

	songsDir := filepath.Join(incoming, "songs")
	start := time.Now()
	songs, stopped := downloadSongs(ctx, client, version.songs, songsDir, report, progress)
	if len(songs) == 0 {
		return report, stopped
	}
	defer func() {
		if err == nil {
			err = stopped
		}
	}()
	emit(progress, fmt.Sprintf("downloaded %s in %s", countSongs(len(songs)), FormatElapsed(time.Since(start))))

	for _, step := range cleaningSteps(songsDir, options, constants) {
		cleaned, err := step.Run(ctx, progress)
		if cleaned != nil {
			report.Errors = append(report.Errors, cleaned.Errors...)
		}
		if err != nil {
			return report, finish(ctx, report, progress, err)
		}
	}

	name, err := localName(version.name)
	if err != nil {
		return report, finish(ctx, report, progress, err)
	}
	versionDir := filepath.Join(chartsDir, name)
	pack := packPath(chartsDir, name)
	if err := unpackVersion(ctx, pack, versionDir, filepath.Join(incoming, "pack")); err != nil {
		return report, finish(ctx, report, progress, err)
	}
	added := moveSongs(songs, songsDir, versionDir, report, progress)
	if options.Pack && len(added) > 0 {
		start := time.Now()
		if err := archive.Repack(ctx, versionDir, pack); err != nil {
			moveSongs(added, versionDir, songsDir, report, progress)
			os.Remove(versionDir)
			return report, finish(ctx, report, progress, fmt.Errorf("no songs added: %w", err))
		}
		emit(progress, fmt.Sprintf("created %s in %s", pack, FormatElapsed(time.Since(start))))
	}
	for _, song := range added {
		report.Changed++
		emit(progress, "added "+song.Name)
	}
	return report, nil
}

func finish(ctx context.Context, report *Report, progress ProgressFunc, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	report.addError(progress, err)
	return nil
}

func cleaningSteps(songsDir string, options AddOptions, constants ConstantSource) []Step {
	var steps []Step
	if options.RemoveDemoSeek {
		steps = append(steps, RemoveDemoSeek(songsDir))
	}
	if options.RemoveSlots {
		steps = append(steps, StripSlots(songsDir, options.Minimum))
	}
	if options.AddConstants {
		steps = append(steps, AddConstants(songsDir, func(context.Context) (ConstantSource, error) { return constants, nil }))
	}
	return steps
}

func unpackVersion(ctx context.Context, pack, versionDir, tempDir string) error {
	folders, err := songFolders(versionDir)
	if err != nil || len(folders) > 0 {
		return err
	}
	if _, err := os.Stat(pack); errors.Is(err, os.ErrNotExist) {
		return os.MkdirAll(versionDir, 0o755)
	}
	extracted, err := archive.Extract(ctx, pack, tempDir)
	if err != nil {
		return err
	}
	if err := os.Remove(versionDir); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Rename(extracted, versionDir)
}

func moveSongs(songs []RemoteSong, from, to string, report *Report, progress ProgressFunc) []RemoteSong {
	var moved []RemoteSong
	for _, song := range songs {
		dest := filepath.Join(to, song.Name)
		if _, err := os.Lstat(dest); err == nil {
			report.addError(progress, fmt.Errorf("%s: %s already exists", song.Name, dest))
			continue
		}
		if err := os.Rename(filepath.Join(from, song.Name), dest); err != nil {
			report.addError(progress, fmt.Errorf("%s: %w", song.Name, err))
			continue
		}
		moved = append(moved, song)
	}
	return moved
}

func describeSongs(songs []RemoteSong) string {
	if len(songs) == 0 {
		return "nothing new"
	}
	var size int64
	for _, song := range songs {
		for _, file := range song.Files {
			size += file.ByteSize()
		}
	}
	return fmt.Sprintf("%s, %d MB", countNewSongs(len(songs)), size/1_000_000)
}

func countNewSongs(count int) string {
	if count == 1 {
		return "1 new song"
	}
	return fmt.Sprintf("%d new songs", count)
}

func countSongs(count int) string {
	if count == 1 {
		return "1 song"
	}
	return fmt.Sprintf("%d songs", count)
}

func prefixed(progress ProgressFunc, prefix string) ProgressFunc {
	if progress == nil {
		return nil
	}
	return func(event Event) {
		event.Message = prefix + ": " + event.Message
		progress(event)
	}
}
