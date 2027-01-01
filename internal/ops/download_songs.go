package ops

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/yoru0/maidata/internal/drive"
)

type songDownload struct {
	song      RemoteSong
	remaining int
	err       error
}

func downloadSongs(ctx context.Context, client Downloader, songs []RemoteSong, dir string, report *Report, progress ProgressFunc) ([]RemoteSong, error) {
	type job struct {
		download *songDownload
		file     drive.File
	}
	downloads := make([]*songDownload, len(songs))
	var jobs []job
	for i, song := range songs {
		downloads[i] = &songDownload{song: song, remaining: len(song.Files)}
		for _, file := range song.Files {
			jobs = append(jobs, job{download: downloads[i], file: file})
		}
	}

	var mu sync.Mutex
	finished := 0
	stopped := forEachParallel(ctx, len(jobs), func(ctx context.Context, i int) error {
		download := jobs[i].download
		mu.Lock()
		skip := download.err != nil
		mu.Unlock()
		if skip {
			return nil
		}
		_, err := client.DownloadFile(ctx, jobs[i].file, filepath.Join(dir, download.song.Name))

		mu.Lock()
		defer mu.Unlock()
		if ctx.Err() != nil || errors.Is(err, drive.ErrBlocked) {
			return err
		}
		if err != nil {
			if download.err == nil {
				download.err = err
			}
			return nil
		}
		download.remaining--
		if download.remaining == 0 {
			finished++
			emit(progress, fmt.Sprintf("downloaded %s (%d of %d)", download.song.Name, finished, len(songs)))
		}
		return nil
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var complete []RemoteSong
	missed := 0
	for _, download := range downloads {
		switch {
		case download.err != nil:
			report.addError(progress, fmt.Errorf("%s: not added: %w", download.song.Name, download.err))
		case download.remaining > 0:
			missed++
		default:
			complete = append(complete, download.song)
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, download.song.Name)); err != nil {
			report.addError(progress, err)
		}
	}
	if missed > 0 {
		emit(progress, countSongs(missed)+" not downloaded")
	}
	return complete, stopped
}
