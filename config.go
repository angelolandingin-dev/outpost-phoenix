package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type AppConfig struct {
	ServerHost       string   `json:"serverHost"`
	ServerPort       int      `json:"serverPort"`
	Username         string   `json:"username"`
	SavedPassword    string   `json:"savedPassword"`
	RememberLogin    bool     `json:"rememberLogin"`
	Theme            string   `json:"theme"`
	Accent           string   `json:"accent"`
	BgColor          string   `json:"bgColor"`
	OutgoingColor    string   `json:"outgoingColor"`
	ChatPattern      string   `json:"chatPattern"`
	ChatWallpaper            string   `json:"chatWallpaper"`
	WallpaperDim             int      `json:"wallpaperDim"`
	WallpaperMatchSaturation int      `json:"wallpaperMatchSaturation"`
	WallpaperMatchBrightness int      `json:"wallpaperMatchBrightness"`
	AutoThemeFromWallpaper   bool     `json:"autoThemeFromWallpaper"`
	FontFamily       string   `json:"fontFamily"`
	ChatStyle        string   `json:"chatStyle"`
	Density          string   `json:"density"`
	FontSize         int      `json:"fontSize"`
	UIScale          int      `json:"uiScale"`
	BubbleRadius     int      `json:"bubbleRadius"`
	SidebarWidth     int      `json:"sidebarWidth"`
	MessageMaxWidth  int      `json:"messageMaxWidth"`
	ShowAvatars      bool     `json:"showAvatars"`
	Use24Hour        bool     `json:"use24Hour"`
	CustomCSS        string   `json:"customCss"`
	AlwaysOnTop          bool     `json:"alwaysOnTop"`
	CloseToTray          bool     `json:"closeToTray"`
	AutoStart            bool     `json:"autoStart"`
	DesktopNotifications bool     `json:"desktopNotifications"`
	NotificationPreview  bool     `json:"notificationPreview"`
	DoNotDisturb         bool     `json:"doNotDisturb"`
	DndUntil             int64    `json:"dndUntil,omitempty"`
	DndScheduleEnabled   bool     `json:"dndScheduleEnabled,omitempty"`
	DndStart             string   `json:"dndStart,omitempty"`
	DndEnd               string   `json:"dndEnd,omitempty"`
	FlashTaskbar         bool     `json:"flashTaskbar"`
	PeopleOnlineOnly     bool     `json:"peopleOnlineOnly"`
	SoundEnabled         bool     `json:"soundEnabled"`
	SoundPreset          string   `json:"soundPreset"`
	SoundVolume          int      `json:"soundVolume"`
	BuzzSound            string   `json:"buzzSound"`
	BuzzAnimEnabled      bool     `json:"buzzAnimEnabled"`
	BuzzAnimStyle        string   `json:"buzzAnimStyle"`
	BuzzBringToFront     bool     `json:"buzzBringToFront"`
	ShowInlineImages     bool     `json:"showInlineImages"`
	RenderMarkdown       bool     `json:"renderMarkdown"`
	EnterToSend          bool     `json:"enterToSend"`
	SendReadReceipts     bool     `json:"sendReadReceipts"`
	SendTyping           bool     `json:"sendTyping"`
	AlertTypes       []string `json:"alertTypes"`
	StarredKeys      []string `json:"starredKeys"`
	PinnedConvos     []string `json:"pinnedConvos"`
	LeftRooms        []string `json:"leftRooms,omitempty"`
	MutedConvos      []string          `json:"mutedConvos"`
	ArchivedConvos   []string          `json:"archivedConvos,omitempty"`
	ConvoNotifyModes map[string]string `json:"convoNotifyModes,omitempty"`
	ConvoMuteUntil   map[string]int64  `json:"convoMuteUntil,omitempty"`
	RecentConvos     []string          `json:"recentConvos"`
	QuickEmojis        []string `json:"quickEmojis"`
	AutoCheckUpdates   bool     `json:"autoCheckUpdates"`
	IncludePrereleases bool     `json:"includePrereleases"`
	PersonalMessage    string   `json:"personalMessage"`
	KlipyAPIKey        string   `json:"klipyApiKey,omitempty"`
}

