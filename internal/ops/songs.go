package ops

import (
	"context"
	"fmt"
	"os"

	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/library"
)

type songFunc func(song library.Song, c *chart.Chart) (change string, err error)

func forEachSong(ctx context.Context, chartsDir, name string, progress ProgressFunc, visit songFunc) (*Report, error) {
	songs, err := library.Scan(chartsDir)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	report := &Report{}
	for _, song := range songs {
		if err := ctx.Err(); err != nil {
			return report, fmt.Errorf("%s: %w", name, err)
		}
		report.Processed++
		c, err := readSong(song)
		if err != nil {
			report.addError(progress, err)
			continue
		}
		change, err := visit(song, c)
		if err != nil {
			report.addError(progress, fmt.Errorf("%s: %w", song.Rel, err))
			continue
		}
		if change != "" {
			report.Changed++
			emit(progress, song.Rel+": "+change)
		}
	}
	return report, nil
}

func readSong(song library.Song) (*chart.Chart, error) {
	data, err := os.ReadFile(song.MaidataPath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", song.Rel, err)
	}
	c, err := chart.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", song.Rel, err)
	}
	return c, nil
}

func writeSong(song library.Song, c *chart.Chart) error {
	temp, err := os.CreateTemp(song.Dir, "maidata-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.Write(c.Bytes()); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), song.MaidataPath)
}
