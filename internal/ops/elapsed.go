package ops

import "time"

func FormatElapsed(elapsed time.Duration) string {
	if elapsed < time.Millisecond {
		return "<1ms"
	}
	if elapsed < time.Second {
		return elapsed.Round(time.Millisecond).String()
	}
	return elapsed.Round(100 * time.Millisecond).String()
}

func TotalElapsed(results []Result) time.Duration {
	var total time.Duration
	for _, result := range results {
		total += result.Elapsed
	}
	return total
}
