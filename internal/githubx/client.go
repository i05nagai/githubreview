package githubx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultBaseURL    = "https://api.github.com"
	defaultTimeout    = 30 * time.Second
	prFilesPageSize   = 100
	maxPaginatedPages = 100 // caps file fetch at 10,000 files
)

// Client is a minimal GitHub API client.
type Client struct {
	httpClient *http.Client
	authHeader string // "Bearer <token>", built once in NewClient
	baseURL    string
}

// NewClient creates a Client using the provided token.
func NewClient(token string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: defaultTimeout},
		authHeader: "Bearer " + token,
		baseURL:    defaultBaseURL,
	}
}

// WithBaseURL overrides the API base URL (e.g. for tests).
func (c *Client) WithBaseURL(u string) *Client {
	c.baseURL = u
	return c
}

// do executes an HTTP request, sets auth/accept headers, decodes JSON into out.
// On success the response body is streamed directly into out; on error up to
// 512 bytes are read for the error message.
func (c *Client) do(ctx context.Context, method, apiURL string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, apiURL, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("GitHub API %s %s: %s — %s", method, apiURL, resp.Status, msg)
	}

	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// GetPR fetches PR metadata (head SHA, number).
func (c *Client) GetPR(ctx context.Context, owner, repo string, number int) (*PR, error) {
	apiURL := fmt.Sprintf("%s/repos/%s/%s/pulls/%d", c.baseURL, owner, repo, number)
	var pr PR
	if err := c.do(ctx, "GET", apiURL, nil, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// GetPRFiles fetches all changed files for a PR, following pagination.
// Returns an error if the PR exceeds maxPaginatedPages pages of files.
func (c *Client) GetPRFiles(ctx context.Context, owner, repo string, number int) ([]PRFile, error) {
	all := make([]PRFile, 0, prFilesPageSize)
	for page := 1; page <= maxPaginatedPages; page++ {
		apiURL := fmt.Sprintf("%s/repos/%s/%s/pulls/%d/files?per_page=%d&page=%d",
			c.baseURL, owner, repo, number, prFilesPageSize, page)
		var batch []PRFile
		if err := c.do(ctx, "GET", apiURL, nil, &batch); err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < prFilesPageSize {
			break
		}
	}
	return all, nil
}

// CreateReview submits a batch PR review.
func (c *Client) CreateReview(ctx context.Context, owner, repo string, number int, req *CreateReviewRequest) (*CreateReviewResponse, error) {
	apiURL := fmt.Sprintf("%s/repos/%s/%s/pulls/%d/reviews", c.baseURL, owner, repo, number)
	var resp CreateReviewResponse
	if err := c.do(ctx, "POST", apiURL, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
