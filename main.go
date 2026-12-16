package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const version = "1.0.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is separated from main so tests can call it with custom args/writers.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("web_search", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		format     = fs.String("f", "markdown", "Output format: markdown, json, text")
		numResults = fs.Int("n", 10, "Number of results to return")
		baseURL    = fs.String("u", "", "SearXNG base URL (overrides SEARXNG_URL env and Consul)")
		noCache    = fs.Bool("no-cache", false, "Bypass searxng-cache, hit SearXNG directly")
		categories = fs.String("c", "general", "Comma-separated categories (general,news,images,it,science)")
		engines    = fs.String("e", "", "Comma-separated engines (default: SearXNG decides)")
		language   = fs.String("l", "en", "Language code, or 'auto' to omit")
		page       = fs.Int("p", 1, "Page number")
		timeout    = fs.Int("timeout", 15, "HTTP timeout in seconds")
		showVer    = fs.Bool("v", false, "Print version and exit")
		showStats  = fs.Bool("stats", false, "Print searxng-cache statistics and exit")
	)

	// Long-form aliases handled manually (flag package only supports single-name).
	fs.String("format", "markdown", "Alias for -f")
	fs.String("url", "", "Alias for -u")
	fs.Bool("version", false, "Alias for -v")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			printUsage(stderr)
			return 0
		}
		return 2
	}

	// Merge long-form aliases into short forms.
	if v := fs.Lookup("format").Value.String(); v != "markdown" && *format == "markdown" {
		*format = v
	}
	if v := fs.Lookup("url").Value.String(); v != "" && *baseURL == "" {
		*baseURL = v
	}
	if v := fs.Lookup("version").Value.String(); v == "true" {
		*showVer = true
	}

	if *showVer {
		fmt.Fprintf(stdout, "web_search %s\n", version)
		return 0
	}

	timeoutDur := time.Duration(*timeout) * time.Second
	resolvedURL := discoverSearXNGURL(*baseURL, *noCache, 3*time.Second)

	if *showStats {
		return printStats(stdout, stderr, resolvedURL, timeoutDur, *noCache)
	}

	// Read query from args or stdin.
	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		// Try reading from stdin (pipe mode).
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				fmt.Fprintf(stderr, "error reading stdin: %v\n", err)
				return 1
			}
			query = strings.TrimSpace(string(b))
		}
	}

	if query == "" {
		fmt.Fprintf(stderr, "error: no query provided\n\n")
		printUsage(stderr)
		return 2
	}

	if *numResults < 1 {
		fmt.Fprintf(stderr, "error: -n must be >= 1\n")
		return 2
	}

	client := NewSearXNGClient(resolvedURL, timeoutDur)

	req := SearchRequest{
		Query:      query,
		Categories: *categories,
		Engines:    *engines,
		Language:   *language,
		Page:       *page,
		NumResults: *numResults,
	}

	resp, err := client.Search(req)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if len(resp.Results) == 0 {
		fmt.Fprintf(stderr, "warning: no results returned for %q\n", query)
	}

	switch strings.ToLower(*format) {
	case "json":
		if err := FormatJSON(stdout, resp); err != nil {
			fmt.Fprintf(stderr, "error formatting JSON: %v\n", err)
			return 1
		}
	case "text":
		if err := FormatText(stdout, resp); err != nil {
			fmt.Fprintf(stderr, "error formatting text: %v\n", err)
			return 1
		}
	case "markdown", "md":
		if err := FormatMarkdown(stdout, resp); err != nil {
			fmt.Fprintf(stderr, "error formatting markdown: %v\n", err)
			return 1
		}
	default:
		fmt.Fprintf(stderr, "error: unknown format %q (choose: markdown, json, text)\n", *format)
		return 2
	}

	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `Usage: web_search [flags] "query"

web_search queries a SearXNG-compatible search endpoint and prints results.

Flags:
  -f, --format string    Output format: markdown (default), json, text
  -n int                 Number of results (default 10)
  -u, --url string       SearXNG base URL (overrides SEARXNG_URL env / Consul)
      --no-cache         Bypass searxng-cache, hit SearXNG directly
  -c string              Categories: general,news,images,it,science (default "general")
  -e string              Engines (comma-separated, default: SearXNG decides)
  -l string              Language code, or "auto" to omit (default "en")
  -p int                 Page number (default 1)
      --timeout int      HTTP timeout in seconds (default 15)
      --stats            Print searxng-cache statistics and exit
  -v, --version          Print version and exit

Environment:
  SEARXNG_URL            Override default SearXNG URL
  CONSUL_HTTP_ADDR       Consul address for service discovery (default: http://127.0.0.1:8500)

Examples:
  web_search "What is the capital of France"
  web_search -f json "golang channels"
  web_search -f text --no-cache "nomad job scheduler"
  web_search -n 3 -c news "ceph storage"
  echo "kubernetes vs nomad" | web_search
  web_search --stats
`)
}

// printStats fetches and displays cache statistics from searxng-cache.
func printStats(stdout, stderr io.Writer, baseURL string, timeout time.Duration, noCache bool) int {
	// Stats are only available from the cache service — resolve its URL even
	// if --no-cache was given for the search itself.
	statsURL := baseURL
	if noCache {
		statsURL = discoverSearXNGURL("", false, 3*time.Second)
	}

	result, err := fetchStats(statsURL, timeout)
	if err != nil {
		fmt.Fprintf(stderr, "error fetching stats: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, result)
	return 0
}
