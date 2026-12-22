package main

import (
	"bytes"
	"container/list"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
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
	maxImageMediaBytes   = 25 * 1024 * 1024
	maxVideoMediaBytes   = 100 * 1024 * 1024
	videoRangeChunkBytes = 2 * 1024 * 1024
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
	case ".mp4":
		return "video/mp4", true
	case ".webm":
		return "video/webm", true
	case ".mov":
		return "video/quicktime", true
	case ".mp3":
		return "audio/mpeg", true
	case ".wav":
		return "audio/wav", true
	case ".ogg":
		return "audio/ogg", true
	case ".m4a":
		return "audio/mp4", true
	case ".flac":
		return "audio/flac", true
	case ".opus":
		return "audio/opus", true
	case ".aac":
		return "audio/aac", true
	default:
		return "", false
	}
}

func isStreamableMediaExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".mp4", ".webm", ".mov", ".mp3", ".wav", ".ogg", ".m4a", ".flac", ".opus", ".aac":
		return true
	default:
		return false
	}
}

// serveVideoMedia streams local video and audio files with HTTP Range (206) support,
// clamping each partial response to videoRangeChunkBytes so Wails's Windows
// WebView2 AssetServer response buffer stays small even for large media files.
func serveVideoMedia(w http.ResponseWriter, r *http.Request, resolved, mime string, size int64) {
	f, err := os.Open(resolved)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "private, max-age=3600")

	rangeHdr := strings.TrimSpace(r.Header.Get("Range"))
	if strings.HasPrefix(rangeHdr, "bytes=") {
		spec := strings.TrimPrefix(rangeHdr, "bytes=")
		if comma := strings.IndexByte(spec, ','); comma >= 0 {
			spec = spec[:comma]
		}
		dash := strings.IndexByte(spec, '-')
		if dash < 0 {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
			http.Error(w, "invalid range", http.StatusRequestedRangeNotSatisfiable)
			return
		}
		startStr := strings.TrimSpace(spec[:dash])
		endStr := strings.TrimSpace(spec[dash+1:])

		var start, end int64
		if startStr == "" {
			suffix, err := strconv.ParseInt(endStr, 10, 64)
			if err != nil || suffix <= 0 {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
				http.Error(w, "invalid range", http.StatusRequestedRangeNotSatisfiable)
				return
			}
			if suffix > size {
				suffix = size
			}
			start = size - suffix
			end = size - 1
		} else {
			parsedStart, err := strconv.ParseInt(startStr, 10, 64)
			if err != nil || parsedStart < 0 || parsedStart >= size {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
				http.Error(w, "range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
				return
			}
			start = parsedStart
			if endStr == "" {
				end = size - 1
			} else {
				parsedEnd, err := strconv.ParseInt(endStr, 10, 64)
				if err != nil || parsedEnd < start {
					w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
					http.Error(w, "range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
					return
				}
				end = min(parsedEnd, size-1)
			}
		}

		maxEnd := start + videoRangeChunkBytes - 1
		if end > maxEnd {
			end = maxEnd
		}
		length := end - start + 1
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
		w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
		w.WriteHeader(http.StatusPartialContent)
		if r.Method != http.MethodHead {
			if _, err := f.Seek(start, io.SeekStart); err == nil {
				_, _ = io.CopyN(w, f, length)
			}
		}
		return
	}

	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, f)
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
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, "", false
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxImageDecodeDimension || cfg.Height > maxImageDecodeDimension ||
		int64(cfg.Width)*int64(cfg.Height) > maxImageDecodePixels {
		return nil, "", false
	}
	if cfg.Width <= maxDim && cfg.Height <= maxDim {
		return nil, "", false
	}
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
		isStreamable := isStreamableMediaExt(ext)
		maxBytes := int64(maxImageMediaBytes)
		if isStreamable {
			maxBytes = int64(maxVideoMediaBytes)
		}
		info, err := os.Stat(resolved)
		if err != nil || info.IsDir() || info.Size() == 0 || info.Size() > maxBytes {
			http.NotFound(w, r)
			return
		}
		if isStreamable {
			serveVideoMedia(w, r, resolved, fallbackMime, info.Size())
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
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if ext == ".svg" {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		}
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
