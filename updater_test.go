package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShouldOfferRelease(t *testing.T) {
	cases := []struct {
		name       string
		latest     string
		current    string
		includePre bool
		latestPre  bool
		want       bool
	}{
		{"newer stable offered", "0.13.10", "0.13.9", false, false, true},
		{"same stable not offered", "0.13.9", "0.13.9", false, false, false},
		{"older stable not offered to stable current", "0.13.8", "0.13.9", false, false, false},
		{"stable newer core than prerelease current", "0.13.10", "0.13.10-beta.1", false, false, true},
		{"stable same core as prerelease current", "0.13.9", "0.13.9-beta.8", false, false, true},
		{"rollback to older stable when prereleases off", "0.13.9", "0.13.10-beta.1", false, false, true},
		{"no rollback when prereleases on", "0.13.9", "0.13.10-beta.1", true, false, false},
		{"no rollback to a prerelease latest", "0.13.9-beta.8", "0.13.10-beta.1", false, true, false},
		{"newer prerelease offered when prereleases on", "0.13.10-beta.2", "0.13.10-beta.1", true, true, true},
		{"empty latest never offered", "", "0.13.10-beta.1", false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldOfferRelease(tc.latest, tc.current, tc.includePre, tc.latestPre); got != tc.want {
				t.Errorf("shouldOfferRelease(%q, %q, includePre=%v, latestPre=%v) = %v, want %v", tc.latest, tc.current, tc.includePre, tc.latestPre, got, tc.want)
			}
		})
	}
}

func TestRateLimitedPrereleaseFallbackUsesAtomFeed(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer apiSrv.Close()

	webSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/angelolandingin-dev/outpost-phoenix/releases.atom":
			w.Header().Set("Content-Type", "application/atom+xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <id>tag:github.com,2008:Repository/1/v0.4.0-beta.5</id>
    <updated>2026-12-22T02:06:51Z</updated>
    <link rel="alternate" href="https://github.com/angelolandingin-dev/outpost-phoenix/releases/tag/v0.4.0-beta.5"/>
  </entry>
  <entry>
    <id>tag:github.com,2008:Repository/1/v0.4.0-beta.6</id>
    <updated>2026-12-22T02:14:30Z</updated>
    <link rel="alternate" href="https://github.com/angelolandingin-dev/outpost-phoenix/releases/tag/v0.4.0-beta.6"/>
  </entry>
  <entry>
    <id>tag:github.com,2008:Repository/1/v0.3.13</id>
    <updated>2026-12-21T01:19:33Z</updated>
    <link rel="alternate" href="https://github.com/angelolandingin-dev/outpost-phoenix/releases/tag/v0.3.13"/>
  </entry>
</feed>`))
		case "/angelolandingin-dev/outpost-phoenix/releases/latest":
			w.Header().Set("Location", "https://github.com/angelolandingin-dev/outpost-phoenix/releases/tag/v0.3.13")
			w.WriteHeader(http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer webSrv.Close()

	origAPI, origWeb, origVer := githubAPIBase, githubWebBase, AppVersion
	defer func() {
		githubAPIBase, githubWebBase, AppVersion = origAPI, origWeb, origVer
		updateCacheMu.Lock()
		releaseCache = map[bool]releaseCacheEntry{}
		updateCacheMu.Unlock()
	}()
	githubAPIBase = apiSrv.URL
	githubWebBase = webSrv.URL
	AppVersion = "0.3.13"

	preInfo := fetchLatestReleaseInfo(true)
	if !preInfo.HasUpdate || preInfo.LatestVersion != "0.4.0-beta.6" || !preInfo.IsPrerelease {
		t.Fatalf("expected prerelease atom fallback to find v0.4.0-beta.6, got %+v", preInfo)
	}

	stableInfo := fetchLatestReleaseInfo(false)
	if stableInfo.HasUpdate || stableInfo.LatestVersion != "0.3.13" {
		t.Fatalf("expected stable redirect fallback to report v0.3.13 up to date, got %+v", stableInfo)
	}
}
