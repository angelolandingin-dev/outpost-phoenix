package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type UpdateInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	IsPrerelease   bool   `json:"isPrerelease"`
	ReleaseURL     string `json:"releaseUrl"`
	DownloadURL    string `json:"downloadUrl"`
	AssetName      string `json:"assetName"`
	AssetSize      int64  `json:"assetSize"`
	ReleaseNotes   string `json:"releaseNotes"`
	PublishedAt    string `json:"publishedAt"`
	CheckedAt      string `json:"checkedAt"`
	Error          string `json:"error"`
}

type githubRelease struct {
	TagName     string `json:"tag_name"`
	HTMLURL     string `json:"html_url"`
	Body        string `json:"body"`
	PublishedAt string `json:"published_at"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	Assets      []struct {
		Name               string `json:"name"`
		Size               int64  `json:"size"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func splitSemver(v string) ([3]int, string) {
	v = strings.TrimSpace(strings.TrimPrefix(v, "v"))
	if idx := strings.IndexByte(v, '+'); idx != -1 {
		v = v[:idx]
	}
	pre := ""
	if idx := strings.IndexByte(v, '-'); idx != -1 {
		pre = v[idx+1:]
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var core [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		core[i] = n
	}
	return core, pre
}

func comparePrerelease(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}
	ap := strings.Split(a, ".")
	bp := strings.Split(b, ".")
	n := len(ap)
	if len(bp) < n {
		n = len(bp)
	}
	for i := 0; i < n; i++ {
		if ap[i] == bp[i] {
			continue
		}
		ai, aErr := strconv.Atoi(ap[i])
		bi, bErr := strconv.Atoi(bp[i])
		if aErr == nil && bErr == nil {
			if ai > bi {
				return 1
			}
			return -1
		}
		if aErr == nil {
			return -1
		}
		if bErr == nil {
			return 1
		}
		if ap[i] > bp[i] {
			return 1
		}
		return -1
	}
	if len(ap) > len(bp) {
		return 1
	}
	return -1
}

func isNewerVersion(latest, current string) bool {
	lCore, lPre := splitSemver(latest)
	cCore, cPre := splitSemver(current)
	for i := 0; i < 3; i++ {
		if lCore[i] != cCore[i] {
			return lCore[i] > cCore[i]
		}
	}
	return comparePrerelease(lPre, cPre) > 0
}

// shouldOfferRelease decides whether latest should be presented as an update.
// Normally only a strictly newer version qualifies. Exception: when the user
// has prereleases disabled but is currently running a prerelease build, the
// latest stable release is offered even if its version core is lower (for
// example after a beta line was deleted or abandoned). That is the escape
// hatch back to the stable channel; without it a deleted beta line traps
// the client because no stable version is ever "newer" than it.
func shouldOfferRelease(latest, current string, includePrereleases bool, latestIsPrerelease bool) bool {
	if isNewerVersion(latest, current) {
		return true
	}
	if includePrereleases || latestIsPrerelease {
		return false
	}
	_, curPre := splitSemver(current)
	if curPre == "" {
		return false
	}
	latest = strings.TrimSpace(strings.TrimPrefix(latest, "v"))
	current = strings.TrimSpace(strings.TrimPrefix(current, "v"))
	return latest != "" && !strings.EqualFold(latest, current)
}

type releaseCacheEntry struct {
	etag string
	info UpdateInfo
}

var (
	updateCacheMu sync.Mutex
	releaseCache  = map[bool]releaseCacheEntry{}
	githubAPIBase = "https://api.github.com"
	githubWebBase = "https://github.com"
)

type githubAtomFeed struct {
	Entries []githubAtomEntry `xml:"entry"`
}

type githubAtomEntry struct {
	ID      string           `xml:"id"`
	Updated string           `xml:"updated"`
	Links   []githubAtomLink `xml:"link"`
}

type githubAtomLink struct {
	Href string `xml:"href,attr"`
}

func extractTagFromAtomEntry(e githubAtomEntry) string {
	const marker = "/releases/tag/"
	for _, l := range e.Links {
		if idx := strings.Index(l.Href, marker); idx != -1 {
			tag := strings.TrimSpace(l.Href[idx+len(marker):])
			if q := strings.IndexAny(tag, "?#/"); q != -1 {
				tag = tag[:q]
			}
			if tag != "" {
				return tag
			}
		}
	}
	if idx := strings.LastIndex(e.ID, "/"); idx != -1 {
		return strings.TrimSpace(e.ID[idx+1:])
	}
	return ""
}

func fetchLatestReleaseViaAtom(info UpdateInfo, includePrereleases bool) (UpdateInfo, bool) {
	atomURL := fmt.Sprintf("%s/%s/%s/releases.atom", strings.TrimRight(githubWebBase, "/"), RepoOwner, RepoName)
	req, err := http.NewRequest(http.MethodGet, atomURL, nil)
	if err != nil {
		return info, false
	}
	req.Header.Set("Accept", "application/atom+xml, application/xml")
	req.Header.Set("User-Agent", fmt.Sprintf("OutpostPhoenix/%s", AppVersion))
	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return info, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return info, false
	}
	var feed githubAtomFeed
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 512*1024)).Decode(&feed); err != nil {
		return info, false
	}

	var bestTag, bestUpdated string
	for _, entry := range feed.Entries {
		tag := extractTagFromAtomEntry(entry)
		if tag == "" {
			continue
		}
		if bestTag == "" || isNewerVersion(strings.TrimPrefix(tag, "v"), strings.TrimPrefix(bestTag, "v")) {
			bestTag = tag
			bestUpdated = strings.TrimSpace(entry.Updated)
		}
	}
	if bestTag == "" {
		return info, false
	}

	ver := strings.TrimPrefix(bestTag, "v")
	webBase := strings.TrimRight(githubWebBase, "/")
	info.LatestVersion = ver
	info.IsPrerelease = strings.Contains(ver, "-")
	info.PublishedAt = bestUpdated
	info.ReleaseURL = fmt.Sprintf("%s/%s/%s/releases/tag/%s", webBase, RepoOwner, RepoName, bestTag)
	info.DownloadURL = fmt.Sprintf("%s/%s/%s/releases/download/%s/Outpost-Phoenix-windows-amd64.exe", webBase, RepoOwner, RepoName, bestTag)
	info.AssetName = "Outpost-Phoenix-windows-amd64.exe"
	info.HasUpdate = shouldOfferRelease(ver, info.CurrentVersion, includePrereleases, info.IsPrerelease)
	info.Error = ""
	if info.HasUpdate {
		info.ReleaseNotes = fmt.Sprintf("Outpost Phoenix **%s** is available. Click **Download & Restart** to update, or **View on GitHub** for full release notes.", bestTag)
	} else {
		info.ReleaseNotes = fmt.Sprintf("You are running the latest release (**%s**).", bestTag)
	}
	return info, true
}

