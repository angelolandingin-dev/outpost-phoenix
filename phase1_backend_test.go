package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhase1AllowedMediaExtAndStreamable(t *testing.T) {
	allowed := map[string]string{
		".mov":  "video/quicktime",
		".MOV":  "video/quicktime",
		".mp4":  "video/mp4",
		".webm": "video/webm",
		".mp3":  "audio/mpeg",
		".wav":  "audio/wav",
		".ogg":  "audio/ogg",
		".m4a":  "audio/mp4",
		".flac": "audio/flac",
		".opus": "audio/opus",
		".aac":  "audio/aac",
	}
	for ext, wantMime := range allowed {
		gotMime, ok := isAllowedMediaExt(ext)
		if !ok {
			t.Fatalf("isAllowedMediaExt(%q) = false, want true", ext)
		}
		if gotMime != wantMime {
			t.Fatalf("isAllowedMediaExt(%q) mime = %q, want %q", ext, gotMime, wantMime)
		}
		if !isStreamableMediaExt(ext) {
			t.Fatalf("isStreamableMediaExt(%q) = false, want true", ext)
		}
	}

	if mime, ok := isAllowedMediaExt(".png"); !ok || mime != "image/png" {
		t.Fatalf("expected .png to remain image/png, got %q, %v", mime, ok)
	}
	if isStreamableMediaExt(".png") {
		t.Fatalf("expected .png not to be streamable")
	}
	for _, bad := range []string{".txt", ".exe", ".pdf", ""} {
		if _, ok := isAllowedMediaExt(bad); ok {
			t.Fatalf("expected %q to be rejected by isAllowedMediaExt", bad)
		}
	}
}

func TestPhase1LocalMediaHandlerRangeAudioAndVideo(t *testing.T) {
	dir := t.TempDir()
	payload := bytes.Repeat([]byte("0123456789abcdef"), 192*1024) // 3 MiB

	cases := []struct {
		name string
		mime string
	}{
		{name: "voice.mp3", mime: "audio/mpeg"},
		{name: "clip.mp4", mime: "video/mp4"},
	}

	app := NewApp()
	h := app.localMediaHandler()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(dir, tc.name)
			if err := os.WriteFile(p, payload, 0o644); err != nil {
				t.Fatal(err)
			}
			app.allowLocalPath(p)

			req := httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(p), nil)
			req.Header.Set("Range", "bytes=32-47")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusPartialContent {
				t.Fatalf("expected 206, got %d", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != tc.mime {
				t.Fatalf("expected Content-Type %q, got %q", tc.mime, ct)
			}
			if ar := rec.Header().Get("Accept-Ranges"); ar != "bytes" {
				t.Fatalf("expected Accept-Ranges bytes, got %q", ar)
			}
			if got := rec.Body.String(); got != "0123456789abcdef" {
				t.Fatalf("unexpected range body: %q", got)
			}

			// Open-ended range clamps to videoRangeChunkBytes (2 MiB)
			reqOpen := httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(p), nil)
			reqOpen.Header.Set("Range", "bytes=0-")
			recOpen := httptest.NewRecorder()
			h.ServeHTTP(recOpen, reqOpen)
			if recOpen.Code != http.StatusPartialContent {
				t.Fatalf("expected 206 for open range, got %d", recOpen.Code)
			}
			if recOpen.Body.Len() != videoRangeChunkBytes {
				t.Fatalf("expected clamped chunk %d, got %d", videoRangeChunkBytes, recOpen.Body.Len())
			}
		})
	}
}

func TestPhase1FormatConversationExportMarkdownAndJSON(t *testing.T) {
	msgs := []Message{
		{
			Date:       "2026-12-20",
			Time:       "09:15:00",
			From:       "Alice",
			To:         "Bob",
			IsOutgoing: false,
			MessageID:  "m1",
			Message:    "Morning!",
		},
		{
			Date:           "2026-12-20",
			Time:           "09:16:12",
			From:           "Bob",
			To:             "Alice",
			IsOutgoing:     true,
			MessageID:      "m2",
			ReplyMessageID: "m1",
			Message:        "See attached",
			IsFile:         true,
			FileName:       "report.pdf",
			IsEdit:         true,
			IsStarred:      true,
			ReactedUsers:   "Alice:thumbsup",
		},
		{
			Date:       "2026-12-21",
			Time:       "14:00:00",
			From:       "Alice",
			To:         "Bob",
			IsOutgoing: false,
			MessageID:  "m3",
			Message:    "Got it.",
		},
	}

	mdBytes, err := formatConversationExport("Alice & Bob", "md", msgs)
	if err != nil {
		t.Fatalf("formatConversationExport(md) error: %v", err)
	}
	md := string(mdBytes)
	for _, want := range []string{
		"# Alice & Bob",
		"Exported: ",
		"## 2026-12-20",
		"## 2026-12-21",
		"**Alice** (09:15:00): Morning!",
		"**Bob** (09:16:12): [Reply to m1] [File: report.pdf] See attached",
		"**Alice** (14:00:00): Got it.",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown export missing %q\nfull output:\n%s", want, md)
		}
	}

	jsonBytes, err := formatConversationExport("Alice & Bob", "json", msgs)
	if err != nil {
		t.Fatalf("formatConversationExport(json) error: %v", err)
	}
	var parsed struct {
		Title      string `json:"title"`
		ExportedAt string `json:"exportedAt"`
		Count      int    `json:"count"`
		Messages   []struct {
			Date           string `json:"date"`
			Time           string `json:"time"`
			From           string `json:"from"`
			To             string `json:"to"`
			IsOutgoing     bool   `json:"isOutgoing"`
			MessageID      string `json:"messageId"`
			ReplyMessageID string `json:"replyMessageId"`
			Message        string `json:"message"`
			IsFile         bool   `json:"isFile"`
			FileName       string `json:"fileName"`
			IsEdit         bool   `json:"isEdit"`
			IsStarred      bool   `json:"isStarred"`
			ReactedUsers   string `json:"reactedUsers"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("failed to unmarshal json export: %v", err)
	}
	if parsed.Title != "Alice & Bob" || parsed.Count != 3 || parsed.ExportedAt == "" {
		t.Fatalf("unexpected json header: %+v", parsed)
	}
	if len(parsed.Messages) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(parsed.Messages))
	}
	m2 := parsed.Messages[1]
	if m2.MessageID != "m2" || m2.ReplyMessageID != "m1" || !m2.IsFile || m2.FileName != "report.pdf" || !m2.IsEdit || !m2.IsStarred || m2.ReactedUsers != "Alice:thumbsup" {
		t.Fatalf("unexpected exported m2: %+v", m2)
	}

	if _, err := formatConversationExport("Test", "xml", msgs); err == nil {
		t.Fatalf("expected error for unsupported format")
	}
}

func TestPhase1SetUnreadBadgeSafe(t *testing.T) {
	// Nil tray on App must be a safe no-op
	app := NewApp()
	app.SetUnreadBadge(0)
	app.SetUnreadBadge(5)
	app.SetUnreadBadge(120)

	// Nil TrayManager receiver must be a safe no-op
	var nilTray *TrayManager
	nilTray.SetUnreadBadge(3)
	nilTray.SetUnreadBadge(0)

	// Non-nil TrayManager with no live app window must not panic
	tm := &TrayManager{}
	tm.SetUnreadBadge(1)
	tm.SetUnreadBadge(99)
	tm.SetUnreadBadge(150)
	tm.SetUnreadBadge(0)
}
