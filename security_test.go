package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIsSafePhotoKey(t *testing.T) {
	valid := []string{
		"C1230102030405.jpg",
		"avatar_1.png",
		"legacy photo key.jpg",
		"user-42",
	}
	for _, k := range valid {
		if !isSafePhotoKey(k) {
			t.Errorf("expected %q to be valid photo key", k)
		}
	}
	invalid := []string{
		"",
		"   ",
		".",
		"..",
		"../secret.txt",
		`..\secret.txt`,
		"sub/file.jpg",
		`sub\file.jpg`,
		"C:evil.jpg",
		"file.jpg:Zone.Identifier",
		"bad\x00key.jpg",
		"bad\nkey.jpg",
	}
	for _, k := range invalid {
		if isSafePhotoKey(k) {
			t.Errorf("expected %q to be rejected as photo key", k)
		}
	}
}

func TestValidatePinnedUpdateURL(t *testing.T) {
	good := "https://github.com/" + RepoOwner + "/" + RepoName + "/releases/download/v0.3.12/Outpost-Phoenix-windows-amd64.exe"
	if err := validatePinnedUpdateURL(good); err != nil {
		t.Fatalf("expected valid release URL, got %v", err)
	}
	bad := []string{
		"",
		"http://github.com/" + RepoOwner + "/" + RepoName + "/releases/download/v0.3.12/Outpost-Phoenix-windows-amd64.exe",
		"https://github.com/attacker/evil/releases/download/v1.0.0/payload.exe",
		"https://objects.githubusercontent.com/attacker/payload.exe",
		"https://github.com/" + RepoOwner + "/" + RepoName + "/releases/download/v0.3.12/../../evil.exe",
		"https://github.com/" + RepoOwner + "/" + RepoName + "/releases/download/v0.3.12/script.bat",
		good + "?redirect=1",
	}
	for _, u := range bad {
		if err := validatePinnedUpdateURL(u); err == nil {
			t.Errorf("expected error for untrusted update URL %q", u)
		}
	}
}

func TestPinnedUpdateClientRejectsUntrustedRedirect(t *testing.T) {
	client := newPinnedUpdateHTTPClient(5 * time.Second)
	target, _ := url.Parse("https://evil.example.com/payload.exe")
	req := &http.Request{URL: target}
	if err := client.CheckRedirect(req, []*http.Request{{}}); err == nil {
		t.Fatal("expected redirect to untrusted host to fail")
	}
	goodTarget, _ := url.Parse("https://objects.githubusercontent.com/github-production-release-asset/123")
	goodReq := &http.Request{URL: goodTarget}
	if err := client.CheckRedirect(goodReq, []*http.Request{{}}); err != nil {
		t.Fatalf("expected redirect to objects.githubusercontent.com to pass, got %v", err)
	}
}

func TestIsAllowedExternalURLAndExplorerPath(t *testing.T) {
	if !isAllowedExternalURL("https://example.com/docs") || !isAllowedExternalURL("http://127.0.0.1:8080") {
		t.Fatal("expected http/https URLs to be allowed")
	}
	for _, bad := range []string{"file:///C:/Windows/System32/calc.exe", "javascript:alert(1)", "ms-msdt:/id", "cmd://calc"} {
		if isAllowedExternalURL(bad) {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
	if !isSafeExplorerPath(`C:\Users\alice\file.png`) {
		t.Fatal("expected normal path to be safe")
	}
	for _, bad := range []string{`\\evil\share\a.png`, `C:\Users\a" /c calc`, "C:\\bad\npath"} {
		if isSafeExplorerPath(bad) {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

func TestLocalMediaAndFileConfinement(t *testing.T) {
	dir := t.TempDir()
	unallowedImg := filepath.Join(dir, "secret.png")
	svgPath := filepath.Join(dir, "icon.svg")
	secretTxt := filepath.Join(dir, "secret.txt")
	_ = os.WriteFile(unallowedImg, []byte("\x89PNG\r\n\x1a\n"), 0o644)
	_ = os.WriteFile(svgPath, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), 0o644)
	_ = os.WriteFile(secretTxt, []byte("top-secret"), 0o644)

	app := NewApp()
	h := app.localMediaHandler()

	// Unallowed local path must return 404 on /om-media and error on GetTextFileContent.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(unallowedImg), nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unallowed media path, got %d", rec.Code)
	}
	if _, err := app.GetTextFileContent(secretTxt); err == nil {
		t.Fatal("expected GetTextFileContent to reject unallowed path")
	}

	// UNC path must always be rejected.
	if got := app.resolveLocalImagePath(`\\evil-host\share\leak.png`); got != "" {
		t.Fatalf("expected UNC path to be rejected, got %q", got)
	}

	// Allowed SVG must carry sandbox CSP and nosniff.
	app.allowLocalPath(svgPath)
	recSVG := httptest.NewRecorder()
	h.ServeHTTP(recSVG, httptest.NewRequest(http.MethodGet, "/om-media?p="+url.QueryEscape(svgPath), nil))
	if recSVG.Code != http.StatusOK {
		t.Fatalf("expected 200 for allowed svg, got %d", recSVG.Code)
	}
	if csp := recSVG.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox") {
		t.Fatalf("expected sandbox CSP for svg, got %q", csp)
	}
	if nosniff := recSVG.Header().Get("X-Content-Type-Options"); nosniff != "nosniff" {
		t.Fatalf("expected nosniff header, got %q", nosniff)
	}
}
