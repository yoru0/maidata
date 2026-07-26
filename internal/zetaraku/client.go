package zetaraku

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const DefaultDataURL = "https://dp4p6x0xfi5o9.cloudfront.net/maimai/data.json"
const fetchTimeout = 60 * time.Second

type Client struct {
	httpClient *http.Client
	url        string
}

// NewClient returns a Zetaraku client.
func NewClient(url string) *Client {
	if url == "" {
		url = DefaultDataURL
	}
	return &Client{
		httpClient: &http.Client{Timeout: fetchTimeout},
		url:        url,
	}
}

// Fetch returns the database of songs from the Zetaraku API.
func (c *Client) Fetch(ctx context.Context) (*DB, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, fmt.Errorf("zetaraku: build request: %w", err)
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("zetaraku: fetch %s: %w", c.url, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("zetaraku: fetch %s: unexpected status %s", c.url, response.Status)
	}

	var payload struct {
		Songs []Song `json:"songs"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("zetaraku: decode data.json: %w", err)
	}
	if len(payload.Songs) == 0 {
		return nil, fmt.Errorf("zetaraku: data.json contains no songs")
	}

	return NewDB(payload.Songs), nil
}
