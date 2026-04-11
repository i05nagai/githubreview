package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const defaultBaseURL = "https://api.github.com"

// Client is a minimal GitHub API client.
type Client struct {
	httpClient *http.Client
	token      string
	baseURL    string
}

// NewClient creates a Client using the provided token. Set baseURL to override
// the default (useful for GitHub Enterprise or tests).
func NewClient(token string) *Client {
	return &Client{
		httpClient: &http.Client{},
		token:      token,
		baseURL:    defaultBaseURL,
	}
}

// WithBaseURL overrides the API base URL (e.g. for GitHub Enterprise or tests).
func (c *Client) WithBaseURL(u string) *Client {
	c.baseURL = u
	return c
}

// do executes an HTTP request, sets auth/accept headers, decodes JSON into out.
func (c *Client) do(method, url string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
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

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1 MB cap
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Truncate large error bodies for readability.
		msg := string(respBody)
		if len(msg) > 512 {
			msg = msg[:512] + "…"
		}
		return fmt.Errorf("GitHub API %s %s: %s — %s", method, url, resp.Status, msg)
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// GetPR fetches PR metadata (head SHA, number).
func (c *Client) GetPR(owner, repo string, number int) (*PR, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/pulls/%d", c.baseURL, owner, repo, number)
	var pr PR
	if err := c.do("GET", url, nil, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// GetPRFiles fetches all changed files for a PR, following pagination.
func (c *Client) GetPRFiles(owner, repo string, number int) ([]PRFile, error) {
	var all []PRFile
	page := 1
	for {
		url := fmt.Sprintf("%s/repos/%s/%s/pulls/%d/files?per_page=100&page=%d",
			c.baseURL, owner, repo, number, page)
		var batch []PRFile
		if err := c.do("GET", url, nil, &batch); err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < 100 {
			break
		}
		page++
	}
	return all, nil
}

// CreateReview submits a batch PR review.
func (c *Client) CreateReview(owner, repo string, number int, req *CreateReviewRequest) (*CreateReviewResponse, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/pulls/%d/reviews", c.baseURL, owner, repo, number)
	var resp CreateReviewResponse
	if err := c.do("POST", url, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
