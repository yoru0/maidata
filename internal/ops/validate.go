package ops

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/library"
)

func Validate(chartsDir string) Step {
	const name = "validate"
	return Step{Name: name, Run: func(ctx context.Context, progress ProgressFunc) (*Report, error) {
		return forEachSong(ctx, chartsDir, name, progress, func(_ library.Song, c *chart.Chart) (string, error) {
			if problems := findProblems(c); len(problems) > 0 {
				return "", errors.New(strings.Join(problems, "; "))
			}
			return "", nil
		})
	}}
}

func findProblems(c *chart.Chart) []string {
	var problems []string
	if strings.TrimSpace(c.GetTitle()) == "" {
		problems = append(problems, "no title")
	}

	slots := c.GetSlots()
	unreadable := c.GetUnreadableSlots()
	if len(slots) == 0 && len(unreadable) == 0 {
		problems = append(problems, "no levels")
	}
	for _, n := range unreadable {
		raw, _ := c.Get(fmt.Sprintf("lv_%d", n))
		problems = append(problems, fmt.Sprintf("slot %d has unreadable level %q", n, raw))
	}
	for _, slot := range slots {
		notes, _ := c.Get(fmt.Sprintf("inote_%d", slot.Number))
		if strings.TrimSpace(notes) == "" {
			problems = append(problems, fmt.Sprintf("slot %d has no notes", slot.Number))
		}
	}

	if bpm, ok := c.Get("wholebpm"); ok {
		if _, err := strconv.ParseFloat(strings.TrimSpace(bpm), 64); err != nil {
			problems = append(problems, fmt.Sprintf("BPM %q is not a number", bpm))
		}
	}
	return problems
}
