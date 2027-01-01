package ops

import (
	"context"

	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/library"
)

func RemoveDemoSeek(chartsDir string) Step {
	const name = "remove demo seek"
	return Step{Name: name, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
		return forEachSong(ctx, chartsDir, name, progress, func(song library.Song, c *chart.Chart) (string, error) {
			seek := c.Delete("demo_seek")
			length := c.Delete("demo_len")
			if !seek && !length {
				return "", nil
			}
			return "removed demo markers", writeSong(song, c)
		})
	}}
}
