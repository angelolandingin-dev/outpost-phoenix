package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestHostScopedProfilesIsolateSameUsernameAcrossServers(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())

	dirA := ensureOMProfileDirForHost("", "10.0.0.1", "admin")
	dirB := ensureOMProfileDirForHost("", "10.0.0.2", "admin")
	if dirA == "" || dirB == "" {
		t.Fatalf("expected non-empty profile dirs, got %q and %q", dirA, dirB)
	}
	if strings.EqualFold(dirA, dirB) {
		t.Fatalf("same username on different hosts collided on %q", dirA)
	}
	if !strings.HasSuffix(dirA, filepath.Join("Profiles", "10_0_0_1__ADMIN")) {
		t.Fatalf("unexpected host-scoped path A: %q", dirA)
	}
	if !strings.HasSuffix(dirB, filepath.Join("Profiles", "10_0_0_2__ADMIN")) {
		t.Fatalf("unexpected host-scoped path B: %q", dirB)
	}
}

func TestLegacyUsernameProfileReusedOnceAndNotSharedWithSecondHost(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())

	// Simulate an existing pre-host-scoping profile created by v0.3.13.
	legacyDir := ensureOMProfileDir("", "alice")
	gotPrimary := ensureOMProfileDirForHost("", "chat.corp.local", "alice")
	if !strings.EqualFold(gotPrimary, legacyDir) {
		t.Fatalf("first host should reuse legacy profile %q, got %q", legacyDir, gotPrimary)
	}

	// A second server with the same username must NOT reuse the claimed legacy profile.
	gotSecond := ensureOMProfileDirForHost("", "staging.corp.local", "alice")
	if strings.EqualFold(gotSecond, legacyDir) {
		t.Fatalf("second host collided with claimed legacy profile %q", legacyDir)
	}
	if !strings.HasSuffix(gotSecond, filepath.Join("Profiles", "STAGING_CORP_LOCAL__ALICE")) {
		t.Fatalf("unexpected second host path: %q", gotSecond)
	}
}

func TestLogoutClearsMetaProfileAndAccountPrefs(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())

	profA := ensureOMProfileDirForHost("", "127.0.0.1", "alice")
	a := NewApp()
	a.profileDir = profA
	a.meta = &MetadataCache{
		Contacts:  []Contact{{ServerUserID: 1, DisplayName: "Bob"}},
		Chatrooms: []Chatroom{{Key: "r1@conference.a", Name: "Team"}},
	}
	a.messages = []Message{{MessageID: "m1", Message: "hi"}}
	a.availableMonths = []string{"M202612"}
	a.loadedMonths = []string{"M202612"}
	a.config.PinnedConvos = []string{"dm:bob"}
	a.config.MutedConvos = []string{"room:r1@conference.a"}
	a.config.PersonalMessage = "alice status"

	boot := a.Logout()
	if len(boot.Contacts) != 0 || len(boot.Chatrooms) != 0 || len(boot.Messages) != 0 {
		t.Fatalf("Logout leaked state: contacts=%d rooms=%d msgs=%d", len(boot.Contacts), len(boot.Chatrooms), len(boot.Messages))
	}
	if boot.Status.ProfileDir != "" || boot.Status.ActiveTable != "" || boot.Status.MessageCount != 0 {
		t.Fatalf("Logout left stale status: %+v", boot.Status)
	}
	if len(boot.Config.PinnedConvos) != 0 || len(boot.Config.MutedConvos) != 0 || boot.Config.PersonalMessage != "" {
		t.Fatalf("Logout leaked account prefs: %+v", boot.Config)
	}

	// Alice's prefs must still be persisted in her profile directory for next login.
	prefs, ok := loadAccountPrefs(profA)
	if !ok {
		t.Fatal("Logout did not save outgoing account prefs to profile dir")
	}
	if len(prefs.PinnedConvos) != 1 || prefs.PinnedConvos[0] != "dm:bob" || prefs.PersonalMessage != "alice status" {
		t.Fatalf("unexpected saved account prefs: %+v", prefs)
	}
}
