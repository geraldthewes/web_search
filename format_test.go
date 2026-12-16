package main

import (
	"strings"
	"testing"
)

var sampleResponse = &SearchResponse{
	Query:           "capital of France",
	NumberOfResults: 1000000,
	Answers:         []string{"Paris"},
	Infoboxes: []Infobox{
		{Infobox: "Paris", Content: "Capital city of France.", URL: "https://en.wikipedia.org/wiki/Paris"},
	},
	Results: []SearchResult{
		{
			Title:   "Paris - Wikipedia",
			URL:     "https://en.wikipedia.org/wiki/Paris",
			Content: "Paris is the capital and most populous city of France.",
			Engine:  "wikipedia",
			Score:   0.98,
		},
		{
			Title:   "Paris - Britannica",
			URL:     "https://www.britannica.com/place/Paris",
			Content: "Paris, city and capital of France.",
			Engine:  "bing",
			Score:   0.87,
		},
	},
}

func TestFormatMarkdown(t *testing.T) {
	var buf strings.Builder
	if err := FormatMarkdown(&buf, sampleResponse); err != nil {
		t.Fatalf("FormatMarkdown error: %v", err)
	}
	out := buf.String()

	checks := []string{
		"# Search: capital of France",
		"**Direct answer:** Paris",
		"**Paris**",
		"Capital city of France.",
		"## Results",
		"### 1. [Paris - Wikipedia](https://en.wikipedia.org/wiki/Paris)",
		"*wikipedia*",
		"score: 0.98",
		"Paris is the capital",
		"### 2. [Paris - Britannica]",
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("markdown output missing %q\ngot:\n%s", want, out)
		}
	}
}

func TestFormatJSON(t *testing.T) {
	var buf strings.Builder
	if err := FormatJSON(&buf, sampleResponse); err != nil {
		t.Fatalf("FormatJSON error: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, `"query"`) {
		t.Error("JSON output missing 'query' field")
	}
	if !strings.Contains(out, "capital of France") {
		t.Error("JSON output missing query value")
	}
	if !strings.Contains(out, "Paris - Wikipedia") {
		t.Error("JSON output missing result title")
	}
}

func TestFormatText(t *testing.T) {
	var buf strings.Builder
	if err := FormatText(&buf, sampleResponse); err != nil {
		t.Fatalf("FormatText error: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "Answer: Paris") {
		t.Error("text output missing direct answer")
	}
	if !strings.Contains(out, "1. Paris - Wikipedia") {
		t.Error("text output missing numbered result")
	}
	if !strings.Contains(out, "https://en.wikipedia.org/wiki/Paris") {
		t.Error("text output missing URL")
	}
}

func TestFormatMarkdownEmptyResults(t *testing.T) {
	empty := &SearchResponse{Query: "nothing", Results: []SearchResult{}}
	var buf strings.Builder
	if err := FormatMarkdown(&buf, empty); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "No results found") {
		t.Error("expected 'No results found' message for empty results")
	}
}

func TestFormatTextEmptyResults(t *testing.T) {
	empty := &SearchResponse{Query: "nothing", Results: []SearchResult{}}
	var buf strings.Builder
	if err := FormatText(&buf, empty); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "No results found") {
		t.Error("expected 'No results found' message for empty results")
	}
}

func TestWrapText(t *testing.T) {
	short := "hello world"
	if wrapText(short, 80, "   ") != short {
		t.Error("short string should not be wrapped")
	}

	long := "The quick brown fox jumps over the lazy dog and keeps on running through the field"
	wrapped := wrapText(long, 40, "   ")
	for _, line := range strings.Split(wrapped, "\n") {
		// First line has no indent; continuation lines have 3-space indent.
		effective := strings.TrimPrefix(line, "   ")
		if len(effective) > 40 {
			t.Errorf("wrapped line too long (%d chars): %q", len(effective), effective)
		}
	}
}
