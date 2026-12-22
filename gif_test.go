package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGifServiceSearchCachesAndNormalizes(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if !strings.Contains(r.URL.Path, "/api/v1/test-key/gifs/search") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("q"); got != "cat" {
			t.Errorf("expected q=cat, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"result": true,
			"data": {
				"data": [{
					"id": 12345,
					"slug": "happy-cat",
					"title": "Happy Cat",
					"blur_preview": "data:image/jpeg;base64,AAA=",
					"file": {
						"sm": {
							"webp": {"url": "https://static.klipy.com/sm.webp", "width": 220, "height": 160},
							"jpg": {"url": "https://static.klipy.com/sm.jpg", "width": 220, "height": 160}
						},
						"md": {
							"mp4": {"url": "https://static.klipy.com/md.mp4", "width": 480, "height": 350},
							"gif": {"url": "https://static.klipy.com/md.gif", "width": 480, "height": 350}
						}
					}
				}],
				"current_page": 1,
				"per_page": 24,
				"has_next": true
			}
		}`))
	}))
	defer srv.Close()

	svc := newGifService(srv.URL)
	res1, err := svc.search(context.Background(), "test-key", "cust1", "cat", 1)
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(res1.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(res1.Items))
	}
	it := res1.Items[0]
	if it.PreviewURL != "https://static.klipy.com/sm.webp" {
		t.Fatalf("unexpected previewUrl: %q", it.PreviewURL)
	}
	if it.SendURL != "https://static.klipy.com/md.mp4" || it.MediaType != "mp4" {
		t.Fatalf("unexpected sendUrl/mediaType: %q / %q", it.SendURL, it.MediaType)
	}
	if res1.Cached {
		t.Fatalf("first call should not be cached")
	}

	// Second identical search (case-insensitive) must hit TTL cache with zero HTTP calls.
	res2, err := svc.search(context.Background(), "test-key", "cust1", " CAT ", 1)
	if err != nil {
		t.Fatalf("cached search failed: %v", err)
	}
	if !res2.Cached {
		t.Fatalf("expected second call to return Cached=true")
	}
	if hits.Load() != 1 {
		t.Fatalf("expected exactly 1 upstream HTTP hit, got %d", hits.Load())
	}
}

func TestGifServiceRateLimitBackoff(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	svc := newGifService(srv.URL)
	if _, err := svc.search(context.Background(), "test-key", "cust1", "", 1); err == nil {
		t.Fatal("expected 429 error")
	}
	if _, err := svc.search(context.Background(), "test-key", "cust1", "dogs", 1); err == nil {
		t.Fatal("expected backoff error without hitting upstream again")
	}
	if hits.Load() != 1 {
		t.Fatalf("expected backoff to prevent 2nd upstream hit, got %d", hits.Load())
	}
}