func defaultConfig() AppConfig {
	return AppConfig{
		ServerHost:       "127.0.0.1",
		ServerPort:       15121,
		Username:         "",
		SavedPassword:    "",
		RememberLogin:    true,
		Theme:            "ember",
		Accent:           "#e06738",
		BgColor:          "",
		OutgoingColor:    "",
		ChatPattern:      "none",
		ChatWallpaper:            "",
		WallpaperDim:             55,
		WallpaperMatchSaturation: 35,
		WallpaperMatchBrightness: 12,
		AutoThemeFromWallpaper:   false,
		FontFamily:       "system",
		ChatStyle:        "bubbles",
		Density:          "comfortable",
		FontSize:         14,
		UIScale:          100,
		BubbleRadius:     15,
		SidebarWidth:         292,
		MessageMaxWidth:      86,
		ShowAvatars:          true,
		Use24Hour:            false,
		CustomCSS:            "",
		AlwaysOnTop:          false,
		CloseToTray:          true,
		DesktopNotifications: true,
		NotificationPreview:  true,
		DoNotDisturb:         false,
		DndUntil:             0,
		DndScheduleEnabled:   false,
		DndStart:             "22:00",
		DndEnd:               "08:00",
		FlashTaskbar:         true,
		PeopleOnlineOnly:     true,
		SoundEnabled:         true,
		SoundPreset:          "chime",
		SoundVolume:          75,
		BuzzSound:            "thunder",
		BuzzAnimEnabled:      true,
		BuzzAnimStyle:        "thunder",
		BuzzBringToFront:     true,
		ShowInlineImages:     true,
		RenderMarkdown:       true,
		EnterToSend:          true,
		SendReadReceipts:     true,
		SendTyping:           true,
		AlertTypes:       []string{},
		StarredKeys:      []string{},
		PinnedConvos:     []string{},
		LeftRooms:        []string{},
		MutedConvos:      []string{},
		ArchivedConvos:   []string{},
		ConvoNotifyModes: map[string]string{},
		ConvoMuteUntil:   map[string]int64{},
		RecentConvos:     []string{},
		QuickEmojis:        []string{"❤️", "😂", "👍", "😮", "😢", "🔥", "🙏"},
		AutoCheckUpdates:   true,
		IncludePrereleases: false,
	}
}

func configFilePath() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "outpost-phoenix", "config.json")
}

func normalizeTheme(t string) string {
	switch t {
	case "ember", "porcelain", "obsidian", "warm", "midnight", "nord", "rosepine",
		"catppuccin", "tokyonight", "dracula", "gruvbox", "forest",
		"light", "latte", "solarized", "sakura":
		return t
	default:
		return "ember"
	}
}

