package ops

import (
	"context"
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

func downloadSongs(ctx context.Context, client Downloader, songs []RemoteSong, dir string, report *Report, progress ProgressFunc) []RemoteSong {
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
	forEachParallel(len(jobs), func(i int) {
		download := jobs[i].download
		mu.Lock()
		skip := download.err != nil
		mu.Unlock()
		if skip || ctx.Err() != nil {
			return
		}
		_, err := client.DownloadFile(ctx, jobs[i].file, filepath.Join(dir, download.song.Name))

		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			if download.err == nil {
				download.err = err
			}
			return
		}
		download.remaining--
		if download.remaining == 0 {
			finished++
			emit(progress, fmt.Sprintf("downloaded %s (%d of %d)", download.song.Name, finished, len(songs)))
		}
	})
	if ctx.Err() != nil {
		return nil
	}

	var complete []RemoteSong
	for _, download := range downloads {
		if download.err == nil {
			complete = append(complete, download.song)
			continue
		}
		report.addError(progress, fmt.Errorf("%s: not added: %w", download.song.Name, download.err))
		if err := os.RemoveAll(filepath.Join(dir, download.song.Name)); err != nil {
			report.addError(progress, err)
		}
	}
	return complete
}