func fetchLatestReleaseViaWebFallback(info UpdateInfo, includePrereleases bool) (UpdateInfo, bool) {
	// GitHub's /releases/latest redirect only ever targets the latest stable release,
	// so pre-release checks must read releases.atom instead of silently reporting stable.
	if includePrereleases {
		return fetchLatestReleaseViaAtom(info, true)
	}
	return fetchLatestReleaseViaRedirect(info, false)
}

func fetchLatestReleaseViaRedirect(info UpdateInfo, includePrereleases bool) (UpdateInfo, bool) {
	webBase := strings.TrimRight(githubWebBase, "/")
	webURL := fmt.Sprintf("%s/%s/%s/releases/latest", webBase, RepoOwner, RepoName)
	req, err := http.NewRequest(http.MethodHead, webURL, nil)
	if err != nil {
		return info, false
	}
	req.Header.Set("User-Agent", fmt.Sprintf("OutpostPhoenix/%s", AppVersion))
	noRedirectClient := &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := noRedirectClient.Do(req)
	if err != nil {
		return info, false
	}
	_ = resp.Body.Close()
	loc := strings.TrimSpace(resp.Header.Get("Location"))
	if loc == "" {
		return info, false
	}
	const marker = "/releases/tag/"
	idx := strings.Index(loc, marker)
	if idx == -1 {
		return info, false
	}
	tag := strings.TrimSpace(loc[idx+len(marker):])
	if q := strings.IndexAny(tag, "?#/"); q != -1 {
		tag = tag[:q]
	}
	if tag == "" {
		return info, false
	}
	ver := strings.TrimPrefix(tag, "v")
	info.LatestVersion = ver
	info.ReleaseURL = fmt.Sprintf("%s/%s/%s/releases/tag/%s", webBase, RepoOwner, RepoName, tag)
	info.DownloadURL = fmt.Sprintf("%s/%s/%s/releases/download/%s/Outpost-Phoenix-windows-amd64.exe", webBase, RepoOwner, RepoName, tag)
	info.AssetName = "Outpost-Phoenix-windows-amd64.exe"
	// The redirect target is always the latest stable release.
	info.HasUpdate = shouldOfferRelease(ver, info.CurrentVersion, includePrereleases, false)
	info.Error = ""
	if info.HasUpdate && !isNewerVersion(ver, info.CurrentVersion) {
		info.ReleaseNotes = fmt.Sprintf("You are running prerelease **v%s**. Switching to the stable channel: Outpost Phoenix **%s** is the latest stable release. Click **Download & Restart** to switch, or **View on GitHub** for full release notes.", info.CurrentVersion, tag)
	} else if info.HasUpdate {
		info.ReleaseNotes = fmt.Sprintf("Outpost Phoenix **%s** is available. Click **Download & Restart** to update, or **View on GitHub** for full release notes.", tag)
	} else {
		info.ReleaseNotes = fmt.Sprintf("You are running the latest release (**%s**).", tag)
	}
	return info, true
}

