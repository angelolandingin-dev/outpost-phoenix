package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalMediaHandlerScalesLargeImageAndCaches(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "big.png")

	src := image.NewRGBA(image.Rect(0, 0, 1600, 1200))
	for y := 0; y < 1200; y++ {
		for x := 0; x < 1600; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(imgPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	app.allowLocalPath(imgPath)
	h := app.localMediaHandler()

	// Scaled thumbnail request
	req := httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(imgPath)+"&w=400", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/jpeg" {
		t.Fatalf("expected opaque scaled image to be image/jpeg, got %q", ct)
	}
	decoded, _, err := image.Decode(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatalf("failed to decode thumbnail: %v", err)
	}
	if decoded.Bounds().Dx() != 400 || decoded.Bounds().Dy() != 300 {
		t.Fatalf("expected 400x300 thumbnail, got %dx%d", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}

	// ETag 304 check
	etag := rec.Header().Get("ETag")
	req304 := httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(imgPath)+"&w=400", nil)
	req304.Header.Set("If-None-Match", etag)
	rec304 := httptest.NewRecorder()
	h.ServeHTTP(rec304, req304)
	if rec304.Code != http.StatusNotModified {
		t.Fatalf("expected 304 Not Modified, got %d", rec304.Code)
	}

	// Reject non-image file
	txtPath := filepath.Join(dir, "secret.txt")
	_ = os.WriteFile(txtPath, []byte("hello"), 0o644)
	reqTxt := httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(txtPath), nil)
	recTxt := httptest.NewRecorder()
	h.ServeHTTP(recTxt, reqTxt)
	if recTxt.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for non-image, got %d", recTxt.Code)
	}
}

func TestLocalMediaHandlerServesVideoRange(t *testing.T) {
	dir := t.TempDir()
	vidPath := filepath.Join(dir, "loop.mp4")
	payload := bytes.Repeat([]byte("0123456789abcdef"), 256*1024) // 4 MiB
	if err := os.WriteFile(vidPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	app.allowLocalPath(vidPath)
	h := app.localMediaHandler()

	// Explicit small Range request
	req := httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(vidPath), nil)
	req.Header.Set("Range", "bytes=16-31")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent {
		t.Fatalf("expected 206, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "video/mp4" {
		t.Fatalf("expected video/mp4, got %q", ct)
	}
	if got := rec.Body.String(); got != "0123456789abcdef" {
		t.Fatalf("unexpected range body: %q", got)
	}

	// Open-ended Range request should be clamped to videoRangeChunkBytes (2 MiB)
	reqOpen := httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(vidPath), nil)
	reqOpen.Header.Set("Range", "bytes=0-")
	recOpen := httptest.NewRecorder()
	h.ServeHTTP(recOpen, reqOpen)
	if recOpen.Code != http.StatusPartialContent {
		t.Fatalf("expected 206, got %d", recOpen.Code)
	}
	if recOpen.Body.Len() != videoRangeChunkBytes {
		t.Fatalf("expected clamped chunk %d, got %d", videoRangeChunkBytes, recOpen.Body.Len())
	}

	// Unsatisfiable range -> 416
	reqBad := httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(vidPath), nil)
	reqBad.Header.Set("Range", "bytes=99999999-")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("expected 416, got %d", recBad.Code)
	}
}