func normalizeConfig(cfg *AppConfig) {
	cfg.Theme = normalizeTheme(cfg.Theme)
	if cfg.ServerPort <= 0 {
		cfg.ServerPort = 15121
	}
	if cfg.Accent == "" {
		cfg.Accent = "#638cff"
	}
	switch cfg.ChatPattern {
	case "none", "dots", "grid", "diagonal", "gradient":
	default:
		cfg.ChatPattern = "none"
	}
	switch cfg.FontFamily {
	case "system", "sans", "mono", "serif":
	default:
		cfg.FontFamily = "system"
	}
	if cfg.ChatStyle != "bubbles" && cfg.ChatStyle != "thread" {
		cfg.ChatStyle = "bubbles"
	}
	if cfg.Density != "compact" && cfg.Density != "comfortable" && cfg.Density != "cozy" {
		cfg.Density = "comfortable"
	}
	switch cfg.SoundPreset {
	case "chime", "pop", "marimba", "woodtap", "bloop", "chord":
	default:
		cfg.SoundPreset = "chime"
	}
	switch cfg.BuzzSound {
	case "thunder", "bees", "klaxon", "firestorm", "quake", "glitch", "classic", "sonar", "doorbell", "retro":
	default:
		cfg.BuzzSound = "thunder"
	}
	switch cfg.BuzzAnimStyle {
	case "thunder", "bees", "klaxon", "firestorm", "quake", "glitch", "none", "shake", "pulse":
	default:
		cfg.BuzzAnimStyle = "thunder"
	}
	if cfg.SoundVolume < 10 || cfg.SoundVolume > 100 {
		cfg.SoundVolume = 75
	}
	if cfg.WallpaperDim < 0 || cfg.WallpaperDim > 90 {
		cfg.WallpaperDim = 55
	}
	if cfg.WallpaperMatchSaturation < 0 {
		cfg.WallpaperMatchSaturation = 0
	} else if cfg.WallpaperMatchSaturation > 100 {
		cfg.WallpaperMatchSaturation = 100
	}
	if cfg.WallpaperMatchBrightness < 0 {
		cfg.WallpaperMatchBrightness = 0
	} else if cfg.WallpaperMatchBrightness > 100 {
		cfg.WallpaperMatchBrightness = 100
	}
	if cfg.FontSize < 12 || cfg.FontSize > 18 {
		cfg.FontSize = 14
	}
	if cfg.UIScale < 85 || cfg.UIScale > 120 {
		cfg.UIScale = 100
	}
	if cfg.BubbleRadius < 6 || cfg.BubbleRadius > 22 {
		cfg.BubbleRadius = 15
	}
	if cfg.SidebarWidth < 210 || cfg.SidebarWidth > 420 {
		cfg.SidebarWidth = 292
	}
	if cfg.MessageMaxWidth < 55 || cfg.MessageMaxWidth > 100 {
		cfg.MessageMaxWidth = 86
	}
	if cfg.AlertTypes == nil {
		cfg.AlertTypes = []string{}
	}
	if cfg.StarredKeys == nil {
		cfg.StarredKeys = []string{}
	}
	if cfg.PinnedConvos == nil {
		cfg.PinnedConvos = []string{}
	}
	if cfg.LeftRooms == nil {
		cfg.LeftRooms = []string{}
	}
	if cfg.MutedConvos == nil {
		cfg.MutedConvos = []string{}
	}
	if cfg.ArchivedConvos == nil {
		cfg.ArchivedConvos = []string{}
	}
	if cfg.ConvoNotifyModes == nil {
		cfg.ConvoNotifyModes = map[string]string{}
	}
	if cfg.ConvoMuteUntil == nil {
		cfg.ConvoMuteUntil = map[string]int64{}
	}
	if cfg.DndUntil < 0 {
		cfg.DndUntil = 0
	}
	if !isValidHHMM(cfg.DndStart) {
		cfg.DndStart = "22:00"
	}
	if !isValidHHMM(cfg.DndEnd) {
		cfg.DndEnd = "08:00"
	}
	if cfg.RecentConvos == nil {
		cfg.RecentConvos = []string{}
	}
	if len(cfg.QuickEmojis) == 0 {
		cfg.QuickEmojis = []string{"❤️", "😂", "👍", "😮", "😢", "🔥", "🙏"}
	}
}

