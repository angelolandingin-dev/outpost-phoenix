package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigHealsZeroedDefaultBooleansAndPreservesUserPrefs(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("AppData", appData)
	if !strings.HasPrefix(strings.ToLower(configFilePath()), strings.ToLower(appData)) {
		t.Skip("could not redirect config directory")
	}

	// Simulate a zero-initialized AppConfig{} saved alongside custom theme/wallpaper.
	broken := AppConfig{
		ServerHost:             "127.0.0.1",
		ServerPort:             15121,
		Username:               "angelo_landingin",
		Theme:                  "light",
		Accent:                 "#a94719",
		ChatWallpaper:          `C:\wallpapers\test.mp4`,
		AutoThemeFromWallpaper: true,
		IncludePrereleases:     true,
		UIScale:                0,
	}
	data, err := json.MarshalIndent(broken, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(configFilePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configFilePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}

	loaded := loadConfig()
	if loaded.UIScale != 100 {
		t.Fatalf("expected healed UIScale=100, got %d", loaded.UIScale)
	}
	if !loaded.DesktopNotifications || !loaded.NotificationPreview || !loaded.FlashTaskbar ||
		!loaded.CloseToTray || !loaded.SoundEnabled || !loaded.ShowAvatars ||
		!loaded.ShowInlineImages || !loaded.RenderMarkdown || !loaded.EnterToSend ||
		!loaded.SendReadReceipts || !loaded.SendTyping || !loaded.AutoCheckUpdates ||
		!loaded.BuzzAnimEnabled || !loaded.BuzzBringToFront || !loaded.PeopleOnlineOnly {
		t.Fatalf("expected all default-on booleans healed to true, got %+v", loaded)
	}
	if loaded.Theme != "light" || loaded.Accent != "#a94719" || !loaded.IncludePrereleases {
		t.Fatalf("expected user customizations preserved, got theme=%q accent=%q pre=%v", loaded.Theme, loaded.Accent, loaded.IncludePrereleases)
	}

	// Verify the healed config was persisted to disk.
	reloaded := loadConfig()
	if !reloaded.DesktopNotifications || reloaded.UIScale != 100 {
		t.Fatalf("expected healed config persisted on disk, got %+v", reloaded)
	}
}

func TestLoadConfigRespectsDeliberatelyDisabledToggles(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("AppData", appData)
	if !strings.HasPrefix(strings.ToLower(configFilePath()), strings.ToLower(appData)) {
		t.Skip("could not redirect config directory")
	}

	// Valid UIScale=100 with toggles deliberately disabled must not be overwritten.
	custom := defaultConfig()
	custom.DesktopNotifications = false
	custom.SoundEnabled = false
	custom.SendReadReceipts = false
	if err := saveConfigFile(custom); err != nil {
		t.Fatal(err)
	}

	loaded := loadConfig()
	if loaded.DesktopNotifications || loaded.SoundEnabled || loaded.SendReadReceipts {
		t.Fatalf("deliberately disabled toggles were overwritten: %+v", loaded)
	}
	if !loaded.EnterToSend || !loaded.ShowAvatars {
		t.Fatalf("other default-on toggles should remain true: %+v", loaded)
	}
}
