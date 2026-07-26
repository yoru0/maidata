package drive

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const DefaultBaseURL = "https://www.googleapis.com/drive/v3"

const (
	listPageSize    = 1000
	downloadTimeout = 30 * time.Minute
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

// NewClient returns a Drive client. baseURL is overridable for tests.
func NewClient(apiKey, baseURL string) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("drive: GDRIVE_API_KEY is not set")
	}
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	return &Client{
		httpClient: &http.Client{Timeout: downloadTimeout},
		baseURL:    baseURL,
		apiKey:     apiKey,
	}, nil
}

// ListFolder returns every file directly inside the given folder, with pagination.
func (c *Client) ListFolder(ctx context.Context, folderID string) ([]File, error) {
	if folderID == "" {
		return nil, fmt.Errorf("drive: folderID is empty")
	}

	var files []File
	pageToken := ""
	for {
		query := url.Values{
			"q":        {fmt.Sprintf("'%s' in parents and trashed = false", folderID)},
			"fields":   {"nextPageToken, files(id, name, mimeType, size)"},
			"pageSize": {strconv.Itoa(listPageSize)},
			"key":      {c.apiKey},
		}
		if pageToken != "" {
			query.Set("pageToken", pageToken)
		}

		var page struct {
			NextPageToken string `json:"nextPageToken"`
			Files         []File `json:"files"`
		}

		if err := c.getJSON(ctx, c.baseURL+"/files?"+query.Encode(), &page); err != nil {
			return nil, fmt.Errorf("drive: list folder %s: %w", folderID, err)
		}

		files = append(files, page.Files...)
		if page.NextPageToken == "" {
			return files, nil
		}
		pageToken = page.NextPageToken
	}
}

// DownloadFile returns the path to the downloaded file.
func (c *Client) DownloadFile(ctx context.Context, file File, destDir string) (string, error) {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("drive: create dest dir: %w", err)
	}

	dest := filepath.Join(destDir, filepath.Base(file.Name))
	query := url.Values{"alt": {"media"}, "key": {c.apiKey}}
	endpoint := fmt.Sprintf("%s/files/%s?%s", c.baseURL, url.PathEscape(file.ID), query.Encode())

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", fmt.Errorf("drive: build download request: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("drive: download %s: unexpected status %s", file.Name, err)
	}

	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("drive: download %s: unexpected status %s", file.Name, response.Status)
	}

	out, err := os.Create(dest)
	if err != nil {
		return "", fmt.Errorf("drive: create %s: %w", dest, err)
	}

	if _, err := io.Copy(out, response.Body); err != nil {
		out.Close()
		os.Remove(dest)
		return "", fmt.Errorf("drive: write %s: %w", dest, err)
	}

	if err := out.Close(); err != nil {
		os.Remove(dest)
		return "", fmt.Errorf("drive: close %s: %w", dest, err)
	}

	return dest, nil
}

// getJSON returns the JSON response from the given endpoint and decodes it into v.
func (c *Client) getJSON(ctx context.Context, endpoint string, v any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}

	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("unexpected status %s: %s", response.Status, body)
	}

	return json.NewDecoder(response.Body).Decode(v)
}
