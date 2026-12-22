package main

import (
	"reflect"
	"testing"
)

func TestPhase3AccountPrefsRoundTrip(t *testing.T) {
	dir := t.TempDir()

	src := defaultConfig()
	src.ArchivedConvos = []string{"dm:alice", "dm:bob"}
	src.ConvoNotifyModes = map[string]string{
		"room:eng@conference.host": "mentions",
		"dm:noisy":                 "muted",
	}
	src.ConvoMuteUntil = map[string]int64{
		"dm:noisy": 1900000000,
	}
	src.DndUntil = 1900003600
	src.DndScheduleEnabled = true
	src.DndStart = "23:15"
	src.DndEnd = "07:30"

	if err := saveAccountPrefs(dir, src); err != nil {
		t.Fatalf("saveAccountPrefs: %v", err)
	}

	loaded, ok := loadAccountPrefs(dir)
	if !ok {
		t.Fatal("loadAccountPrefs returned ok=false")
	}

	dst := defaultConfig()
	applyAccountPrefsToConfig(&dst, loaded)

	if !reflect.DeepEqual(dst.ArchivedConvos, src.ArchivedConvos) {
		t.Fatalf("ArchivedConvos = %v, want %v", dst.ArchivedConvos, src.ArchivedConvos)
	}
	if !reflect.DeepEqual(dst.ConvoNotifyModes, src.ConvoNotifyModes) {
		t.Fatalf("ConvoNotifyModes = %v, want %v", dst.ConvoNotifyModes, src.ConvoNotifyModes)
	}
	if !reflect.DeepEqual(dst.ConvoMuteUntil, src.ConvoMuteUntil) {
		t.Fatalf("ConvoMuteUntil = %v, want %v", dst.ConvoMuteUntil, src.ConvoMuteUntil)
	}
	if dst.DndUntil != src.DndUntil {
		t.Fatalf("DndUntil = %d, want %d", dst.DndUntil, src.DndUntil)
	}
	if dst.DndScheduleEnabled != src.DndScheduleEnabled {
		t.Fatalf("DndScheduleEnabled = %v, want %v", dst.DndScheduleEnabled, src.DndScheduleEnabled)
	}
	if dst.DndStart != src.DndStart || dst.DndEnd != src.DndEnd {
		t.Fatalf("DndStart/End = %q/%q, want %q/%q", dst.DndStart, dst.DndEnd, src.DndStart, src.DndEnd)
	}

	// Verify deep copy isolation between prefs and config.
	prefs := accountPrefsFromConfig(dst)
	prefs.ArchivedConvos[0] = "dm:mutated"
	prefs.ConvoNotifyModes["dm:noisy"] = "all"
	prefs.ConvoMuteUntil["dm:noisy"] = 0
	if dst.ArchivedConvos[0] != "dm:alice" || dst.ConvoNotifyModes["dm:noisy"] != "muted" || dst.ConvoMuteUntil["dm:noisy"] != 1900000000 {
		t.Fatalf("accountPrefsFromConfig shared backing slice/map with config")
	}

	clearAccountPrefsOnConfig(&dst)
	if len(dst.ArchivedConvos) != 0 || len(dst.ConvoNotifyModes) != 0 || len(dst.ConvoMuteUntil) != 0 {
		t.Fatalf("clearAccountPrefsOnConfig did not clear phase 3 collections")
	}
	if dst.DndUntil != 0 || dst.DndScheduleEnabled || dst.DndStart != "22:00" || dst.DndEnd != "08:00" {
		t.Fatalf("clearAccountPrefsOnConfig did not reset DND fields: %+v", dst)
	}
}

func TestPhase3NormalizeConfigDefaults(t *testing.T) {
	cfg := AppConfig{
		DndUntil: -50,
		DndStart: "99:99",
		DndEnd:   "",
	}
	normalizeConfig(&cfg)

	if cfg.ArchivedConvos == nil {
		t.Fatal("ArchivedConvos should be initialized to non-nil slice")
	}
	if cfg.ConvoNotifyModes == nil {
		t.Fatal("ConvoNotifyModes should be initialized to non-nil map")
	}
	if cfg.ConvoMuteUntil == nil {
		t.Fatal("ConvoMuteUntil should be initialized to non-nil map")
	}
	if cfg.DndUntil != 0 {
		t.Fatalf("DndUntil = %d, want 0", cfg.DndUntil)
	}
	if cfg.DndStart != "22:00" {
		t.Fatalf("DndStart = %q, want %q", cfg.DndStart, "22:00")
	}
	if cfg.DndEnd != "08:00" {
		t.Fatalf("DndEnd = %q, want %q", cfg.DndEnd, "08:00")
	}

	valid := AppConfig{
		DndStart: "21:30",
		DndEnd:   "06:45",
	}
	normalizeConfig(&valid)
	if valid.DndStart != "21:30" || valid.DndEnd != "06:45" {
		t.Fatalf("valid DndStart/End overwritten: %q/%q", valid.DndStart, valid.DndEnd)
	}
}
