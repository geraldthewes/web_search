package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// CacheStats mirrors the /stats response from searxng-cache.
type CacheStats struct {
	Cache  CacheCounters `json:"cache"`
	Config CacheConfig   `json:"config"`
}

type CacheCounters struct {
	Hits            int64   `json:"hits"`
	Misses          int64   `json:"misses"`
	Errors          int64   `json:"errors"`
	Passthrough     int64   `json:"passthrough"`
	TotalRequests   int64   `json:"total_requests"`
	HitRatePercent  float64 `json:"hit_rate_percent"`
	UptimeSeconds   float64 `json:"uptime_seconds"`
}

type CacheConfig struct {
	SimilarityThreshold float64 `json:"similarity_threshold"`
	CacheTTLHours       int     `json:"cache_ttl_hours"`
	EmbeddingModel      string  `json:"embedding_model"`
}

// fetchStats calls GET /stats on the cache service and returns a formatted string.
func fetchStats(baseURL string, timeout time.Duration) (string, error) {
	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequest("GET", baseURL+"/stats", nil)
	if err != nil {
		return "", fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("User-Agent", "web_search-cli/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("stats endpoint returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading response: %w", err)
	}

	var stats CacheStats
	if err := json.Unmarshal(body, &stats); err != nil {
		// Fall back to printing raw JSON if the structure doesn't match.
		return string(body), nil
	}

	return formatStats(&stats), nil
}

func formatStats(s *CacheStats) string {
	uptime := s.Cache.UptimeSeconds
	uptimeStr := fmt.Sprintf("%.0fs", uptime)
	if uptime >= 3600 {
		uptimeStr = fmt.Sprintf("%.1fh", uptime/3600)
	} else if uptime >= 60 {
		uptimeStr = fmt.Sprintf("%.1fm", uptime/60)
	}

	return fmt.Sprintf(`searxng-cache statistics
========================
Uptime:       %s
Total reqs:   %d
  Hits:       %d (%.1f%%)
  Misses:     %d
  Errors:     %d
  Passthrough:%d

Config
  Similarity threshold: %.2f
  Cache TTL:            %dh
  Embedding model:      %s
`,
		uptimeStr,
		s.Cache.TotalRequests,
		s.Cache.Hits, s.Cache.HitRatePercent,
		s.Cache.Misses,
		s.Cache.Errors,
		s.Cache.Passthrough,
		s.Config.SimilarityThreshold,
		s.Config.CacheTTLHours,
		s.Config.EmbeddingModel,
	)
}
