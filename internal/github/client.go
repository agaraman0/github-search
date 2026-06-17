package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

const (
	baseURL   = "https://api.github.com"
	userAgent = "github-search-service/1.0"
)

type Client struct {
	http  *http.Client
	token string
}

type SearchResult struct {
	FileURL string
	Repo    string
}

type searchResponse struct {
	Items []struct {
		HTMLURL    string `json:"html_url"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	} `json:"items"`
}

func New() *Client {
	return &Client{
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
		token: os.Getenv("GITHUB_TOKEN"),
	}
}

func (c *Client) SearchCode(ctx context.Context, term, user string) ([]SearchResult, error) {
	q := term
	if user != "" {
		q = fmt.Sprintf("%s user:%s", term, user)
	}

	endpoint := fmt.Sprintf("%s/search/code?q=%s&per_page=30", baseURL, url.QueryEscape(q))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:

	case http.StatusForbidden:
		return nil, fmt.Errorf("github rate limit hit or token lacks permissions")
	case http.StatusUnprocessableEntity:

		return nil, fmt.Errorf("invalid search query: %q", term)
	default:
		return nil, fmt.Errorf("unexpected status %d from github api", resp.StatusCode)
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	results := make([]SearchResult, 0, len(sr.Items))
	for _, item := range sr.Items {
		results = append(results, SearchResult{
			FileURL: item.HTMLURL,
			Repo:    item.Repository.FullName,
		})
	}
	return results, nil
}
