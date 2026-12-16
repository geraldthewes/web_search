package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// mockSearXNG returns a test HTTP server that serves a canned SearXNG response.
func mockSearXNG(t *testing.T) *httptest.Server {
	t.Helper()
	resp := SearchResponse{
		Query:           "test query",
		NumberOfResults: 42,
		Answers:         []string{"42"},
		Results: []SearchResult{
			{Title: "Result One", URL: "https://example.com/1", Content: "First result content.", Engine: "google", Score: 0.9},
			{Title: "Result Two", URL: "https://example.com/2", Content: "Second result content.", Engine: "bing", Score: 0.8},
		},
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
}

func TestRunMarkdown(t *testing.T) {
	srv := mockSearXNG(t)
	defer srv.Close()
	os.Setenv("SEARXNG_URL", srv.URL)
	defer os.Unsetenv("SEARXNG_URL")

	var stdout, stderr strings.Builder
	code := run([]string{"-f", "markdown", "test query"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d. stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "# Search: test query") {
		t.Errorf("markdown missing header, got:\n%s", out)
	}
	if !strings.Contains(out, "Result One") {
		t.Errorf("markdown missing first result")
	}
}

func TestRunJSON(t *testing.T) {
	srv := mockSearXNG(t)
	defer srv.Close()
	os.Setenv("SEARXNG_URL", srv.URL)
	defer os.Unsetenv("SEARXNG_URL")

	var stdout, stderr strings.Builder
	code := run([]string{"-f", "json", "test query"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d. stderr: %s", code, stderr.String())
	}
	var parsed SearchResponse
	if err := json.Unmarshal([]byte(stdout.String()), &parsed); err != nil {
		t.Fatalf("JSON output not valid: %v\noutput: %s", err, stdout.String())
	}
	if parsed.Query != "test query" {
		t.Errorf("unexpected query in JSON: %q", parsed.Query)
	}
}

func TestRunText(t *testing.T) {
	srv := mockSearXNG(t)
	defer srv.Close()
	os.Setenv("SEARXNG_URL", srv.URL)
	defer os.Unsetenv("SEARXNG_URL")

	var stdout, stderr strings.Builder
	code := run([]string{"-f", "text", "test query"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d. stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "1. Result One") {
		t.Errorf("text output missing numbered result, got:\n%s", out)
	}
}

func TestRunVersion(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run([]string{"-v"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), "web_search") {
		t.Error("version output missing 'web_search'")
	}
}

func TestRunNoQuery(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run([]string{}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("expected exit 2 for no query, got %d", code)
	}
}

func TestRunBadFormat(t *testing.T) {
	srv := mockSearXNG(t)
	defer srv.Close()
	os.Setenv("SEARXNG_URL", srv.URL)
	defer os.Unsetenv("SEARXNG_URL")

	var stdout, stderr strings.Builder
	code := run([]string{"-f", "xml", "test query"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("expected exit 2 for bad format, got %d", code)
	}
}

func TestRunNumResultsTrimming(t *testing.T) {
	srv := mockSearXNG(t)
	defer srv.Close()
	os.Setenv("SEARXNG_URL", srv.URL)
	defer os.Unsetenv("SEARXNG_URL")

	var stdout, stderr strings.Builder
	code := run([]string{"-f", "text", "-n", "1", "test query"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d. stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	if strings.Contains(out, "Result Two") {
		t.Error("expected only 1 result but got more")
	}
	if !strings.Contains(out, "Result One") {
		t.Error("expected first result to appear")
	}
}

func TestRunHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	os.Setenv("SEARXNG_URL", srv.URL)
	defer os.Unsetenv("SEARXNG_URL")

	var stdout, stderr strings.Builder
	code := run([]string{"test query"}, &stdout, &stderr)
	if code != 1 {
		t.Errorf("expected exit 1 for server error, got %d", code)
	}
}
