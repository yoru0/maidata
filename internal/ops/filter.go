package ops

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/library"
)

func FilterSongs(ctx context.Context, chartsDir string, minimum chart.Level, progress ProgressFunc) (*Report, error) {
	return forEachSong(ctx, chartsDir, "filter songs", progress, func(song library.Song, c *chart.Chart) (string, error) {
		highest, ok := c.GetMaxLevel()
		if ok && highest.Atleast(minimum) {
			return "", nil
		}
		if slots := c.GetUnreadableSlots(); len(slots) > 0 {
			return "", fmt.Errorf("kept: cannot read the level of slots %v", slots)
		}
		if !ok {
			return "", errors.New("kept: no levels found")
		}
		if err := checkOnlySong(song); err != nil {
			return "", err
		}
		if err := os.RemoveAll(song.Dir); err != nil {
			return "", err
		}
		return fmt.Sprintf("deleted, highest level %s is below %s", highest, minimum), nil
	})
}

func checkOnlySong(song library.Song) error {
	if song.Rel == "." {
		return errors.New("kept: the song is directly in the charts folder")
	}
	songs, err := library.Scan(song.Dir)
	if err != nil {
		return err
	}
	if len(songs) != 1 {
		return errors.New("kept: the folder contains other songs")
	}
	return nil
}
