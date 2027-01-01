package drive

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type reply struct {
	status     int
	body       string
	retryAfter string
}

type scriptedTransport struct {
	replies []reply
	calls   int
}

func (s *scriptedTransport) RoundTrip(*http.Request) (*http.Response, error) {
	next := s.replies[min(s.calls, len(s.replies)-1)]
	s.calls++
	header := http.Header{}
	if next.retryAfter != "" {
		header.Set("Retry-After", next.retryAfter)
	}
	return &http.Response{
		StatusCode: next.status,
		Status:     http.StatusText(next.status),
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(next.body)),
	}, nil
}

func TestReadFileRetriesWhenDriveIsBusy(t *testing.T) {
	ok := reply{status: 200, body: "data"}
	tests := []struct {
		name      string
		replies   []reply
		wantCalls int
		wantErr   bool
		minWait   time.Duration
	}{
		{"too many requests", []reply{{status: 429}, {status: 429}, ok}, 3, false, 3 * time.Second},
		{"rate limit as forbidden", []reply{{status: 403, body: `{"reason":"userRateLimitExceeded"}`}, ok}, 2, false, time.Second},
		{"server error", []reply{{status: 503}, ok}, 2, false, time.Second},
		{"asked to wait", []reply{{status: 429, retryAfter: "20"}, ok}, 2, false, 20 * time.Second},
		{"never recovers", []reply{{status: 429}}, maxAttempts, true, 15 * time.Second},
		{"forbidden", []reply{{status: 403, body: "no access"}}, 1, true, 0},
		{"not found", []reply{{status: 404}}, 1, true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				transport := &scriptedTransport{replies: tt.replies}
				start := time.Now()
				data, err := scriptedClient(transport).ReadFile(t.Context(), File{ID: "a", Name: "a"})
				if (err != nil) != tt.wantErr {
					t.Fatalf("err = %v, want error %t", err, tt.wantErr)
				}
				if err == nil && string(data) != "data" {
					t.Errorf("data = %q", data)
				}
				if transport.calls != tt.wantCalls {
					t.Errorf("made %d requests, want %d", transport.calls, tt.wantCalls)
				}
				if waited := time.Since(start); waited < tt.minWait || waited > 2*tt.minWait {
					t.Errorf("waited %v, want %v to %v", waited, tt.minWait, 2*tt.minWait)
				}
			})
		})
	}
}

func TestRetryStopsWhenCanceled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		defer cancel()
		transport := &scriptedTransport{replies: []reply{{status: 429, retryAfter: "30"}}}
		start := time.Now()
		_, err := scriptedClient(transport).ReadFile(ctx, File{ID: "a", Name: "a"})
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 500*time.Millisecond {
			t.Errorf("err = %v after %v, want canceled after 500ms", err, time.Since(start))
		}
	})
}

func scriptedClient(transport http.RoundTripper) *Client {
	return &Client{httpClient: &http.Client{Transport: transport}, baseURL: "http://drive.test", apiKey: "test-key"}
}
