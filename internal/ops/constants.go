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

type FetchConstants func(ctx context.Context) (ConstantSource, error)

var constantPrefix = regexp.MustCompile(`^\[\d+\.\d\]\s*`)

func AddConstants(chartsDir string, fetch FetchConstants) Step {
	const name = "add constants"
	return Step{Name: name, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
		source, err := fetch(ctx)
		if err != nil {
			return nil, err
		}
		return forEachSong(ctx, chartsDir, name, progress, func(song library.Song, c *chart.Chart) (string, error) {
			highest, ok := c.GetMaxLevel()
			if !ok {
				return "", errors.New("no readable levels")
			}
			constant, ok := source.Constant(c.GetTitle(), highest)
			if !ok {
				return "", fmt.Errorf("no constant found for %q level %s", c.GetTitle(), highest)
			}

			bareArtist := constantPrefix.ReplaceAllString(c.GetArtist(), "")
			artist := strings.TrimSpace(fmt.Sprintf("[%.1f] %s", constant, bareArtist))
			if artist == c.GetArtist() {
				return "", nil
			}
			c.Set("artist", artist)
			return "artist is now " + artist, writeSong(song, c)
		})
	}}
}