// healZeroedDefaultBooleans repairs a config.json that was previously written
// from a zero-initialized AppConfig{} (uiScale == 0 and every default-on toggle
// false simultaneously, which cannot occur through the Settings UI where
// uiScale is clamped to 85..120).
func healZeroedDefaultBooleans(cfg *AppConfig) bool {
	if cfg == nil || cfg.UIScale != 0 {
		return false
	}
	if cfg.ShowAvatars || cfg.CloseToTray || cfg.DesktopNotifications ||
		cfg.NotificationPreview || cfg.FlashTaskbar || cfg.PeopleOnlineOnly ||
		cfg.SoundEnabled || cfg.BuzzAnimEnabled || cfg.BuzzBringToFront ||
		cfg.ShowInlineImages || cfg.RenderMarkdown || cfg.EnterToSend ||
		cfg.SendReadReceipts || cfg.SendTyping || cfg.AutoCheckUpdates {
		return false
	}
	def := defaultConfig()
	cfg.UIScale = def.UIScale
	cfg.ShowAvatars = def.ShowAvatars
	cfg.CloseToTray = def.CloseToTray
	cfg.DesktopNotifications = def.DesktopNotifications
	cfg.NotificationPreview = def.NotificationPreview
	cfg.FlashTaskbar = def.FlashTaskbar
	cfg.PeopleOnlineOnly = def.PeopleOnlineOnly
	cfg.SoundEnabled = def.SoundEnabled
	cfg.BuzzAnimEnabled = def.BuzzAnimEnabled
	cfg.BuzzBringToFront = def.BuzzBringToFront
	cfg.ShowInlineImages = def.ShowInlineImages
	cfg.RenderMarkdown = def.RenderMarkdown
	cfg.EnterToSend = def.EnterToSend
	cfg.SendReadReceipts = def.SendReadReceipts
	cfg.SendTyping = def.SendTyping
	cfg.AutoCheckUpdates = def.AutoCheckUpdates
	return true
}

func loadConfig() AppConfig {
	cfg := defaultConfig()
	data, err := os.ReadFile(configFilePath())
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return defaultConfig()
	}
	healed := healZeroedDefaultBooleans(&cfg)
	needsReencrypt := false
	if cfg.SavedPassword != "" {
		rawStored := cfg.SavedPassword
		plain, err := unprotectSecret(rawStored)
		if err != nil {
			cfg.SavedPassword = ""
		} else {
			cfg.SavedPassword = plain
			if !strings.HasPrefix(rawStored, dpapiPrefix) {
				needsReencrypt = true
			}
		}
	}
	normalizeConfig(&cfg)
	if healed {
		_ = saveConfigFile(cfg)
	} else if needsReencrypt && cfg.SavedPassword != "" {
		if encrypted, err := protectSecret(cfg.SavedPassword); err == nil && strings.HasPrefix(encrypted, dpapiPrefix) {
			_ = saveConfigFile(cfg)
		}
	}
	return cfg
}

// writeFileAtomic writes data to a sibling temp file, fsyncs, and renames it
// into place so a crash or concurrent reader never observes a truncated file.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	_ = tmp.Chmod(perm)
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	var renameErr error
	for i := 0; i < 4; i++ {
		if renameErr = os.Rename(tmpName, path); renameErr == nil {
			cleanup = false
			return nil
		}
		time.Sleep(time.Duration(i+1) * 10 * time.Millisecond)
	}
	return renameErr
}

