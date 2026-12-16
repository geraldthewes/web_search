package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// SearchRequest holds the parameters for a SearXNG search.
type SearchRequest struct {
	Query      string
	Categories string
	Engines    string
	Language   string
	Page       int
	NumResults int
}

// SearchResult is a single result item from SearXNG.
type SearchResult struct {
	URL           string  `json:"url"`
	Title         string  `json:"title"`
	Content       string  `json:"content"`
	Engine        string  `json:"engine"`
	Category      string  `json:"category"`
	Score         float64 `json:"score"`
	PublishedDate string  `json:"publishedDate"`
}

// Infobox is a rich structured information panel returned by SearXNG.
type Infobox struct {
	Infobox    string `json:"infobox"`
	Content    string `json:"content"`
	URL        string `json:"url"`
	Engine     string `json:"engine"`
}

// SearchResponse is the top-level SearXNG JSON response.
type SearchResponse struct {
	Query           string         `json:"query"`
	NumberOfResults int64          `json:"number_of_results"`
	Results         []SearchResult `json:"results"`
	Answers         []string       `json:"answers"`
	Infoboxes       []Infobox      `json:"infoboxes"`
}

// SearXNGClient performs searches against a SearXNG instance.
type SearXNGClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewSearXNGClient creates a client with the given base URL and timeout.
func NewSearXNGClient(baseURL string, timeout time.Duration) *SearXNGClient {
	return &SearXNGClient{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// Search executes a search request and returns the parsed response.
func (c *SearXNGClient) Search(req SearchRequest) (*SearchResponse, error) {
	params := url.Values{}
	params.Set("q", req.Query)
	params.Set("format", "json")
	params.Set("pageno", fmt.Sprintf("%d", req.Page))

	if req.Categories != "" {
		params.Set("categories", req.Categories)
	}
	if req.Engines != "" {
		params.Set("engines", req.Engines)
	}
	if req.Language != "" && req.Language != "auto" {
		params.Set("language", req.Language)
	}

	searchURL := c.BaseURL + "/search?" + params.Encode()

	httpReq, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	httpReq.Header.Set("User-Agent", "web_search-cli/1.0")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SearXNG returned HTTP %d", resp.StatusCode)
	}

	var result SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	// Trim to requested number of results.
	if req.NumResults > 0 && len(result.Results) > req.NumResults {
		result.Results = result.Results[:req.NumResults]
	}

	return &result, nil
}
