package drive

import (
	"bytes"
	"context"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

const (
	maxAttempts    = 5
	firstRetryWait = time.Second
	longestWait    = time.Minute
)

func shouldRetry(status int, body []byte) bool {
	switch {
	case status == http.StatusTooManyRequests, status >= http.StatusInternalServerError:
		return true
	case status == http.StatusForbidden:
		return bytes.Contains(body, []byte("rateLimitExceeded")) || bytes.Contains(body, []byte("userRateLimitExceeded"))
	}
	return false
}

func retryWait(header http.Header, attempt int) time.Duration {
	if seconds, err := strconv.Atoi(header.Get("Retry-After")); err == nil && seconds > 0 {
		return min(time.Duration(seconds)*time.Second, longestWait)
	}
	wait := firstRetryWait << (attempt - 1)
	return wait + rand.N(wait/2)
}

func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
