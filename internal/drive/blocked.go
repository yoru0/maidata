package drive

import (
	"bytes"
	"errors"
	"fmt"
)

var ErrBlocked = errors.New("Google is blocking downloads for now, try again in a few hours")

func isBlocked(body []byte) bool {
	return bytes.Contains(body, []byte("automated queries"))
}

func statusError(status string, body []byte) error {
	body = bytes.TrimSpace(body)
	if len(body) == 0 || body[0] == '<' {
		return fmt.Errorf("unexpected status %s", status)
	}
	return fmt.Errorf("unexpected status %s: %s", status, body)
}
