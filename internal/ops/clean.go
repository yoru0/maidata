package ops

import "github.com/yoru0/maidata/internal/chart"

func Clean(chartsDir string, minimum chart.Level, fetch FetchConstants) []Step {
	return []Step{
		FilterSongs(chartsDir, minimum),
		DeleteMP4(chartsDir),
		RemoveDemoSeek(chartsDir),
		StripSlots(chartsDir, minimum),
		AddConstants(chartsDir, fetch),
	}
}
