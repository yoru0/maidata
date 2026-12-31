package ops

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/library"
)

type ConstantSource interface {
	Constant(title string, level chart.Level) (float64, bool)
}

var constantPrefix = regexp.MustCompile(`^\[\d+\.\d\]\s*`)

func AddConstants(ctx context.Context, chartsDir string, source ConstantSource, progress ProgressFunc) (*Report, error) {
	return forEachSong(ctx, chartsDir, "add constants", progress, func(song library.Song, c *chart.Chart) (string, error) {
		highest, ok := c.GetMaxLevel()
		if !ok {
			return "", errors.New("no readable levels")
		}
		constant, ok := source.Constant(c.GetTitle(), highest)
		if !ok {
			return "", fmt.Errorf("no constant found for %q level %s", c.GetTitle(), highest)
		}

		name := constantPrefix.ReplaceAllString(c.GetArtist(), "")
		artist := strings.TrimSpace(fmt.Sprintf("[%.1f] %s", constant, name))
		if artist == c.GetArtist() {
			return "", nil
		}
		c.Set("artist", artist)
		return "artist is now " + artist, writeSong(song, c)
	})
}
