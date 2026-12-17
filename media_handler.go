package main

import (
	"bytes"
	"container/list"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	thumbCacheMaxEntries = 128
	thumbCacheMaxBytes   = 16 * 1024 * 1024
)

type thumbCacheEntry struct {
	key  string
	mime string
	data []byte
}

type mediaThumbCache struct {
	mu       sync.Mutex
	ll       *list.List
	byKey    map[string]*list.Element
	curBytes int
}

func newMediaThumbCache() *mediaThumbCache {
	return &mediaThumbCache{
		ll:    list.New(),
		byKey: make(map[string]*list.Element, 64),
	}
}

func (c *mediaThumbCache) get(key string) (thumbCacheEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.byKey[key]; ok {
		c.ll.MoveToFront(el)
		return el.Value.(thumbCacheEntry), true
	}
	return thumbCacheEntry{}, false
}

func (c *mediaThumbCache) put(entry thumbCacheEntry) {
	if len(entry.data) == 0 || len(entry.data) > thumbCacheMaxBytes/2 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.byKey[entry.key]; ok {
		old := el.Value.(thumbCacheEntry)
		c.curBytes -= len(old.data)
		el.Value = entry
		c.curBytes += len(entry.data)
		c.ll.MoveToFront(el)
	} else {
		el := c.ll.PushFront(entry)
		c.byKey[entry.key] = el
		c.curBytes += len(entry.data)
	}
	for c.ll.Len() > thumbCacheMaxEntries || c.curBytes > thumbCacheMaxBytes {
		back := c.ll.Back()
		if back == nil {
			break
		}
		ev := back.Value.(thumbCacheEntry)
		delete(c.byKey, ev.key)
		c.curBytes -= len(ev.data)
		c.ll.Remove(back)
	}
}

var globalMediaThumbs = newMediaThumbCache()

func isAllowedMediaExt(ext string) (string, bool) {
	switch strings.ToLower(ext) {
	case ".png":
		return "image/png", true
	case ".jpg", ".jpeg", ".jfif":
		return "image/jpeg", true
	case ".gif":
		return "image/gif", true
	case ".webp":
		return "image/webp", true
	case ".bmp":
		return "image/bmp", true
	case ".avif":
		return "image/avif", true
	case ".ico":
		return "image/x-icon", true
	case ".svg":
		return "image/svg+xml", true
	default:
		return "", false
	}
}

func imageHasTransparency(img image.Image) bool {
	if op, ok := img.(interface{ Opaque() bool }); ok {
		return !op.Opaque()
	}
	b := img.Bounds()
	// Sample a sparse grid to avoid scanning every pixel of large images.
	stepX := max(1, b.Dx()/24)
	stepY := max(1, b.Dy()/24)
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			_, _, _, a := img.At(x, y).RGBA()
			if a < 0xffff {
				return true
			}
		}
	}
	return false
}

func buildScaledThumbnail(raw []byte, fallbackMime string, maxDim int) ([]byte, string, bool) {
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, "", false
	}
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 || (sw <= maxDim && sh <= maxDim) {
		return nil, "", false
	}
	var dw, dh int
	if sw >= sh {
		dw = maxDim
		dh = max(1, (sh*maxDim+sw/2)/sw)
	} else {
		dh = maxDim
		dw = max(1, (sw*maxDim+sh/2)/sh)
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)

	var out bytes.Buffer
	if imageHasTransparency(dst) {
		enc := png.Encoder{CompressionLevel: png.BestSpeed}
		if err := enc.Encode(&out, dst); err != nil {
			return nil, "", false
		}
		return out.Bytes(), "image/png", true
	}
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 82}); err != nil {
		return nil, "", false
	}
	return out.Bytes(), "image/jpeg", true
}

// localMediaHandler serves local chat images and downscaled thumbnails over
// Wails's AssetServer HTTP pipeline, avoiding multi-MB base64 IPC copies and
// full-resolution RGBA bitmap spikes in WebView2 when switching chats.
func (a *App) localMediaHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/om-media" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		reqPath := strings.TrimSpace(r.URL.Query().Get("p"))
		if reqPath == "" {
			http.NotFound(w, r)
			return
		}
		resolved := a.resolveLocalImagePath(reqPath)
		if resolved == "" {
			http.NotFound(w, r)
			return
		}
		ext := strings.ToLower(filepath.Ext(resolved))
		fallbackMime, ok := isAllowedMediaExt(ext)
		if !ok {
			http.NotFound(w, r)
			return
		}
		info, err := os.Stat(resolved)
		if err != nil || info.IsDir() || info.Size() == 0 || info.Size() > 25*1024*1024 {
			http.NotFound(w, r)
			return
		}

		maxDim := 0
		if wStr := strings.TrimSpace(r.URL.Query().Get("w")); wStr != "" {
			if parsed, err := strconv.Atoi(wStr); err == nil && parsed >= 64 {
				if parsed > 1920 {
					parsed = 1920
				}
				maxDim = parsed
			}
		}

		etag := fmt.Sprintf(`"%x-%x-%d"`, info.Size(), info.ModTime().UnixNano(), maxDim)
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "private, max-age=3600")
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}

		canScale := maxDim > 0 && ext != ".gif" && ext != ".svg" && ext != ".ico" && ext != ".avif"
		if canScale {
			cacheKey := fmt.Sprintf("%s|%d|%d|%d", resolved, info.ModTime().UnixNano(), info.Size(), maxDim)
			if entry, hit := globalMediaThumbs.get(cacheKey); hit {
				w.Header().Set("Content-Type", entry.mime)
				w.Header().Set("Content-Length", strconv.Itoa(len(entry.data)))
				if r.Method != http.MethodHead {
					_, _ = w.Write(entry.data)
				}
				return
			}
			raw, err := os.ReadFile(resolved)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			if scaled, scaledMime, didScale := buildScaledThumbnail(raw, fallbackMime, maxDim); didScale {
				globalMediaThumbs.put(thumbCacheEntry{key: cacheKey, mime: scaledMime, data: scaled})
				w.Header().Set("Content-Type", scaledMime)
				w.Header().Set("Content-Length", strconv.Itoa(len(scaled)))
				if r.Method != http.MethodHead {
					_, _ = w.Write(scaled)
				}
				return
			}
			mime := fallbackMime
			if detected := http.DetectContentType(raw); strings.HasPrefix(detected, "image/") {
				mime = detected
			}
			w.Header().Set("Content-Type", mime)
			w.Header().Set("Content-Length", strconv.Itoa(len(raw)))
			if r.Method != http.MethodHead {
				_, _ = w.Write(raw)
			}
			return
		}

		raw, err := os.ReadFile(resolved)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		mime := fallbackMime
		if ext != ".svg" {
			if detected := http.DetectContentType(raw); strings.HasPrefix(detected, "image/") {
				mime = detected
			}
		}
		w.Header().Set("Content-Type", mime)
		w.Header().Set("Content-Length", strconv.Itoa(len(raw)))
		if r.Method != http.MethodHead {
			_, _ = w.Write(raw)
		}
	})
}