func populateUpdateInfoFromRelease(info UpdateInfo, rel githubRelease, includePrereleases bool) UpdateInfo {
	info.LatestVersion = strings.TrimPrefix(rel.TagName, "v")
	info.IsPrerelease = rel.Prerelease || strings.Contains(info.LatestVersion, "-")
	info.ReleaseURL = rel.HTMLURL
	info.ReleaseNotes = rel.Body
	info.PublishedAt = rel.PublishedAt
	info.HasUpdate = shouldOfferRelease(info.LatestVersion, info.CurrentVersion, includePrereleases, info.IsPrerelease)
	if info.HasUpdate && !isNewerVersion(info.LatestVersion, info.CurrentVersion) {
		info.ReleaseNotes = fmt.Sprintf("You are running prerelease **v%s** and prereleases are disabled. The latest stable release is **v%s**.\n\n%s", info.CurrentVersion, info.LatestVersion, info.ReleaseNotes)
	}

	for _, asset := range rel.Assets {
		lower := strings.ToLower(asset.Name)
		if !strings.HasSuffix(lower, ".exe") {
			continue
		}
		// Never pick the NSIS installer for in-app binary self-update
		if strings.Contains(lower, "setup") || strings.Contains(lower, "installer") {
			continue
		}
		info.DownloadURL = asset.BrowserDownloadURL
		info.AssetName = asset.Name
		info.AssetSize = asset.Size
		if strings.Contains(lower, "amd64") || strings.Contains(lower, "windows") {
			break
		}
	}
	return info
}

