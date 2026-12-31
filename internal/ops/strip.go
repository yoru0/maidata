package ops

import (
	"context"
	"fmt"
	"strings"

	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/library"
)

func StripSlots(ctx context.Context, chartsDir string, minimum chart.Level, progress ProgressFunc) (*Report, error) {
	return forEachSong(ctx, chartsDir, "strip slots", progress, func(song library.Song, c *chart.Chart) (string, error) {
		var dropped []string
		slots := c.GetSlots()
		for _, slot := range slots {
			if !slot.Level.Atleast(minimum) {
				c.DeleteSlot(slot.Number)
				dropped = append(dropped, slot.Level.String())
			}
		}
		if len(dropped) == 0 {
			return "", nil
		}
		if len(dropped) == len(slots) && len(c.GetUnreadableSlots()) == 0 {
			return "", fmt.Errorf("unchanged: every level is below %s", minimum)
		}
		return "dropped levels " + strings.Join(dropped, ", "), writeSong(song, c)
	})
}
