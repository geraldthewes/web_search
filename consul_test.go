package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestDiscoverSearXNGURL_Flag(t *testing.T) {
	url := discoverSearXNGURL("http://custom.example.com:9000", false, time.Second)
	if url != "http://custom.example.com:9000" {
		t.Errorf("expected flag URL, got %q", url)
	}
}

func TestDiscoverSearXNGURL_TrailingSlash(t *testing.T) {
	url := discoverSearXNGURL("http://custom.example.com:9000/", false, time.Second)
	if url != "http://custom.example.com:9000" {
		t.Errorf("expected trailing slash stripped, got %q", url)
	}
}

func TestDiscoverSearXNGURL_Env(t *testing.T) {
	os.Setenv("SEARXNG_URL", "http://env.example.com:9999")
	defer os.Unsetenv("SEARXNG_URL")

	url := discoverSearXNGURL("", false, time.Second)
	if url != "http://env.example.com:9999" {
		t.Errorf("expected env URL, got %q", url)
	}
}

func TestDiscoverSearXNGURL_Fallback(t *testing.T) {
	os.Unsetenv("SEARXNG_URL")
	// Point Consul at a non-existent address so discovery fails quickly.
	os.Setenv("CONSUL_HTTP_ADDR", "http://127.0.0.1:1")
	defer os.Unsetenv("CONSUL_HTTP_ADDR")

	url := discoverSearXNGURL("", false, 100*time.Millisecond)
	if url != defaultCacheURL {
		t.Errorf("expected fallback cache URL %q, got %q", defaultCacheURL, url)
	}

	urlDirect := discoverSearXNGURL("", true, 100*time.Millisecond)
	if urlDirect != defaultDirectURL {
		t.Errorf("expected fallback direct URL %q, got %q", defaultDirectURL, urlDirect)
	}
}

func TestConsulKVGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/kv/services/searxng-cache/url" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("http://searxng-cache.example.com:9999"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	os.Setenv("CONSUL_HTTP_ADDR", server.URL)
	defer os.Unsetenv("CONSUL_HTTP_ADDR")

	val := consulKVGet("services/searxng-cache/url", time.Second)
	if val != "http://searxng-cache.example.com:9999" {
		t.Errorf("expected consul value, got %q", val)
	}
}

func TestConsulKVGet_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	os.Setenv("CONSUL_HTTP_ADDR", server.URL)
	defer os.Unsetenv("CONSUL_HTTP_ADDR")

	val := consulKVGet("services/missing/url", time.Second)
	if val != "" {
		t.Errorf("expected empty string for 404, got %q", val)
	}
}

func TestDiscoverSearXNGURL_Consul(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/kv/services/searxng-cache/url" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("http://consul-discovered.example.com:9999"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	os.Unsetenv("SEARXNG_URL")
	os.Setenv("CONSUL_HTTP_ADDR", server.URL)
	defer os.Unsetenv("CONSUL_HTTP_ADDR")

	url := discoverSearXNGURL("", false, time.Second)
	if url != "http://consul-discovered.example.com:9999" {
		t.Errorf("expected consul-discovered URL, got %q", url)
	}
}
