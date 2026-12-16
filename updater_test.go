package main

import "testing"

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
