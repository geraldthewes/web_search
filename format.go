package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// FormatJSON writes the raw SearXNG JSON response to w.
func FormatJSON(w io.Writer, resp *SearchResponse) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(resp)
}

// FormatMarkdown writes a human/LLM-friendly markdown rendering to w.
func FormatMarkdown(w io.Writer, resp *SearchResponse) error {
	fmt.Fprintf(w, "# Search: %s\n\n", resp.Query)

	if resp.NumberOfResults > 0 {
		fmt.Fprintf(w, "*About %d results*\n\n", resp.NumberOfResults)
	}

	// Direct answers (e.g. calculator, units).
	for _, answer := range resp.Answers {
		if strings.TrimSpace(answer) != "" {
			fmt.Fprintf(w, "**Direct answer:** %s\n\n", answer)
		}
	}

	// Infoboxes — structured knowledge panels.
	for _, box := range resp.Infoboxes {
		if strings.TrimSpace(box.Content) == "" {
			continue
		}
		title := box.Infobox
		if title == "" {
			title = "Info"
		}
		fmt.Fprintf(w, "> **%s**\n> %s\n\n", title, strings.ReplaceAll(strings.TrimSpace(box.Content), "\n", "\n> "))
	}

	if len(resp.Results) == 0 {
		fmt.Fprintf(w, "*No results found.*\n")
		return nil
	}

	fmt.Fprintf(w, "## Results\n\n")

	for i, r := range resp.Results {
		fmt.Fprintf(w, "### %d. [%s](%s)\n", i+1, r.Title, r.URL)

		meta := []string{}
		if r.Engine != "" {
			meta = append(meta, "*"+r.Engine+"*")
		}
		if r.Score > 0 {
			meta = append(meta, fmt.Sprintf("score: %.2f", r.Score))
		}
		if r.PublishedDate != "" {
			meta = append(meta, r.PublishedDate)
		}
		if len(meta) > 0 {
			fmt.Fprintf(w, "%s\n", strings.Join(meta, " · "))
		}

		if snippet := strings.TrimSpace(r.Content); snippet != "" {
			fmt.Fprintf(w, "%s\n", snippet)
		}
		fmt.Fprintln(w)
	}

	return nil
}

// FormatText writes a compact numbered list suitable for terminal scanning.
func FormatText(w io.Writer, resp *SearchResponse) error {
	// Direct answers first.
	for _, answer := range resp.Answers {
		if strings.TrimSpace(answer) != "" {
			fmt.Fprintf(w, "Answer: %s\n\n", answer)
		}
	}

	if len(resp.Results) == 0 {
		fmt.Fprintln(w, "No results found.")
		return nil
	}

	for i, r := range resp.Results {
		fmt.Fprintf(w, "%d. %s\n", i+1, r.Title)
		fmt.Fprintf(w, "   %s\n", r.URL)
		if snippet := strings.TrimSpace(r.Content); snippet != "" {
			// Wrap long snippets at 80 chars for readability.
			fmt.Fprintf(w, "   %s\n", wrapText(snippet, 77, "   "))
		}
		fmt.Fprintln(w)
	}

	return nil
}

// wrapText wraps s at maxWidth characters, prefixing continuation lines with indent.
func wrapText(s string, maxWidth int, indent string) string {
	if len(s) <= maxWidth {
		return s
	}

	var sb strings.Builder
	words := strings.Fields(s)
	lineLen := 0

	for i, word := range words {
		if i == 0 {
			sb.WriteString(word)
			lineLen = len(word)
			continue
		}
		if lineLen+1+len(word) > maxWidth {
			sb.WriteString("\n" + indent)
			sb.WriteString(word)
			lineLen = len(word)
		} else {
			sb.WriteByte(' ')
			sb.WriteString(word)
			lineLen += 1 + len(word)
		}
	}

	return sb.String()
}
