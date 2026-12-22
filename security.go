package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const maxUpdateDownloadBytes int64 = 256 * 1024 * 1024

var allowedUpdateRedirectHosts = map[string]bool{
	"github.com":                          true,
	"objects.githubusercontent.com":       true,
	"release-assets.githubusercontent.com": true,
	"github-releases.githubusercontent.com": true,
}

func isUNCPath(p string) bool {
	return strings.HasPrefix(p, `\\`) || strings.HasPrefix(p, "//")
}

func hasControlOrNul(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// isSafePhotoKey validates untrusted remote photo keys using path-segment checks
// so legacy keys containing spaces or Unicode stay valid while traversal and
// Windows drive/ADS tricks are rejected.
func isSafePhotoKey(key string) bool {
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 255 || hasControlOrNul(key) {
		return false
	}
	if key == "." || key == ".." {
		return false
	}
	if strings.ContainsAny(key, `/\:`) {
		return false
	}
	if filepath.VolumeName(key) != "" {
		return false
	}
	return filepath.Base(key) == key
}

func isWithinDir(baseDir, candidate string) bool {
	baseDir = strings.TrimSpace(baseDir)
	candidate = strings.TrimSpace(candidate)
	if baseDir == "" || candidate == "" || hasControlOrNul(candidate) || isUNCPath(candidate) {
		return false
	}
	absBase, err := filepath.Abs(filepath.Clean(baseDir))
	if err != nil {
		return false
	}
	absCand, err := filepath.Abs(filepath.Clean(candidate))
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(absBase, absCand)
	if err != nil {
		return false
	}
	if rel == "." {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false
	}
	return true
}

func normalizeAllowedPathKey(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || hasControlOrNul(p) || isUNCPath(p) {
		return ""
	}
	abs, err := filepath.Abs(filepath.Clean(p))
	if err != nil {
		return ""
	}
	if runtime.GOOS == "windows" {
		return strings.ToLower(abs)
	}
	return abs
}

func isAllowedExternalURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || hasControlOrNul(raw) {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return scheme == "http" || scheme == "https"
}

func isSafeExplorerPath(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" || hasControlOrNul(p) || isUNCPath(p) || strings.ContainsRune(p, '"') {
		return false
	}
	return true
}

func stampMarkOfTheWeb(filePath string) {
	if runtime.GOOS != "windows" {
		return
	}
	filePath = strings.TrimSpace(filePath)
	if filePath == "" || isUNCPath(filePath) {
		return
	}
	// Best-effort NTFS Zone.Identifier ADS (Internet zone = 3).
	_ = os.WriteFile(filePath+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0o600)
}

func validatePinnedUpdateURL(rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" || hasControlOrNul(rawURL) {
		return errors.New("empty update download URL")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid update download URL: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return errors.New("refusing non-HTTPS update URL")
	}
	if !strings.EqualFold(u.Hostname(), "github.com") || u.Port() != "" || u.User != nil {
		return errors.New("refusing to download update from untrusted host")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return errors.New("refusing update URL with query or fragment")
	}
	prefix := fmt.Sprintf("/%s/%s/releases/download/", RepoOwner, RepoName)
	if !strings.HasPrefix(u.Path, prefix) {
		return errors.New("refusing update URL outside configured repository releases")
	}
	rest := strings.TrimPrefix(u.Path, prefix)
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return errors.New("invalid release asset URL path")
	}
	for _, seg := range parts {
		if seg == "." || seg == ".." || strings.ContainsRune(seg, '\\') {
			return errors.New("invalid path segment in update URL")
		}
	}
	lowerAsset := strings.ToLower(parts[1])
	if !strings.HasSuffix(lowerAsset, ".exe") && lowerAsset != "sha256sums.txt" {
		return errors.New("unexpected update asset filename")
	}
	return nil
}

func newPinnedUpdateHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects while downloading update")
			}
			if !strings.EqualFold(req.URL.Scheme, "https") {
				return errors.New("refusing redirect to non-HTTPS URL")
			}
			host := strings.ToLower(req.URL.Hostname())
			if !allowedUpdateRedirectHosts[host] {
				return fmt.Errorf("refusing redirect to untrusted host %q", host)
			}
			return nil
		},
	}
}

func (a *App) allowLocalPath(p string) {
	key := normalizeAllowedPathKey(p)
	if key == "" {
		return
	}
	a.allowedPathsMu.Lock()
	if a.allowedPaths == nil {
		a.allowedPaths = make(map[string]struct{}, 32)
	}
	a.allowedPaths[key] = struct{}{}
	a.allowedPathsMu.Unlock()
}

func (a *App) clearAllowedLocalPaths() {
	a.allowedPathsMu.Lock()
	a.allowedPaths = nil
	a.allowedPathsMu.Unlock()
}

func (a *App) isAllowedLocalPath(candidate string) bool {
	key := normalizeAllowedPathKey(candidate)
	if key == "" {
		return false
	}

	a.allowedPathsMu.RLock()
	if a.allowedPaths != nil {
		if _, ok := a.allowedPaths[key]; ok {
			a.allowedPathsMu.RUnlock()
			return true
		}
	}
	a.allowedPathsMu.RUnlock()

	a.mu.RLock()
	prof := a.profileDir
	wp := a.config.ChatWallpaper
	msgs := a.messages
	a.mu.RUnlock()

	if wp != "" && normalizeAllowedPathKey(wp) == key {
		return true
	}

	roots := []string{
		resolveSharedFilesDir(prof, "Received Files", "Outpost Phoenix"),
		resolveSharedFilesDir(prof, "Screenshots", "OutpostPhoenix-Screenshots"),
		filepath.Dir(configFilePath()),
		filepath.Join(os.TempDir(), "outpost-phoenix"),
	}
	if prof != "" {
		roots = append(roots, prof)
	}
	roots = append(roots, omProfileBaseDirs()...)

	for _, root := range roots {
		if isWithinDir(root, candidate) {
			return true
		}
	}

	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].FilePath != "" && normalizeAllowedPathKey(msgs[i].FilePath) == key {
			return true
		}
	}
	return false
}
