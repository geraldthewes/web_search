package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultConsulAddr = "http://127.0.0.1:8500"
	defaultCacheURL   = "http://searxng-cache.cluster:9999"
	defaultDirectURL  = "http://searxng.cluster:9999"
	consulKVCacheURL  = "services/searxng-cache/url"
	consulKVDirectURL = "services/searxng/url"
)

// discoverSearXNGURL returns the best SearXNG URL to use.
// Priority: --url flag > SEARXNG_URL env > Consul KV > hardcoded fallback.
// If noCache is true, resolves the direct SearXNG URL instead of the cache proxy.
func discoverSearXNGURL(flagURL string, noCache bool, timeout time.Duration) string {
	if flagURL != "" {
		return strings.TrimRight(flagURL, "/")
	}

	if envURL := os.Getenv("SEARXNG_URL"); envURL != "" {
		return strings.TrimRight(envURL, "/")
	}

	kvKey := consulKVCacheURL
	fallback := defaultCacheURL
	if noCache {
		kvKey = consulKVDirectURL
		fallback = defaultDirectURL
	}

	if u := consulKVGet(kvKey, timeout); u != "" {
		return strings.TrimRight(u, "/")
	}

	return fallback
}

// consulKVGet fetches a raw string value from the Consul KV HTTP API using the
// ?raw query parameter, which returns the value as plain text.
// Returns "" silently on any failure — callers fall back to defaults.
func consulKVGet(key string, timeout time.Duration) string {
	consulAddr := os.Getenv("CONSUL_HTTP_ADDR")
	if consulAddr == "" {
		consulAddr = defaultConsulAddr
	}

	reqURL := fmt.Sprintf("%s/v1/kv/%s?raw", consulAddr, key)

	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "web_search-cli/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ""
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2048))
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(body))
}
