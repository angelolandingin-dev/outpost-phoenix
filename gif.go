package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	klipyAPIBaseURL      = "https://api.klipy.com"
	gifPerPage           = 24
	gifTrendingCacheTTL  = 10 * time.Minute
	gifSearchCacheTTL    = 5 * time.Minute
	gifCacheMaxEntries   = 64
	gifMaxResponseBytes  = 2 * 1024 * 1024
)

type GifItem struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	PreviewURL  string `json:"previewUrl"`
	SendURL     string `json:"sendUrl"`
	PosterURL   string `json:"posterUrl"`
	BlurPreview string `json:"blurPreview"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	MediaType   string `json:"mediaType"` // "mp4", "webm", "webp", "gif"
}

type GifSearchResult struct {
	Items   []GifItem `json:"items"`
	Page    int       `json:"page"`
	HasNext bool      `json:"hasNext"`
	Cached  bool      `json:"cached"`
}

type klipyMediaVariant struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Size   int64  `json:"size"`
}

type klipyFormatSet struct {
	GIF  klipyMediaVariant `json:"gif"`
	WebP klipyMediaVariant `json:"webp"`
	JPG  klipyMediaVariant `json:"jpg"`
	MP4  klipyMediaVariant `json:"mp4"`
	WebM klipyMediaVariant `json:"webm"`
}

type klipyItem struct {
	ID          json.Number `json:"id"`
	Slug        string      `json:"slug"`
	Title       string      `json:"title"`
	BlurPreview string      `json:"blur_preview"`
	File        struct {
		HD klipyFormatSet `json:"hd"`
		MD klipyFormatSet `json:"md"`
		SM klipyFormatSet `json:"sm"`
		XS klipyFormatSet `json:"xs"`
	} `json:"file"`
}

type klipyAPIResponse struct {
	Result bool `json:"result"`
	Data   struct {
		Data        []klipyItem `json:"data"`
		CurrentPage int         `json:"current_page"`
		PerPage     int         `json:"per_page"`
		HasNext     bool        `json:"has_next"`
	} `json:"data"`
}

type gifCacheEntry struct {
	result    GifSearchResult
	expiresAt time.Time
	inserted  time.Time
}

type gifInflightCall struct {
	done   chan struct{}
	result GifSearchResult
	err    error
}

type gifService struct {
	mu          sync.Mutex
	baseURL     string
	httpClient  *http.Client
	cache       map[string]gifCacheEntry
	inflight    map[string]*gifInflightCall
	rateLimited time.Time
}

var defaultGifService = newGifService(klipyAPIBaseURL)

func newGifService(baseURL string) *gifService {
	return &gifService{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		cache:    make(map[string]gifCacheEntry),
		inflight: make(map[string]*gifInflightCall),
	}
}

func (a *App) effectiveKlipyKey() string {
	a.mu.RLock()
	cfgKey := strings.TrimSpace(a.config.KlipyAPIKey)
	a.mu.RUnlock()
	if cfgKey != "" {
		return cfgKey
	}
	if envKey := strings.TrimSpace(os.Getenv("OUTPOST_KLIPY_API_KEY")); envKey != "" {
		return envKey
	}
	return strings.TrimSpace(KlipyAPIKey)
}

func (a *App) gifCustomerID() string {
	a.mu.RLock()
	seed := strings.TrimSpace(a.auth.Username) + "@" + strings.TrimSpace(a.auth.Host)
	a.mu.RUnlock()
	if seed == "@" {
		seed = "outpost-phoenix"
	}
	sum := sha256.Sum256([]byte("outpost-gif:" + strings.ToLower(seed)))
	return hex.EncodeToString(sum[:8])
}

func (a *App) HasGifProvider() bool {
	return a.effectiveKlipyKey() != ""
}

func (a *App) SearchGifs(query string, page int) (GifSearchResult, error) {
	key := a.effectiveKlipyKey()
	if key == "" {
		return GifSearchResult{}, errors.New("KLIPY API key is not configured (set one in Settings → Advanced)")
	}
	return defaultGifService.search(context.Background(), key, a.gifCustomerID(), query, page)
}

func (s *gifService) search(ctx context.Context, apiKey, customerID, query string, page int) (GifSearchResult, error) {
	q := strings.TrimSpace(query)
	if len(q) > 120 {
		q = q[:120]
	}
	if page < 1 {
		page = 1
	}
	if page > 20 {
		page = 20
	}

	cacheKey := fmt.Sprintf("%s|%d", strings.ToLower(q), page)
	now := time.Now()

	s.mu.Lock()
	if ent, ok := s.cache[cacheKey]; ok && now.Before(ent.expiresAt) {
		res := ent.result
		res.Cached = true
		s.mu.Unlock()
		return res, nil
	}
	if now.Before(s.rateLimited) {
		waitSec := int(time.Until(s.rateLimited).Seconds()) + 1
		s.mu.Unlock()
		return GifSearchResult{}, fmt.Errorf("GIF search rate limit reached — retry in %ds", waitSec)
	}
	if call, ok := s.inflight[cacheKey]; ok {
		s.mu.Unlock()
		<-call.done
		return call.result, call.err
	}
	call := &gifInflightCall{done: make(chan struct{})}
	s.inflight[cacheKey] = call
	s.mu.Unlock()

	res, err := s.fetchKlipy(ctx, apiKey, customerID, q, page)

	s.mu.Lock()
	delete(s.inflight, cacheKey)
	if err == nil {
		ttl := gifSearchCacheTTL
		if q == "" {
			ttl = gifTrendingCacheTTL
		}
		s.cache[cacheKey] = gifCacheEntry{
			result:    res,
			expiresAt: time.Now().Add(ttl),
			inserted:  time.Now(),
		}
		s.pruneCacheLocked()
	}
	call.result = res
	call.err = err
	close(call.done)
	s.mu.Unlock()

	return res, err
}

func (s *gifService) pruneCacheLocked() {
	now := time.Now()
	for k, v := range s.cache {
		if now.After(v.expiresAt) {
			delete(s.cache, k)
		}
	}
	for len(s.cache) > gifCacheMaxEntries {
		var oldestKey string
		var oldestTime time.Time
		for k, v := range s.cache {
			if oldestKey == "" || v.inserted.Before(oldestTime) {
				oldestKey = k
				oldestTime = v.inserted
			}
		}
		if oldestKey == "" {
			break
		}
		delete(s.cache, oldestKey)
	}
}

func (s *gifService) fetchKlipy(ctx context.Context, apiKey, customerID, query string, page int) (GifSearchResult, error) {
	params := url.Values{}
	params.Set("page", fmt.Sprintf("%d", page))
	params.Set("per_page", fmt.Sprintf("%d", gifPerPage))
	params.Set("customer_id", customerID)
	params.Set("content_filter", "medium")

	endpoint := "trending"
	if query != "" {
		endpoint = "search"
		params.Set("q", query)
	}

	reqURL := fmt.Sprintf("%s/api/v1/%s/gifs/%s?%s", s.baseURL, url.PathEscape(apiKey), endpoint, params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return GifSearchResult{}, err
	}
	req.Header.Set("User-Agent", fmt.Sprintf("OutpostPhoenix/%s", AppVersion))
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return GifSearchResult{}, fmt.Errorf("GIF search request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		s.mu.Lock()
		s.rateLimited = time.Now().Add(30 * time.Second)
		s.mu.Unlock()
		return GifSearchResult{}, errors.New("GIF search rate limit reached — try again in 30s")
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return GifSearchResult{}, errors.New("KLIPY API key rejected (check key in Settings → Advanced)")
	}
	if resp.StatusCode != http.StatusOK {
		return GifSearchResult{}, fmt.Errorf("KLIPY API returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, gifMaxResponseBytes))
	if err != nil {
		return GifSearchResult{}, fmt.Errorf("failed reading KLIPY response: %w", err)
	}

	var parsed klipyAPIResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return GifSearchResult{}, fmt.Errorf("invalid KLIPY response: %w", err)
	}

	items := make([]GifItem, 0, len(parsed.Data.Data))
	for _, raw := range parsed.Data.Data {
		item, ok := normalizeKlipyItem(raw)
		if ok {
			items = append(items, item)
		}
	}
	curPage := parsed.Data.CurrentPage
	if curPage <= 0 {
		curPage = page
	}
	return GifSearchResult{
		Items:   items,
		Page:    curPage,
		HasNext: parsed.Data.HasNext,
	}, nil
}

func firstNonEmptyVariant(candidates ...klipyMediaVariant) klipyMediaVariant {
	for _, c := range candidates {
		if strings.HasPrefix(strings.TrimSpace(c.URL), "https://") {
			return c
		}
	}
	return klipyMediaVariant{}
}

func normalizeKlipyItem(raw klipyItem) (GifItem, bool) {
	// Grid preview prefers compact animated WebP (smooth, low RAM, no hardware video decoder cap).
	preview := firstNonEmptyVariant(
		raw.File.SM.WebP,
		raw.File.XS.WebP,
		raw.File.MD.WebP,
		raw.File.SM.GIF,
		raw.File.XS.GIF,
		raw.File.MD.GIF,
	)
	// Sent chat URL prefers compact MP4 loop (5-15x smaller than GIF), falling back to GIF.
	send := firstNonEmptyVariant(
		raw.File.MD.MP4,
		raw.File.HD.MP4,
		raw.File.SM.MP4,
		raw.File.MD.GIF,
		raw.File.HD.GIF,
		raw.File.SM.GIF,
	)
	if send.URL == "" || preview.URL == "" {
		return GifItem{}, false
	}

	poster := firstNonEmptyVariant(raw.File.SM.JPG, raw.File.MD.JPG, raw.File.XS.JPG)
	w, h := preview.Width, preview.Height
	if w <= 0 || h <= 0 {
		w, h = send.Width, send.Height
	}
	if w <= 0 || h <= 0 {
		w, h = 240, 180
	}

	mediaType := "gif"
	lowerSend := strings.ToLower(send.URL)
	switch {
	case strings.Contains(lowerSend, ".mp4"):
		mediaType = "mp4"
	case strings.Contains(lowerSend, ".webm"):
		mediaType = "webm"
	case strings.Contains(lowerSend, ".webp"):
		mediaType = "webp"
	}

	return GifItem{
		ID:          raw.ID.String(),
		Slug:        strings.TrimSpace(raw.Slug),
		Title:       strings.TrimSpace(raw.Title),
		PreviewURL:  strings.TrimSpace(preview.URL),
		SendURL:     strings.TrimSpace(send.URL),
		PosterURL:   strings.TrimSpace(poster.URL),
		BlurPreview: strings.TrimSpace(raw.BlurPreview),
		Width:       w,
		Height:      h,
		MediaType:   mediaType,
	}, true
}
