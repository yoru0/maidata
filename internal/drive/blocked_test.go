package drive

import (
	"errors"
	"strings"
	"testing"
)

const blockedPage = `<html><head><title>Sorry...</title></head><body><h1>We're sorry...</h1><p>... but your computer or network may be sending automated queries.</p></body></html>`

func TestBlockedByGoogle(t *testing.T) {
	for _, status := range []int{403, 429, 503} {
		transport := &scriptedTransport{replies: []reply{{status: status, body: blockedPage}}}
		_, err := scriptedClient(transport).ReadFile(t.Context(), File{ID: "a", Name: "maidata.txt"})
		if !errors.Is(err, ErrBlocked) {
			t.Errorf("status %d: err = %v, want ErrBlocked", status, err)
		}
		if transport.calls != 1 {
			t.Errorf("status %d: made %d requests, want no retry", status, transport.calls)
		}
	}
}

func TestErrorsLeaveOutWebPages(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"web page", "\n<!DOCTYPE html><html><body>Not here</body></html>", "drive: read a: unexpected status Not Found"},
		{"API error", `{"reason":"notFound"}`, `drive: read a: unexpected status Not Found: {"reason":"notFound"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := &scriptedTransport{replies: []reply{{status: 404, body: tt.body}}}
			_, err := scriptedClient(transport).ReadFile(t.Context(), File{ID: "a", Name: "a"})
			if err == nil || strings.TrimSpace(err.Error()) != tt.want {
				t.Errorf("err = %v, want %s", err, tt.want)
			}
		})
	}
}