func saveConfigFile(cfg AppConfig) error {
	p := configFilePath()
	diskCfg := cfg
	if diskCfg.SavedPassword != "" {
		encrypted, err := protectSecret(diskCfg.SavedPassword)
		if err != nil {
			return err
		}
		diskCfg.SavedPassword = encrypted
	}
	data, err := json.MarshalIndent(diskCfg, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(p, data, 0o600)
}

type AccountPrefs struct {
	StarredKeys        []string          `json:"starredKeys"`
	PinnedConvos       []string          `json:"pinnedConvos"`
	LeftRooms          []string          `json:"leftRooms,omitempty"`
	MutedConvos        []string          `json:"mutedConvos"`
	ArchivedConvos     []string          `json:"archivedConvos,omitempty"`
	ConvoNotifyModes   map[string]string `json:"convoNotifyModes,omitempty"`
	ConvoMuteUntil     map[string]int64  `json:"convoMuteUntil,omitempty"`
	DndUntil           int64             `json:"dndUntil,omitempty"`
	DndScheduleEnabled bool              `json:"dndScheduleEnabled,omitempty"`
	DndStart           string            `json:"dndStart,omitempty"`
	DndEnd             string            `json:"dndEnd,omitempty"`
	RecentConvos       []string          `json:"recentConvos"`
	PersonalMessage    string            `json:"personalMessage"`
}

func isValidHHMM(s string) bool {
	if len(s) != 5 || s[2] != ':' {
		return false
	}
	for _, i := range []int{0, 1, 3, 4} {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	h := int(s[0]-'0')*10 + int(s[1]-'0')
	m := int(s[3]-'0')*10 + int(s[4]-'0')
	return h >= 0 && h <= 23 && m >= 0 && m <= 59
}

func copyStringMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyInt64Map(in map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func accountPrefsFromConfig(cfg AppConfig) AccountPrefs {
	cp := func(in []string) []string {
		if len(in) == 0 {
			return []string{}
		}
		out := make([]string, len(in))
		copy(out, in)
		return out
	}
	return AccountPrefs{
		StarredKeys:        cp(cfg.StarredKeys),
		PinnedConvos:       cp(cfg.PinnedConvos),
		LeftRooms:          cp(cfg.LeftRooms),
		MutedConvos:        cp(cfg.MutedConvos),
		ArchivedConvos:     cp(cfg.ArchivedConvos),
		ConvoNotifyModes:   copyStringMap(cfg.ConvoNotifyModes),
		ConvoMuteUntil:     copyInt64Map(cfg.ConvoMuteUntil),
		DndUntil:           cfg.DndUntil,
		DndScheduleEnabled: cfg.DndScheduleEnabled,
		DndStart:           cfg.DndStart,
		DndEnd:             cfg.DndEnd,
		RecentConvos:       cp(cfg.RecentConvos),
		PersonalMessage:    cfg.PersonalMessage,
	}
}

func applyAccountPrefsToConfig(cfg *AppConfig, p AccountPrefs) {
	if cfg == nil {
		return
	}
	cp := func(in []string) []string {
		if len(in) == 0 {
			return []string{}
		}
		out := make([]string, len(in))
		copy(out, in)
		return out
	}
	cfg.StarredKeys = cp(p.StarredKeys)
	cfg.PinnedConvos = cp(p.PinnedConvos)
	cfg.LeftRooms = cp(p.LeftRooms)
	cfg.MutedConvos = cp(p.MutedConvos)
	cfg.ArchivedConvos = cp(p.ArchivedConvos)
	cfg.ConvoNotifyModes = copyStringMap(p.ConvoNotifyModes)
	cfg.ConvoMuteUntil = copyInt64Map(p.ConvoMuteUntil)
	cfg.DndUntil = p.DndUntil
	if cfg.DndUntil < 0 {
		cfg.DndUntil = 0
	}
	cfg.DndScheduleEnabled = p.DndScheduleEnabled
	if isValidHHMM(p.DndStart) {
		cfg.DndStart = p.DndStart
	} else {
		cfg.DndStart = "22:00"
	}
	if isValidHHMM(p.DndEnd) {
		cfg.DndEnd = p.DndEnd
	} else {
		cfg.DndEnd = "08:00"
	}
	cfg.RecentConvos = cp(p.RecentConvos)
	cfg.PersonalMessage = p.PersonalMessage
}

func clearAccountPrefsOnConfig(cfg *AppConfig) {
	applyAccountPrefsToConfig(cfg, AccountPrefs{})
}

func accountPrefsPath(profileDir string) string {
	if profileDir == "" {
		return ""
	}
	return filepath.Join(profileDir, "account_prefs.json")
}

func loadAccountPrefs(profileDir string) (AccountPrefs, bool) {
	p := accountPrefsPath(profileDir)
	if p == "" {
		return AccountPrefs{}, false
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return AccountPrefs{}, false
	}
	var prefs AccountPrefs
	if err := json.Unmarshal(data, &prefs); err != nil {
		return AccountPrefs{}, false
	}
	return prefs, true
}

func saveAccountPrefs(profileDir string, cfg AppConfig) error {
	p := accountPrefsPath(profileDir)
	if p == "" {
		return nil
	}
	data, err := json.MarshalIndent(accountPrefsFromConfig(cfg), "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(p, data, 0o600)
}

func saveConfigWithProfile(cfg AppConfig, profileDir string) error {
	if profileDir != "" {
		_ = saveAccountPrefs(profileDir, cfg)
	}
	return saveConfigFile(cfg)
}