func fetchLatestReleaseInfo(includePrereleases bool) UpdateInfo {
	info := UpdateInfo{
		CurrentVersion: strings.TrimPrefix(AppVersion, "v"),
		CheckedAt:      time.Now().Format(time.RFC3339),
		ReleaseURL:     fmt.Sprintf("https://github.com/%s/%s/releases", RepoOwner, RepoName),
	}

	updateCacheMu.Lock()
	cached := releaseCache[includePrereleases]
	updateCacheMu.Unlock()

	apiBase := strings.TrimRight(githubAPIBase, "/")
	apiURL := fmt.Sprintf("%s/repos/%s/%s/releases/latest", apiBase, RepoOwner, RepoName)
	if includePrereleases {
		apiURL = fmt.Sprintf("%s/repos/%s/%s/releases?per_page=20", apiBase, RepoOwner, RepoName)
	}
	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", fmt.Sprintf("OutpostPhoenix/%s", AppVersion))
	if cached.etag != "" {
		req.Header.Set("If-None-Match", cached.etag)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		if fallback, ok := fetchLatestReleaseViaWebFallback(info, includePrereleases); ok {
			return fallback
		}
		info.Error = fmt.Sprintf("update check failed: %v", err)
		return info
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified && cached.info.LatestVersion != "" {
		cachedInfo := cached.info
		cachedInfo.CurrentVersion = info.CurrentVersion
		cachedInfo.CheckedAt = info.CheckedAt
		cachedInfo.HasUpdate = shouldOfferRelease(cachedInfo.LatestVersion, cachedInfo.CurrentVersion, includePrereleases, cachedInfo.IsPrerelease)
		cachedInfo.Error = ""
		return cachedInfo
	}
	if resp.StatusCode == http.StatusNotFound {
		info.LatestVersion = info.CurrentVersion
		return info
	}
	if resp.StatusCode != http.StatusOK {
		if fallback, ok := fetchLatestReleaseViaWebFallback(info, includePrereleases); ok {
			return fallback
		}
		info.Error = fmt.Sprintf("GitHub API returned status %d", resp.StatusCode)
		return info
	}

	var chosen githubRelease
	if includePrereleases {
		var rels []githubRelease
		if err := json.NewDecoder(resp.Body).Decode(&rels); err != nil {
			if fallback, ok := fetchLatestReleaseViaWebFallback(info, includePrereleases); ok {
				return fallback
			}
			info.Error = fmt.Sprintf("failed to decode releases: %v", err)
			return info
		}
		found := false
		for _, r := range rels {
			if r.Draft || strings.TrimSpace(r.TagName) == "" {
				continue
			}
			if !found || isNewerVersion(strings.TrimPrefix(r.TagName, "v"), strings.TrimPrefix(chosen.TagName, "v")) {
				chosen = r
				found = true
			}
		}
		if !found {
			info.LatestVersion = info.CurrentVersion
			return info
		}
	} else {
		if err := json.NewDecoder(resp.Body).Decode(&chosen); err != nil {
			if fallback, ok := fetchLatestReleaseViaWebFallback(info, includePrereleases); ok {
				return fallback
			}
			info.Error = fmt.Sprintf("failed to decode release: %v", err)
			return info
		}
	}

	info = populateUpdateInfoFromRelease(info, chosen, includePrereleases)

	if etag := strings.TrimSpace(resp.Header.Get("ETag")); etag != "" {
		updateCacheMu.Lock()
		releaseCache[includePrereleases] = releaseCacheEntry{etag: etag, info: info}
		updateCacheMu.Unlock()
	}

	return info
}

func cleanupOldBinary() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	removeOld := func() {
		_ = os.Remove(exePath + ".old")
		_ = os.Remove(exePath + ".new")
		if matches, err := filepath.Glob(exePath + ".old.*"); err == nil {
			for _, m := range matches {
				_ = os.Remove(m)
			}
		}
	}
	removeOld()
	go func() {
		time.Sleep(2 * time.Second)
		removeOld()
	}()
}

func parseSHA256Sums(raw, assetFile string) (string, error) {
	want := strings.ToLower(filepath.Base(strings.TrimPrefix(strings.TrimSpace(assetFile), "*")))
	if want == "" {
		return "", errors.New("missing update asset filename")
	}
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		name := strings.ToLower(filepath.Base(strings.TrimPrefix(fields[1], "*")))
		if name != want {
			continue
		}
		sum := strings.ToLower(strings.TrimSpace(fields[0]))
		if len(sum) != 64 {
			return "", errors.New("invalid SHA-256 value in checksum manifest")
		}
		if _, err := hex.DecodeString(sum); err != nil {
			return "", errors.New("invalid SHA-256 value in checksum manifest")
		}
		return sum, nil
	}
	return "", fmt.Errorf("checksum manifest does not list %s", want)
}

func fetchReleaseSHA256Sums(ctx context.Context, client *http.Client, sumsURL, assetFile string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	sReq, err := http.NewRequestWithContext(ctx, http.MethodGet, sumsURL, nil)
	if err != nil {
		return "", err
	}
	sReq.Header.Set("User-Agent", fmt.Sprintf("OutpostPhoenix/%s", AppVersion))
	sResp, err := client.Do(sReq)
	if err != nil {
		return "", fmt.Errorf("fetch checksum manifest: %w", err)
	}
	defer sResp.Body.Close()
	if sResp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch checksum manifest: HTTP %d", sResp.StatusCode)
	}
	rawSums, err := io.ReadAll(io.LimitReader(sResp.Body, 64*1024))
	if err != nil {
		return "", fmt.Errorf("read checksum manifest: %w", err)
	}
	return parseSHA256Sums(string(rawSums), assetFile)
}

