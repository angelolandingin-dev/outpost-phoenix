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
