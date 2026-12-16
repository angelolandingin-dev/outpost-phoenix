package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureOMProfileDirCreatesStandaloneTables(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", t.TempDir())

	prof := ensureOMProfileDir("", "alice")
	want := filepath.Join(appData, "OutpostPhoenix", "Profiles", "ALICE")
	if prof != want {
		t.Fatalf("profileDir = %q, want %q", prof, want)
	}

	omPath := filepath.Join(prof, "OM.db3")
	if _, err := os.Stat(omPath); err != nil {
		t.Fatalf("OM.db3 missing: %v", err)
	}
	logPath := filepath.Join(prof, "Log", "OMLog.db3")
	if _, err := os.Stat(logPath); err != nil {
		t.Fatalf("OMLog.db3 missing: %v", err)
	}

	db, err := sql.Open("sqlite", omPath)
	if err != nil {
		t.Fatalf("open OM.db3: %v", err)
	}
	defer db.Close()

	wantTables := []string{
		"om_settings",
		"om_user_master",
		"om_user_photo",
		"om_chatroom",
		"om_chatroom_user",
	}
	for _, tbl := range wantTables {
		var name string
		err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, tbl).Scan(&name)
		if err != nil || name != tbl {
			t.Fatalf("table %q missing in OM.db3 (err=%v)", tbl, err)
		}
	}

	meta, err := loadMetadataSnapshot(prof)
	if err != nil {
		t.Fatalf("loadMetadataSnapshot failed: %v", err)
	}
	if meta == nil {
		t.Fatal("loadMetadataSnapshot returned nil cache")
	}
}

func TestEnsureOMProfileDirPerUserRoutingNoDefaultHijack(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", t.TempDir())

	if got := ensureOMProfileDir("", ""); got != "" {
		t.Fatalf("empty preferred + username created profile %q, want empty", got)
	}
	defaultDir := filepath.Join(appData, "OutpostPhoenix", "Profiles", "Default")
	if _, err := os.Stat(defaultDir); !os.IsNotExist(err) {
		t.Fatalf("Profiles\\Default should not exist after empty call")
	}

	// Pre-populate Default and BOB profiles to ensure alice is never hijacked to them.
	_ = ensureOMProfileDir(defaultDir, "")
	bobDir := ensureOMProfileDir("", "bob")
	if bobDir != filepath.Join(appData, "OutpostPhoenix", "Profiles", "BOB") {
		t.Fatalf("bobDir = %q", bobDir)
	}

	aliceDir := ensureOMProfileDir("", "alice")
	wantAlice := filepath.Join(appData, "OutpostPhoenix", "Profiles", "ALICE")
	if aliceDir != wantAlice {
		t.Fatalf("aliceDir = %q, want %q (hijacked by existing profile)", aliceDir, wantAlice)
	}
}

func TestUpsertOMDBUserInsertAndUpdate(t *testing.T) {
	prof := ensureOMProfileDir(t.TempDir(), "alice")
	if prof == "" {
		t.Fatal("failed to init profile dir")
	}

	initial := Contact{
		ServerUserID:    42,
		UserKey:         "42@a",
		DisplayName:     "Alice",
		GroupName:       "Engineering",
		Email:           "alice@example.com",
		Phone:           "555-0100",
		PersonalMessage: "Hello",
		Status:          "Online",
		IsActive:        true,
		Rank:            3,
	}
	upsertOMDBUser(prof, initial)

	meta, err := loadMetadataSnapshot(prof)
	if err != nil {
		t.Fatalf("load after insert: %v", err)
	}
	if len(meta.Contacts) != 1 {
		t.Fatalf("got %d contacts after insert, want 1", len(meta.Contacts))
	}
	got := meta.Contacts[0]
	if got.ServerUserID != 42 || got.DisplayName != "Alice" || got.GroupName != "Engineering" ||
		got.Email != "alice@example.com" || got.Phone != "555-0100" || got.PersonalMessage != "Hello" || got.Rank != 3 {
		t.Fatalf("inserted contact mismatch: %+v", got)
	}

	updated := Contact{
		ServerUserID:    42,
		UserKey:         "42@a",
		DisplayName:     "Alice Updated",
		GroupName:       "Platform",
		Email:           "",
		Phone:           "",
		PersonalMessage: "In a meeting",
		PinMessage:      "Pinned note",
		IsActive:        true,
		IsHidden:        true,
		Rank:            5,
	}
	upsertOMDBUser(prof, updated)

	meta, err = loadMetadataSnapshot(prof)
	if err != nil {
		t.Fatalf("load after update: %v", err)
	}
	if len(meta.Contacts) != 1 {
		t.Fatalf("got %d contacts after update, want 1", len(meta.Contacts))
	}
	got = meta.Contacts[0]
	if got.DisplayName != "Alice Updated" || got.GroupName != "Platform" ||
		got.PersonalMessage != "In a meeting" || got.PinMessage != "Pinned note" ||
		!got.IsHidden || got.Rank != 5 {
		t.Fatalf("updated contact fields mismatch: %+v", got)
	}
	if got.Email != "alice@example.com" || got.Phone != "555-0100" {
		t.Fatalf("empty update clobbered email/phone: email=%q phone=%q", got.Email, got.Phone)
	}
}

func TestCleanupLegacyLocalDBLeavesOutpostUntouched(t *testing.T) {
	appData := t.TempDir()
	localApp := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", localApp)

	outpostDir := filepath.Join(localApp, "Outpost")
	if err := os.MkdirAll(outpostDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(outpostDir, "history.db")
	if err := os.WriteFile(sentinel, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	cleanupLegacyLocalDB()

	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("cleanupLegacyLocalDB deleted Outpost's history.db: %v", err)
	}
}