func downloadAndApplyUpdate(ctx context.Context, downloadURL string, beforeExit func()) error {
	if err := validatePinnedUpdateURL(downloadURL); err != nil {
		return err
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot locate current executable: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", fmt.Sprintf("OutpostPhoenix/%s", AppVersion))

	client := newPinnedUpdateHTTPClient(5 * time.Minute)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxUpdateDownloadBytes {
		return fmt.Errorf("update download exceeds %d MB limit", maxUpdateDownloadBytes/(1024*1024))
	}

	newPath := exePath + ".new"
	oldPath := exePath + ".old"
	_ = os.Remove(newPath)

	out, err := os.Create(newPath)
	if err != nil {
		return fmt.Errorf("cannot write update file (try moving exe to a writable folder): %w", err)
	}

	total := resp.ContentLength
	var downloaded int64
	hasher := sha256.New()
	buf := make([]byte, 32*1024)
	lastPct := -1

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if downloaded+int64(n) > maxUpdateDownloadBytes {
				out.Close()
				_ = os.Remove(newPath)
				return fmt.Errorf("update download exceeds %d MB limit", maxUpdateDownloadBytes/(1024*1024))
			}
			if _, writeErr := out.Write(buf[:n]); writeErr != nil {
				out.Close()
				_ = os.Remove(newPath)
				return fmt.Errorf("write error: %w", writeErr)
			}
			_, _ = hasher.Write(buf[:n])
			downloaded += int64(n)
			if total > 0 && ctx != nil {
				pct := int(downloaded * 100 / total)
				if pct != lastPct {
					lastPct = pct
					runtime.EventsEmit(ctx, "update:progress", map[string]any{
						"percent":    pct,
						"downloaded": downloaded,
						"total":      total,
					})
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			out.Close()
			_ = os.Remove(newPath)
			return fmt.Errorf("stream interrupted: %w", readErr)
		}
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(newPath)
		return err
	}

	f, err := os.Open(newPath)
	if err != nil {
		return err
	}
	magic := make([]byte, 2)
	_, readErr := io.ReadFull(f, magic)
	f.Close()
	if readErr != nil || magic[0] != 'M' || magic[1] != 'Z' {
		_ = os.Remove(newPath)
		return errors.New("downloaded file is not a valid Windows executable")
	}

	// Verify SHA-256 against the release's mandatory SHA256SUMS.txt manifest.
	actualHash := hex.EncodeToString(hasher.Sum(nil))
	idx := strings.LastIndex(downloadURL, "/")
	if idx <= 0 || idx == len(downloadURL)-1 {
		_ = os.Remove(newPath)
		return errors.New("cannot verify update checksum: missing asset filename")
	}
	assetFile := downloadURL[idx+1:]
	sumsURL := downloadURL[:idx+1] + "SHA256SUMS.txt"
	expectedHash, err := fetchReleaseSHA256Sums(ctx, client, sumsURL, assetFile)
	if err != nil {
		_ = os.Remove(newPath)
		return fmt.Errorf("update checksum verification failed: %w", err)
	}
	if !strings.EqualFold(expectedHash, actualHash) {
		_ = os.Remove(newPath)
		return errors.New("update checksum verification failed: SHA-256 mismatch")
	}

	if err := os.Remove(oldPath); err != nil && !os.IsNotExist(err) {
		// Previous .old may still be held by an older lingering process; use a unique backup name
		oldPath = fmt.Sprintf("%s.old.%d", exePath, os.Getpid())
	}
	if err := os.Rename(exePath, oldPath); err != nil {
		_ = os.Remove(newPath)
		return fmt.Errorf("could not swap current binary: %w", err)
	}
	if err := os.Rename(newPath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath)
		return fmt.Errorf("could not install new binary: %w", err)
	}

	if beforeExit != nil {
		beforeExit()
	}

	cmd := exec.Command(exePath, "--updated")
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("updated successfully, please reopen manually: %w", err)
	}

	go func() {
		time.Sleep(200 * time.Millisecond)
		if ctx != nil {
			runtime.Quit(ctx)
		}
		time.Sleep(500 * time.Millisecond)
		os.Exit(0)
	}()
	return nil
}
