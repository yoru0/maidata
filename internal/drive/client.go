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
	"regexp"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://www.googleapis.com/drive/v3"

const (
	listPageSize    = 1000
	downloadTimeout = 30 * time.Minute
)

var (
	folderIDPattern  = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	folderURLPattern = regexp.MustCompile(`/folders/([A-Za-z0-9_-]+)`)
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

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

func FolderID(input string) string {
	if match := folderURLPattern.FindStringSubmatch(input); match != nil {
		return match[1]
	}
	return strings.TrimSpace(input)
}

func (c *Client) ListFolder(ctx context.Context, folderID string) ([]File, error) {
	if !folderIDPattern.MatchString(folderID) {
		return nil, fmt.Errorf("drive: %q is not a folder ID", folderID)
	}

	listed, err := c.search(ctx, inFolder(folderID))
	if err != nil {
		return nil, fmt.Errorf("drive: list folder %s: %w", folderID, err)
	}
	files := make([]File, len(listed))
	for i, file := range listed {
		files[i] = file.File
	}
	return files, nil
}

func (c *Client) DownloadFile(ctx context.Context, file File, destDir string) (string, error) {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("drive: create dest dir: %w", err)
	}

	dest := filepath.Join(destDir, filepath.Base(file.Name))
	response, err := c.getContent(ctx, file)
	if err != nil {
		return "", fmt.Errorf("drive: download %s: %w", file.Name, err)
	}
	defer response.Body.Close()

	out, err := os.CreateTemp(destDir, ".download-*.tmp")
	if err != nil {
		return "", fmt.Errorf("drive: create temporary file: %w", err)
	}
	defer os.Remove(out.Name())
	if _, err := io.Copy(out, response.Body); err != nil {
		out.Close()
		return "", fmt.Errorf("drive: write %s: %w", dest, err)
	}
	if err := out.Close(); err != nil {
		return "", fmt.Errorf("drive: close %s: %w", dest, err)
	}
	if err := os.Rename(out.Name(), dest); err != nil {
		return "", fmt.Errorf("drive: save %s: %w", dest, err)
	}

	return dest, nil
}

func (c *Client) ReadFile(ctx context.Context, file File) ([]byte, error) {
	response, err := c.getContent(ctx, file)
	if err != nil {
		return nil, fmt.Errorf("drive: read %s: %w", file.Name, err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("drive: read %s: %w", file.Name, err)
	}
	return data, nil
}

func (c *Client) getContent(ctx context.Context, file File) (*http.Response, error) {
	return c.get(ctx, fmt.Sprintf("%s/files/%s?alt=media", c.baseURL, url.PathEscape(file.ID)))
}

func (c *Client) search(ctx context.Context, folders string) ([]listedFile, error) {
	var files []listedFile
	pageToken := ""
	for {
		query := url.Values{
			"q":        {fmt.Sprintf("(%s) and trashed = false", folders)},
			"fields":   {"nextPageToken, files(id, name, mimeType, size, parents)"},
			"pageSize": {strconv.Itoa(listPageSize)},
		}
		if pageToken != "" {
			query.Set("pageToken", pageToken)
		}

		var page struct {
			NextPageToken string       `json:"nextPageToken"`
			Files         []listedFile `json:"files"`
		}
		if err := c.getJSON(ctx, c.baseURL+"/files?"+query.Encode(), &page); err != nil {
			return nil, err
		}

		files = append(files, page.Files...)
		if page.NextPageToken == "" {
			return files, nil
		}
		pageToken = page.NextPageToken
	}
}

func (c *Client) getJSON(ctx context.Context, endpoint string, v any) error {
	response, err := c.get(ctx, endpoint)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return json.NewDecoder(response.Body).Decode(v)
}

func (c *Client) get(ctx context.Context, endpoint string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("X-Goog-Api-Key", c.apiKey)
	for attempt := 1; ; attempt++ {
		response, err := c.httpClient.Do(request)
		if err != nil {
			return nil, err
		}
		if response.StatusCode == http.StatusOK {
			return response, nil
		}
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		response.Body.Close()
		if attempt == maxAttempts || !shouldRetry(response.StatusCode, body) {
			return nil, fmt.Errorf("unexpected status %s: %s", response.Status, body)
		}
		if err := sleep(ctx, retryWait(response.Header, attempt)); err != nil {
			return nil, err
		}
	}
}
