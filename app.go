package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type AuthState struct {
	Authenticated bool   `json:"authenticated"`
	AutoLoggingIn bool   `json:"autoLoggingIn"`
	Host          string `json:"host"`
	Port          int    `json:"port"`
	Username      string `json:"username"`
	MyJID         string `json:"myJid"`
	DisplayName   string `json:"displayName"`
	Remember      bool   `json:"remember"`
	Error         string `json:"error"`
}

type StatusInfo struct {
	Connected       bool   `json:"connected"`
	ProfileDir      string `json:"profileDir"`
	ActiveTable     string `json:"activeTable"`
	MessageCount    int    `json:"messageCount"`
	LastSync        string `json:"lastSync"`
	Error           string `json:"error"`
	Version         string `json:"version"`
	RepoURL         string `json:"repoUrl"`
	SelfName        string `json:"selfName"`
	MyStatus        string `json:"myStatus"`
	PersonalMessage string `json:"personalMessage"`
	ServerAddr      string `json:"serverAddr"`
}

type BootstrapData struct {
	Auth            AuthState       `json:"auth"`
	Status          StatusInfo      `json:"status"`
	Config          AppConfig       `json:"config"`
	Messages        []Message       `json:"messages"`
	Contacts        []Contact       `json:"contacts"`
	Chatrooms       []Chatroom      `json:"chatrooms"`
	Presets         []PresetMessage `json:"presets"`
	AvailableMonths []string        `json:"availableMonths"`
	LoadedMonths    []string        `json:"loadedMonths"`
	Update          *UpdateInfo     `json:"update"`
}

type App struct {
	ctx                context.Context
	mu                 sync.RWMutex
	loginMu            sync.Mutex
	authGen            uint64
	stopCh             chan struct{}
	config             AppConfig
	auth               AuthState
	xmpp               *XMPPClient
	profileDir         string
	meta               *MetadataCache
	monthsToLoad       int
	availableMonths    []string
	loadedMonths       []string
	messages           []Message
	status             StatusInfo
	lastUpdate         *UpdateInfo
	tray               *TrayManager
	quitting           bool
	wasMaximized       bool
	sentReadIDs        map[string]bool
	sentReadOrder      []string
	lastPassword       string
	reconnecting       bool
	reconnectDelays    []time.Duration
	dialXMPPFn         func(XMPPCredentials, XMPPCallbacks) (*XMPPClient, error)
	profilesSynced     bool
	photoDlMu          sync.Mutex
	pendingPhotoUIDs   map[int64]bool
	photoDlTimer       *time.Timer
	lastNotifConvo     string
	livePresenceByUID  map[int64]XMPPPresenceEvent
	livePresenceByBare map[string]XMPPPresenceEvent
	outboxMu           sync.Mutex
	backlogSyncMu      sync.Mutex
	backlogSyncSince   string
	backlogSyncDays    int
	backlogSyncPages   int
	backlogSyncStarted string
	allowedPathsMu     sync.RWMutex
	allowedPaths       map[string]struct{}
	unfurlMu           sync.Mutex
	unfurlCache        map[string]LinkPreview
	unfurlCacheOrder   []string
}

type QueuedMessage struct {
	Username    string `json:"username"`
	MessageID   string `json:"messageId"`
	ToJID       string `json:"toJid"`
	TargetName  string `json:"targetName"`
	Body        string `json:"body"`
	ReplyToID   string `json:"replyToId,omitempty"`
	IsRoom      bool   `json:"isRoom,omitempty"`
	NeedAck     bool   `json:"needAck,omitempty"`
	AtNotifyIDs string `json:"atNotifyIds,omitempty"`
	CreatedAt   int64  `json:"createdAt"`
}

func outboxFilePath() string {
	return filepath.Join(filepath.Dir(configFilePath()), "outbox.json")
}

func loadOutboxFile() []QueuedMessage {
	raw, err := os.ReadFile(outboxFilePath())
	if err != nil || len(raw) == 0 {
		return nil
	}
	var items []QueuedMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	return items
}

func saveOutboxFile(items []QueuedMessage) {
	p := outboxFilePath()
	if len(items) == 0 {
		_ = os.Remove(p)
		return
	}
	if raw, err := json.MarshalIndent(items, "", "  "); err == nil {
		_ = writeFileAtomic(p, raw, 0o600)
	}
}

func (a *App) enqueueOutboxMessage(item QueuedMessage) {
	a.outboxMu.Lock()
	items := loadOutboxFile()
	items = append(items, item)
	saveOutboxFile(items)
	a.outboxMu.Unlock()
}

func (a *App) joinKnownRooms(client *XMPPClient) {
	if client == nil {
		return
	}
	time.Sleep(600 * time.Millisecond)
	a.mu.RLock()
	seen := make(map[string]bool)
	var rooms []string
	domain := jidDomain(a.auth.MyJID)
	if domain == "" {
		domain = "a"
	}
	confHost := domain
	addRoom := func(raw string) {
		rk := bareJID(strings.TrimPrefix(strings.TrimSpace(raw), "room:"))
		if rk == "" {
			return
		}
		if !strings.Contains(rk, "@") {
			rk = rk + "@conference." + confHost
		}
		low := strings.ToLower(rk)
		if !seen[low] {
			seen[low] = true
			rooms = append(rooms, rk)
		}
	}
	if a.meta != nil {
		for _, r := range a.meta.Chatrooms {
			if r.Key != "" {
				addRoom(r.Key)
			} else if r.NewKey != "" {
				addRoom(r.NewKey)
			}
		}
	}
	for _, m := range a.messages {
		if m.IsChatroom || m.IsGroupchat {
			if m.GroupChatKey != "" {
				addRoom(m.GroupChatKey)
			} else if m.ChatKey != "" {
				addRoom(m.ChatKey)
			}
		}
	}
	a.mu.RUnlock()
	for _, rk := range rooms {
		_ = client.EnsureJoinedRoom(rk)
	}
}

func (a *App) flushOutbox() {
	a.outboxMu.Lock()
	defer a.outboxMu.Unlock()

	items := loadOutboxFile()
	if len(items) == 0 {
		return
	}
	a.mu.RLock()
	client := a.xmpp
	connected := a.status.Connected
	user := a.auth.Username
	profDir := a.profileDir
	a.mu.RUnlock()
	if client == nil || !connected || user == "" {
		return
	}

	remaining := make([]QueuedMessage, 0, len(items))
	stopped := false
	for _, it := range items {
		if stopped || !strings.EqualFold(it.Username, user) {
			remaining = append(remaining, it)
			continue
		}
		if _, err := client.SendChatWithMeta(it.MessageID, it.ToJID, it.Body, it.ReplyToID, it.IsRoom, it.NeedAck, it.TargetName, it.AtNotifyIDs, a.roomRSID(it.ToJID)); err != nil {
			remaining = append(remaining, it)
			if isTransientXMPPErr(err) {
				stopped = true
				a.TriggerReconnect()
			}
			continue
		}
		var updatedMsg *Message
		a.mu.Lock()
		for i := len(a.messages) - 1; i >= 0; i-- {
			if strings.EqualFold(a.messages[i].MessageID, it.MessageID) {
				a.messages[i].IsServerDelivered = true
				cp := a.messages[i]
				updatedMsg = &cp
				break
			}
		}
		a.mu.Unlock()
		if updatedMsg != nil {
			enqueueOMLogUpsert(profDir, user, *updatedMsg)
		}
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:receipt", map[string]any{
				"messageId":       it.MessageID,
				"serverDelivered": true,
			})
		}
	}
	saveOutboxFile(remaining)
}

func (a *App) applyLivePresenceLocked(c *Contact) bool {
	if c == nil {
		return false
	}
	var ev XMPPPresenceEvent
	found := false
	if c.ServerUserID > 0 && a.livePresenceByUID != nil {
		if v, ok := a.livePresenceByUID[c.ServerUserID]; ok {
			ev, found = v, true
		}
	}
	if !found && a.livePresenceByBare != nil {
		if b := strings.ToLower(bareJID(c.UserKey)); b != "" {
			if v, ok := a.livePresenceByBare[b]; ok {
				ev, found = v, true
			}
		}
	}
	if !found {
		return false
	}
	if ev.Status != "" {
		c.Status = ev.Status
	}
	if ev.StatusText != "" {
		c.PersonalMessage = ev.StatusText
	}
	if pk := strings.TrimSpace(ev.PhotoKey); pk != "" {
		c.PhotoKey = pk
	}
	return true
}

func (a *App) queueProfilePhotoDownload(uids ...int64) {
	a.photoDlMu.Lock()
	if a.pendingPhotoUIDs == nil {
		a.pendingPhotoUIDs = make(map[int64]bool)
	}
	added := false
	for _, id := range uids {
		if id > 0 && !a.pendingPhotoUIDs[id] {
			a.pendingPhotoUIDs[id] = true
			added = true
		}
	}
	if !added {
		a.photoDlMu.Unlock()
		return
	}
	if a.photoDlTimer != nil {
		a.photoDlTimer.Stop()
	}
	a.photoDlTimer = time.AfterFunc(450*time.Millisecond, func() {
		a.photoDlMu.Lock()
		batch := make([]int64, 0, len(a.pendingPhotoUIDs))
		for id := range a.pendingPhotoUIDs {
			batch = append(batch, id)
		}
		a.pendingPhotoUIDs = make(map[int64]bool)
		a.photoDlTimer = nil
		a.photoDlMu.Unlock()
		if len(batch) == 0 {
			return
		}
		a.mu.RLock()
		client := a.xmpp
		a.mu.RUnlock()
		if client != nil {
			_ = client.RequestDownloadProfiles(batch)
		}
	})
	a.photoDlMu.Unlock()
}

func NewApp() *App {
	cleanupLegacyLocalDB()
	cfg := loadConfig()
	return &App{
		config:       cfg,
		meta:         newMetadataCache(),
		monthsToLoad: 2,
		sentReadIDs:  make(map[string]bool),
		auth: AuthState{
			Authenticated: false,
			Host:          cfg.ServerHost,
			Port:          cfg.ServerPort,
			Username:      cfg.Username,
			Remember:      cfg.RememberLogin,
		},
		status: StatusInfo{
			Version:  AppVersion,
			MyStatus: "Online",
			RepoURL:  fmt.Sprintf("https://github.com/%s/%s", RepoOwner, RepoName),
		},
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.stopCh = make(chan struct{})

	if a.config.AlwaysOnTop {
		runtime.WindowSetAlwaysOnTop(ctx, true)
	}

	// Native Wails file drop passes OS disk paths directly (no base64 IPC or 25 MB cap).
	runtime.OnFileDrop(ctx, func(_ int, _ int, paths []string) {
		if len(paths) == 0 {
			return
		}
		var dropped []map[string]any
		for _, p := range paths {
			clean := filepath.Clean(strings.TrimSpace(p))
			if clean == "" || isUNCPath(clean) {
				continue
			}
			info, err := os.Stat(clean)
			if err != nil || info.IsDir() || info.Size() == 0 {
				continue
			}
			a.allowLocalPath(clean)
			dropped = append(dropped, map[string]any{
				"path": clean,
				"name": filepath.Base(clean),
				"size": info.Size(),
			})
		}
		if len(dropped) > 0 && a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:files-dropped", dropped)
		}
	})

	// Load local history only when a saved account exists so unauthenticated
	// startup never creates a stray Profiles\Default directory.
	if strings.TrimSpace(a.config.Username) != "" {
		a.loadLocalHistory()
	}

	// Start Windows system tray icon & apply dynamic theme/accent window & tray icon
	a.tray = StartTray(a.ShowWindow, a.setStatusFromTray, a.QuitApp, a.TriggerReconnect)
	themeInit, accentInit := a.config.Theme, a.config.Accent
	go func() {
		time.Sleep(450 * time.Millisecond)
		EnableTaskbarClickMinimize("Outpost Phoenix")
		if a.tray != nil {
			a.tray.SetDynamicIcon("Outpost Phoenix", themeInit, accentInit)
		} else {
			ApplyAppWindowIcon("Outpost Phoenix")
		}
	}()

	// Attempt automatic sign-in with retry backoff if saved credentials exist
	if a.config.RememberLogin && a.config.ServerHost != "" && a.config.Username != "" && a.config.SavedPassword != "" {
		a.mu.Lock()
		a.auth.AutoLoggingIn = true
		host, port, user, pass := a.config.ServerHost, a.config.ServerPort, a.config.Username, a.config.SavedPassword
		a.mu.Unlock()
		go a.autoLoginLoop(host, port, user, pass)
	}

	go a.updateLoop()
}

func isPermanentAuthError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not-authorized") ||
		strings.Contains(msg, "invalid") ||
		strings.Contains(msg, "incorrect") ||
		strings.Contains(msg, "wrong password") ||
		strings.Contains(msg, "credentials") ||
		strings.Contains(msg, "forbidden")
}

func (a *App) autoLoginLoop(host string, port int, username, password string) {
	delays := []time.Duration{0, 2 * time.Second, 4 * time.Second, 6 * time.Second, 10 * time.Second, 15 * time.Second}
	for i, d := range delays {
		if d > 0 {
			select {
			case <-a.stopCh:
				return
			case <-time.After(d):
			}
		}
		a.mu.RLock()
		stop := a.quitting || a.auth.Authenticated || !a.config.RememberLogin || a.config.SavedPassword == ""
		a.mu.RUnlock()
		if stop {
			return
		}
		_, err := a.Login(host, port, username, password, true)
		if err == nil {
			return
		}
		if isPermanentAuthError(err) || i == len(delays)-1 {
			a.mu.Lock()
			a.auth.AutoLoggingIn = false
			authCopy := a.auth
			a.mu.Unlock()
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "om:auth", authCopy)
			}
			return
		}
		// Keep AutoLoggingIn = true during transient network retries so UI doesn't flash a dead login prompt
		a.mu.Lock()
		a.auth.AutoLoggingIn = true
		a.auth.Error = fmt.Sprintf("Connecting to %s… (retry %d/%d)", host, i+2, len(delays))
		authCopy := a.auth
		a.mu.Unlock()
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:auth", authCopy)
		}
	}
}

func (a *App) beforeClose(ctx context.Context) bool {
	a.mu.RLock()
	quitting := a.quitting
	closeToTray := a.config.CloseToTray
	a.mu.RUnlock()
	if !quitting && closeToTray {
		wasMax := runtime.WindowIsMaximised(ctx)
		a.mu.Lock()
		a.wasMaximized = wasMax
		a.mu.Unlock()
		runtime.WindowHide(ctx)
		return true
	}
	return false
}

func (a *App) setStatusFromTray(status string) {
	_, _ = a.SendMessage(SendRequest{Mode: "status", StatusText: status})
}

func (a *App) ShowWindow() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	wasMax := a.wasMaximized
	tray := a.tray
	notifConvo := a.lastNotifConvo
	a.lastNotifConvo = ""
	a.mu.Unlock()
	if tray != nil {
		tray.DismissToast()
	}

	if runtime.WindowIsMinimised(a.ctx) {
		runtime.WindowUnminimise(a.ctx)
	}
	runtime.WindowShow(a.ctx)
	if wasMax && !runtime.WindowIsMaximised(a.ctx) {
		runtime.WindowMaximise(a.ctx)
	}
	BringAppWindowToFront("Outpost Phoenix")
	if notifConvo != "" {
		runtime.EventsEmit(a.ctx, "om:open-convo", notifConvo)
	}
}

func (a *App) prepareForUpdateExit() {
	a.mu.Lock()
	a.quitting = true
	tray := a.tray
	a.tray = nil
	client := a.xmpp
	a.xmpp = nil
	a.mu.Unlock()
	if tray != nil {
		tray.Close()
	}
	if client != nil {
		client.Close()
	}
	flushOMLogQueue()
	closeSQLitePool()
	ReleaseSingleInstance()
}

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	client := a.xmpp
	a.xmpp = nil
	tray := a.tray
	a.tray = nil
	a.mu.Unlock()
	if tray != nil {
		tray.Close()
	}
	if client != nil {
		client.Close()
	}
	flushOMLogQueue()
	closeSQLitePool()
	if a.stopCh != nil {
		select {
		case <-a.stopCh:
		default:
			close(a.stopCh)
		}
	}
}

func (a *App) applyLocalStars(msgs []Message) {
	if len(a.config.StarredKeys) == 0 {
		return
	}
	set := make(map[string]bool, len(a.config.StarredKeys))
	for _, k := range a.config.StarredKeys {
		set[k] = true
	}
	for i := range msgs {
		key := fmt.Sprintf("%s:%d", msgs[i].Table, msgs[i].LogID)
		if set[key] {
			msgs[i].IsStarred = true
		}
	}
}

func (a *App) loadLocalHistory() {
	a.mu.RLock()
	username := a.auth.Username
	if username == "" {
		username = a.config.Username
	}
	host := a.auth.Host
	if host == "" {
		host = a.config.ServerHost
	}
	monthCount := a.monthsToLoad
	a.mu.RUnlock()

	var profileDir string
	if strings.TrimSpace(username) != "" {
		profileDir = ensureOMProfileDirForHost("", host, username)
	}
	var meta *MetadataCache
	var allMonths, loadedMonths []string
	var msgs []Message
	if profileDir != "" {
		meta, _ = loadMetadataSnapshot(profileDir)
		allMonths, loadedMonths, msgs, _ = fetchMonthsMessages(profileDir, meta, monthCount)
	}
	if meta == nil {
		meta = newMetadataCache()
	}

	a.mu.Lock()
	a.profileDir = profileDir
	if profileDir != "" {
		if prefs, ok := loadAccountPrefs(profileDir); ok {
			applyAccountPrefsToConfig(&a.config, prefs)
		} else {
			_ = saveAccountPrefs(profileDir, a.config)
		}
		a.status.PersonalMessage = a.config.PersonalMessage
	}
	a.meta = meta
	a.applyLocalStars(msgs)
	mergeSeenReaders(profileDir, msgs)
	a.availableMonths = allMonths
	a.loadedMonths = loadedMonths
	a.messages = msgs
	if meta.SelfName != "" {
		a.status.SelfName = meta.SelfName
		if a.auth.DisplayName == "" {
			a.auth.DisplayName = meta.SelfName
		}
	}
	a.status.ProfileDir = profileDir
	if len(allMonths) > 0 {
		a.status.ActiveTable = allMonths[0]
	}
	a.status.MessageCount = len(msgs)
	a.mu.Unlock()
	if profileDir != "" {
		enableSQLitePool(profileDir)
	}
}

func loginNeedsHistoryReload(hadMessages bool, profileDir, prevUsername, username string) bool {
	return !hadMessages || strings.TrimSpace(profileDir) == "" || !strings.EqualFold(prevUsername, username)
}

func (a *App) Login(host string, port int, username, password string, remember bool) (BootstrapData, error) {
	return a.loginInternal(host, port, username, password, remember, false)
}

func (a *App) loginInternal(host string, port int, username, password string, remember bool, isReconnect bool) (BootstrapData, error) {
	a.loginMu.Lock()
	defer a.loginMu.Unlock()

	host = strings.TrimSpace(host)
	username = strings.TrimSpace(username)
	if port <= 0 {
		port = 15121
	}

	// Close any existing XMPP session first
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return a.GetBootstrap(), fmt.Errorf("app shutting down")
	}
	if isReconnect {
		if !a.auth.Authenticated || a.lastPassword == "" {
			a.reconnecting = false
			a.mu.Unlock()
			return a.GetBootstrap(), fmt.Errorf("reconnect cancelled")
		}
		if a.xmpp != nil {
			a.reconnecting = false
			a.mu.Unlock()
			return a.GetBootstrap(), nil
		}
	}
	gen := a.authGen
	old := a.xmpp
	a.xmpp = nil
	a.livePresenceByUID = make(map[int64]XMPPPresenceEvent)
	a.livePresenceByBare = make(map[string]XMPPPresenceEvent)
	prevUsername := a.config.Username
	if prevUsername == "" {
		prevUsername = a.auth.Username
	}
	prevHost := a.config.ServerHost
	if prevHost == "" {
		prevHost = a.auth.Host
	}
	accountChanged := (prevUsername != "" && !strings.EqualFold(prevUsername, username)) ||
		(prevHost != "" && host != "" && !strings.EqualFold(prevHost, host))
	prevProfileDir := a.profileDir
	prevCfgCopy := a.config
	if accountChanged {
		a.meta = nil
		a.messages = nil
	}
	initDisplayName := username
	if a.meta != nil && a.meta.SelfName != "" && !accountChanged {
		initDisplayName = a.meta.SelfName
	}
	initProfileDir := a.profileDir
	hadMessages := len(a.messages) > 0
	dialFn := a.dialXMPPFn
	a.mu.Unlock()
	if accountChanged && prevProfileDir != "" {
		_ = saveAccountPrefs(prevProfileDir, prevCfgCopy)
	}
	if old != nil {
		old.Close()
	}
	if initProfileDir == "" || accountChanged {
		if resolved := ensureOMProfileDirForHost("", host, username); resolved != "" {
			initProfileDir = resolved
		}
	}
	// Decide before dialing: callbacks can append a live message while the
	// handshake runs, and a logout clears a.messages. If that made the check
	// depend on post-dial state, the OMLog history on disk would be skipped.
	needHistoryReload := loginNeedsHistoryReload(hadMessages, initProfileDir, prevUsername, username) || accountChanged

	if dialFn == nil {
		dialFn = DialAndLoginXMPP
	}
	client, err := dialFn(XMPPCredentials{
		Host:       host,
		Port:       port,
		Username:   username,
		Password:   password,
		SelfName:   initDisplayName,
		ProfileDir: initProfileDir,
	}, XMPPCallbacks{
		OnRoster:           a.handleXMPPRoster,
		OnMessage:          a.handleXMPPMessage,
		OnReaction:         a.handleXMPPReaction,
		OnAck:              a.handleXMPPAck,
		OnAckRequest:       a.handleXMPPAckRequest,
		OnReplace:          a.handleXMPPReplace,
		OnPinMessage:       a.handleXMPPPinMessage,
		OnStarMessage:      a.handleXMPPStarMessage,
		OnRoomInvite:       a.handleXMPPRoomInvite,
		OnRoomPresence:     a.handleXMPPRoomPresence,
		OnPresence:         a.handleXMPPPresence,
		OnPresenceSnapshot: a.handleXMPPPresenceSnapshot,
		OnTyping:           a.handleXMPPTyping,
		OnReceipt:          a.handleXMPPReceipt,
		OnProfileZip:       a.handleProfileZip,
		OnRoomProfileZip:   a.handleRoomProfileZip,
		OnRoomPhotoKey:     a.handleRoomPhotoKey,
		OnRoomListSync:     a.handleRoomListSync,
		OnRoomConfig:       a.handleRoomConfig,
		OnReadSync:         a.handleXMPPReadSync,
		OnBacklogPage:      a.handleXMPPBacklogPage,
		OnFileFetchServe:   a.handleXMPPFileFetchServe,
		OnDisconnected:     a.handleXMPPDisconnect,
	})
	if err != nil {
		if isReconnect && !isPermanentAuthError(err) {
			a.mu.Lock()
			stillActive := !a.quitting && a.auth.Authenticated && a.authGen == gen
			if stillActive {
				a.status.Connected = false
				a.status.Error = "Reconnecting: " + err.Error()
			}
			statusCopy := a.status
			a.mu.Unlock()
			if stillActive && a.ctx != nil {
				runtime.EventsEmit(a.ctx, "om:status", statusCopy)
			}
			return a.GetBootstrap(), err
		}
		a.mu.Lock()
		a.reconnecting = false
		a.auth = AuthState{
			Authenticated: false,
			Host:          host,
			Port:          port,
			Username:      username,
			Remember:      remember,
			Error:         err.Error(),
		}
		a.status.Connected = false
		a.status.Error = err.Error()
		authCopy := a.auth
		statusCopy := a.status
		a.mu.Unlock()
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:auth", authCopy)
			runtime.EventsEmit(a.ctx, "om:status", statusCopy)
		}
		return a.GetBootstrap(), err
	}

	nowStr := time.Now().Format("15:04:05")
	a.mu.Lock()
	if a.quitting || a.authGen != gen || (isReconnect && !a.auth.Authenticated) {
		a.mu.Unlock()
		if client != nil {
			client.Close()
		}
		return a.GetBootstrap(), fmt.Errorf("login cancelled")
	}
	a.xmpp = client
	a.lastPassword = password
	a.reconnecting = false
	a.profilesSynced = false
	a.config.ServerHost = host
	a.config.ServerPort = port
	a.config.Username = username
	a.config.RememberLogin = remember
	if remember {
		a.config.SavedPassword = password
	} else {
		a.config.SavedPassword = ""
	}
	displayName := initDisplayName
	if dn := strings.TrimSpace(client.SelfDisplayName()); dn != "" {
		displayName = dn
	} else if a.meta != nil && a.meta.SelfName != "" {
		displayName = a.meta.SelfName
	}

	a.auth = AuthState{
		Authenticated: true,
		AutoLoggingIn: false,
		Host:          host,
		Port:          port,
		Username:      username,
		MyJID:         client.myJID,
		DisplayName:   displayName,
		Remember:      remember,
	}
	a.status.Connected = true
	a.status.Error = ""
	a.status.LastSync = nowStr
	a.status.SelfName = displayName
	if a.status.MyStatus == "" {
		a.status.MyStatus = "Online"
	}
	if initProfileDir != "" {
		if prefs, ok := loadAccountPrefs(initProfileDir); ok {
			applyAccountPrefsToConfig(&a.config, prefs)
		} else if accountChanged || prevUsername == "" {
			clearAccountPrefsOnConfig(&a.config)
		}
	}
	a.status.PersonalMessage = a.config.PersonalMessage
	a.status.ServerAddr = fmt.Sprintf("%s:%d", host, port)
	if a.meta != nil && len(a.meta.Contacts) > 0 {
		a.applySelfProfileLocked(client)
	}
	monthCount := a.monthsToLoad
	cfgCopy := a.config
	authCopy := a.auth
	statusCopy := a.status
	a.mu.Unlock()

	if needHistoryReload {
		profileDir := initProfileDir
		if profileDir == "" {
			profileDir = ensureOMProfileDirForHost("", host, username)
		}
		var diskMeta *MetadataCache
		var allMonths, loadedMonths []string
		var diskMsgs []Message
		if profileDir != "" {
			diskMeta, _ = loadMetadataSnapshot(profileDir)
			allMonths, loadedMonths, diskMsgs, _ = fetchMonthsMessages(profileDir, diskMeta, monthCount)
		}
		if diskMeta == nil {
			diskMeta = newMetadataCache()
		}

		if profileDir != "" {
			enableSQLitePool(profileDir)
		}
		a.mu.Lock()
		a.profileDir = profileDir
		a.status.ProfileDir = profileDir
		if a.meta == nil || len(a.meta.Contacts) == 0 {
			// Never trust stale OM.db3 Status; default everyone to Offline and overlay live XMPP presence.
			for i := range diskMeta.Contacts {
				c := &diskMeta.Contacts[i]
				c.Status = "Offline"
				a.applyLivePresenceLocked(c)
				if c.ServerUserID > 0 {
					diskMeta.UsersByServerID[c.ServerUserID] = *c
				}
				if c.DisplayName != "" {
					diskMeta.UsersByName[strings.ToLower(c.DisplayName)] = *c
				}
			}
			a.meta = diskMeta
		} else {
			// Live XMPP roster already arrived during DialAndLoginXMPP — merge disk metadata
			// without ever wiping live contacts/UsersByName/UsersByServerID.
			if len(a.meta.Presets) == 0 && len(diskMeta.Presets) > 0 {
				a.meta.Presets = diskMeta.Presets
			}
			if a.meta.SelfName == "" && diskMeta.SelfName != "" {
				a.meta.SelfName = diskMeta.SelfName
			}
			if len(a.meta.Chatrooms) == 0 && len(diskMeta.Chatrooms) > 0 {
				a.meta.Chatrooms = diskMeta.Chatrooms
				a.meta.RoomsByKey = diskMeta.RoomsByKey
				a.meta.RoomCanonicalKey = diskMeta.RoomCanonicalKey
			}
			// Backfill PinMessage / Title / Email / Phone from OM.db3 onto live roster contacts
			for i := range a.meta.Contacts {
				c := &a.meta.Contacts[i]
				if dc, ok := diskMeta.UsersByServerID[c.ServerUserID]; ok && c.ServerUserID > 0 {
					c.PinMessage = dc.PinMessage
					if c.Title == "" && dc.Title != "" {
						c.Title = dc.Title
					}
					if c.Email == "" && dc.Email != "" {
						c.Email = dc.Email
					}
					if c.Phone == "" && dc.Phone != "" {
						c.Phone = dc.Phone
					}
					a.meta.UsersByServerID[c.ServerUserID] = *c
					if c.DisplayName != "" {
						a.meta.UsersByName[strings.ToLower(c.DisplayName)] = *c
					}
				}
			}
			if len(diskMeta.StarredMsgIDs) > 0 {
				if a.meta.StarredMsgIDs == nil {
					a.meta.StarredMsgIDs = make(map[string]bool)
				}
				for k, v := range diskMeta.StarredMsgIDs {
					if v {
						a.meta.StarredMsgIDs[k] = true
					}
				}
			}
		}

		a.applyLocalStars(diskMsgs)
		if len(a.messages) > 0 {
			seenMsgID := make(map[string]bool, len(diskMsgs))
			seenKey := make(map[string]bool, len(diskMsgs))
			for _, m := range diskMsgs {
				if m.MessageID != "" {
					seenMsgID[m.MessageID] = true
				}
				seenKey[fmt.Sprintf("%s:%d", m.Table, m.LogID)] = true
			}
			for _, m := range a.messages {
				if m.MessageID != "" && seenMsgID[m.MessageID] {
					continue
				}
				k := fmt.Sprintf("%s:%d", m.Table, m.LogID)
				if seenKey[k] {
					continue
				}
				diskMsgs = append(diskMsgs, m)
			}
		}
		a.availableMonths = allMonths
		a.loadedMonths = loadedMonths
		mergeSeenReaders(profileDir, diskMsgs)
		a.messages = diskMsgs
		if diskMeta.SelfName != "" {
			a.status.SelfName = diskMeta.SelfName
			if a.auth.DisplayName == "" || strings.EqualFold(a.auth.DisplayName, username) {
				a.auth.DisplayName = diskMeta.SelfName
			}
			if a.xmpp != nil {
				a.xmpp.SetSelfName(diskMeta.SelfName)
			}
		}
		if len(allMonths) > 0 {
			a.status.ActiveTable = allMonths[0]
		}
		a.applySelfProfileLocked(client)
		a.status.MessageCount = len(diskMsgs)
		authCopy = a.auth
		statusCopy = a.status
		a.mu.Unlock()
	}

	_ = saveConfigWithProfile(cfgCopy, initProfileDir)
	if strings.TrimSpace(cfgCopy.PersonalMessage) != "" {
		presType, show := presenceArgsForStatus(statusCopy.MyStatus)
		_ = client.SendPresence(presType, show, strings.TrimSpace(cfgCopy.PersonalMessage))
	}

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:auth", authCopy)
		runtime.EventsEmit(a.ctx, "om:status", statusCopy)
		if needHistoryReload {
			runtime.EventsEmit(a.ctx, "om:sync", true)
		}
	}

	go a.flushOutbox()
	go a.joinKnownRooms(client)
	// Drain offline/backlog pages immediately after connect without a 2-second delay.
	go func() {
		_ = a.SyncBacklog(30)
	}()

	return a.GetBootstrap(), nil
}

func (a *App) Logout() BootstrapData {
	a.mu.Lock()
	a.authGen++
	client := a.xmpp
	a.xmpp = nil
	prevProfileDir := a.profileDir
	prevCfgCopy := a.config
	a.lastPassword = ""
	a.reconnecting = false
	a.profilesSynced = false
	a.config.SavedPassword = ""
	a.config.RememberLogin = false
	clearAccountPrefsOnConfig(&a.config)
	a.auth.Authenticated = false
	a.auth.MyJID = ""
	a.auth.Error = ""
	a.status.Connected = false
	a.status.Error = ""
	a.status.SelfName = ""
	a.status.ProfileDir = ""
	a.status.ActiveTable = ""
	a.status.MessageCount = 0
	a.status.PersonalMessage = ""
	a.profileDir = ""
	a.meta = newMetadataCache()
	a.messages = nil
	a.availableMonths = nil
	a.loadedMonths = nil
	a.sentReadIDs = make(map[string]bool)
	a.sentReadOrder = nil
	a.livePresenceByUID = make(map[int64]XMPPPresenceEvent)
	a.livePresenceByBare = make(map[string]XMPPPresenceEvent)
	cfgCopy := a.config
	authCopy := a.auth
	statusCopy := a.status
	a.mu.Unlock()

	if prevProfileDir != "" {
		_ = saveAccountPrefs(prevProfileDir, prevCfgCopy)
	}
	if client != nil {
		client.Close()
	}
	a.clearAllowedLocalPaths()
	flushOMLogQueue()
	closeSQLitePool()
	_ = saveConfigFile(cfgCopy)

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:auth", authCopy)
		runtime.EventsEmit(a.ctx, "om:status", statusCopy)
	}
	return a.GetBootstrap()
}

func applySelfProfileToContact(c *Contact, prof SelfProfile) {
	if c == nil {
		return
	}
	if prof.DisplayName != "" {
		c.DisplayName = prof.DisplayName
	}
	if prof.GroupName != "" {
		c.GroupName = prof.GroupName
	}
	if prof.Email != "" {
		c.Email = prof.Email
	}
	if prof.Phone != "" {
		c.Phone = prof.Phone
	}
	if prof.Title != "" {
		c.Title = prof.Title
	}
	if prof.PersonalMessage != "" && strings.TrimSpace(c.PersonalMessage) == "" {
		c.PersonalMessage = prof.PersonalMessage
	}
	if prof.PhotoKey != "" && strings.TrimSpace(c.PhotoKey) == "" {
		c.PhotoKey = prof.PhotoKey
	}
}

func (a *App) applySelfProfileLocked(client *XMPPClient) {
	if client == nil || a.meta == nil {
		return
	}
	prof := client.SelfProfile()
	if prof.GroupName == "" && prof.DisplayName == "" && prof.Email == "" && prof.Phone == "" && prof.Title == "" && prof.PhotoKey == "" {
		return
	}
	myBare := bareJID(a.auth.MyJID)
	if myBare == "" {
		myBare = bareJID(client.myJID)
	}
	myUID, _ := strconv.ParseInt(jidLocalPart(myBare), 10, 64)
	selfLower := strings.ToLower(strings.TrimSpace(a.status.SelfName))
	if selfLower == "" {
		selfLower = strings.ToLower(strings.TrimSpace(prof.DisplayName))
	}
	for i := range a.meta.Contacts {
		c := &a.meta.Contacts[i]
		if (myBare != "" && strings.EqualFold(bareJID(c.UserKey), myBare)) ||
			(myUID > 0 && c.ServerUserID == myUID) ||
			(selfLower != "" && strings.EqualFold(strings.TrimSpace(c.DisplayName), selfLower)) {
			applySelfProfileToContact(c, prof)
			if c.ServerUserID > 0 {
				a.meta.UsersByServerID[c.ServerUserID] = *c
			}
			if k := strings.ToLower(strings.TrimSpace(c.DisplayName)); k != "" {
				a.meta.UsersByName[k] = *c
			}
			return
		}
	}
}

func (a *App) handleXMPPRoster(items []Contact) {
	a.mu.Lock()
	if a.meta == nil {
		a.meta = newMetadataCache()
	}
	var missingPhotoUIDs []int64
	for i := range items {
		c := items[i]
		if existing, ok := a.meta.UsersByServerID[c.ServerUserID]; ok && c.ServerUserID > 0 {
			if c.DisplayName == "" {
				c.DisplayName = existing.DisplayName
			}
			if c.GroupName == "" {
				c.GroupName = existing.GroupName
			}
			if c.Email == "" {
				c.Email = existing.Email
			}
			if c.Phone == "" {
				c.Phone = existing.Phone
			}
			if c.PersonalMessage == "" {
				c.PersonalMessage = existing.PersonalMessage
			}
			if c.PinMessage == "" {
				c.PinMessage = existing.PinMessage
			}
			if c.Title == "" {
				c.Title = existing.Title
			}
			if c.PhotoKey == "" {
				c.PhotoKey = existing.PhotoKey
			}
			if c.AvatarURL == "" && (c.PhotoKey == "" || c.PhotoKey == existing.PhotoKey) {
				c.AvatarURL = existing.AvatarURL
			}
		}
		// Never trust stale OM.db3 or roster status; start Offline and overlay buffered live XMPP presence.
		c.Status = "Offline"
		a.applyLivePresenceLocked(&c)
		if c.ServerUserID > 0 {
			key := strings.TrimSpace(c.PhotoKey)
			if key != "" {
				a.meta.PhotoKeysByServerID[c.ServerUserID] = key
			} else {
				key = a.meta.PhotoKeysByServerID[c.ServerUserID]
				c.PhotoKey = key
			}
			if key != "" {
				if av := loadAvatarDataURL(key, c.ServerUserID); av != "" {
					c.AvatarURL = av
				} else {
					missingPhotoUIDs = append(missingPhotoUIDs, c.ServerUserID)
				}
			}
		}
		items[i] = c
		if c.ServerUserID > 0 {
			a.meta.UsersByServerID[c.ServerUserID] = c
		}
		if c.DisplayName != "" {
			a.meta.UsersByName[strings.ToLower(c.DisplayName)] = c
		}
	}
	// Rebuild Contacts slice cleanly. Roster updates for a renamed user carry
	// the same ServerUserID/UserKey under a new DisplayName; match on those
	// identities too so the old contact row does not survive as a duplicate.
	seenNames := make(map[string]bool)
	seenServerIDs := make(map[int64]bool)
	seenUserKeys := make(map[string]bool)
	merged := make([]Contact, 0, len(a.meta.Contacts)+len(items))
	addContact := func(c Contact) bool {
		nameKey := strings.ToLower(strings.TrimSpace(c.DisplayName))
		if nameKey == "" {
			return false
		}
		if c.ServerUserID > 0 && seenServerIDs[c.ServerUserID] {
			return false
		}
		userKey := strings.ToLower(bareJID(strings.TrimSpace(c.UserKey)))
		if userKey != "" && seenUserKeys[userKey] {
			return false
		}
		if seenNames[nameKey] {
			return false
		}
		seenNames[nameKey] = true
		if c.ServerUserID > 0 {
			seenServerIDs[c.ServerUserID] = true
		}
		if userKey != "" {
			seenUserKeys[userKey] = true
		}
		return true
	}
	for _, c := range items {
		if addContact(c) {
			merged = append(merged, c)
		}
	}
	for _, c := range a.meta.Contacts {
		if addContact(c) {
			merged = append(merged, c)
		}
	}
	a.meta.Contacts = merged
	// Ensure self contact exists (even on machines without Output Messenger OM.db3) and sync personal message + server profile fields
	var selfProf SelfProfile
	if a.xmpp != nil {
		selfProf = a.xmpp.SelfProfile()
	}
	statusChanged := false
	myBare := bareJID(a.auth.MyJID)
	selfName := strings.TrimSpace(a.status.SelfName)
	if selfName == "" {
		selfName = strings.TrimSpace(a.auth.DisplayName)
	}
	if selfProf.DisplayName != "" && (selfName == "" || strings.EqualFold(selfName, a.auth.Username)) {
		selfName = selfProf.DisplayName
		if !strings.EqualFold(a.status.SelfName, selfName) {
			a.status.SelfName = selfName
			statusChanged = true
		}
		if !strings.EqualFold(a.auth.DisplayName, selfName) {
			a.auth.DisplayName = selfName
		}
	}
	selfLower := strings.ToLower(selfName)
	foundSelf := false
	for i := range merged {
		c := &merged[i]
		if (myBare != "" && strings.EqualFold(bareJID(c.UserKey), myBare)) ||
			(selfLower != "" && strings.EqualFold(strings.TrimSpace(c.DisplayName), selfLower)) {
			foundSelf = true
			applySelfProfileToContact(c, selfProf)
			if dn := strings.TrimSpace(c.DisplayName); dn != "" {
				selfName = dn
				if !strings.EqualFold(a.status.SelfName, dn) {
					a.status.SelfName = dn
					statusChanged = true
				}
				if !strings.EqualFold(a.auth.DisplayName, dn) {
					a.auth.DisplayName = dn
				}
			}
			if strings.TrimSpace(a.status.PersonalMessage) == "" {
				if pm := strings.TrimSpace(c.PersonalMessage); pm != "" {
					a.status.PersonalMessage = pm
					statusChanged = true
				}
			}
			if c.ServerUserID > 0 {
				a.meta.UsersByServerID[c.ServerUserID] = *c
			}
			break
		}
	}
	if !foundSelf && myBare != "" {
		myUID, _ := strconv.ParseInt(jidLocalPart(myBare), 10, 64)
		if selfName == "" || strings.EqualFold(selfName, a.auth.Username) {
			if dn := strings.TrimSpace(selfProf.DisplayName); dn != "" {
				selfName = dn
				if !strings.EqualFold(a.status.SelfName, dn) {
					a.status.SelfName = dn
					statusChanged = true
				}
				if !strings.EqualFold(a.auth.DisplayName, dn) {
					a.auth.DisplayName = dn
				}
			}
		}
		if selfName == "" {
			selfName = a.auth.Username
		}
		pk := strings.TrimSpace(selfProf.PhotoKey)
		if pk == "" {
			pk = a.meta.PhotoKeysByServerID[myUID]
		} else if myUID > 0 {
			a.meta.PhotoKeysByServerID[myUID] = pk
		}
		pmsg := strings.TrimSpace(a.status.PersonalMessage)
		if pmsg == "" {
			pmsg = selfProf.PersonalMessage
		}
		selfC := Contact{
			UserID:          myUID,
			ServerUserID:    myUID,
			UserKey:         myBare,
			DisplayName:     selfName,
			GroupName:       selfProf.GroupName,
			Email:           selfProf.Email,
			Phone:           selfProf.Phone,
			Title:           selfProf.Title,
			PersonalMessage: pmsg,
			Status:          a.status.MyStatus,
			PhotoKey:        pk,
			AvatarURL:       loadAvatarDataURL(pk, myUID),
			IsActive:        true,
		}
		if myUID > 0 && pk != "" && selfC.AvatarURL == "" {
			missingPhotoUIDs = append(missingPhotoUIDs, myUID)
		}
		merged = append(merged, selfC)
		if myUID > 0 {
			a.meta.UsersByServerID[myUID] = selfC
		}
		if selfName != "" {
			a.meta.UsersByName[strings.ToLower(selfName)] = selfC
		}
	}
	if selfName != "" && a.xmpp != nil {
		a.xmpp.SetSelfName(selfName)
	}
	a.meta.UsersByName = make(map[string]Contact, len(merged))
	for _, c := range merged {
		if k := strings.ToLower(strings.TrimSpace(c.DisplayName)); k != "" {
			a.meta.UsersByName[k] = c
		}
	}
	a.meta.Contacts = merged
	a.profilesSynced = true
	// Re-resolve any DM messages that arrived before roster (e.g. numeric "58" -> real display name)
	// or whose contact display name changed on roster refresh.
	reResolvedMsgs := false
	for i := range a.messages {
		m := &a.messages[i]
		if m.IsChatroom {
			continue
		}
		needsResolve := parseNumericPeerID(m.PeerName) > 0 || parseNumericPeerID(m.From) > 0 || parseNumericPeerID(m.To) > 0
		if !needsResolve && m.UserID > 0 {
			if c, ok := a.meta.UsersByServerID[m.UserID]; ok && c.DisplayName != "" {
				if m.PeerName != c.DisplayName || m.ConvoKey != dmConvoKey(c.ServerUserID, c.DisplayName) {
					needsResolve = true
				}
			}
		}
		if needsResolve {
			oldKey := m.ConvoKey
			oldPeer := m.PeerName
			oldFrom := m.From
			oldTo := m.To
			resolveMessageIdentity(m, a.meta, a.status.SelfName)
			if m.ConvoKey != oldKey || m.PeerName != oldPeer || m.From != oldFrom || m.To != oldTo {
				reResolvedMsgs = true
			}
		}
	}
	statusCopy := a.status
	contactsCopy := append([]Contact{}, a.meta.Contacts...)
	roomsCopy := append([]Chatroom{}, a.meta.Chatrooms...)
	profDir := a.profileDir
	selfTitle := ""
	myBare = bareJID(a.auth.MyJID)
	for _, c := range contactsCopy {
		if myBare != "" && strings.EqualFold(bareJID(c.UserKey), myBare) && strings.TrimSpace(c.Title) != "" {
			selfTitle = strings.TrimSpace(c.Title)
			break
		}
	}
	a.mu.Unlock()

	go func(dir string, list []Contact, title string) {
		upsertOMDBUsersBatch(dir, list)
		if title != "" {
			upsertOMDBSetting(dir, "UserTitle", title)
		}
	}(profDir, contactsCopy, selfTitle)

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
		if reResolvedMsgs {
			runtime.EventsEmit(a.ctx, "om:sync", true)
		}
		if statusChanged {
			runtime.EventsEmit(a.ctx, "om:status", statusCopy)
		}
	}
	if len(missingPhotoUIDs) > 0 {
		a.queueProfilePhotoDownload(missingPhotoUIDs...)
	}
	a.requestMissingRoomPhotos()
}

// resolveRoomSender mirrors Output Messenger's Modcommon.UserID(resource) -> UserCollection.GetUser
// with fallback to UserCollection.GetUserByName so resources like "88@a", "88", or "Display Name"
// all resolve to the real contact DisplayName and ServerUserID.
func resolveRoomSender(meta *MetadataCache, raw string) (int64, string) {
	s := strings.TrimSpace(raw)
	if s == "" || meta == nil {
		return 0, s
	}
	meta.ensureIndexes()
	if c, ok := meta.UsersByName[strings.ToLower(s)]; ok && c.DisplayName != "" {
		return c.ServerUserID, c.DisplayName
	}
	local := s
	if idx := strings.IndexByte(local, '@'); idx > 0 {
		local = local[:idx]
	}
	if uid, err := strconv.ParseInt(strings.TrimSpace(local), 10, 64); err == nil && uid > 0 {
		if c, ok := meta.UsersByServerID[uid]; ok && c.DisplayName != "" {
			return uid, c.DisplayName
		}
		for i := range meta.Contacts {
			if meta.Contacts[i].ServerUserID == uid && strings.TrimSpace(meta.Contacts[i].DisplayName) != "" {
				return uid, meta.Contacts[i].DisplayName
			}
		}
		return uid, s
	}
	return 0, s
}

func isLeftRoomKey(leftRooms []string, roomKey string) bool {
	rk := strings.ToLower(bareJID(strings.TrimSpace(roomKey)))
	if rk == "" {
		return false
	}
	pref := "room:" + rk
	for _, lr := range leftRooms {
		low := strings.ToLower(strings.TrimSpace(lr))
		if low == rk || low == pref {
			return true
		}
	}
	return false
}

func (a *App) handleXMPPMessage(msg Message) {
	a.mu.Lock()
	if msg.IsChatroom && isLeftRoomKey(a.config.LeftRooms, msg.ChatKey) {
		a.mu.Unlock()
		return
	}
	if a.meta != nil {
		if !msg.IsChatroom {
			if c, ok := a.meta.UsersByServerID[msg.UserID]; ok && c.DisplayName != "" {
				if !msg.IsOutgoing {
					msg.From = c.DisplayName
				} else {
					msg.To = c.DisplayName
				}
				msg.PeerName = c.DisplayName
				msg.PeerGroup = c.GroupName
				msg.PeerStatus = c.Status
				if msg.ChatKey == "" {
					msg.ChatKey = c.UserKey
				}
			}
		} else {
			if !msg.IsOutgoing {
				if uid, name := resolveRoomSender(a.meta, msg.From); name != "" {
					msg.From = name
					if uid > 0 {
						msg.UserID = uid
					}
				}
			}
			// Sync server-provided room name (rname='...') into directory so invitees see the real title
			if rn := strings.TrimSpace(msg.Room); rn != "" && msg.ChatKey != "" {
				rk := bareJID(msg.ChatKey)
				for i := range a.meta.Chatrooms {
					r := &a.meta.Chatrooms[i]
					if strings.EqualFold(bareJID(r.Key), rk) || strings.EqualFold(bareJID(r.NewKey), rk) {
						curName := strings.TrimSpace(r.Name)
						if curName == "" || curName == rk || strings.EqualFold(curName, "Group Chat") || strings.HasPrefix(curName, "Group with ") {
							r.Name = rn
							if r.Key != "" {
								a.meta.RoomsByKey[r.Key] = *r
							}
							if r.NewKey != "" {
								a.meta.RoomsByKey[r.NewKey] = *r
							}
						}
						break
					}
				}
			}
		}
		resolveMessageIdentity(&msg, a.meta, a.status.SelfName)
		if a.meta != nil && a.meta.StarredMsgIDs[strings.TrimSpace(msg.MessageID)] {
			msg.IsStarred = true
		}
	}
	// Deduplicate by MessageID or matching file attachment; merge richer metadata instead of duplicating
	if existingIdx := findMatchingMessageLocked(a.messages, msg); existingIdx >= 0 {
		cur := &a.messages[existingIdx]
		if !mergeMessageMetadata(cur, msg) {
			a.mu.Unlock()
			return
		}
		mergedMsg := *cur
		profDir := a.profileDir
		username := a.auth.Username
		a.mu.Unlock()
		enqueueOMLogUpsert(profDir, username, mergedMsg)
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:message", mergedMsg)
		}
		return
	}
	a.messages = insertMessageChronologically(a.messages, msg)
	a.status.MessageCount = len(a.messages)
	a.status.LastSync = time.Now().Format("15:04:05")
	statusCopy := a.status
	profDir := a.profileDir
	username := a.auth.Username
	a.mu.Unlock()

	enqueueOMLogUpsert(profDir, username, msg)

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:message", msg)
		runtime.EventsEmit(a.ctx, "om:status", statusCopy)
	}
}

func messageOrderKey(m Message) string {
	return strings.TrimSpace(m.Date) + " " + strings.TrimSpace(m.Time)
}

// insertMessageChronologically places msg by local date/time; backfilled
// server history can be older than rows already in memory.
func insertMessageChronologically(msgs []Message, msg Message) []Message {
	key := messageOrderKey(msg)
	idx := len(msgs)
	for idx > 0 && messageOrderKey(msgs[idx-1]) > key {
		idx--
	}
	msgs = append(msgs, Message{})
	copy(msgs[idx+1:], msgs[idx:])
	msgs[idx] = msg
	return msgs
}

func applyReactionEntry(existing, reactor, emoji, ts string) string {
	entries := strings.Split(existing, ";")
	kept := make([]string, 0, len(entries)+1)
	if emoji == "" {
		for _, e := range entries {
			e = strings.TrimSpace(e)
			if e == "" {
				continue
			}
			parts := strings.Split(e, "||")
			if len(parts) >= 2 && strings.EqualFold(strings.TrimSpace(parts[0]), reactor) {
				continue
			}
			kept = append(kept, e)
		}
		return strings.Join(kept, ";")
	}
	removed := false
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		parts := strings.Split(e, "||")
		if len(parts) >= 2 && strings.EqualFold(strings.TrimSpace(parts[0]), reactor) && parts[1] == emoji {
			removed = true
			continue
		}
		kept = append(kept, e)
	}
	if !removed {
		kept = append(kept, fmt.Sprintf("%s||%s||%s", reactor, emoji, ts))
	}
	return strings.Join(kept, ";")
}

func (a *App) handleXMPPReaction(ev XMPPReactionEvent) {
	a.mu.Lock()
	reactor := jidLocalPart(ev.FromJID)
	// Official ProcessNewMessage: room/groupchat actor is the resource after '/'
	// (room@conference.a/Displayname); DM actor is the sender contact. Using the
	// localpart for rooms yielded the room name, which never matched runs appended
	// by ReactToMessage (own Displayname), duplicating self-reactions.
	if ev.IsRoom {
		if idx := strings.IndexByte(ev.FromJID, '/'); idx != -1 && idx+1 < len(ev.FromJID) {
			if res := strings.TrimSpace(ev.FromJID[idx+1:]); res != "" {
				reactor = res
			}
		}
		// Server fanout rewrites From to the room bare and stamps fu with the
		// sender ServerUserID. Resolve that to a display name first.
		if actorID := strings.TrimSpace(ev.ActorID); actorID != "" {
			if _, resolved := resolveRoomSender(a.meta, actorID); resolved != "" && resolved != actorID {
				reactor = resolved
			} else if reactor == jidLocalPart(ev.FromJID) {
				reactor = actorID
			}
		}
		if res := strings.TrimSpace(ev.ReactorName); res != "" && !strings.Contains(res, "@") {
			if _, resolved := resolveRoomSender(a.meta, res); resolved != "" && resolved != res {
				reactor = resolved
			} else if reactor == jidLocalPart(ev.FromJID) {
				reactor = res
			}
		}
		// Normalize own echo to the exact name ReactToMessage writes locally so
		// the dedup below replaces instead of duplicating (official invariant:
		// local write and echo both use ExClient.Displayname).
		selfName := strings.TrimSpace(a.auth.DisplayName)
		if selfName == "" {
			selfName = strings.TrimSpace(a.status.SelfName)
		}
		if selfName == "" {
			selfName = strings.TrimSpace(a.auth.Username)
		}
		resLower := strings.ToLower(reactor)
		if strings.EqualFold(reactor, selfName) || resLower == strings.ToLower(strings.TrimSpace(a.status.SelfName)) ||
			resLower == strings.ToLower(strings.TrimSpace(a.auth.DisplayName)) ||
			resLower == strings.ToLower(strings.TrimSpace(a.auth.Username)) {
			if selfName != "" {
				reactor = selfName
			}
		}
	} else if a.meta != nil {
		for _, c := range a.meta.Contacts {
			if strings.EqualFold(c.UserKey, bareJID(ev.FromJID)) || fmt.Sprintf("%d", c.ServerUserID) == reactor {
				reactor = c.DisplayName
				break
			}
		}
	}
	nowTS := time.Now().Format("2006-01-02 15:04:05")
	for i := len(a.messages) - 1; i >= 0; i-- {
		if a.messages[i].MessageID == ev.MessageID {
			a.messages[i].ReactedUsers = applyReactionEntry(a.messages[i].ReactedUsers, reactor, ev.Emoji, nowTS)
			profDir := a.profileDir
			username := a.auth.Username
			tbl := a.messages[i].Table
			reacted := a.messages[i].ReactedUsers
			go updateOMLogReaction(profDir, username, tbl, ev.MessageID, reacted)
			break
		}
	}
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:reaction", map[string]any{
			"messageId": ev.MessageID,
			"reactor":   reactor,
			"emoji":     ev.Emoji,
		})
	}
}

func appendAckUser(existing, actor, ts string) string {
	entries := strings.Split(existing, ";")
	kept := make([]string, 0, len(entries)+1)
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		parts := strings.Split(e, "||")
		if len(parts) >= 1 && strings.EqualFold(strings.TrimSpace(parts[0]), actor) {
			continue
		}
		kept = append(kept, e)
	}
	kept = append(kept, fmt.Sprintf("%s||%s", actor, ts))
	return strings.Join(kept, ";")
}

func (a *App) handleXMPPAck(ev XMPPAckEvent) {
	a.mu.Lock()
	actor := jidLocalPart(ev.FromJID)
	if ev.IsRoom && strings.Contains(ev.FromJID, "/") {
		if res := strings.TrimSpace(strings.SplitN(ev.FromJID, "/", 2)[1]); res != "" {
			actor = res
		}
	}
	if a.meta != nil {
		for _, c := range a.meta.Contacts {
			if strings.EqualFold(c.UserKey, bareJID(ev.FromJID)) || fmt.Sprintf("%d", c.ServerUserID) == actor {
				actor = c.DisplayName
				break
			}
		}
	}
	nowTS := time.Now().Format("2006-01-02 15:04:05")
	var updatedUsers string
	for i := len(a.messages) - 1; i >= 0; i-- {
		if a.messages[i].MessageID == ev.MessageID {
			a.messages[i].IsAcknowledged = true
			a.messages[i].AcknowledgedUsers = appendAckUser(a.messages[i].AcknowledgedUsers, actor, nowTS)
			updatedUsers = a.messages[i].AcknowledgedUsers
			profDir := a.profileDir
			username := a.auth.Username
			tbl := a.messages[i].Table
			go updateOMLogAck(profDir, username, tbl, ev.MessageID, updatedUsers)
			break
		}
	}
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:ack", map[string]any{
			"messageId":         ev.MessageID,
			"actor":             actor,
			"acknowledgedUsers": updatedUsers,
		})
	}
}

func (a *App) handleXMPPAckRequest(ev XMPPAckEvent) {
	if strings.TrimSpace(ev.MessageID) == "" {
		return
	}
	logFileRxLine("ACKREQ from=%s room=%v id=%s", ev.FromJID, ev.IsRoom, ev.MessageID)
	a.mu.Lock()
	changed := false
	for i := len(a.messages) - 1; i >= 0; i-- {
		if a.messages[i].MessageID == ev.MessageID {
			if !a.messages[i].IsAcknowledged && !a.messages[i].IsAcknowledgement {
				a.messages[i].IsAcknowledgement = true
				changed = true
				profDir := a.profileDir
				username := a.auth.Username
				tbl := a.messages[i].Table
				go updateOMLogAckRequest(profDir, username, tbl, ev.MessageID)
			}
			break
		}
	}
	a.mu.Unlock()

	if changed && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:ack", map[string]any{
			"messageId":       ev.MessageID,
			"acknowledgement": true,
		})
	}
}

func (a *App) AcknowledgeMessage(req AckRequest) (SendResult, error) {
	toJID := strings.TrimSpace(req.ChatKey)
	if toJID == "" {
		return SendResult{OK: false, Detail: "Unknown chat JID"}, fmt.Errorf("unknown chat JID")
	}
	if !strings.Contains(toJID, "@") {
		toJID += "@a"
	}
	tbl := strings.TrimSpace(req.Table)
	if tbl == "" {
		tbl = "M" + time.Now().Format("200601")
	}
	if req.Mode == "request" {
		if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
			return client.SendAckRequest(toJID, req.MessageID, tbl, req.IsRoom, a.roomRSID(toJID))
		}); err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		a.mu.Lock()
		for i := len(a.messages) - 1; i >= 0; i-- {
			if a.messages[i].MessageID == req.MessageID {
				if !a.messages[i].IsAcknowledged {
					a.messages[i].IsAcknowledgement = true
					profDir := a.profileDir
					username := a.auth.Username
					msgTbl := a.messages[i].Table
					go updateOMLogAckRequest(profDir, username, msgTbl, req.MessageID)
				}
				break
			}
		}
		a.mu.Unlock()
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:ack", map[string]any{
				"messageId":       req.MessageID,
				"acknowledgement": true,
			})
		}
		return SendResult{OK: true, Detail: "Acknowledgement requested", Method: "xmpp"}, nil
	}
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.SendAck(toJID, req.MessageID, tbl, req.IsRoom, a.roomRSID(toJID))
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}

	a.mu.Lock()
	actor := a.auth.DisplayName
	if actor == "" {
		actor = a.status.SelfName
	}
	if actor == "" {
		actor = a.auth.Username
	}
	nowTS := time.Now().Format("2006-01-02 15:04:05")
	var updatedUsers string
	for i := len(a.messages) - 1; i >= 0; i-- {
		if a.messages[i].MessageID == req.MessageID {
			a.messages[i].IsAcknowledged = true
			a.messages[i].AcknowledgedUsers = appendAckUser(a.messages[i].AcknowledgedUsers, actor, nowTS)
			updatedUsers = a.messages[i].AcknowledgedUsers
			profDir := a.profileDir
			username := a.auth.Username
			msgTbl := a.messages[i].Table
			go updateOMLogAck(profDir, username, msgTbl, req.MessageID, updatedUsers)
			break
		}
	}
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:ack", map[string]any{
			"messageId":         req.MessageID,
			"actor":             actor,
			"acknowledgedUsers": updatedUsers,
		})
	}
	return SendResult{OK: true, Detail: "Acknowledged", Method: "xmpp"}, nil
}

func (a *App) handleXMPPReplace(ev XMPPReplaceEvent) {
	msgID := strings.TrimSpace(ev.MessageID)
	if msgID == "" {
		return
	}
	a.mu.Lock()
	profDir := a.profileDir
	username := a.auth.Username
	tbl := ev.Table
	for i := len(a.messages) - 1; i >= 0; i-- {
		if strings.EqualFold(a.messages[i].MessageID, msgID) {
			a.messages[i].IsEdit = true
			if ev.IsDelete {
				a.messages[i].Message = ""
				a.messages[i].IsFile = false
				a.messages[i].FileName = ""
				a.messages[i].FilePath = ""
				a.messages[i].FileSize = ""
				a.messages[i].FileMode = ""
				a.messages[i].FileDescription = ""
				a.messages[i].IsBuzz = false
				a.messages[i].IsStarred = false
			} else {
				a.messages[i].Message = ev.NewBody
			}
			if a.messages[i].Table != "" {
				tbl = a.messages[i].Table
			}
			break
		}
	}
	a.mu.Unlock()

	go updateOMLogReplace(profDir, username, tbl, msgID, ev.NewBody, ev.IsDelete)

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:replace", map[string]any{
			"messageId": msgID,
			"newBody":   ev.NewBody,
			"isDelete":  ev.IsDelete,
		})
	}
}

func (a *App) DeleteMessage(req DeleteRequest) (SendResult, error) {
	msgID := strings.TrimSpace(req.MessageID)
	if msgID == "" {
		return SendResult{OK: false, Detail: "Missing message ID"}, fmt.Errorf("missing message ID")
	}
	toJID := strings.TrimSpace(req.ChatKey)
	if toJID == "" {
		return SendResult{OK: false, Detail: "Unknown chat JID"}, fmt.Errorf("unknown chat JID")
	}
	if !strings.Contains(toJID, "@") {
		toJID += "@a"
	}
	tbl := strings.TrimSpace(req.Table)
	if tbl == "" {
		tbl = "M" + time.Now().Format("200601")
	}
	// Official SendEditMessage adds admin='1' when deleting another user's message with manager rights.
	isAdminDelete := false
	a.mu.RLock()
	for i := len(a.messages) - 1; i >= 0; i-- {
		if strings.EqualFold(a.messages[i].MessageID, msgID) {
			isAdminDelete = !a.messages[i].IsOutgoing
			break
		}
	}
	a.mu.RUnlock()
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.SendDeleteMessage(toJID, msgID, tbl, req.IsRoom, req.IsFile, isAdminDelete, a.roomRSID(toJID))
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}

	a.mu.Lock()
	profDir := a.profileDir
	username := a.auth.Username
	for i := len(a.messages) - 1; i >= 0; i-- {
		if strings.EqualFold(a.messages[i].MessageID, msgID) {
			a.messages[i].IsEdit = true
			a.messages[i].Message = ""
			a.messages[i].IsFile = false
			a.messages[i].FileName = ""
			a.messages[i].FilePath = ""
			a.messages[i].FileSize = ""
			a.messages[i].FileMode = ""
			a.messages[i].FileDescription = ""
			a.messages[i].IsBuzz = false
			a.messages[i].IsStarred = false
			if a.messages[i].Table != "" {
				tbl = a.messages[i].Table
			}
			break
		}
	}
	a.mu.Unlock()

	go updateOMLogReplace(profDir, username, tbl, msgID, "", true)

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:replace", map[string]any{
			"messageId": msgID,
			"newBody":   "",
			"isDelete":  true,
		})
	}
	return SendResult{OK: true, Detail: "Message removed", Method: "xmpp"}, nil
}

func (a *App) EditMessage(req EditRequest) (SendResult, error) {
	msgID := strings.TrimSpace(req.MessageID)
	if msgID == "" {
		return SendResult{OK: false, Detail: "Missing message ID"}, fmt.Errorf("missing message ID")
	}
	newBody := req.NewBody
	if strings.TrimSpace(newBody) == "" {
		return SendResult{OK: false, Detail: "Message cannot be empty"}, fmt.Errorf("message cannot be empty")
	}
	toJID := strings.TrimSpace(req.ChatKey)
	if toJID == "" {
		return SendResult{OK: false, Detail: "Unknown chat JID"}, fmt.Errorf("unknown chat JID")
	}
	if !strings.Contains(toJID, "@") {
		toJID += "@a"
	}
	tbl := strings.TrimSpace(req.Table)
	if tbl == "" {
		tbl = "M" + time.Now().Format("200601")
	}
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.SendEditMessage(toJID, msgID, newBody, tbl, req.IsRoom, a.roomRSID(toJID))
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}

	a.mu.Lock()
	profDir := a.profileDir
	username := a.auth.Username
	for i := len(a.messages) - 1; i >= 0; i-- {
		if strings.EqualFold(a.messages[i].MessageID, msgID) {
			a.messages[i].IsEdit = true
			a.messages[i].Message = newBody
			if a.messages[i].Table != "" {
				tbl = a.messages[i].Table
			}
			break
		}
	}
	a.mu.Unlock()

	go updateOMLogReplace(profDir, username, tbl, msgID, escapeOMEnvelopeText(newBody), false)

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:replace", map[string]any{
			"messageId": msgID,
			"newBody":   newBody,
			"isDelete":  false,
		})
	}
	return SendResult{OK: true, Detail: "Message edited", Method: "xmpp"}, nil
}

// roomRSID returns the room's remote server id (0 for local rooms), for
// threading remoteserver/rsid attrs on outbound room stanzas.
func (a *App) roomRSID(roomKey string) int64 {
	rk := bareJID(strings.TrimSpace(roomKey))
	if rk == "" {
		return 0
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.meta == nil {
		return 0
	}
	for i := range a.meta.Chatrooms {
		r := &a.meta.Chatrooms[i]
		if strings.EqualFold(bareJID(r.Key), rk) || strings.EqualFold(bareJID(r.NewKey), rk) {
			if r.IsRemoteServer {
				return r.RemoteServerID
			}
			return 0
		}
	}
	return 0
}

func (a *App) handleXMPPPinMessage(ev XMPPPinEvent) {
	fromBare := strings.ToLower(bareJID(ev.FromJID))
	if fromBare == "" {
		return
	}
	fromUID, _ := strconv.ParseInt(jidLocalPart(fromBare), 10, 64)
	pinVal := strings.TrimSpace(ev.PinMessage)

	a.mu.Lock()
	profDir := a.profileDir
	changed := false
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	var roomPinKeys []string
	if a.meta != nil {
		if ev.IsRoom {
			for i := range a.meta.Chatrooms {
				r := &a.meta.Chatrooms[i]
				if strings.EqualFold(bareJID(r.Key), fromBare) || strings.EqualFold(bareJID(r.NewKey), fromBare) {
					r.PinMessage = pinVal
					if r.Key != "" {
						a.meta.RoomsByKey[r.Key] = *r
						roomPinKeys = append(roomPinKeys, r.Key)
					}
					if r.NewKey != "" {
						a.meta.RoomsByKey[r.NewKey] = *r
						roomPinKeys = append(roomPinKeys, r.NewKey)
					}
					changed = true
				}
			}
		} else {
			for i := range a.meta.Contacts {
				c := &a.meta.Contacts[i]
				if strings.EqualFold(bareJID(c.UserKey), fromBare) || (fromUID > 0 && c.ServerUserID == fromUID) {
					c.PinMessage = pinVal
					if c.ServerUserID > 0 {
						a.meta.UsersByServerID[c.ServerUserID] = *c
					}
					if c.DisplayName != "" {
						a.meta.UsersByName[strings.ToLower(c.DisplayName)] = *c
					}
					changed = true
				}
			}
		}
		if changed {
			contactsCopy = append([]Contact{}, a.meta.Contacts...)
			roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
		}
	}
	a.mu.Unlock()
	if ev.SyncDate != "" && !ev.IsRoom {
		go upsertOMDBSetting(profDir, "PinMessageSyncDate", ev.SyncDate)
	}
	if ev.IsRoom {
		if len(roomPinKeys) == 0 {
			go updateOMDBPinMessage(profDir, 0, fromBare, pinVal)
		} else {
			for _, k := range roomPinKeys {
				go updateOMDBPinMessage(profDir, 0, k, pinVal)
			}
		}
	} else if fromUID > 0 {
		go updateOMDBPinMessage(profDir, fromUID, "", pinVal)
	}

	logFileRxLine("PINAPP room=%v from=%s changed=%v bodyLen=%d", ev.IsRoom, fromBare, changed, len(pinVal))
	if changed && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
}

// handleXMPPReadSync applies cmd=74 read-state replies and cmd=89 activity
// log entries, mirroring official UpdateReadMessages / ProcessActivityLogs:
// room entries and acks land in acknowledged_users, S/R ids clear is_unread.
func (a *App) handleXMPPReadSync(ev XMPPReadSyncEvent) {
	a.mu.RLock()
	profDir := a.profileDir
	username := a.auth.Username
	if username == "" {
		username = a.config.Username
	}
	uidNames := make(map[int64]string)
	if a.meta != nil {
		for uid, c := range a.meta.UsersByServerID {
			if name := strings.TrimSpace(c.DisplayName); name != "" {
				uidNames[uid] = name
			}
		}
	}
	a.mu.RUnlock()

	nameForUID := func(uid int64) string {
		if name, ok := uidNames[uid]; ok {
			return name
		}
		return fmt.Sprintf("%d", uid)
	}

	var dbOps []func()
	flushDBOps := func() {
		if len(dbOps) == 0 {
			return
		}
		ops := dbOps
		dbOps = nil
		go func() {
			for _, op := range ops {
				op()
			}
		}()
	}

	fieldAt := func(f []string, i int) string {
		if i < 0 || i >= len(f) {
			return ""
		}
		return strings.TrimSpace(f[i])
	}
	uidName := func(s string) string {
		if uid, err := strconv.ParseInt(s, 10, 64); err == nil && uid > 0 {
			return nameForUID(uid)
		}
		return s
	}
	applyRoom := func(entries []XMPPReadEntry) {
		type roomReaderUpdate struct{ table, msgID, readUsers string }
		type roomAckUpdate struct{ table, msgID, name string }
		var readerUpdates []roomReaderUpdate
		var ackUpdates []roomAckUpdate
		var receipts []map[string]any
		a.mu.Lock()
		for _, e := range entries {
			f := e.Fields
			if len(f) < 2 {
				continue
			}
			code := strings.ToUpper(fieldAt(f, 0))
			if code == "RE" {
				continue
			}
			msgID := fieldAt(f, 1)
			if msgID == "" {
				continue
			}
			if code == "R" {
				reader := fieldAt(f, 6)
				if reader == "" {
					reader = uidName(fieldAt(f, 3))
				}
				reader = strings.TrimSpace(reader)
				if reader == "" || strings.Contains(reader, "@") {
					continue
				}
				for i := range a.messages {
					if !strings.EqualFold(strings.TrimSpace(a.messages[i].MessageID), msgID) {
						continue
					}
					next := mergeReadUsersList(a.messages[i].ReadUsers, reader)
					if next == a.messages[i].ReadUsers {
						break
					}
					a.messages[i].ReadUsers = next
					tbl := fieldAt(f, 5)
					if tbl == "" {
						tbl = a.messages[i].Table
					}
					readerUpdates = append(readerUpdates, roomReaderUpdate{tbl, msgID, next})
					receipts = append(receipts, map[string]any{"messageId": msgID, "readUsers": next})
					break
				}
				continue
			}
			name := fieldAt(f, 6)
			if name == "" {
				name = uidName(fieldAt(f, 3))
			}
			ackUpdates = append(ackUpdates, roomAckUpdate{fieldAt(f, 5), msgID, name})
		}
		a.mu.Unlock()
		for _, u := range ackUpdates {
			u := u
			dbOps = append(dbOps, func() { updateOMLogAck(profDir, username, u.table, u.msgID, u.name) })
		}
		for _, u := range readerUpdates {
			u := u
			dbOps = append(dbOps, func() { updateOMLogReceipt(profDir, username, u.table, u.msgID, false, false, "", u.readUsers) })
		}
		if a.ctx != nil {
			for _, ev := range receipts {
				runtime.EventsEmit(a.ctx, "om:receipt", ev)
			}
		}
	}
	applyAck := func(entries []XMPPReadEntry) {
		for _, e := range entries {
			f := e.Fields
			if len(f) < 1 {
				continue
			}
			if msgID := fieldAt(f, 0); msgID != "" {
				tbl := fieldAt(f, 4)
				who := uidName(fieldAt(f, 2))
				dbOps = append(dbOps, func() { updateOMLogAck(profDir, username, tbl, msgID, who) })
			}
		}
	}
	saveReadDate := func() {
		nowUTC := time.Now().UTC().Format("2006-01-02 15:04:05")
		dbOps = append(dbOps, func() { upsertOMDBSetting(profDir, "ReadMessageUpdatedDate", nowUTC) })
	}

	if ev.Cmd == 89 {
		if ev.Chatroom {
			applyRoom(ev.Entries)
			flushDBOps()
			return
		}
		text2 := ""
		for _, e := range ev.Entries {
			f := e.Fields
			if len(f) < 2 {
				continue
			}
			code := fieldAt(f, 0)
			id := fieldAt(f, 1)
			switch code {
			case "DL":
				msgID := id
				dbOps = append(dbOps, func() { updateOMLogReceipt(profDir, username, "", msgID, true, false, "", "") })
				continue
			case "SR":
				msgID := id
				dbOps = append(dbOps, func() { deleteOMLogStarred(profDir, username, msgID) })
			case "GA":
				tbl, msgID, who := fieldAt(f, 5), id, uidName(fieldAt(f, 3))
				dbOps = append(dbOps, func() { updateOMLogAck(profDir, username, tbl, msgID, who) })
			case "A":
				tbl, msgID, who := fieldAt(f, 4), id, uidName(fieldAt(f, 3))
				dbOps = append(dbOps, func() { updateOMLogAck(profDir, username, tbl, msgID, who) })
			case "S", "R":
				msgID := id
				dbOps = append(dbOps, func() { updateOMLogRead(profDir, username, "", msgID) })
			default:
				logFileRxLine("READ89SKIP code=%s", code)
				continue
			}
			if id != "" {
				text2 = id
			}
		}
		if text2 == "" && ev.Matched && ev.LastSyncID != "" {
			parts := strings.Split(ev.LastSyncID, "|")
			if len(parts) > 1 {
				text2 = strings.TrimSpace(parts[1])
			}
		}
		if text2 != "" {
			syncID := text2
			dbOps = append(dbOps, func() { upsertOMDBSetting(profDir, "LastSyncActivityMessageID", syncID) })
		}
		saveReadDate()
		flushDBOps()
		return
	}

	// cmd=74
	if ev.Chatroom {
		applyRoom(ev.Entries)
		saveReadDate()
		flushDBOps()
		return
	}
	if ev.RMType == "GA" {
		for _, e := range ev.Entries {
			f := e.Fields
			if len(f) < 1 {
				continue
			}
			if msgID := fieldAt(f, 0); msgID != "" {
				tbl := fieldAt(f, 5)
				who := uidName(fieldAt(f, 2))
				dbOps = append(dbOps, func() { updateOMLogAck(profDir, username, tbl, msgID, who) })
			}
		}
		saveReadDate()
		flushDBOps()
		return
	}
	if ev.Matched {
		switch ev.RMType {
		case "A":
			applyAck(ev.Entries)
		default:
			for _, e := range ev.Entries {
				if len(e.Fields) > 0 {
					if id := fieldAt(e.Fields, 0); id != "" {
						msgID := id
						dbOps = append(dbOps, func() { updateOMLogRead(profDir, username, "", msgID) })
					}
				}
			}
		}
	}
	saveReadDate()
	flushDBOps()
}

// requestReadStateSync sends the cmd=74 S/R/A/GA sync requests, mirroring
// ChatLogHelper's post-log-load calls. Ids are computed from loaded messages.
func (a *App) requestReadStateSync(client *XMPPClient) {
	if client == nil {
		return
	}
	a.mu.RLock()
	profDir := a.profileDir
	msgs := append([]Message{}, a.messages...)
	selfName := strings.TrimSpace(a.status.SelfName)
	var selfUID int64
	peerUIDByConvo := make(map[string]int64)
	if a.meta != nil {
		if c, ok := a.meta.UsersByName[strings.ToLower(selfName)]; ok {
			selfUID = c.ServerUserID
		}
	}
	myUID, _ := strconv.ParseInt(jidLocalPart(bareJID(a.auth.MyJID)), 10, 64)
	if selfUID == 0 {
		selfUID = myUID
	}
	for _, m := range msgs {
		if m.IsChatroom || !strings.HasPrefix(m.ConvoKey, "dm:") {
			continue
		}
		if _, done := peerUIDByConvo[m.ConvoKey]; done {
			continue
		}
		if strings.HasPrefix(m.ConvoKey, "dm:uid:") {
			if uid, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(m.ConvoKey, "dm:uid:")), 10, 64); err == nil && uid > 0 {
				peerUIDByConvo[m.ConvoKey] = uid
				continue
			}
		}
		if a.meta != nil {
			peerName := strings.TrimSpace(strings.TrimPrefix(m.ConvoKey, "dm:"))
			if c, ok := a.meta.UsersByName[strings.ToLower(peerName)]; ok {
				peerUIDByConvo[m.ConvoKey] = c.ServerUserID
			}
		}
	}
	a.mu.RUnlock()

	lastOut := make(map[string]string)
	lastIn := make(map[string]string)
	ackByPeer := make(map[int64][]string)
	var roomIDs []string
	for _, m := range msgs {
		id := strings.TrimSpace(m.MessageID)
		if id == "" {
			continue
		}
		if m.IsChatroom {
			roomIDs = append(roomIDs, id)
			continue
		}
		if m.IsOutgoing {
			lastOut[m.ConvoKey] = id
			if uid := peerUIDByConvo[m.ConvoKey]; uid > 0 {
				ackByPeer[uid] = append(ackByPeer[uid], id)
			}
		} else {
			lastIn[m.ConvoKey] = id
		}
	}
	var lastOutID, lastInID string
	var outConvoKeys, inConvoKeys []string
	outSeen := make(map[string]bool, len(lastOut))
	inSeen := make(map[string]bool, len(lastIn))
	for _, m := range msgs {
		id := strings.TrimSpace(m.MessageID)
		if id == "" || m.IsChatroom {
			continue
		}
		if m.IsOutgoing {
			lastOutID = id
			if !outSeen[m.ConvoKey] {
				outSeen[m.ConvoKey] = true
				outConvoKeys = append(outConvoKeys, m.ConvoKey)
			}
		} else {
			lastInID = id
			if !inSeen[m.ConvoKey] {
				inSeen[m.ConvoKey] = true
				inConvoKeys = append(inConvoKeys, m.ConvoKey)
			}
		}
	}
	sIDs := make([]string, 0, len(outConvoKeys))
	for _, k := range outConvoKeys {
		sIDs = append(sIDs, lastOut[k])
	}
	rIDs := make([]string, 0, len(inConvoKeys))
	for _, k := range inConvoKeys {
		rIDs = append(rIDs, lastIn[k])
	}
	ackPeerUIDs := make([]int64, 0, len(ackByPeer))
	for uid := range ackByPeer {
		ackPeerUIDs = append(ackPeerUIDs, uid)
	}
	sort.Slice(ackPeerUIDs, func(i, j int) bool { return ackPeerUIDs[i] < ackPeerUIDs[j] })
	syncDate := getOMDBSetting(profDir, "ReadMessageUpdatedDate")
	if client.AboveVersion("1.5.0") {
		// cmd=89 activity-log sync replaces cmd=74 on newer servers.
		updated := syncDate
		if updated == "" {
			updated = time.Now().UTC().Format("2006-01-02 15:04:05")
		}
		lastOf := func(ids []string) string {
			if len(ids) == 0 {
				return ""
			}
			return ids[len(ids)-1]
		}
		_ = client.RequestActivityLog("S", lastOutID, 0, "", updated, syncDate)
		_ = client.RequestActivityLog("R", lastInID, 0, "", updated, syncDate)
		for _, uid := range ackPeerUIDs {
			_ = client.RequestActivityLog("A", lastOf(ackByPeer[uid]), uid, "", updated, syncDate)
		}
		if len(roomIDs) > 0 && selfUID > 0 {
			gk := ""
			for i := len(msgs) - 1; i >= 0; i-- {
				if msgs[i].IsChatroom {
					gk = bareJID(strings.TrimSpace(msgs[i].ChatKey))
					break
				}
			}
			_ = client.RequestActivityLog("GA", roomIDs[len(roomIDs)-1], selfUID, gk, updated, syncDate)
		}
		return
	}
	_ = client.RequestReadMessages("S", sIDs, 0, syncDate)
	_ = client.RequestReadMessages("R", rIDs, 0, syncDate)
	for _, uid := range ackPeerUIDs {
		_ = client.RequestReadMessages("A", ackByPeer[uid], uid, syncDate)
	}
	if len(roomIDs) > 0 && selfUID > 0 {
		gaMid := roomIDs[len(roomIDs)-1] + "|" + strconv.FormatInt(selfUID, 10) + "|" + strings.Join(roomIDs, ",")
		_ = client.RequestGroupAckLog(gaMid)
	}
}

type PinMessageRequest struct {
	TargetName  string `json:"targetName"`
	TargetKey   string `json:"targetKey"`
	MessageID   string `json:"messageId"`
	Message     string `json:"message"`
	DisplayName string `json:"displayName"`
	Date        string `json:"date"`
	UserID      int64  `json:"userId"`
	IsRoom      bool   `json:"isRoom"`
	Unpin       bool   `json:"unpin"`
}

func (a *App) PinMessage(req PinMessageRequest) (SendResult, error) {
	a.mu.RLock()
	myBare := bareJID(a.auth.MyJID)
	a.mu.RUnlock()
	toJID := a.resolveTargetJID(req.TargetName, req.TargetKey, req.IsRoom)
	if toJID == "" {
		return SendResult{OK: false, Detail: "Could not resolve chat JID"}, fmt.Errorf("unknown chat JID")
	}
	payload := ""
	if !req.Unpin {
		// Fall back to the stored message for sender id/date when the caller omitted them.
		var origMsg *Message
		a.mu.RLock()
		for i := len(a.messages) - 1; i >= 0; i-- {
			if strings.EqualFold(a.messages[i].MessageID, strings.TrimSpace(req.MessageID)) {
				cp := a.messages[i]
				origMsg = &cp
				break
			}
		}
		a.mu.RUnlock()
		uid := req.UserID
		if uid <= 0 && origMsg != nil {
			uid = origMsg.UserID
		}
		if uid <= 0 {
			uid, _ = strconv.ParseInt(jidLocalPart(myBare), 10, 64)
		}
		dt := strings.TrimSpace(req.Date)
		if dt == "" && origMsg != nil && origMsg.Date != "" && origMsg.Time != "" {
			dt = origMsg.Date + " " + origMsg.Time
		}
		// Official MessageDate renders in UTC (TaskActions.StandardDateFormat).
		if parsed, perr := time.ParseInLocation("2006-01-02 15:04:05", dt, time.Local); perr == nil {
			dt = parsed.UTC().Format("2006-01-02 15:04:05")
		} else if parsed, perr := time.Parse(time.RFC3339, dt); perr == nil {
			dt = parsed.UTC().Format("2006-01-02 15:04:05")
		}
		if dt == "" {
			dt = time.Now().UTC().Format("2006-01-02 15:04:05")
		}
		pinObj := struct {
			UserID      int64  `json:"UserID"`
			DisplayName string `json:"DisplayName"`
			MessageID   string `json:"MessageID"`
			Message     string `json:"Message"`
			Date        string `json:"MessageDate"`
		}{
			UserID:      uid,
			DisplayName: strings.TrimSpace(req.DisplayName),
			MessageID:   strings.TrimSpace(req.MessageID),
			Message:     escapeOMEnvelopeText(req.Message),
			Date:        dt,
		}
		raw, err := json.Marshal(pinObj)
		if err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		payload = string(raw)
	}
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.SendPinMessage(toJID, req.IsRoom, payload, a.roomRSID(toJID))
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	// Reflect immediately in local directory & UI
	a.handleXMPPPinMessage(XMPPPinEvent{
		FromJID:    toJID,
		PinMessage: payload,
		IsRoom:     req.IsRoom,
	})
	if req.Unpin {
		return SendResult{OK: true, Detail: "Message unpinned", Method: "xmpp"}, nil
	}
	return SendResult{OK: true, Detail: "Message pinned", Method: "xmpp"}, nil
}

func (a *App) handleXMPPRoomPresence(ev XMPPRoomPresenceEvent) {
	rk := bareJID(strings.TrimSpace(ev.RoomJID))
	nick := strings.TrimSpace(ev.Nick)
	if rk == "" || nick == "" {
		return
	}
	a.mu.Lock()
	if a.meta == nil {
		a.mu.Unlock()
		return
	}
	uid, resolvedNick := resolveRoomSender(a.meta, nick)
	if resolvedNick != "" {
		nick = resolvedNick
	}
	changed := false
	myUID, _ := strconv.ParseInt(jidLocalPart(bareJID(a.auth.MyJID)), 10, 64)
	profDir := a.profileDir
	var removedSelf *Chatroom
	var removedMemberID, removedMemberRoom int64
	var removedMemberKey string
	for i := range a.meta.Chatrooms {
		r := &a.meta.Chatrooms[i]
		if strings.EqualFold(bareJID(r.Key), rk) || strings.EqualFold(bareJID(r.NewKey), rk) {
			if ev.Available {
				found := false
				for j := range r.Members {
					if (uid > 0 && r.Members[j].ServerUserID == uid) || strings.EqualFold(r.Members[j].DisplayName, nick) {
						if !r.Members[j].IsActive {
							r.Members[j].IsActive = true
							changed = true
						}
						if r.Members[j].DisplayName == "" {
							r.Members[j].DisplayName = nick
							changed = true
						}
						if r.Members[j].ServerUserID == 0 && uid > 0 {
							r.Members[j].ServerUserID = uid
							changed = true
						}
						found = true
						break
					}
				}
				if !found {
					r.Members = append(r.Members, ChatroomMember{
						ServerUserID: uid,
						DisplayName:  nick,
						Role:         "M",
						IsActive:     true,
					})
					changed = true
				}
			} else if myUID > 0 && uid == myUID {
				cp := *r
				removedSelf = &cp
				a.meta.Chatrooms = append(a.meta.Chatrooms[:i], a.meta.Chatrooms[i+1:]...)
				if r.Key != "" {
					delete(a.meta.RoomsByKey, r.Key)
					delete(a.meta.RoomCanonicalKey, r.Key)
				}
				if r.NewKey != "" {
					delete(a.meta.RoomsByKey, r.NewKey)
					delete(a.meta.RoomCanonicalKey, r.NewKey)
				}
				changed = true
			} else {
				for j := range r.Members {
					if (uid > 0 && r.Members[j].ServerUserID == uid) || strings.EqualFold(r.Members[j].DisplayName, nick) {
						removedMemberID = r.Members[j].ServerUserID
						if removedMemberID == 0 {
							removedMemberID = uid
						}
						removedMemberRoom = r.ChatroomID
						removedMemberKey = r.Key
						r.Members = append(r.Members[:j], r.Members[j+1:]...)
						changed = true
						break
					}
				}
			}
			if changed && removedSelf == nil {
				if r.Key != "" {
					a.meta.RoomsByKey[r.Key] = *r
				}
				if r.NewKey != "" {
					a.meta.RoomsByKey[r.NewKey] = *r
				}
			}
			break
		}
	}
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	if changed {
		contactsCopy = append([]Contact{}, a.meta.Contacts...)
		roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
	}
	a.mu.Unlock()
	if removedSelf != nil {
		go deleteOMDBChatRoom(profDir, removedSelf.ChatroomID, removedSelf.Key)
		if removedSelf.PhotoKey != "" {
			deleteRoomPhotoFiles(profDir, removedSelf.PhotoKey)
		}
		logFileRxLine("ROOMREMOVE self room=%s photo=%s", rk, removedSelf.PhotoKey)
	} else if removedMemberID > 0 {
		go deleteOMDBChatRoomMember(profDir, removedMemberRoom, removedMemberKey, removedMemberID)
		logFileRxLine("ROOMREMOVE member room=%s uid=%d", rk, removedMemberID)
	}
	if changed && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
}

func (a *App) handleXMPPRoomInvite(ev XMPPRoomInviteEvent) {
	rk := bareJID(strings.TrimSpace(ev.RoomJID))
	if rk == "" {
		return
	}
	a.mu.Lock()
	profDir := a.profileDir
	var persistRoom *Chatroom
	// Re-invited to a previously left room: clear from LeftRooms so it becomes active again
	leftKey := "room:" + strings.ToLower(rk)
	if len(a.config.LeftRooms) > 0 {
		kept := make([]string, 0, len(a.config.LeftRooms))
		removedLeft := false
		for _, lr := range a.config.LeftRooms {
			if strings.EqualFold(lr, leftKey) || strings.EqualFold(lr, rk) {
				removedLeft = true
				continue
			}
			kept = append(kept, lr)
		}
		if removedLeft {
			a.config.LeftRooms = kept
			cfgCopy := a.config
			go func(c AppConfig, p string) { _ = saveConfigWithProfile(c, p) }(cfgCopy, profDir)
		}
	}
	if a.meta == nil {
		a.meta = newMetadataCache()
	}
	exists := false
	for i := range a.meta.Chatrooms {
		r := &a.meta.Chatrooms[i]
		if strings.EqualFold(bareJID(r.Key), rk) || strings.EqualFold(bareJID(r.NewKey), rk) {
			r.IsActive = true
			exists = true
			cp := *r
			persistRoom = &cp
			break
		}
	}
	if !exists {
		inviterName := jidLocalPart(ev.InviterJID)
		if uid, err := strconv.ParseInt(inviterName, 10, 64); err == nil && uid > 0 {
			if c, ok := a.meta.UsersByServerID[uid]; ok && c.DisplayName != "" {
				inviterName = c.DisplayName
			}
		}
		roomName := rk
		if inviterName != "" {
			roomName = "Group with " + inviterName
		}
		nr := Chatroom{
			Key:        rk,
			NewKey:     rk,
			Name:       roomName,
			AllowLeave: true,
			IsActive:   true,
		}
		a.meta.Chatrooms = append(a.meta.Chatrooms, nr)
		a.meta.RoomsByKey[rk] = nr
		a.meta.RoomCanonicalKey[rk] = rk
		cp := nr
		persistRoom = &cp
	}
	contactsCopy := append([]Contact{}, a.meta.Contacts...)
	roomsCopy := append([]Chatroom{}, a.meta.Chatrooms...)
	a.mu.Unlock()

	// Persist so an invited-but-empty group survives reloads (rooms load
	// only from OM.db3); for an existing room this just reactivates the row.
	if persistRoom != nil {
		_ = insertOMDBChatRoom(profDir, *persistRoom)
	}

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
}

// handleRoomConfig applies a muc#owner roomconfig IQ relayed by the server,
// mirroring official ChatRoom.CreateChatRoom: name, members and the
// leaveroom/adminonlychat flags upsert into OM.db3. pkey/pinmsg only apply
// when the attr is present (official wipes photo_key when absent; cmd44/cmd114
// stay our photo-key source, so absence keeps the stored key).
func (a *App) handleRoomConfig(ev XMPPRoomConfigEvent) {
	roomBare := bareJID(strings.TrimSpace(ev.RoomBare))
	if roomBare == "" {
		return
	}
	a.mu.Lock()
	profDir := a.profileDir
	client := a.xmpp
	if a.meta == nil {
		a.meta = newMetadataCache()
	}
	byBare := make(map[string]Contact, len(a.meta.Contacts))
	for _, ct := range a.meta.Contacts {
		if b := bareJID(ct.UserKey); b != "" {
			byBare[strings.ToLower(b)] = ct
		}
	}
	idx := -1
	for i := range a.meta.Chatrooms {
		r := &a.meta.Chatrooms[i]
		if strings.EqualFold(bareJID(r.Key), roomBare) || strings.EqualFold(bareJID(r.NewKey), roomBare) {
			idx = i
			break
		}
	}
	var existingMembers []ChatroomMember
	if idx >= 0 {
		existingMembers = a.meta.Chatrooms[idx].Members
	}
	nameByID := make(map[int64]string, len(existingMembers))
	for _, m := range existingMembers {
		nameByID[m.ServerUserID] = m.DisplayName
	}
	buildMembers := func(jids []string, role string, displays map[string]string) []ChatroomMember {
		var out []ChatroomMember
		seen := make(map[int64]bool)
		for _, j := range jids {
			b := bareJID(strings.TrimSpace(j))
			if b == "" {
				continue
			}
			var uid int64
			name := ""
			if ct, ok := byBare[strings.ToLower(b)]; ok {
				uid = ct.ServerUserID
				name = ct.DisplayName
			}
			if uid <= 0 {
				if n, err := strconv.ParseInt(jidLocalPart(b), 10, 64); err == nil {
					uid = n
				}
			}
			if uid <= 0 || seen[uid] {
				continue
			}
			seen[uid] = true
			if name == "" && displays != nil {
				name = displays[b]
			}
			if name == "" {
				name = nameByID[uid]
			}
			if name == "" {
				name = jidLocalPart(b)
			}
			out = append(out, ChatroomMember{ServerUserID: uid, DisplayName: name, Role: role, IsActive: true})
		}
		return out
	}
	var newMembers []ChatroomMember
	newMembers = append(newMembers, buildMembers(ev.Owners, "O", ev.OwnersDisplay)...)
	newMembers = append(newMembers, buildMembers(ev.Admins, "A", ev.AdminsDisplay)...)
	added := make(map[int64]bool, len(newMembers))
	for _, m := range newMembers {
		added[m.ServerUserID] = true
	}
	for _, m := range buildMembers(ev.Members, "M", ev.MembersDisplay) {
		if !added[m.ServerUserID] {
			newMembers = append(newMembers, m)
			added[m.ServerUserID] = true
		}
	}

	photoChanged := false
	var roomCopy Chatroom
	if idx >= 0 {
		r := &a.meta.Chatrooms[idx]
		if strings.TrimSpace(ev.Name) != "" {
			r.Name = strings.TrimSpace(ev.Name)
		}
		r.AllowLeave = ev.LeaveRoom
		r.AdminOnly = ev.AdminOnly
		if ev.DT != "" {
			r.UpdatedDate = ev.DT
		}
		r.Notification = ev.Notify == nil || *ev.Notify
		r.IsRemoteServer = ev.RemoteServer
		r.RemoteServerID = ev.RemoteServerID
		if ev.PinMessage != nil {
			r.PinMessage = strings.TrimSpace(*ev.PinMessage)
		}
		if ev.PhotoKey != nil {
			pk := strings.TrimSpace(*ev.PhotoKey)
			if pk != r.PhotoKey {
				photoChanged = true
			}
			r.PhotoKey = pk
			if pk == "" {
				r.AvatarURL = ""
			} else {
				r.AvatarURL = loadRoomAvatarDataURL(profDir, pk)
			}
		}
		if len(newMembers) > 0 {
			r.Members = newMembers
		}
		r.IsActive = true
		roomCopy = *r
	} else {
		roomCopy = Chatroom{
			Key:            roomBare,
			NewKey:         roomBare,
			Name:           strings.TrimSpace(ev.Name),
			AllowLeave:     ev.LeaveRoom,
			AdminOnly:      ev.AdminOnly,
			Notification:   ev.Notify == nil || *ev.Notify,
			UpdatedDate:    ev.DT,
			IsRemoteServer: ev.RemoteServer,
			RemoteServerID: ev.RemoteServerID,
			IsActive:       true,
			Members:        newMembers,
		}
		if roomCopy.Name == "" {
			roomCopy.Name = jidLocalPart(roomBare)
		}
		if roomCopy.Name == "" {
			roomCopy.Name = roomBare
		}
		if ev.PinMessage != nil {
			roomCopy.PinMessage = strings.TrimSpace(*ev.PinMessage)
		}
		if ev.PhotoKey != nil {
			roomCopy.PhotoKey = strings.TrimSpace(*ev.PhotoKey)
		}
		if roomCopy.PhotoKey != "" {
			roomCopy.AvatarURL = loadRoomAvatarDataURL(profDir, roomCopy.PhotoKey)
			photoChanged = true
		}
		if roomCopy.Members == nil {
			roomCopy.Members = []ChatroomMember{}
		}
		a.meta.Chatrooms = append(a.meta.Chatrooms, roomCopy)
	}
	if roomCopy.Key != "" {
		a.meta.RoomsByKey[roomCopy.Key] = roomCopy
		a.meta.RoomCanonicalKey[roomCopy.Key] = roomCopy.Key
	}
	if roomCopy.NewKey != "" {
		a.meta.RoomsByKey[roomCopy.NewKey] = roomCopy
		a.meta.RoomCanonicalKey[roomCopy.NewKey] = roomCopy.Key
	}
	contactsCopy := append([]Contact{}, a.meta.Contacts...)
	roomsCopy := append([]Chatroom{}, a.meta.Chatrooms...)
	a.mu.Unlock()

	id := insertOMDBChatRoom(profDir, roomCopy)
	updateOMDBChatRoomAdminOnly(profDir, roomBare, roomCopy.AdminOnly)
	updateOMDBChatRoomLeaveRoom(profDir, roomBare, roomCopy.AllowLeave)
	updateOMDBChatRoomMeta(profDir, roomBare, roomCopy.Notification, roomCopy.UpdatedDate, roomCopy.IsRemoteServer, roomCopy.RemoteServerID)
	if ev.PinMessage != nil {
		updateOMDBPinMessage(profDir, 0, roomBare, roomCopy.PinMessage)
	}
	if ev.PhotoKey != nil {
		updateOMDBChatRoomPhotoKey(profDir, roomBare, roomCopy.PhotoKey)
	}
	if id > 0 {
		a.mu.Lock()
		for i := range a.meta.Chatrooms {
			r := &a.meta.Chatrooms[i]
			if strings.EqualFold(bareJID(r.Key), roomBare) || strings.EqualFold(bareJID(r.NewKey), roomBare) {
				r.ChatroomID = id
				if r.Key != "" {
					a.meta.RoomsByKey[r.Key] = *r
				}
				if r.NewKey != "" {
					a.meta.RoomsByKey[r.NewKey] = *r
				}
				break
			}
		}
		roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
		a.mu.Unlock()
	}
	if photoChanged && roomCopy.PhotoKey != "" && client != nil {
		rsid := int64(0)
		if roomCopy.IsRemoteServer {
			rsid = roomCopy.RemoteServerID
		}
		_ = client.RequestDownloadRoomProfiles([]RoomPhotoDownload{{RoomBare: roomBare, RSID: rsid}})
	}
	logFileRxLine("ROOMCONFIG room=%s leave=%v adminOnly=%v members=%d photoChanged=%v", roomBare, roomCopy.AllowLeave, roomCopy.AdminOnly, len(roomCopy.Members), photoChanged)
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
}

type CreateGroupRequest struct {
	Name      string  `json:"name"`
	MemberIDs []int64 `json:"memberIds"`
}

type CreateGroupResult struct {
	OK       bool   `json:"ok"`
	RoomKey  string `json:"roomKey"`
	ConvoKey string `json:"convoKey"`
	Name     string `json:"name"`
	Detail   string `json:"detail"`
}

func (a *App) CreateGroupChat(req CreateGroupRequest) (CreateGroupResult, error) {
	if len(req.MemberIDs) == 0 {
		return CreateGroupResult{OK: false, Detail: "Select at least one person"}, fmt.Errorf("no members selected")
	}
	a.mu.RLock()
	profDir := a.profileDir
	myBare := bareJID(a.auth.MyJID)
	myUIDStr := jidLocalPart(myBare)
	domain := jidDomain(myBare)
	if domain == "" {
		domain = "a"
	}
	selfName := strings.TrimSpace(a.status.SelfName)
	if selfName == "" {
		selfName = strings.TrimSpace(a.auth.DisplayName)
	}
	var members []ChatroomMember
	var memberIDStrs []string
	var targets []GroupInviteTarget
	var nameParts []string
	seen := make(map[int64]bool)
	if myUID, err := strconv.ParseInt(myUIDStr, 10, 64); err == nil && myUID > 0 {
		seen[myUID] = true
		memberIDStrs = append(memberIDStrs, myUIDStr)
		members = append(members, ChatroomMember{
			ServerUserID: myUID,
			DisplayName:  selfName,
			Role:         "O",
			IsActive:     true,
		})
	}
	for _, uid := range req.MemberIDs {
		if uid <= 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		uidStr := strconv.FormatInt(uid, 10)
		memberIDStrs = append(memberIDStrs, uidStr)
		uKey := fmt.Sprintf("%d@%s", uid, domain)
		dName := uidStr
		if a.meta != nil {
			if c, ok := a.meta.UsersByServerID[uid]; ok {
				if uk := bareJID(strings.TrimSpace(c.UserKey)); uk != "" {
					uKey = uk
				}
				if c.DisplayName != "" {
					dName = c.DisplayName
				}
			}
		}
		members = append(members, ChatroomMember{
			ServerUserID: uid,
			DisplayName:  dName,
			Role:         "M",
			IsActive:     true,
		})
		targets = append(targets, GroupInviteTarget{
			JID:         uKey,
			DisplayName: dName,
		})
		nameParts = append(nameParts, dName)
	}
	a.mu.RUnlock()

	if len(targets) == 0 {
		return CreateGroupResult{OK: false, Detail: "Select at least one other person"}, fmt.Errorf("no other members selected")
	}

	// outpost-server rooms use the server JID domain: conference.<cfg.Domain>
	// (e.g. a_...@conference.a), not the TCP host/IP typed on the login screen.
	roomKey := fmt.Sprintf("%s_%s@conference.%s", domain, time.Now().Format("20060102150405"), domain)
	roomName := strings.TrimSpace(req.Name)
	if roomName == "" {
		if len(nameParts) <= 3 {
			roomName = strings.Join(nameParts, ", ")
		} else {
			roomName = fmt.Sprintf("%s +%d", strings.Join(nameParts[:3], ", "), len(nameParts)-3)
		}
	}

	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.CreateGroupChat(roomKey, roomName, myUIDStr, memberIDStrs, targets)
	}); err != nil {
		return CreateGroupResult{OK: false, Detail: err.Error()}, err
	}

	nr := Chatroom{
		Key:        roomKey,
		NewKey:     roomKey,
		Name:       roomName,
		AllowLeave: true,
		IsActive:   true,
		Members:    members,
	}
	// Persist like an official-created room, otherwise the empty group
	// vanishes on the next reload from OM.db3 (rooms load only from there).
	nr.ChatroomID = insertOMDBChatRoom(profDir, nr)

	a.mu.Lock()
	if a.meta == nil {
		a.meta = newMetadataCache()
	}
	replaced := false
	for i := range a.meta.Chatrooms {
		r := &a.meta.Chatrooms[i]
		if strings.EqualFold(bareJID(r.Key), roomKey) || strings.EqualFold(bareJID(r.NewKey), roomKey) {
			r.Name = roomName
			r.IsActive = true
			r.Members = members
			if nr.ChatroomID > 0 {
				r.ChatroomID = nr.ChatroomID
			}
			nr = *r
			replaced = true
			break
		}
	}
	if !replaced {
		a.meta.Chatrooms = append([]Chatroom{nr}, a.meta.Chatrooms...)
	}
	a.meta.RoomsByKey[roomKey] = nr
	a.meta.RoomCanonicalKey[roomKey] = roomKey
	contactsCopy := append([]Contact{}, a.meta.Contacts...)
	roomsCopy := append([]Chatroom{}, a.meta.Chatrooms...)
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
	return CreateGroupResult{
		OK:       true,
		RoomKey:  roomKey,
		ConvoKey: "room:" + roomKey,
		Name:     roomName,
		Detail:   "Group chat created",
	}, nil
}

type InviteGroupRequest struct {
	RoomKey   string  `json:"roomKey"`
	MemberIDs []int64 `json:"memberIds"`
}

func (a *App) InviteToGroupChat(req InviteGroupRequest) (SendResult, error) {
	rk := a.resolveTargetJID("", req.RoomKey, true)
	if rk == "" {
		return SendResult{OK: false, Detail: "Invalid group chat key"}, fmt.Errorf("invalid room key")
	}
	if len(req.MemberIDs) == 0 {
		return SendResult{OK: false, Detail: "Select at least one person"}, fmt.Errorf("no members selected")
	}
	a.mu.RLock()
	domain := jidDomain(a.auth.MyJID)
	if domain == "" {
		domain = "a"
	}
	var idStrs []string
	var targets []GroupInviteTarget
	var addedMembers []ChatroomMember
	for _, uid := range req.MemberIDs {
		if uid <= 0 {
			continue
		}
		uidStr := strconv.FormatInt(uid, 10)
		idStrs = append(idStrs, uidStr)
		uKey := fmt.Sprintf("%d@%s", uid, domain)
		dName := uidStr
		if a.meta != nil {
			if c, ok := a.meta.UsersByServerID[uid]; ok {
				if uk := bareJID(strings.TrimSpace(c.UserKey)); uk != "" {
					uKey = uk
				}
				if c.DisplayName != "" {
					dName = c.DisplayName
				}
			}
		}
		targets = append(targets, GroupInviteTarget{JID: uKey, DisplayName: dName})
		addedMembers = append(addedMembers, ChatroomMember{
			ServerUserID: uid,
			DisplayName:  dName,
			Role:         "M",
			IsActive:     true,
		})
	}
	a.mu.RUnlock()
	if len(targets) == 0 {
		return SendResult{OK: false, Detail: "No valid contacts selected"}, fmt.Errorf("no valid targets")
	}
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.InviteGroupChatMembers(rk, idStrs, targets)
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}

	a.mu.Lock()
	profDir := a.profileDir
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	var persistedMembers []ChatroomMember
	var roomNameForForm string
	var ownersForm, adminsForm, membersForm []string
	adminOnlyForForm := false
	allowLeaveForForm := true
	if a.meta != nil {
		for i := range a.meta.Chatrooms {
			r := &a.meta.Chatrooms[i]
			if strings.EqualFold(bareJID(r.Key), rk) || strings.EqualFold(bareJID(r.NewKey), rk) {
				existing := make(map[int64]bool, len(r.Members))
				for _, m := range r.Members {
					existing[m.ServerUserID] = true
				}
				for _, am := range addedMembers {
					if !existing[am.ServerUserID] {
						r.Members = append(r.Members, am)
						existing[am.ServerUserID] = true
					}
				}
				roomNameForForm = r.Name
				adminOnlyForForm = r.AdminOnly
				allowLeaveForForm = r.AllowLeave
				persistedMembers = append([]ChatroomMember(nil), r.Members...)
				for _, m := range r.Members {
					jid := fmt.Sprintf("%d@%s", m.ServerUserID, domain)
					if c, ok := a.meta.UsersByServerID[m.ServerUserID]; ok && bareJID(c.UserKey) != "" {
						jid = bareJID(c.UserKey)
					}
					switch strings.ToUpper(m.Role) {
					case "O":
						ownersForm = append(ownersForm, jid)
					case "A":
						adminsForm = append(adminsForm, jid)
					default:
						membersForm = append(membersForm, jid)
					}
				}
				if r.Key != "" {
					a.meta.RoomsByKey[r.Key] = *r
				}
				if r.NewKey != "" {
					a.meta.RoomsByKey[r.NewKey] = *r
				}
				break
			}
		}
		contactsCopy = append([]Contact{}, a.meta.Contacts...)
		roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
	}
	a.mu.Unlock()

	if len(persistedMembers) > 0 {
		replaceOMDBChatRoomMembers(profDir, rk, persistedMembers)
	}

	if len(ownersForm) > 0 || len(membersForm) > 0 {
		_ = a.withXMPPRetry(6*time.Second, func(client *XMPPClient) error {
			return client.SendChatRoomForm(rk, roomNameForForm, ownersForm, adminsForm, membersForm, adminOnlyForForm, allowLeaveForForm)
		})
	}

	if a.ctx != nil && len(roomsCopy) > 0 {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
	return SendResult{OK: true, Detail: fmt.Sprintf("Invited %d member(s)", len(targets)), Method: "xmpp"}, nil
}

func (a *App) RenameGroupChat(roomKey, newName string) (SendResult, error) {
	rk := a.resolveTargetJID("", roomKey, true)
	cleanName := strings.TrimSpace(newName)
	if rk == "" {
		return SendResult{OK: false, Detail: "Invalid group chat key"}, fmt.Errorf("invalid room key")
	}
	if cleanName == "" {
		return SendResult{OK: false, Detail: "Group name cannot be empty"}, fmt.Errorf("empty group name")
	}
	a.mu.Lock()
	profDir := a.profileDir
	domain := jidDomain(a.auth.MyJID)
	if domain == "" {
		domain = "a"
	}
	myBare := bareJID(a.auth.MyJID)
	var owners, admins, members []string
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	adminOnlyForForm := false
	allowLeaveForForm := true
	found := false
	if a.meta != nil {
		for i := range a.meta.Chatrooms {
			r := &a.meta.Chatrooms[i]
			if strings.EqualFold(bareJID(r.Key), rk) || strings.EqualFold(bareJID(r.NewKey), rk) {
				r.Name = cleanName
				adminOnlyForForm = r.AdminOnly
				allowLeaveForForm = r.AllowLeave
				found = true
				for _, m := range r.Members {
					jid := fmt.Sprintf("%d@%s", m.ServerUserID, domain)
					if c, ok := a.meta.UsersByServerID[m.ServerUserID]; ok && bareJID(c.UserKey) != "" {
						jid = bareJID(c.UserKey)
					}
					switch strings.ToUpper(m.Role) {
					case "O":
						owners = append(owners, jid)
					case "A":
						admins = append(admins, jid)
					default:
						members = append(members, jid)
					}
				}
				if r.Key != "" {
					a.meta.RoomsByKey[r.Key] = *r
				}
				if r.NewKey != "" {
					a.meta.RoomsByKey[r.NewKey] = *r
				}
				break
			}
		}
		if !found {
			nr := Chatroom{Key: rk, NewKey: rk, Name: cleanName, AllowLeave: true, IsActive: true}
			a.meta.Chatrooms = append(a.meta.Chatrooms, nr)
			a.meta.RoomsByKey[rk] = nr
			a.meta.RoomCanonicalKey[rk] = rk
		}
		contactsCopy = append([]Contact{}, a.meta.Contacts...)
		roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
	}
	a.mu.Unlock()
	if len(owners) == 0 && myBare != "" {
		owners = []string{myBare}
	}
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.SendChatRoomForm(rk, cleanName, owners, admins, members, adminOnlyForForm, allowLeaveForForm)
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	updateOMDBChatRoomName(profDir, rk, cleanName)
	if a.ctx != nil && len(roomsCopy) > 0 {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
	return SendResult{OK: true, Detail: "Group renamed to " + cleanName, Method: "xmpp"}, nil
}

func (a *App) RemoveGroupChatMember(roomKey string, serverUserID int64, displayName string) (SendResult, error) {
	rk := a.resolveTargetJID("", roomKey, true)
	if rk == "" {
		return SendResult{OK: false, Detail: "Invalid group chat key"}, fmt.Errorf("invalid room key")
	}
	nick := strings.TrimSpace(displayName)
	if nick == "" && serverUserID > 0 {
		a.mu.RLock()
		if a.meta != nil {
			if c, ok := a.meta.UsersByServerID[serverUserID]; ok {
				nick = c.DisplayName
			}
		}
		a.mu.RUnlock()
	}
	if nick == "" {
		return SendResult{OK: false, Detail: "Missing member name"}, fmt.Errorf("missing member name")
	}
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.RemoveGroupChatMember(rk, nick)
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	a.mu.Lock()
	profDir := a.profileDir
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	var removedUID int64
	var removedRoomID int64
	var remainingMembers []ChatroomMember
	matchedRoom := false
	if a.meta != nil {
		for i := range a.meta.Chatrooms {
			r := &a.meta.Chatrooms[i]
			if strings.EqualFold(bareJID(r.Key), rk) || strings.EqualFold(bareJID(r.NewKey), rk) {
				matchedRoom = true
				removedRoomID = r.ChatroomID
				filtered := r.Members[:0]
				for _, m := range r.Members {
					if (serverUserID > 0 && m.ServerUserID == serverUserID) || strings.EqualFold(m.DisplayName, nick) {
						if removedUID == 0 && m.ServerUserID > 0 {
							removedUID = m.ServerUserID
						}
						continue
					}
					filtered = append(filtered, m)
				}
				r.Members = filtered
				remainingMembers = append([]ChatroomMember(nil), filtered...)
				if r.Key != "" {
					a.meta.RoomsByKey[r.Key] = *r
				}
				if r.NewKey != "" {
					a.meta.RoomsByKey[r.NewKey] = *r
				}
				break
			}
		}
		contactsCopy = append([]Contact{}, a.meta.Contacts...)
		roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
	}
	a.mu.Unlock()
	if removedUID > 0 {
		deleteOMDBChatRoomMember(profDir, removedRoomID, rk, removedUID)
	} else if serverUserID > 0 {
		deleteOMDBChatRoomMember(profDir, removedRoomID, rk, serverUserID)
	} else if matchedRoom {
		replaceOMDBChatRoomMembers(profDir, rk, remainingMembers)
	}
	if a.ctx != nil && len(roomsCopy) > 0 {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
	return SendResult{OK: true, Detail: "Removed " + nick, Method: "xmpp"}, nil
}

func (a *App) LeaveGroupChat(roomKey string) (SendResult, error) {
	rk := a.resolveTargetJID("", roomKey, true)
	if rk == "" {
		return SendResult{OK: false, Detail: "Invalid group chat key"}, fmt.Errorf("invalid room key")
	}
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.LeaveGroupChat(rk)
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	a.mu.Lock()
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	var leftRoom *Chatroom
	profDir := a.profileDir
	if a.meta != nil {
		for i := range a.meta.Chatrooms {
			r := &a.meta.Chatrooms[i]
			if strings.EqualFold(bareJID(r.Key), rk) || strings.EqualFold(bareJID(r.NewKey), rk) {
				cp := *r
				leftRoom = &cp
				r.IsActive = false
				if r.Key != "" {
					a.meta.RoomsByKey[r.Key] = *r
				}
				if r.NewKey != "" {
					a.meta.RoomsByKey[r.NewKey] = *r
				}
			}
		}
		contactsCopy = append([]Contact{}, a.meta.Contacts...)
		roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
	}
	// Persist left room in config so it stays removed across restarts until re-invited
	leftKey := "room:" + strings.ToLower(rk)
	alreadyLeft := false
	for _, lr := range a.config.LeftRooms {
		if strings.EqualFold(lr, leftKey) || strings.EqualFold(lr, rk) {
			alreadyLeft = true
			break
		}
	}
	if !alreadyLeft {
		a.config.LeftRooms = append(a.config.LeftRooms, leftKey)
	}
	cfgCopy := a.config
	a.mu.Unlock()
	_ = saveConfigWithProfile(cfgCopy, profDir)
	if leftRoom != nil {
		go deleteOMDBChatRoom(profDir, leftRoom.ChatroomID, rk)
		if leftRoom.PhotoKey != "" {
			deleteRoomPhotoFiles(profDir, leftRoom.PhotoKey)
		}
	}
	if a.ctx != nil && len(roomsCopy) > 0 {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
	return SendResult{OK: true, Detail: "Left group chat", Method: "xmpp"}, nil
}

func (a *App) DeleteGroupChat(roomKey string) (SendResult, error) {
	rk := a.resolveTargetJID("", roomKey, true)
	if rk == "" {
		rk = bareJID(strings.TrimSpace(roomKey))
	}
	if rk == "" {
		return SendResult{OK: false, Detail: "Invalid group chat key"}, fmt.Errorf("invalid room key")
	}
	// Best-effort server delete/destroy (succeeds for owners; non-owners still leave + clear local history)
	_ = a.withXMPPRetry(8*time.Second, func(client *XMPPClient) error {
		return client.DeleteGroupChat(rk, a.roomRSID(rk))
	})

	a.mu.Lock()
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	var deletedRoom *Chatroom
	if a.meta != nil {
		filtered := a.meta.Chatrooms[:0]
		for _, r := range a.meta.Chatrooms {
			if strings.EqualFold(bareJID(r.Key), rk) || strings.EqualFold(bareJID(r.NewKey), rk) {
				cp := r
				deletedRoom = &cp
				delete(a.meta.RoomsByKey, r.Key)
				delete(a.meta.RoomsByKey, r.NewKey)
				continue
			}
			filtered = append(filtered, r)
		}
		a.meta.Chatrooms = filtered
		contactsCopy = append([]Contact{}, a.meta.Contacts...)
		roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
	}
	// Purge in-memory messages for this room
	if len(a.messages) > 0 {
		kept := a.messages[:0]
		for _, m := range a.messages {
			if m.IsChatroom && strings.EqualFold(bareJID(m.ChatKey), rk) {
				continue
			}
			kept = append(kept, m)
		}
		a.messages = kept
	}
	leftKey := "room:" + strings.ToLower(rk)
	alreadyLeft := false
	for _, lr := range a.config.LeftRooms {
		if strings.EqualFold(lr, leftKey) || strings.EqualFold(lr, rk) {
			alreadyLeft = true
			break
		}
	}
	if !alreadyLeft {
		a.config.LeftRooms = append(a.config.LeftRooms, leftKey)
	}
	filterKey := func(list []string) []string {
		out := make([]string, 0, len(list))
		for _, k := range list {
			if strings.EqualFold(k, leftKey) || strings.EqualFold(k, rk) {
				continue
			}
			out = append(out, k)
		}
		return out
	}
	a.config.RecentConvos = filterKey(a.config.RecentConvos)
	a.config.PinnedConvos = filterKey(a.config.PinnedConvos)
	a.config.StarredKeys = filterKey(a.config.StarredKeys)
	a.config.MutedConvos = filterKey(a.config.MutedConvos)
	profileDir := a.profileDir
	username := a.config.Username
	cfgCopy := a.config
	a.mu.Unlock()

	deleteOMLogRoomMessages(profileDir, username, rk)
	if deletedRoom != nil {
		deleteOMDBChatRoom(profileDir, deletedRoom.ChatroomID, rk)
		if deletedRoom.PhotoKey != "" {
			deleteRoomPhotoFiles(profileDir, deletedRoom.PhotoKey)
		}
	}
	_ = saveConfigWithProfile(cfgCopy, profileDir)
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
	return SendResult{OK: true, Detail: "Group chat deleted", Method: "xmpp"}, nil
}

type pmsgChange struct {
	uid  int64
	pmsg string
}

func (a *App) handleXMPPPresenceSnapshot(events []XMPPPresenceEvent) {
	byBare := make(map[string]XMPPPresenceEvent, len(events))
	byUID := make(map[int64]XMPPPresenceEvent, len(events))
	for _, ev := range events {
		b := strings.ToLower(bareJID(ev.FromJID))
		if b == "" {
			continue
		}
		byBare[b] = ev
		if uid, err := strconv.ParseInt(jidLocalPart(b), 10, 64); err == nil && uid > 0 {
			byUID[uid] = ev
		}
	}

	a.mu.Lock()
	if a.livePresenceByUID == nil {
		a.livePresenceByUID = make(map[int64]XMPPPresenceEvent)
	}
	if a.livePresenceByBare == nil {
		a.livePresenceByBare = make(map[string]XMPPPresenceEvent)
	}
	for b, ev := range byBare {
		a.livePresenceByBare[b] = ev
	}
	for uid, ev := range byUID {
		a.livePresenceByUID[uid] = ev
	}
	var missingUIDs []int64
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	var pmsgChanges []pmsgChange
	profDir := a.profileDir
	selfStatusChanged := false
	myBare := strings.ToLower(bareJID(a.auth.MyJID))
	if ev, ok := byBare[myBare]; ok && myBare != "" {
		if ev.Status != "" && a.status.MyStatus != ev.Status {
			a.status.MyStatus = ev.Status
			selfStatusChanged = true
		}
		if ev.StatusText != "" && a.status.PersonalMessage != ev.StatusText {
			a.status.PersonalMessage = ev.StatusText
			selfStatusChanged = true
		}
	}
	if a.meta != nil {
		for i := range a.meta.Contacts {
			c := &a.meta.Contacts[i]
			cBare := strings.ToLower(bareJID(c.UserKey))
			ev, matched := byBare[cBare]
			if !matched && c.ServerUserID > 0 {
				ev, matched = byUID[c.ServerUserID]
			}
			if matched {
				c.Status = ev.Status
				if ev.StatusText != "" && c.PersonalMessage != ev.StatusText {
					c.PersonalMessage = ev.StatusText
					if c.ServerUserID > 0 {
						pmsgChanges = append(pmsgChanges, pmsgChange{uid: c.ServerUserID, pmsg: ev.StatusText})
					}
				}
				if pk := strings.TrimSpace(ev.PhotoKey); pk != "" {
					if c.ServerUserID > 0 {
						a.meta.PhotoKeysByServerID[c.ServerUserID] = pk
					}
					if c.PhotoKey != pk || c.AvatarURL == "" {
						c.PhotoKey = pk
						if av := loadAvatarDataURL(pk, c.ServerUserID); av != "" {
							c.AvatarURL = av
						} else if c.ServerUserID > 0 {
							missingUIDs = append(missingUIDs, c.ServerUserID)
						}
					}
				}
				if c.ServerUserID > 0 {
					a.meta.UsersByServerID[c.ServerUserID] = *c
				}
				if c.DisplayName != "" {
					a.meta.UsersByName[strings.ToLower(c.DisplayName)] = *c
				}
			}
		}
		for uid, ev := range byUID {
			if pk := strings.TrimSpace(ev.PhotoKey); pk != "" {
				a.meta.PhotoKeysByServerID[uid] = pk
				if !profilePhotoFileExists(pk) {
					missingUIDs = append(missingUIDs, uid)
				}
			}
		}
		contactsCopy = append([]Contact{}, a.meta.Contacts...)
		roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
	}
	statusCopy := a.status
	a.mu.Unlock()

	for _, ch := range pmsgChanges {
		go updateOMDBUserPersonalMessage(profDir, ch.uid, ch.pmsg)
	}

	if a.ctx != nil {
		if len(contactsCopy) > 0 {
			runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
				"contacts":  contactsCopy,
				"chatrooms": roomsCopy,
			})
		}
		if selfStatusChanged {
			runtime.EventsEmit(a.ctx, "om:status", statusCopy)
		}
	}
	if len(missingUIDs) > 0 {
		a.queueProfilePhotoDownload(missingUIDs...)
	}
}

func (a *App) handleXMPPPresence(ev XMPPPresenceEvent) {
	a.mu.Lock()
	changed := false
	var downloadUID int64
	var pmsgChanges []pmsgChange
	profDir := a.profileDir
	evBare := bareJID(ev.FromJID)
	evUID, _ := strconv.ParseInt(jidLocalPart(evBare), 10, 64)
	pk := strings.TrimSpace(ev.PhotoKey)
	if a.livePresenceByUID == nil {
		a.livePresenceByUID = make(map[int64]XMPPPresenceEvent)
	}
	if a.livePresenceByBare == nil {
		a.livePresenceByBare = make(map[string]XMPPPresenceEvent)
	}
	if evBare != "" {
		a.livePresenceByBare[strings.ToLower(evBare)] = ev
	}
	if evUID > 0 {
		a.livePresenceByUID[evUID] = ev
	}
	if a.meta != nil {
		matched := false
		for i := range a.meta.Contacts {
			c := &a.meta.Contacts[i]
			if strings.EqualFold(bareJID(c.UserKey), evBare) ||
				(evUID > 0 && c.ServerUserID == evUID) ||
				fmt.Sprintf("%d@a", c.ServerUserID) == strings.ToLower(evBare) {
				matched = true
				c.Status = ev.Status
				if ev.StatusText != "" || (pk == "" && !strings.EqualFold(ev.Status, "Offline")) {
					if c.PersonalMessage != ev.StatusText {
						uid := c.ServerUserID
						if uid == 0 {
							uid = evUID
						}
						if uid > 0 {
							pmsgChanges = append(pmsgChanges, pmsgChange{uid: uid, pmsg: ev.StatusText})
						}
					}
					c.PersonalMessage = ev.StatusText
				}
				if pk != "" {
					uid := c.ServerUserID
					if uid == 0 {
						uid = evUID
					}
					if uid > 0 {
						a.meta.PhotoKeysByServerID[uid] = pk
					}
					if c.PhotoKey != pk || c.AvatarURL == "" {
						c.PhotoKey = pk
						if av := loadAvatarDataURL(pk, uid); av != "" {
							c.AvatarURL = av
						} else if uid > 0 {
							downloadUID = uid
						}
					}
				}
				if c.ServerUserID > 0 {
					a.meta.UsersByServerID[c.ServerUserID] = *c
				}
				if c.DisplayName != "" {
					a.meta.UsersByName[strings.ToLower(c.DisplayName)] = *c
				}
				changed = true
			}
		}
		if !matched && pk != "" && evUID > 0 {
			a.meta.PhotoKeysByServerID[evUID] = pk
			if !profilePhotoFileExists(pk) {
				downloadUID = evUID
			}
		}
	}
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	selfStatusChanged := false
	myBare := bareJID(a.auth.MyJID)
	if myBare != "" && strings.EqualFold(evBare, myBare) && ev.Status != "" {
		if a.status.MyStatus != ev.Status {
			a.status.MyStatus = ev.Status
			selfStatusChanged = true
		}
		if ev.StatusText != "" && a.status.PersonalMessage != ev.StatusText {
			a.status.PersonalMessage = ev.StatusText
			selfStatusChanged = true
		}
	}
	statusCopy := a.status
	if changed && a.meta != nil {
		contactsCopy = append([]Contact{}, a.meta.Contacts...)
		roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
	}
	a.mu.Unlock()

	for _, ch := range pmsgChanges {
		go updateOMDBUserPersonalMessage(profDir, ch.uid, ch.pmsg)
	}

	if a.ctx != nil {
		if changed {
			runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
				"contacts":  contactsCopy,
				"chatrooms": roomsCopy,
			})
		}
		if selfStatusChanged {
			runtime.EventsEmit(a.ctx, "om:status", statusCopy)
		}
	}
	if downloadUID > 0 {
		a.queueProfilePhotoDownload(downloadUID)
	}
}

func (a *App) handleXMPPTyping(ev XMPPTypingEvent) {
	senderName := strings.TrimSpace(ev.SenderName)
	typerID := ""
	if ev.IsRoom {
		a.mu.RLock()
		if isLeftRoomKey(a.config.LeftRooms, ev.FromJID) {
			a.mu.RUnlock()
			return
		}
		// Room typing arrives under several identity shapes (resource display
		// name, fu ServerUserID, fromname). Canonicalize to one stable typer:
		// ServerUserID when resolvable, else the lowercased name. Unnamed room
		// events (self echoes without fu) are dropped, never shown as Someone.
		if senderName != "" && a.meta != nil {
			if uid, resolved := resolveRoomSender(a.meta, senderName); resolved != "" {
				senderName = resolved
				if uid > 0 {
					typerID = fmt.Sprintf("u%d", uid)
				}
			}
		}
		if typerID == "" {
			if uidStr := jidLocalPart(senderName); uidStr != "" && uidStr == senderName {
				typerID = "u" + uidStr
			} else if senderName != "" {
				typerID = "n:" + strings.ToLower(senderName)
			}
		}
		selfName := strings.TrimSpace(a.status.SelfName)
		myUID := ""
		if a.auth.MyJID != "" {
			myUID = jidLocalPart(bareJID(a.auth.MyJID))
		}
		a.mu.RUnlock()
		if senderName == "" {
			return
		}
		if selfName != "" && strings.EqualFold(senderName, selfName) {
			return
		}
		if myUID != "" && typerID == "u"+myUID {
			return
		}
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:typing", map[string]any{
			"fromJid":    ev.FromJID,
			"senderName": senderName,
			"typerId":    typerID,
			"isRoom":     ev.IsRoom,
			"typing":     ev.Typing,
		})
	}
}

func (a *App) handleXMPPReceipt(ev XMPPReceiptEvent) {
	evID := strings.TrimSpace(ev.MessageID)
	if evID == "" {
		return
	}
	logFileRxLine("RECEIPT-APP id=%s from=%s reader=%q disp=%v deliv=%v srvdeliv=%v", evID, ev.FromJID, ev.ReaderName, ev.Displayed, ev.Delivered, ev.ServerDelivered)
	readUsersVal := ""
	matched := false
	a.mu.Lock()
	for i := len(a.messages) - 1; i >= 0; i-- {
		if strings.EqualFold(strings.TrimSpace(a.messages[i].MessageID), evID) {
			matched = true
			if ev.Delivered {
				a.messages[i].IsDelivered = true
			}
			if ev.ServerDelivered {
				a.messages[i].IsServerDelivered = true
			}
			if ev.Displayed {
				a.messages[i].SeenDate = time.Now().Format("2006-01-02 15:04:05")
				if a.messages[i].IsChatroom && strings.TrimSpace(ev.ReaderName) != "" {
					reader := strings.TrimSpace(ev.ReaderName)
					if a.meta != nil {
						if _, resolved := resolveRoomSender(a.meta, reader); resolved != "" {
							reader = resolved
						}
					}
					if !strings.Contains(reader, "@") && !strings.EqualFold(reader, strings.TrimSpace(a.status.SelfName)) {
						a.messages[i].ReadUsers = mergeReadUsersList(a.messages[i].ReadUsers, reader)
						readUsersVal = a.messages[i].ReadUsers
					}
				}
			}
			profDir := a.profileDir
			username := a.auth.Username
			tbl := a.messages[i].Table
			seen := a.messages[i].SeenDate
			// Persist the authoritative seen-by list in OMLog's readusers column.
			go updateOMLogReceipt(profDir, username, tbl, a.messages[i].MessageID, ev.Delivered, ev.ServerDelivered, seen, readUsersVal)
			break
		}
	}
	totalMsgs := len(a.messages)
	a.mu.Unlock()
	if !matched {
		logFileRxLine("RECEIPT-NOMATCH id=%s total=%d", evID, totalMsgs)
	}

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:receipt", map[string]any{
			"messageId":       ev.MessageID,
			"delivered":       ev.Delivered,
			"serverDelivered": ev.ServerDelivered,
			"displayed":       ev.Displayed,
			"readUsers":       readUsersVal,
		})
	}
}

func (a *App) handleXMPPDisconnect(client *XMPPClient, err error) {
	a.mu.Lock()
	if a.xmpp == nil || (client != nil && a.xmpp != client) {
		a.mu.Unlock()
		return
	}
	a.xmpp = nil
	a.status.Connected = false
	if err != nil {
		a.status.Error = "Disconnected: " + err.Error()
	} else {
		a.status.Error = "Disconnected from server"
	}
	statusCopy := a.status
	canReconnect := !a.quitting && a.auth.Authenticated && a.lastPassword != "" && !a.reconnecting
	if canReconnect {
		a.reconnecting = true
	}
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:status", statusCopy)
	}
	if canReconnect {
		go a.reconnectLoop()
	}
}

func (a *App) reconnectLoop() {
	defer func() {
		a.mu.Lock()
		a.reconnecting = false
		a.mu.Unlock()
	}()
	a.mu.RLock()
	delays := a.reconnectDelays
	a.mu.RUnlock()
	if len(delays) == 0 {
		delays = []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second, 25 * time.Second}
	}
	for attempt := 0; ; attempt++ {
		wait := delays[len(delays)-1]
		if attempt < len(delays) {
			wait = delays[attempt]
		}
		select {
		case <-a.stopCh:
			return
		case <-time.After(wait):
		}
		a.mu.RLock()
		shouldTry := !a.quitting && a.auth.Authenticated && a.xmpp == nil && a.lastPassword != ""
		host, port, user, pass, rem := a.auth.Host, a.auth.Port, a.auth.Username, a.lastPassword, a.auth.Remember
		a.mu.RUnlock()
		if !shouldTry {
			return
		}
		if _, err := a.loginInternal(host, port, user, pass, rem, true); err == nil {
			return
		} else if isPermanentAuthError(err) {
			return
		}
	}
}

func (a *App) TriggerReconnect() {
	a.mu.Lock()
	if a.quitting || !a.auth.Authenticated || a.lastPassword == "" {
		a.mu.Unlock()
		return
	}
	old := a.xmpp
	if old != nil {
		a.xmpp = nil
	}
	already := a.reconnecting
	a.reconnecting = true
	a.mu.Unlock()
	if old != nil {
		old.Close()
	}
	if !already {
		go a.reconnectLoop()
	}
}

func isTransientXMPPErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "eof") ||
		strings.Contains(msg, "broken pipe") ||
		strings.Contains(msg, "wsasend") ||
		strings.Contains(msg, "wsarecv") ||
		strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "connection aborted") ||
		strings.Contains(msg, "closed network connection") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "not connected") ||
		strings.Contains(msg, "reconnecting to server")
}

// ensureConnectedClient returns the active XMPPClient, or if the user is authenticated
// but currently reconnecting after a network blip, triggers reconnect and waits up to maxWait.
func (a *App) ensureConnectedClient(maxWait time.Duration) (*XMPPClient, error) {
	a.mu.RLock()
	client := a.xmpp
	authed := a.auth.Authenticated
	hasPass := a.lastPassword != ""
	a.mu.RUnlock()
	if client != nil {
		return client, nil
	}
	if !authed || !hasPass {
		return nil, fmt.Errorf("not signed in")
	}
	a.TriggerReconnect()
	deadline := time.Now().Add(maxWait)
	for time.Now().Before(deadline) {
		select {
		case <-a.stopCh:
			return nil, fmt.Errorf("app shutting down")
		case <-time.After(200 * time.Millisecond):
		}
		a.mu.RLock()
		client = a.xmpp
		stillAuthed := a.auth.Authenticated
		a.mu.RUnlock()
		if client != nil {
			return client, nil
		}
		if !stillAuthed {
			return nil, fmt.Errorf("not signed in")
		}
	}
	return nil, fmt.Errorf("reconnecting to server — please try again in a moment")
}

// withXMPPRetry executes an XMPP write/send action with tenacity: waits through an active
// reconnect window, and if a half-open socket fails mid-send, triggers reconnect and retries once.
func (a *App) withXMPPRetry(maxWait time.Duration, fn func(*XMPPClient) error) error {
	client, err := a.ensureConnectedClient(maxWait)
	if err != nil {
		return err
	}
	err = fn(client)
	if err == nil || !isTransientXMPPErr(err) {
		return err
	}
	a.TriggerReconnect()
	retryClient, waitErr := a.ensureConnectedClient(10 * time.Second)
	if waitErr != nil {
		return err
	}
	return fn(retryClient)
}

func (a *App) resolveTargetJID(targetName, targetKey string, isRoom bool) string {
	k := strings.TrimSpace(targetKey)
	a.mu.RLock()
	defer a.mu.RUnlock()

	domain := jidDomain(a.auth.MyJID)
	if domain == "" {
		domain = "a"
	}
	confHost := domain

	if isRoom {
		k = strings.TrimPrefix(k, "room:")
		if k != "" {
			if !strings.Contains(k, "@") {
				return k + "@conference." + confHost
			}
			return bareJID(k)
		}
		if a.meta != nil && targetName != "" {
			want := strings.ToLower(strings.TrimSpace(targetName))
			for _, r := range a.meta.Chatrooms {
				if strings.EqualFold(strings.TrimSpace(r.Name), want) ||
					strings.EqualFold(strings.TrimSpace(r.Key), want) ||
					strings.EqualFold(strings.TrimSpace(r.NewKey), want) {
					if rk := strings.TrimSpace(r.Key); rk != "" {
						if !strings.Contains(rk, "@") {
							return rk + "@conference." + confHost
						}
						return bareJID(rk)
					}
					if rk := strings.TrimSpace(r.NewKey); rk != "" {
						if !strings.Contains(rk, "@") {
							return rk + "@conference." + confHost
						}
						return bareJID(rk)
					}
				}
			}
		}
		return ""
	}

	if strings.HasPrefix(strings.ToLower(k), "dm:uid:") {
		if uid, err := strconv.ParseInt(strings.TrimSpace(k[len("dm:uid:"):]), 10, 64); err == nil && uid > 0 {
			if a.meta != nil {
				if c, ok := a.meta.UsersByServerID[uid]; ok {
					if uk := bareJID(strings.TrimSpace(c.UserKey)); uk != "" && strings.Contains(uk, "@") {
						return uk
					}
				}
			}
			return fmt.Sprintf("%d@%s", uid, domain)
		}
	}

	k = strings.TrimPrefix(k, "dm:")
	if a.meta != nil {
		if targetName != "" {
			if c, ok := a.meta.UsersByName[strings.ToLower(strings.TrimSpace(targetName))]; ok {
				if uk := bareJID(strings.TrimSpace(c.UserKey)); uk != "" && strings.Contains(uk, "@") {
					return uk
				}
				if c.ServerUserID > 0 {
					return fmt.Sprintf("%d@%s", c.ServerUserID, domain)
				}
			}
			if uid := parseNumericPeerID(targetName); uid > 0 {
				if c, ok := a.meta.UsersByServerID[uid]; ok {
					if uk := bareJID(strings.TrimSpace(c.UserKey)); uk != "" && strings.Contains(uk, "@") {
						return uk
					}
				}
				return fmt.Sprintf("%d@%s", uid, domain)
			}
		}
		if uid := parseNumericPeerID(k); uid > 0 {
			if c, ok := a.meta.UsersByServerID[uid]; ok {
				if uk := bareJID(strings.TrimSpace(c.UserKey)); uk != "" && strings.Contains(uk, "@") {
					return uk
				}
			}
			return fmt.Sprintf("%d@%s", uid, domain)
		}
	}
	if k != "" {
		if !strings.Contains(k, "@") {
			return k + "@" + domain
		}
		return bareJID(k)
	}
	if uid := parseNumericPeerID(targetName); uid > 0 {
		return fmt.Sprintf("%d@%s", uid, domain)
	}
	return ""
}

func (a *App) updateLoop() {
	select {
	case <-a.stopCh:
		return
	case <-time.After(2 * time.Second):
	}
	a.checkAndEmitUpdate()

	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-a.stopCh:
			return
		case <-ticker.C:
			a.mu.RLock()
			auto := a.config.AutoCheckUpdates
			a.mu.RUnlock()
			if auto {
				a.checkAndEmitUpdate()
			}
		}
	}
}

func (a *App) checkAndEmitUpdate() {
	a.mu.RLock()
	includePre := a.config.IncludePrereleases
	a.mu.RUnlock()
	info := fetchLatestReleaseInfo(includePre)
	a.mu.Lock()
	a.lastUpdate = &info
	a.mu.Unlock()
	if a.ctx != nil && info.HasUpdate {
		runtime.EventsEmit(a.ctx, "update:available", info)
	}
}

// --- Bound Methods Exposed to Frontend ---

func (a *App) GetBootstrap() BootstrapData {
	a.mu.RLock()
	defer a.mu.RUnlock()

	msgs := make([]Message, len(a.messages))
	copy(msgs, a.messages)

	contacts := []Contact{}
	chatrooms := []Chatroom{}
	presets := []PresetMessage{}
	if a.meta != nil {
		contacts = append(contacts, a.meta.Contacts...)
		chatrooms = append(chatrooms, a.meta.Chatrooms...)
		presets = append(presets, a.meta.Presets...)
	}

	var upd *UpdateInfo
	if a.lastUpdate != nil {
		u := *a.lastUpdate
		upd = &u
	}

	// Never send saved password back to frontend JS
	safeCfg := a.config
	safeCfg.SavedPassword = ""

	return BootstrapData{
		Auth:            a.auth,
		Status:          a.status,
		Config:          safeCfg,
		Messages:        msgs,
		Contacts:        contacts,
		Chatrooms:       chatrooms,
		Presets:         presets,
		AvailableMonths: append([]string{}, a.availableMonths...),
		LoadedMonths:    append([]string{}, a.loadedMonths...),
		Update:          upd,
	}
}

func (a *App) RefreshNow() BootstrapData {
	a.loadLocalHistory()
	_ = a.SyncBacklog(3)
	return a.GetBootstrap()
}

type omLogUpsertJob struct {
	profileDir string
	username   string
	msg        Message
}

var (
	omLogQueueOnce sync.Once
	omLogQueueCh   chan omLogUpsertJob
	omLogQueueWG   sync.WaitGroup
)

func enqueueOMLogUpsert(profileDir, username string, msg Message) {
	omLogQueueOnce.Do(func() {
		omLogQueueCh = make(chan omLogUpsertJob, 1024)
		go func() {
			for job := range omLogQueueCh {
				upsertOMLogMessage(job.profileDir, job.username, job.msg)
				omLogQueueWG.Done()
			}
		}()
	})
	omLogQueueWG.Add(1)
	select {
	case omLogQueueCh <- omLogUpsertJob{profileDir: profileDir, username: username, msg: msg}:
	default:
		go func() {
			defer omLogQueueWG.Done()
			upsertOMLogMessage(profileDir, username, msg)
		}()
	}
}

func flushOMLogQueue() {
	omLogQueueWG.Wait()
}

const maxBacklogSyncPages = 20

func (a *App) SyncBacklog(days int) error {
	if days <= 0 {
		days = 30
	}
	a.mu.RLock()
	client := a.xmpp
	connected := a.status.Connected
	profDir := a.profileDir
	hasActiveRooms := a.meta != nil && len(a.meta.Chatrooms) > 0
	hasRoomMessages := false
	var lastStarID, lastStarUTC string
	for i := len(a.messages) - 1; i >= 0; i-- {
		m := a.messages[i]
		if m.IsChatroom || m.IsGroupchat {
			hasRoomMessages = true
		}
		if lastStarID == "" && m.IsStarred && strings.TrimSpace(m.MessageID) != "" {
			lastStarID = strings.TrimSpace(m.MessageID)
			if parsed, err := time.ParseInLocation("2006-01-02 15:04:05", m.Date+" "+m.Time, time.Local); err == nil {
				lastStarUTC = parsed.UTC().Format("2006-01-02 15:04:05")
			}
		}
	}
	a.mu.RUnlock()
	if client == nil || !connected {
		return nil
	}
	if !client.saveLogOnServer {
		return client.RequestBacklogSync("", "", days)
	}
	_ = client.RequestStarredSync(lastStarID, lastStarUTC)
	a.requestReadStateSync(client)

	// Non-destructive cursor + modified_at sync: on reconnects, pull everything
	// created or modified since the last completed sync (with a 60s skew cushion)
	// and paginate through has_more='1' via after_id. If the user has active rooms
	// but zero local room messages (e.g. recovering from the @conference.a cleanup
	// bug), do a full windowed backfill once instead of skipping older room rows.
	sinceUTC := ""
	syncDays := days
	if profDir != "" && !(hasActiveRooms && !hasRoomMessages) {
		if saved := strings.TrimSpace(getOMDBSetting(profDir, "LastSyncUTC")); saved != "" {
			if t, err := time.ParseInLocation("2006-01-02 15:04:05", saved, time.UTC); err == nil {
				sinceUTC = t.Add(-60 * time.Second).Format("2006-01-02 15:04:05")
			}
		}
	}
	startedAt := time.Now().UTC().Format("2006-01-02 15:04:05")
	a.backlogSyncMu.Lock()
	a.backlogSyncSince = sinceUTC
	a.backlogSyncDays = syncDays
	a.backlogSyncPages = 1
	a.backlogSyncStarted = startedAt
	a.backlogSyncMu.Unlock()

	return client.RequestBacklogPage(0, sinceUTC, syncDays, true)
}

func (a *App) handleXMPPBacklogPage(ev XMPPBacklogPageEvent) {
	if !ev.SyncLog {
		return
	}
	a.mu.RLock()
	client := a.xmpp
	connected := a.status.Connected
	profDir := a.profileDir
	a.mu.RUnlock()

	a.backlogSyncMu.Lock()
	sinceUTC := a.backlogSyncSince
	syncDays := a.backlogSyncDays
	startedAt := a.backlogSyncStarted
	if ev.HasMore && ev.NextAfterID > 0 && a.backlogSyncPages < maxBacklogSyncPages && client != nil && connected {
		a.backlogSyncPages++
		a.backlogSyncMu.Unlock()
		_ = client.RequestBacklogPage(ev.NextAfterID, sinceUTC, syncDays, true)
		return
	}
	a.backlogSyncStarted = ""
	a.backlogSyncMu.Unlock()

	if profDir != "" && startedAt != "" {
		upsertOMDBSetting(profDir, "LastSyncUTC", startedAt)
	}
}

func pruneStarredKeys(keys []string) []string {
	out := keys[:0]
	seen := make(map[string]bool, len(keys))
	for _, k := range keys {
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	return out
}

func (a *App) LoadOlderMonth() BootstrapData {
	a.mu.Lock()
	if a.monthsToLoad < len(a.availableMonths) {
		a.monthsToLoad++
	}
	a.mu.Unlock()
	a.loadLocalHistory()
	return a.GetBootstrap()
}

func (a *App) handleXMPPStarMessage(ev XMPPStarEvent) {
	msgID := strings.TrimSpace(ev.MessageID)
	if msgID == "" {
		return
	}
	a.mu.Lock()
	var found *Message
	for i := range a.messages {
		if a.messages[i].MessageID == msgID {
			found = &a.messages[i]
			break
		}
	}
	profDir := a.profileDir
	username := a.auth.Username
	if username == "" {
		username = a.config.Username
	}
	if found != nil {
		if strings.TrimSpace(ev.Body) == "" {
			found.IsStarred = false
		} else {
			found.IsStarred = true
			if found.Message == "" {
				found.Message = ev.Body
			}
		}
		if a.meta != nil {
			if a.meta.StarredMsgIDs == nil {
				a.meta.StarredMsgIDs = make(map[string]bool)
			}
			if found.IsStarred {
				a.meta.StarredMsgIDs[msgID] = true
			} else {
				delete(a.meta.StarredMsgIDs, msgID)
			}
		}
		msgCopy := *found
		a.mu.Unlock()
		if msgCopy.IsStarred {
			go saveOMLogStarred(profDir, username, msgCopy)
		} else {
			go deleteOMLogStarred(profDir, username, msgID)
		}
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:message", msgCopy)
		}
		return
	}
	if a.meta != nil {
		if a.meta.StarredMsgIDs == nil {
			a.meta.StarredMsgIDs = make(map[string]bool)
		}
		if strings.TrimSpace(ev.Body) == "" {
			delete(a.meta.StarredMsgIDs, msgID)
		} else {
			a.meta.StarredMsgIDs[msgID] = true
		}
	}
	a.mu.Unlock()
	if strings.TrimSpace(ev.Body) == "" {
		go deleteOMLogStarred(profDir, username, msgID)
		return
	}
	uid, _ := strconv.ParseInt(jidLocalPart(ev.FromJID), 10, 64)
	date, tm := "", ""
	if len(ev.DT) >= 19 {
		date, tm = ev.DT[:10], ev.DT[11:19]
	}
	stub := Message{
		Date: date, Time: tm, UserID: uid, Type: ev.MType,
		MessageID: msgID, Message: ev.Body, IsFile: ev.IsFile,
		GroupChatKey: ev.FromJID, IsChatroom: ev.IsRoom, IsGroupchat: ev.IsRoom,
		IsStarred: true,
	}
	go saveOMLogStarred(profDir, username, stub)
}

func (a *App) ToggleStar(table string, logID int64) ([]string, error) {
	key := fmt.Sprintf("%s:%d", table, logID)
	a.mu.Lock()
	found := -1
	for i, k := range a.config.StarredKeys {
		if k == key {
			found = i
			break
		}
	}
	starred := false
	if found >= 0 {
		a.config.StarredKeys = append(a.config.StarredKeys[:found], a.config.StarredKeys[found+1:]...)
	} else {
		a.config.StarredKeys = append(a.config.StarredKeys, key)
		starred = true
	}
	var target *Message
	for i := range a.messages {
		if a.messages[i].Table == table && a.messages[i].LogID == logID {
			a.messages[i].IsStarred = starred
			target = &a.messages[i]
		}
	}
	if a.meta != nil && target != nil && target.MessageID != "" {
		if a.meta.StarredMsgIDs == nil {
			a.meta.StarredMsgIDs = make(map[string]bool)
		}
		if starred {
			a.meta.StarredMsgIDs[target.MessageID] = true
		} else {
			delete(a.meta.StarredMsgIDs, target.MessageID)
		}
	}
	cfg := a.config
	keysCopy := append([]string{}, a.config.StarredKeys...)
	profDir := a.profileDir
	username := a.auth.Username
	if username == "" {
		username = a.config.Username
	}
	var msgCopy Message
	var hasMsg bool
	if target != nil {
		msgCopy = *target
		hasMsg = true
	}
	a.mu.Unlock()

	if pruned := pruneStarredKeys(cfg.StarredKeys); len(pruned) != len(cfg.StarredKeys) {
		cfg.StarredKeys = pruned
		keysCopy = append([]string{}, pruned...)
	}
	if err := saveConfigWithProfile(cfg, profDir); err != nil {
		return keysCopy, err
	}
	if hasMsg && strings.TrimSpace(msgCopy.MessageID) != "" {
		if starred {
			go saveOMLogStarred(profDir, username, msgCopy)
		} else {
			go deleteOMLogStarred(profDir, username, msgCopy.MessageID)
		}
		_ = a.withXMPPRetry(6*time.Second, func(client *XMPPClient) error {
			isRoom := msgCopy.IsChatroom || msgCopy.IsGroupchat
			toJID := msgCopy.ChatKey
			if toJID == "" && !isRoom {
				toJID = a.resolveTargetJID(msgCopy.PeerName, "", false)
			}
			if toJID == "" && !isRoom && msgCopy.UserID > 0 {
				a.mu.RLock()
				toJID = fmt.Sprintf("%d@%s", msgCopy.UserID, jidDomain(a.auth.MyJID))
				a.mu.RUnlock()
			}
			if toJID == "" && isRoom {
				toJID = msgCopy.GroupChatKey
			}
			dt := ""
			if msgCopy.Date != "" {
				dt = msgCopy.Date
				if msgCopy.Time != "" {
					dt += " " + msgCopy.Time
				}
			}
			if parsed, perr := time.ParseInLocation("2006-01-02 15:04:05", dt, time.Local); perr == nil {
				dt = parsed.UTC().Format("2006-01-02 15:04:05")
			}
			if isRoom && starred && !strings.Contains(toJID, "/") {
				if author := strings.TrimSpace(msgCopy.From); author != "" {
					toJID += "/" + strings.NewReplacer("/", " ").Replace(author)
				}
			}
			return client.SendStarMessage(toJID, msgCopy.MessageID, msgCopy.Type, escapeOMEnvelopeText(msgCopy.Message), dt, msgCopy.IsFile, isRoom, starred)
		})
	}
	return keysCopy, nil
}

func (a *App) SendMessage(req SendRequest) (SendResult, error) {
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "chat"
	}

	a.mu.RLock()
	selfName := a.status.SelfName
	authed := a.auth.Authenticated
	hasPass := a.lastPassword != ""
	username := a.auth.Username
	a.mu.RUnlock()

	if mode != "chat" {
		if _, err := a.ensureConnectedClient(12 * time.Second); err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
	} else if !authed {
		return SendResult{OK: false, Detail: "Not signed in to server"}, fmt.Errorf("not signed in")
	}

	if mode == "status" {
		presType, show := presenceArgsForStatus(req.StatusText)
		a.mu.RLock()
		personalMsg := strings.TrimSpace(a.status.PersonalMessage)
		a.mu.RUnlock()
		if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
			return client.SendPresence(presType, show, personalMsg)
		}); err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		a.mu.Lock()
		a.status.MyStatus = req.StatusText
		var contactsCopy []Contact
		var roomsCopy []Chatroom
		dirChanged := false
		if a.meta != nil {
			myBare := bareJID(a.auth.MyJID)
			selfLower := strings.ToLower(strings.TrimSpace(a.status.SelfName))
			for i := range a.meta.Contacts {
				c := &a.meta.Contacts[i]
				if (myBare != "" && strings.EqualFold(bareJID(c.UserKey), myBare)) ||
					(selfLower != "" && strings.EqualFold(strings.TrimSpace(c.DisplayName), selfLower)) {
					c.Status = req.StatusText
					if c.ServerUserID > 0 {
						a.meta.UsersByServerID[c.ServerUserID] = *c
					}
					if c.DisplayName != "" {
						a.meta.UsersByName[strings.ToLower(c.DisplayName)] = *c
					}
					dirChanged = true
				}
			}
			if dirChanged {
				contactsCopy = append([]Contact{}, a.meta.Contacts...)
				roomsCopy = append([]Chatroom{}, a.meta.Chatrooms...)
			}
		}
		statusCopy := a.status
		a.mu.Unlock()
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:status", statusCopy)
			if dirChanged {
				runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
					"contacts":  contactsCopy,
					"chatrooms": roomsCopy,
				})
			}
		}
		return SendResult{OK: true, Detail: "Status set to " + req.StatusText, Method: "xmpp"}, nil
	}

	isRoom := req.TargetType == "room"
	toJID := a.resolveTargetJID(req.TargetName, req.TargetKey, isRoom)
	if toJID == "" {
		return SendResult{OK: false, Detail: "Could not resolve recipient JID"}, fmt.Errorf("unknown recipient JID")
	}

	if mode == "buzz" {
		var msgID string
		err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
			var sendErr error
			msgID, sendErr = client.SendBuzz(toJID, isRoom, a.roomRSID(toJID))
			return sendErr
		})
		if err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		a.recordOutgoing(toJID, req.TargetName, "BUZZ!", msgID, "", isRoom, selfName, false)
		return SendResult{OK: true, Detail: "Sent Buzz", Method: "xmpp"}, nil
	}

	if mode == "file" {
		rawFilePath := strings.TrimSpace(req.FilePath)
		clean := ""
		if rawFilePath != "" {
			cand := filepath.Clean(rawFilePath)
			if a.isAllowedLocalPath(cand) {
				if info, statErr := os.Stat(cand); statErr == nil && !info.IsDir() {
					clean = cand
				}
			}
		}
		if clean == "" {
			if resolved := a.resolveLocalImagePath(req.FilePath); resolved != "" {
				clean = resolved
			}
		}
		if clean == "" {
			return SendResult{OK: false, Detail: "File path not allowed or not found"}, fmt.Errorf("file path not allowed or not found")
		}
		ext := strings.ToLower(filepath.Ext(clean))
		if (ext == ".md" || ext == ".markdown" || ext == ".txt") && req.Message == "__SEND_MD_CONTENT__" {
			data, err := os.ReadFile(clean)
			if err != nil {
				return SendResult{OK: false, Detail: "Failed to read file: " + err.Error()}, err
			}
			body := string(data)
			if len(body) > 32000 {
				cut := body[:32000]
				for len(cut) > 0 && !utf8.ValidString(cut) {
					cut = cut[:len(cut)-1]
				}
				body = cut + "\n\n...(truncated)"
			}
			var msgID string
			err = a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
				var sendErr error
				msgID, sendErr = client.SendChat(toJID, body, req.ReplyToID, isRoom, req.NeedAck, a.roomRSID(toJID))
				return sendErr
			})
			if err != nil {
				return SendResult{OK: false, Detail: err.Error()}, err
			}
			a.recordOutgoing(toJID, req.TargetName, body, msgID, req.ReplyToID, isRoom, selfName, req.NeedAck)
			return SendResult{OK: true, Detail: "Sent Markdown content", Method: "xmpp"}, nil
		}
		info, statErr := os.Stat(clean)
		if statErr != nil {
			return SendResult{OK: false, Detail: "File not found: " + statErr.Error()}, statErr
		}
		caption := strings.TrimSpace(req.Message)
		var msgID string
		err := a.withXMPPRetry(12*time.Second, func(client *XMPPClient) error {
			var sendErr error
			msgID, sendErr = client.SendFile(toJID, clean, caption, isRoom, req.NeedAck)
			return sendErr
		})
		if err != nil {
			a.recordOutgoingFile(toJID, req.TargetName, clean, info.Size(), "", isRoom, selfName, "failed", caption, req.NeedAck)
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		a.recordOutgoingFile(toJID, req.TargetName, clean, info.Size(), msgID, isRoom, selfName, "file sent", caption, req.NeedAck)
		return SendResult{OK: true, Detail: "Sent " + filepath.Base(clean), Method: "xmpp-bytestreams"}, nil
	}

	if mode == "forward" {
		origID := strings.TrimSpace(req.ReplyToID)
		if origID == "" {
			return SendResult{OK: false, Detail: "Missing original message to forward"}, fmt.Errorf("missing forward source")
		}
		var orig *Message
		a.mu.RLock()
		for i := len(a.messages) - 1; i >= 0; i-- {
			if strings.EqualFold(strings.TrimSpace(a.messages[i].MessageID), origID) {
				cp := a.messages[i]
				orig = &cp
				break
			}
		}
		a.mu.RUnlock()
		if orig == nil {
			return SendResult{OK: false, Detail: "Original message not found"}, fmt.Errorf("forward source not found")
		}
		note := strings.TrimSpace(req.Message)
		if orig.IsFile {
			fpath := filepath.Clean(strings.TrimSpace(req.FilePath))
			if fpath == "" || fpath == "." {
				fpath = filepath.Clean(strings.TrimSpace(orig.FilePath))
			}
			if _, statErr := os.Stat(fpath); statErr != nil {
				if resolved := a.resolveLocalImagePath(req.FilePath); resolved != "" {
					fpath = resolved
				} else if resolved := a.resolveLocalImagePath(orig.FilePath); resolved != "" {
					fpath = resolved
				}
			}
			if info, statErr := os.Stat(fpath); statErr == nil && !info.IsDir() {
				fileID := generateMessageID()
				var sentID string
				err := a.withXMPPRetry(12*time.Second, func(client *XMPPClient) error {
					var sendErr error
					sentID, sendErr = client.SendFileForward(toJID, fpath, note, isRoom, req.NeedAck, fileID, orig.MessageID)
					return sendErr
				})
				if err != nil {
					a.recordOutgoingFile(toJID, req.TargetName, fpath, info.Size(), "", isRoom, selfName, "failed", note, req.NeedAck)
					return SendResult{OK: false, Detail: err.Error()}, err
				}
				a.recordOutgoingFile(toJID, req.TargetName, fpath, info.Size(), sentID, isRoom, selfName, "file sent", note, req.NeedAck)
				return SendResult{OK: true, Detail: "Forwarded file", Method: "xmpp-bytestreams"}, nil
			}
		}
		wireBody := a.buildOMForwardEnvelope(origID, note, "")
		fwdMsgID := generateMessageID()
		fwdAtIDs := ""
		if isRoom {
			fwdAtIDs = a.extractAtMentionIDs(toJID, note)
		}
		err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
			_, sendErr := client.SendChatWithMeta(fwdMsgID, toJID, wireBody, "1", isRoom, req.NeedAck, req.TargetName, fwdAtIDs, a.roomRSID(toJID))
			return sendErr
		})
		if err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		a.recordOutgoing(toJID, req.TargetName, wireBody, fwdMsgID, "1", isRoom, selfName, req.NeedAck)
		return SendResult{OK: true, Detail: "Forwarded", Method: "xmpp"}, nil
	}

	msgID := generateMessageID()
	wireBody := req.Message
	if strings.TrimSpace(req.ReplyToID) != "" {
		wireBody = a.buildOMReplyEnvelope(req.ReplyToID, req.Message)
	}
	atNotifyIDs := ""
	if isRoom && strings.Contains(req.Message, "@") {
		atNotifyIDs = a.extractAtMentionIDs(toJID, req.Message)
	}
	err := a.withXMPPRetry(4*time.Second, func(client *XMPPClient) error {
		_, sendErr := client.SendChatWithMeta(msgID, toJID, wireBody, req.ReplyToID, isRoom, req.NeedAck, req.TargetName, atNotifyIDs, a.roomRSID(toJID))
		return sendErr
	})
	if err != nil {
		if authed && hasPass && isTransientXMPPErr(err) {
			a.enqueueOutboxMessage(QueuedMessage{
				Username:    username,
				MessageID:   msgID,
				ToJID:       toJID,
				TargetName:  req.TargetName,
				Body:        wireBody,
				ReplyToID:   req.ReplyToID,
				IsRoom:      isRoom,
				NeedAck:     req.NeedAck,
				AtNotifyIDs: atNotifyIDs,
				CreatedAt:   time.Now().Unix(),
			})
			a.recordOutgoingWithState(toJID, req.TargetName, wireBody, msgID, req.ReplyToID, isRoom, selfName, req.NeedAck, false)
			a.TriggerReconnect()
			return SendResult{OK: true, Detail: "Queued — will send automatically on reconnect", Method: "queued"}, nil
		}
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	a.recordOutgoing(toJID, req.TargetName, wireBody, msgID, req.ReplyToID, isRoom, selfName, req.NeedAck)
	return SendResult{OK: true, Detail: "Sent", Method: "xmpp"}, nil
}

// buildOMReplyEnvelope formats a reply using Output Messenger's exact JSON reply envelope
// so replies sent from Outpost render with the native quote block in Output Messenger.
func (a *App) buildOMReplyEnvelope(replyToID, replyBody string) string {
	body, _ := a.buildOMEnvelope(replyToID, replyBody, "", false)
	return body
}

// buildOMForwardEnvelope is the forward variant: same JsonMessage envelope, rid='1' is
// added by the caller on the wire (ForwardMessage.SendFowardMessage), FileID set for files.
func (a *App) buildOMForwardEnvelope(origID, note, fileID string) string {
	body, _ := a.buildOMEnvelope(origID, note, fileID, true)
	return body
}

// escapeOMEnvelopeText mirrors official StringHelper.ReplaceAmpGT(
// ReplaceAmpLT(x)) in GetReplyJsonMessage: < and > become entities so the
// receiver's quote HTML cannot be shaped by message content.
func escapeOMEnvelopeText(s string) string {
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

func unescapeOMEnvelopeText(s string) string {
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	return s
}

func (a *App) buildOMEnvelope(replyToID, outerBody, fileID string, isForward bool) (string, bool) {
	rid := strings.TrimSpace(replyToID)
	if rid == "" {
		return outerBody, false
	}
	a.mu.RLock()
	var orig *Message
	for i := len(a.messages) - 1; i >= 0; i-- {
		if strings.EqualFold(strings.TrimSpace(a.messages[i].MessageID), rid) {
			cp := a.messages[i]
			orig = &cp
			break
		}
	}
	selfName := a.status.SelfName
	if selfName == "" {
		selfName = a.auth.DisplayName
	}
	a.mu.RUnlock()
	if orig == nil {
		return outerBody, false
	}
	dispName := orig.From
	if orig.IsOutgoing && selfName != "" {
		dispName = selfName
	}
	origText := strings.TrimSpace(orig.Message)
	// If replying to a message that is itself a JSON reply envelope, unwrap its inner Message
	if strings.HasPrefix(origText, "{") && strings.Contains(origText, `"UsersMessages"`) {
		var nested struct {
			Message string `json:"Message"`
		}
		if json.Unmarshal([]byte(origText), &nested) == nil && strings.TrimSpace(nested.Message) != "" {
			origText = strings.TrimSpace(unescapeOMEnvelopeText(nested.Message))
		}
	}
	if orig.IsFile && origText == "" {
		origText = orig.FileName
	}
	dateISO := ""
	if orig.Date != "" && orig.Time != "" {
		dateISO = orig.Date + " " + orig.Time
	} else {
		dateISO = time.Now().Format("2006-01-02 15:04:05")
	}
	isFileStr := "0"
	fileHash := ""
	if orig.IsFile {
		isFileStr = "1"
		fileHash = orig.MessageID
	}
	type omReplyItem struct {
		Displayname   string `json:"Displayname"`
		Date          string `json:"Date"`
		Message       string `json:"Message"`
		IsFile        string `json:"IsFile"`
		FileHash      string `json:"FileHash"`
		ParentKey     string `json:"ParentKey"`
		IsHtml        bool   `json:"IsHtml"`
		ChildMessage  string `json:"ChildMessage"`
		IsDriveFile   string `json:"IsDriveFile"`
		IsQuoteSelect string `json:"IsQuoteSelect"`
		CreatedName   string `json:"CreatedName"`
	}
	env := struct {
		UsersMessages []omReplyItem `json:"UsersMessages"`
		Message       string        `json:"Message"`
		FileID        string        `json:"FileID"`
		RoomID        string        `json:"RoomID"`
	}{
		UsersMessages: []omReplyItem{{
			Displayname:   dispName,
			Date:          dateISO,
			Message:       escapeOMEnvelopeText(origText),
			IsFile:        isFileStr,
			FileHash:      fileHash,
			ParentKey:     "",
			IsHtml:        false,
			ChildMessage:  "",
			IsDriveFile:   "0",
			IsQuoteSelect: "0",
			CreatedName:   "",
		}},
		Message: escapeOMEnvelopeText(outerBody),
		FileID:  fileID,
		RoomID:  "",
	}
	raw, err := json.Marshal(env)
	if err != nil {
		return outerBody, false
	}
	return string(raw), true
}

// Official Pathing.GetUserIdsFromAtName tokenizes @name and @"quoted name"
// and matches whole tokens against display names (case-insensitive).
var atMentionTokenRe = regexp.MustCompile(`(?i)(?:\B@"([^"<]*)")|(?:\B@([^\s<]*\b))`)

func (a *App) extractAtMentionIDs(roomJID, body string) string {
	if !strings.Contains(body, "@") {
		return ""
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.meta == nil {
		return ""
	}
	// Outpost extension: @all/@everyone expands to room members (official has no such token).
	lowBody := strings.ToLower(body)
	mentionAll := strings.Contains(lowBody, "@all") || strings.Contains(lowBody, "@everyone")
	wanted := make(map[string]bool)
	for _, m := range atMentionTokenRe.FindAllStringSubmatch(body, -1) {
		nm := m[1]
		if nm == "" {
			nm = m[2]
		}
		nm = strings.ToLower(strings.TrimSpace(nm))
		if nm != "" {
			wanted[nm] = true
		}
	}
	seen := make(map[int64]bool)
	var ids []string
	addID := func(uid int64) {
		if uid > 0 && !seen[uid] {
			seen[uid] = true
			ids = append(ids, strconv.FormatInt(uid, 10))
		}
	}
	for _, r := range a.meta.Chatrooms {
		if strings.EqualFold(bareJID(r.Key), bareJID(roomJID)) || strings.EqualFold(bareJID(r.NewKey), bareJID(roomJID)) {
			for _, m := range r.Members {
				nameKey := strings.ToLower(strings.TrimSpace(m.DisplayName))
				if mentionAll || (nameKey != "" && wanted[nameKey]) {
					addID(m.ServerUserID)
				}
			}
			break
		}
	}
	for _, c := range a.meta.Contacts {
		nameKey := strings.ToLower(strings.TrimSpace(c.DisplayName))
		if c.ServerUserID > 0 && nameKey != "" && wanted[nameKey] {
			addID(c.ServerUserID)
		}
	}
	return strings.Join(ids, ",")
}

func presenceArgsForStatus(statusText string) (presType, show string) {
	switch strings.ToLower(strings.TrimSpace(statusText)) {
	case "online", "available", "":
		return "", ""
	case "idle":
		return "", "away"
	case "away", "stepped out", "xa":
		return "", "xa"
	case "mobile":
		return "", "mobile"
	case "chat":
		return "", "chat"
	case "lunch":
		return "", "lunch"
	case "meeting", "in a meeting":
		return "", "meet"
	case "busy", "do not disturb", "dnd":
		return "", "dnd"
	case "invisible":
		return "invisible", ""
	default:
		return "", ""
	}
}

func (a *App) SetPersonalMessage(message string) (SendResult, error) {
	msg := message
	a.mu.RLock()
	curStatus := a.status.MyStatus
	a.mu.RUnlock()
	presType, show := presenceArgsForStatus(curStatus)
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.SendPresence(presType, show, msg)
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	a.mu.Lock()
	a.status.PersonalMessage = msg
	a.config.PersonalMessage = msg
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	if a.meta != nil {
		myBare := bareJID(a.auth.MyJID)
		selfLower := strings.ToLower(strings.TrimSpace(a.status.SelfName))
		for i := range a.meta.Contacts {
			c := &a.meta.Contacts[i]
			if (myBare != "" && strings.EqualFold(bareJID(c.UserKey), myBare)) ||
				(selfLower != "" && strings.EqualFold(strings.TrimSpace(c.DisplayName), selfLower)) {
				c.PersonalMessage = msg
			}
		}
		contactsCopy = append([]Contact(nil), a.meta.Contacts...)
		roomsCopy = append([]Chatroom(nil), a.meta.Chatrooms...)
	}
	cfgCopy := a.config
	statusCopy := a.status
	myUID, _ := strconv.ParseInt(jidLocalPart(bareJID(a.auth.MyJID)), 10, 64)
	profDir := a.profileDir
	a.mu.Unlock()
	if myUID > 0 {
		go updateOMDBUserPersonalMessage(profDir, myUID, msg)
	}
	_ = saveConfigWithProfile(cfgCopy, profDir)
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:status", statusCopy)
		if len(contactsCopy) > 0 {
			runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
				"contacts":  contactsCopy,
				"chatrooms": roomsCopy,
			})
		}
	}
	if msg == "" {
		return SendResult{OK: true, Detail: "Personal message cleared", Method: "xmpp"}, nil
	}
	return SendResult{OK: true, Detail: "Personal message updated", Method: "xmpp"}, nil
}

func (a *App) recordOutgoing(toJID, targetName, body, msgID, replyToID string, isRoom bool, selfName string, needAck bool) {
	a.recordOutgoingWithState(toJID, targetName, body, msgID, replyToID, isRoom, selfName, needAck, true)
}

func (a *App) persistOutgoingMessage(profDir, username string, msg Message) {
	dbMsg := msg
	dbMsg.Message = escapeOMEnvelopeText(msg.Message)
	upsertOMLogMessage(profDir, username, dbMsg)
}

func (a *App) recordOutgoingWithState(toJID, targetName, body, msgID, replyToID string, isRoom bool, selfName string, needAck bool, serverDelivered bool) {
	now := time.Now()
	msg := Message{
		Table:             "M" + now.Format("200601"),
		LogID:             nextLiveLogID(),
		Date:              now.Format("2006-01-02"),
		Time:              now.Format("15:04:05"),
		Type:              "S",
		From:              selfName,
		To:                targetName,
		PeerName:          targetName,
		ChatKey:           toJID,
		IsOutgoing:        true,
		IsChatroom:        isRoom,
		MessageID:         msgID,
		ReplyMessageID:    replyToID,
		Message:           body,
		IsBuzz:            strings.EqualFold(strings.TrimSpace(body), "BUZZ!"),
		IsAcknowledgement: needAck,
		IsServerDelivered: serverDelivered,
	}
	if isRoom {
		msg.Room = targetName
		msg.GroupChatKey = toJID
		msg.IsGroupchat = true
		msg.ConvoKey = "room:" + toJID
	}

	a.mu.Lock()
	if !isRoom {
		var targetUID int64
		if id, err := strconv.ParseInt(jidLocalPart(bareJID(toJID)), 10, 64); err == nil && id > 0 {
			targetUID = id
			if a.meta != nil {
				if c, ok := a.meta.UsersByServerID[id]; ok && c.ServerUserID > 0 {
					targetUID = c.ServerUserID
				}
			}
		}
		if targetUID == 0 && a.meta != nil {
			if c, ok := a.meta.UsersByName[strings.ToLower(strings.TrimSpace(targetName))]; ok && c.ServerUserID > 0 {
				targetUID = c.ServerUserID
			}
		}
		msg.UserID = targetUID
		msg.ConvoKey = dmConvoKey(targetUID, targetName)
	}
	var emitMsg Message
	if existingIdx := findMatchingMessageLocked(a.messages, msg); existingIdx >= 0 {
		cur := &a.messages[existingIdx]
		mergeMessageMetadata(cur, msg)
		emitMsg = *cur
	} else {
		a.messages = append(a.messages, msg)
		emitMsg = msg
	}
	a.status.MessageCount = len(a.messages)
	a.status.LastSync = now.Format("15:04:05")
	profDir := a.profileDir
	username := a.auth.Username
	a.mu.Unlock()

	a.persistOutgoingMessage(profDir, username, emitMsg)

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:message", emitMsg)
	}
}

func formatByteSize(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// placeOutgoingFileCopy puts a durable copy of an outgoing file in the
// shared Received Files month folder and returns its path. Official's
// self-echo bubble for our sends resolves previews only from its in-memory
// offline-file table, so on reload both clients need file_path in the
// shared DB row to point at a real file.
func (a *App) placeOutgoingFileCopy(profDir, filePath string) string {
	src := filepath.Clean(strings.TrimSpace(filePath))
	if src == "" || src == "." {
		return filePath
	}
	if info, err := os.Stat(src); err != nil || info.IsDir() {
		return filePath
	}
	dir := filepath.Join(resolveSharedFilesDir(profDir, "Received Files", "Outpost Phoenix"), time.Now().Format("200601"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return filePath
	}
	dest := filepath.Join(dir, filepath.Base(src))
	if strings.EqualFold(dest, src) {
		return src
	}
	if info, err := os.Stat(dest); err == nil && !info.IsDir() {
		if srcInfo, err := os.Stat(src); err == nil && srcInfo.Size() == info.Size() {
			return dest
		}
	}
	tmp := dest + ".part"
	if err := copyFileShared(src, tmp); err != nil {
		logFileRxLine("FILEPREPLACE fail src=%s dst=%s err=%v", src, dest, err)
		return filePath
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		logFileRxLine("FILEPREPLACE fail src=%s dst=%s err=%v", src, dest, err)
		return filePath
	}
	logFileRxLine("FILEPREPLACE src=%s dst=%s", src, dest)
	return dest
}

func (a *App) recordOutgoingFile(toJID, targetName, filePath string, size int64, msgID string, isRoom bool, selfName string, fileMode string, caption string, needAck bool) {
	now := time.Now()
	failed := strings.EqualFold(strings.TrimSpace(fileMode), "failed")
	imgW, imgH := decodeImageDims(filePath)
	if !failed {
		a.mu.RLock()
		profDir0 := a.profileDir
		a.mu.RUnlock()
		filePath = a.placeOutgoingFileCopy(profDir0, filePath)
	}
	msg := Message{
		Table:             "M" + now.Format("200601"),
		LogID:             nextLiveLogID(),
		Date:              now.Format("2006-01-02"),
		Time:              now.Format("15:04:05"),
		Type:              "S",
		From:              selfName,
		To:                targetName,
		PeerName:          targetName,
		ChatKey:           toJID,
		IsOutgoing:        true,
		IsChatroom:        isRoom,
		IsFile:            true,
		FileName:          filepath.Base(filePath),
		FilePath:          filePath,
		FileSize:          formatByteSize(size),
		FileMode:          fileMode,
		FileDescription:   strings.TrimSpace(caption),
		IsAcknowledgement: needAck,
		MessageID:         msgID,
		ImgWidth:          imgW,
		ImgHeight:         imgH,
		IsServerDelivered: !failed,
	}
	if isRoom {
		msg.Room = targetName
		msg.GroupChatKey = toJID
		msg.ConvoKey = "room:" + toJID
	}

	a.mu.Lock()
	if isRoom {
		if a.meta != nil && selfName != "" {
			if c, ok := a.meta.UsersByName[strings.ToLower(strings.TrimSpace(selfName))]; ok && c.ServerUserID > 0 {
				msg.UserID = c.ServerUserID
			}
		}
	} else {
		var targetUID int64
		if id, err := strconv.ParseInt(jidLocalPart(bareJID(toJID)), 10, 64); err == nil && id > 0 {
			targetUID = id
			if a.meta != nil {
				if c, ok := a.meta.UsersByServerID[id]; ok && c.ServerUserID > 0 {
					targetUID = c.ServerUserID
				}
			}
		}
		if targetUID == 0 && a.meta != nil {
			if c, ok := a.meta.UsersByName[strings.ToLower(strings.TrimSpace(targetName))]; ok && c.ServerUserID > 0 {
				targetUID = c.ServerUserID
			}
		}
		msg.UserID = targetUID
		msg.ConvoKey = dmConvoKey(targetUID, targetName)
	}
	var emitMsg Message
	if existingIdx := findMatchingMessageLocked(a.messages, msg); existingIdx >= 0 {
		cur := &a.messages[existingIdx]
		mergeMessageMetadata(cur, msg)
		emitMsg = *cur
	} else {
		a.messages = append(a.messages, msg)
		emitMsg = msg
	}
	a.status.MessageCount = len(a.messages)
	a.status.LastSync = now.Format("15:04:05")
	profDir := a.profileDir
	username := a.auth.Username
	a.mu.Unlock()

	a.persistOutgoingMessage(profDir, username, emitMsg)

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:message", emitMsg)
	}
}

func fileDedupKey(m Message) string {
	if !m.IsFile {
		return ""
	}
	name := strings.TrimSpace(m.FileName)
	if name == "" {
		return ""
	}
	side := "R"
	if m.IsOutgoing || m.Type == "S" {
		side = "S"
	}
	return strings.ToLower(m.ConvoKey + "|" + side + "|" + m.Date + "|" + name)
}

func shouldMergeFileDuplicate(cur, incoming Message) bool {
	curID := strings.TrimSpace(cur.MessageID)
	incID := strings.TrimSpace(incoming.MessageID)
	if curID != "" && incID != "" && strings.EqualFold(curID, incID) {
		return true
	}
	// Merge when either copy lacks local file metadata or an ID (typical XMPP echo
	// vs local recordOutgoingFile/DB row), while allowing two distinct full sends of
	// the same filename with separate IDs.
	curPending := strings.EqualFold(cur.FileMode, "pending") || strings.EqualFold(cur.FileMode, "file receiving")
	incPending := strings.EqualFold(incoming.FileMode, "pending") || strings.EqualFold(incoming.FileMode, "file receiving")
	return cur.FilePath == "" || incoming.FilePath == "" ||
		cur.FileSize == "" || incoming.FileSize == "" ||
		curPending || incPending ||
		curID == "" || incID == ""
}

func findMatchingMessageLocked(messages []Message, incoming Message) int {
	if id := strings.TrimSpace(incoming.MessageID); id != "" {
		for i := len(messages) - 1; i >= 0; i-- {
			if strings.EqualFold(strings.TrimSpace(messages[i].MessageID), id) {
				return i
			}
		}
	}
	if fk := fileDedupKey(incoming); fk != "" {
		for i := len(messages) - 1; i >= 0; i-- {
			if fileDedupKey(messages[i]) == fk && shouldMergeFileDuplicate(messages[i], incoming) {
				return i
			}
		}
	}
	return -1
}

func mergeMessageMetadata(cur *Message, incoming Message) bool {
	updated := false
	curPending := strings.EqualFold(cur.FileMode, "pending") || strings.EqualFold(cur.FileMode, "file receiving")
	if strings.TrimSpace(cur.MessageID) == "" && strings.TrimSpace(incoming.MessageID) != "" {
		cur.MessageID = incoming.MessageID
		updated = true
	}
	if incoming.IsFile && !cur.IsFile {
		cur.IsFile = true
		updated = true
	}
	if incoming.FileName != "" && cur.FileName == "" {
		cur.FileName = incoming.FileName
		updated = true
	}
	if incoming.FilePath != "" && (cur.FilePath == "" || curPending) {
		cur.FilePath = incoming.FilePath
		updated = true
	}
	if incoming.FileSize != "" && (cur.FileSize == "" || curPending) {
		cur.FileSize = incoming.FileSize
		updated = true
	}
	if incoming.FileMode != "" && !strings.EqualFold(incoming.FileMode, "pending") && (cur.FileMode == "" || curPending) {
		cur.FileMode = incoming.FileMode
		updated = true
	}
	if incoming.FileDescription != "" && cur.FileDescription == "" {
		cur.FileDescription = incoming.FileDescription
		updated = true
	}
	if incoming.ImgWidth > 0 && cur.ImgWidth == 0 {
		cur.ImgWidth = incoming.ImgWidth
		updated = true
	}
	if incoming.ImgHeight > 0 && cur.ImgHeight == 0 {
		cur.ImgHeight = incoming.ImgHeight
		updated = true
	}
	if incoming.IsAcknowledgement && !cur.IsAcknowledgement {
		cur.IsAcknowledgement = true
		updated = true
	}
	if incoming.IsServerDelivered && !cur.IsServerDelivered {
		cur.IsServerDelivered = true
		updated = true
	}
	if incoming.IsDelivered && !cur.IsDelivered {
		cur.IsDelivered = true
		updated = true
	}
	if incoming.IsStarred && !cur.IsStarred {
		cur.IsStarred = true
		updated = true
	}
	if merged := mergeReadUsersList(cur.ReadUsers, incoming.ReadUsers); merged != cur.ReadUsers {
		cur.ReadUsers = merged
		updated = true
	}
	return updated
}

func (a *App) ReactToMessage(req ReactRequest) (SendResult, error) {
	toJID := strings.TrimSpace(req.ChatKey)
	if toJID == "" {
		return SendResult{OK: false, Detail: "Missing recipient chat key"}, fmt.Errorf("missing chat key")
	}
	if !req.IsRoom && !strings.Contains(toJID, "@") {
		toJID += "@a"
	}
	if err := a.withXMPPRetry(10*time.Second, func(client *XMPPClient) error {
		return client.SendReaction(toJID, req.MessageID, req.Emoji, req.Table, req.IsRoom, a.roomRSID(toJID))
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	// Persist own reaction in memory & OMLog.db3 and broadcast om:reaction so UI & restarts stay in sync
	a.mu.Lock()
	reactor := a.auth.DisplayName
	if reactor == "" {
		reactor = a.status.SelfName
	}
	if reactor == "" {
		reactor = a.auth.Username
	}
	nowTS := time.Now().Format("2006-01-02 15:04:05")
	var persistProfDir, persistUser, persistTbl, persistReacted string
	var persistFound bool
	for i := len(a.messages) - 1; i >= 0; i-- {
		if a.messages[i].MessageID == req.MessageID {
			a.messages[i].ReactedUsers = applyReactionEntry(a.messages[i].ReactedUsers, reactor, req.Emoji, nowTS)
			persistProfDir = a.profileDir
			persistUser = a.auth.Username
			persistTbl = a.messages[i].Table
			persistReacted = a.messages[i].ReactedUsers
			persistFound = true
			break
		}
	}
	a.mu.Unlock()
	if persistFound {
		updateOMLogReaction(persistProfDir, persistUser, persistTbl, req.MessageID, persistReacted)
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:reaction", map[string]any{
			"messageId": req.MessageID,
			"reactor":   reactor,
			"emoji":     req.Emoji,
		})
	}
	detail := "Removed reaction"
	if req.Emoji != "" {
		detail = "Reacted " + req.Emoji
	}
	return SendResult{OK: true, Detail: detail, Method: "xmpp"}, nil
}

func (a *App) SendTyping(targetName, targetKey string, isRoom, typing bool) {
	a.mu.RLock()
	client := a.xmpp
	a.mu.RUnlock()
	if client == nil {
		return
	}
	toJID := a.resolveTargetJID(targetName, targetKey, isRoom)
	if toJID == "" {
		return
	}
	_ = client.SendTyping(toJID, isRoom, typing, a.roomRSID(toJID))
}

func (a *App) PickFileToSend() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("window not ready")
	}
	picked, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select file to send",
	})
	if err == nil && strings.TrimSpace(picked) != "" {
		a.allowLocalPath(picked)
	}
	return picked, err
}

func (a *App) PickFilesToSend() ([]string, error) {
	if a.ctx == nil {
		return nil, fmt.Errorf("window not ready")
	}
	picked, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select files or images to send",
	})
	if err == nil {
		for _, p := range picked {
			if strings.TrimSpace(p) != "" {
				a.allowLocalPath(p)
			}
		}
	}
	return picked, err
}

func (a *App) PickWallpaper() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("window not ready")
	}
	picked, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select chat wallpaper image or video",
		Filters: []runtime.FileFilter{
			{DisplayName: "Images & Videos (*.png;*.jpg;*.jpeg;*.webp;*.gif;*.mp4;*.webm)", Pattern: "*.png;*.jpg;*.jpeg;*.webp;*.gif;*.mp4;*.webm"},
			{DisplayName: "Videos (*.mp4;*.webm)", Pattern: "*.mp4;*.webm"},
			{DisplayName: "Images (*.png;*.jpg;*.jpeg;*.webp;*.gif)", Pattern: "*.png;*.jpg;*.jpeg;*.webp;*.gif"},
		},
	})
	if err == nil && strings.TrimSpace(picked) != "" {
		a.allowLocalPath(picked)
	}
	return picked, err
}

func (a *App) SaveConfig(cfg AppConfig) (AppConfig, error) {
	a.mu.Lock()
	// Preserve stored auth & list fields BEFORE normalizeConfig converts nil slices to empty slices
	cfg.ServerHost = a.config.ServerHost
	cfg.ServerPort = a.config.ServerPort
	cfg.Username = a.config.Username
	cfg.SavedPassword = a.config.SavedPassword
	cfg.RememberLogin = a.config.RememberLogin
	if cfg.StarredKeys == nil {
		cfg.StarredKeys = append([]string{}, a.config.StarredKeys...)
	}
	if cfg.PinnedConvos == nil {
		cfg.PinnedConvos = append([]string{}, a.config.PinnedConvos...)
	}
	if cfg.MutedConvos == nil {
		cfg.MutedConvos = append([]string{}, a.config.MutedConvos...)
	}
	normalizeConfig(&cfg)
	if wp := strings.TrimSpace(cfg.ChatWallpaper); wp != "" && wp != a.config.ChatWallpaper {
		prevWP := a.config.ChatWallpaper
		a.mu.Unlock()
		allowed := a.isAllowedLocalPath(wp)
		a.mu.Lock()
		if !allowed {
			cfg.ChatWallpaper = prevWP
		}
	}
	prereleaseChanged := cfg.IncludePrereleases != a.config.IncludePrereleases
	if prereleaseChanged {
		a.lastUpdate = nil
	}
	a.config = cfg
	profDir := a.profileDir
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.WindowSetAlwaysOnTop(a.ctx, cfg.AlwaysOnTop)
	}
	SetWindowsAutoStart(cfg.AutoStart)
	a.PreviewAppIcon(cfg.Theme, cfg.Accent)
	if err := saveConfigWithProfile(cfg, profDir); err != nil {
		return cfg, err
	}
	if prereleaseChanged && cfg.AutoCheckUpdates {
		go a.checkAndEmitUpdate()
	}
	safe := cfg
	safe.SavedPassword = ""
	return safe, nil
}

func (a *App) PreviewAppIcon(theme, accent string) {
	a.mu.RLock()
	tray := a.tray
	a.mu.RUnlock()
	if tray != nil {
		go tray.SetDynamicIcon("Outpost Phoenix", theme, accent)
	}
}

func (a *App) CheckForUpdates() UpdateInfo {
	a.mu.RLock()
	includePre := a.config.IncludePrereleases
	a.mu.RUnlock()
	info := fetchLatestReleaseInfo(includePre)
	a.mu.Lock()
	a.lastUpdate = &info
	a.mu.Unlock()
	return info
}

func (a *App) InstallUpdate(_ string) error {
	a.mu.RLock()
	var cached *UpdateInfo
	if a.lastUpdate != nil {
		cp := *a.lastUpdate
		cached = &cp
	}
	includePre := a.config.IncludePrereleases
	a.mu.RUnlock()

	if cached == nil || strings.TrimSpace(cached.DownloadURL) == "" {
		info := fetchLatestReleaseInfo(includePre)
		if info.Error != "" {
			return fmt.Errorf("update check failed: %s", info.Error)
		}
		a.mu.Lock()
		a.lastUpdate = &info
		a.mu.Unlock()
		cached = &info
	}
	if !cached.HasUpdate || strings.TrimSpace(cached.DownloadURL) == "" {
		return fmt.Errorf("no verified update available")
	}
	return downloadAndApplyUpdate(a.ctx, cached.DownloadURL, a.prepareForUpdateExit)
}

func (a *App) OpenExternalURL(rawURL string) {
	if a.ctx != nil && isAllowedExternalURL(rawURL) {
		runtime.BrowserOpenURL(a.ctx, strings.TrimSpace(rawURL))
	}
}

func (a *App) OpenFile(filePath string) error {
	if strings.TrimSpace(filePath) == "" {
		return fmt.Errorf("empty file path")
	}
	clean := filepath.Clean(strings.TrimSpace(filePath))
	if !a.isAllowedLocalPath(clean) {
		if resolved := a.resolveLocalImagePath(filePath); resolved != "" {
			clean = resolved
		} else {
			return fmt.Errorf("file path not allowed")
		}
	}
	if _, err := os.Stat(clean); err != nil {
		return fmt.Errorf("file not found: %s", clean)
	}
	return openLocalFile(clean)
}

func (a *App) OpenFileLocation(filePath string) error {
	if strings.TrimSpace(filePath) == "" {
		return fmt.Errorf("empty file path")
	}
	clean := filepath.Clean(strings.TrimSpace(filePath))
	if !a.isAllowedLocalPath(clean) {
		if resolved := a.resolveLocalImagePath(filePath); resolved != "" {
			clean = resolved
		} else {
			return fmt.Errorf("file path not allowed")
		}
	}
	return revealLocalFile(clean)
}

func (a *App) CopyFileToClipboard(filePath string) error {
	if strings.TrimSpace(filePath) == "" {
		return fmt.Errorf("empty file path")
	}
	clean := filepath.Clean(strings.TrimSpace(filePath))
	if !a.isAllowedLocalPath(clean) {
		if resolved := a.resolveLocalImagePath(filePath); resolved != "" {
			clean = resolved
		} else {
			return fmt.Errorf("file path not allowed")
		}
	}
	if _, err := os.Stat(clean); err != nil {
		return fmt.Errorf("file not found on disk")
	}
	return copyFileToWindowsClipboard(clean)
}

func (a *App) resolveLocalImagePath(filePath string) string {
	raw := strings.TrimSpace(filePath)
	if raw == "" || hasControlOrNul(raw) || isUNCPath(raw) {
		return ""
	}
	clean := filepath.Clean(raw)
	if a.isAllowedLocalPath(clean) {
		if info, err := os.Stat(clean); err == nil && !info.IsDir() {
			return clean
		}
	}
	base := filepath.Base(clean)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return ""
	}
	a.mu.RLock()
	prof := a.profileDir
	a.mu.RUnlock()

	searchRoots := []string{
		resolveSharedFilesDir(prof, "Received Files", "Outpost Phoenix"),
		resolveSharedFilesDir(prof, "Screenshots", "OutpostPhoenix-Screenshots"),
	}
	if prof != "" {
		searchRoots = append(searchRoots, filepath.Join(prof, "Received Files"), filepath.Join(prof, "Screenshots"))
	}
	seen := make(map[string]bool)
	for _, root := range searchRoots {
		root = filepath.Clean(root)
		if root == "" || seen[root] {
			continue
		}
		seen[root] = true
		direct := filepath.Join(root, base)
		if info, err := os.Stat(direct); err == nil && !info.IsDir() {
			return direct
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for i := len(entries) - 1; i >= 0; i-- {
			if !entries[i].IsDir() {
				continue
			}
			cand := filepath.Join(root, entries[i].Name(), base)
			if info, err := os.Stat(cand); err == nil && !info.IsDir() {
				return cand
			}
		}
	}
	return ""
}

func (a *App) GetImageDataURL(filePath string) (string, error) {
	if strings.TrimSpace(filePath) == "" {
		return "", fmt.Errorf("empty path")
	}
	resolved := a.resolveLocalImagePath(filePath)
	if resolved == "" {
		return "", fmt.Errorf("image file not found")
	}
	ext := strings.ToLower(filepath.Ext(resolved))
	var fallbackMime string
	switch ext {
	case ".png":
		fallbackMime = "image/png"
	case ".jpg", ".jpeg", ".jfif":
		fallbackMime = "image/jpeg"
	case ".gif":
		fallbackMime = "image/gif"
	case ".webp":
		fallbackMime = "image/webp"
	case ".bmp":
		fallbackMime = "image/bmp"
	case ".avif":
		fallbackMime = "image/avif"
	case ".ico":
		fallbackMime = "image/x-icon"
	case ".svg":
		fallbackMime = "image/svg+xml"
	default:
		return "", fmt.Errorf("not an image")
	}
	info, err := os.Stat(resolved)
	if err != nil || info.IsDir() || info.Size() == 0 || info.Size() > 25*1024*1024 {
		return "", fmt.Errorf("image unavailable or too large")
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return "", err
	}
	mime := fallbackMime
	if ext != ".svg" {
		if detected := http.DetectContentType(data); strings.HasPrefix(detected, "image/") {
			mime = detected
		}
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func (a *App) GetTextFileContent(path string) (string, error) {
	clean := filepath.Clean(strings.TrimSpace(path))
	if !a.isAllowedLocalPath(clean) {
		if resolved := a.resolveLocalImagePath(path); resolved != "" {
			clean = resolved
		} else {
			return "", fmt.Errorf("file path not allowed")
		}
	}
	info, err := os.Stat(clean)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("path is a directory")
	}
	if info.Size() > 256*1024 {
		return "", fmt.Errorf("file too large for preview (>256 KB)")
	}
	data, err := os.ReadFile(clean)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (a *App) SavePastedFile(fileName, dataBase64 string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(dataBase64))
	if err != nil {
		return "", fmt.Errorf("invalid base64 data: %w", err)
	}
	if len(raw) == 0 {
		return "", fmt.Errorf("empty pasted file")
	}
	if len(raw) > 100*1024*1024 {
		return "", fmt.Errorf("pasted file exceeds 100 MB limit")
	}
	a.mu.RLock()
	prof := a.profileDir
	a.mu.RUnlock()
	dir := resolveSharedFilesDir(prof, "Screenshots", "OutpostPhoenix-Screenshots")
	safe := filepath.Base(strings.TrimSpace(fileName))
	if safe == "" || safe == "." || safe == string(filepath.Separator) {
		safe = "clipboard.png"
	}
	outPath := filepath.Join(dir, fmt.Sprintf("%d_%s_%s", time.Now().UnixNano(), generateHexID(2), safe))
	if err := os.WriteFile(outPath, raw, 0o644); err != nil {
		return "", err
	}
	a.allowLocalPath(outPath)
	return outPath, nil
}

func (a *App) RequestFileFetch(msgID string) (string, error) {
	a.mu.RLock()
	client := a.xmpp
	connected := a.status.Connected
	a.mu.RUnlock()
	if client == nil || !connected {
		return "", fmt.Errorf("not connected")
	}
	return client.RequestFileFetch(msgID)
}

func (a *App) handleXMPPFileFetchServe(ev XMPPFileFetchServeEvent) {
	msgID := strings.TrimSpace(ev.MsgID)
	requester := strings.TrimSpace(ev.Requester)
	if msgID == "" || requester == "" {
		return
	}
	var filePath string
	a.mu.RLock()
	client := a.xmpp
	for i := len(a.messages) - 1; i >= 0; i-- {
		m := a.messages[i]
		if strings.EqualFold(strings.TrimSpace(m.MessageID), msgID) && strings.TrimSpace(m.FilePath) != "" {
			filePath = strings.TrimSpace(m.FilePath)
			break
		}
	}
	a.mu.RUnlock()
	if client == nil || filePath == "" {
		return
	}
	if !a.isAllowedLocalPath(filePath) {
		return
	}
	if info, err := os.Stat(filePath); err != nil || info.IsDir() {
		return
	}
	_ = client.ServeFileForFetch(requester, filePath, msgID, ev.IsRoom, ev.RoomKey)
}

func (a *App) MarkMessagesRead(targetKey, targetName string, isRoom bool, msgIDs []string) int {
	if len(msgIDs) == 0 {
		return 0
	}
	a.mu.RLock()
	client := a.xmpp
	connected := a.status.Connected
	a.mu.RUnlock()
	if client == nil || !connected {
		return 0
	}
	toJID := a.resolveTargetJID(targetName, targetKey, isRoom)
	if toJID == "" {
		return 0
	}
	// Cap to most recent 25 IDs per batch to avoid flooding on old threads
	if len(msgIDs) > 25 {
		msgIDs = msgIDs[len(msgIDs)-25:]
	}
	sent := 0
	var toSend []string
	tablesByID := make(map[string]string)
	a.mu.RLock()
	for _, id := range msgIDs {
		id = strings.TrimSpace(id)
		if id == "" || a.sentReadIDs[id] {
			continue
		}
		toSend = append(toSend, id)
	}
	for _, m := range a.messages {
		if _, ok := tablesByID[m.MessageID]; !ok {
			tablesByID[m.MessageID] = strings.TrimSpace(m.Table)
		}
	}
	a.mu.RUnlock()

	acked := make(map[string]bool, len(toSend))
	// Official MessageAcknowledgement.SendDisplayedReport batches ids comma-joined per table.
	groups := make(map[string][]string)
	var groupOrder []string
	for _, id := range toSend {
		tbl := tablesByID[id]
		if _, ok := groups[tbl]; !ok {
			groupOrder = append(groupOrder, tbl)
		}
		groups[tbl] = append(groups[tbl], id)
	}
	for _, tbl := range groupOrder {
		ids := groups[tbl]
		if err := client.SendReadReceipt(toJID, strings.Join(ids, ","), tbl, isRoom); err == nil {
			for _, id := range ids {
				acked[id] = true
				sent++
			}
		}
	}
	if len(acked) > 0 {
		const maxSentReadIDs = 5000
		type readMark struct{ table, msgID string }
		var marks []readMark
		a.mu.Lock()
		if a.sentReadIDs == nil {
			a.sentReadIDs = make(map[string]bool)
		}
		for id := range acked {
			if !a.sentReadIDs[id] {
				a.sentReadIDs[id] = true
				a.sentReadOrder = append(a.sentReadOrder, id)
			}
		}
		for len(a.sentReadOrder) > maxSentReadIDs {
			oldest := a.sentReadOrder[0]
			a.sentReadOrder = a.sentReadOrder[1:]
			delete(a.sentReadIDs, oldest)
		}
		profDir := a.profileDir
		username := a.auth.Username
		for i := range a.messages {
			if acked[a.messages[i].MessageID] && a.messages[i].IsUnread {
				a.messages[i].IsUnread = false
				marks = append(marks, readMark{table: a.messages[i].Table, msgID: a.messages[i].MessageID})
			}
		}
		a.mu.Unlock()
		if len(marks) > 0 {
			go func() {
				for _, mk := range marks {
					updateOMLogRead(profDir, username, mk.table, mk.msgID)
				}
			}()
		}
	}
	return sent
}

func (a *App) DismissNotification() {
	a.mu.RLock()
	tray := a.tray
	a.mu.RUnlock()
	if tray != nil {
		tray.DismissToast()
	}
}

func (a *App) SetUnreadBadge(count int) {
	a.mu.RLock()
	tray := a.tray
	a.mu.RUnlock()
	if tray != nil {
		tray.SetUnreadBadge(count)
	}
}

type ExportConversationRequest struct {
	ConvoKey string `json:"convoKey"`
	Title    string `json:"title"`
	Format   string `json:"format"` // "md" or "json"
}

type ExportConversationResult struct {
	OK        bool   `json:"ok"`
	Path      string `json:"path,omitempty"`
	Count     int    `json:"count"`
	Cancelled bool   `json:"cancelled,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

type exportedConversationMessage struct {
	Date           string `json:"date"`
	Time           string `json:"time"`
	From           string `json:"from"`
	To             string `json:"to"`
	IsOutgoing     bool   `json:"isOutgoing"`
	MessageID      string `json:"messageId"`
	ReplyMessageID string `json:"replyMessageId,omitempty"`
	Message        string `json:"message"`
	IsFile         bool   `json:"isFile,omitempty"`
	FileName       string `json:"fileName,omitempty"`
	IsEdit         bool   `json:"isEdit,omitempty"`
	IsStarred      bool   `json:"isStarred,omitempty"`
	ReactedUsers   string `json:"reactedUsers,omitempty"`
}

type exportedConversationJSON struct {
	Title      string                        `json:"title"`
	ExportedAt string                        `json:"exportedAt"`
	Count      int                           `json:"count"`
	Messages   []exportedConversationMessage `json:"messages"`
}

var exportEntityReplacer = strings.NewReplacer(
	"&lt;", "<",
	"&gt;", ">",
	"&amp;", "&",
)

func unescapeExportBody(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	return exportEntityReplacer.Replace(s)
}

func formatConversationExport(title, format string, msgs []Message) ([]byte, error) {
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		cleanTitle = "Conversation"
	}
	fmtLower := strings.ToLower(strings.TrimSpace(format))
	exportedAt := time.Now().UTC().Format(time.RFC3339)

	switch fmtLower {
	case "md":
		var b strings.Builder
		b.WriteString("# ")
		b.WriteString(cleanTitle)
		b.WriteString("\n\nExported: ")
		b.WriteString(exportedAt)
		b.WriteString("\n")

		currentDate := ""
		for _, m := range msgs {
			d := strings.TrimSpace(m.Date)
			if d == "" {
				d = "Unknown date"
			}
			if d != currentDate {
				currentDate = d
				b.WriteString("\n## ")
				b.WriteString(currentDate)
				b.WriteString("\n\n")
			}

			sender := strings.TrimSpace(m.From)
			if sender == "" {
				sender = "Unknown"
			}
			tm := strings.TrimSpace(m.Time)
			if tm != "" {
				fmt.Fprintf(&b, "**%s** (%s): ", sender, tm)
			} else {
				fmt.Fprintf(&b, "**%s**: ", sender)
			}

			var parts []string
			if rid := strings.TrimSpace(m.ReplyMessageID); rid != "" {
				parts = append(parts, fmt.Sprintf("[Reply to %s]", rid))
			}
			if m.IsFile {
				fn := strings.TrimSpace(m.FileName)
				if fn != "" {
					parts = append(parts, fmt.Sprintf("[File: %s]", fn))
				} else {
					parts = append(parts, "[File]")
				}
			}
			if body := strings.TrimSpace(unescapeExportBody(m.Message)); body != "" {
				parts = append(parts, body)
			}
			b.WriteString(strings.Join(parts, " "))
			b.WriteString("\n")
		}
		return []byte(b.String()), nil

	case "json":
		out := exportedConversationJSON{
			Title:      cleanTitle,
			ExportedAt: exportedAt,
			Count:      len(msgs),
			Messages:   make([]exportedConversationMessage, 0, len(msgs)),
		}
		for _, m := range msgs {
			out.Messages = append(out.Messages, exportedConversationMessage{
				Date:           m.Date,
				Time:           m.Time,
				From:           m.From,
				To:             m.To,
				IsOutgoing:     m.IsOutgoing,
				MessageID:      m.MessageID,
				ReplyMessageID: m.ReplyMessageID,
				Message:        unescapeExportBody(m.Message),
				IsFile:         m.IsFile,
				FileName:       m.FileName,
				IsEdit:         m.IsEdit,
				IsStarred:      m.IsStarred,
				ReactedUsers:   m.ReactedUsers,
			})
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil

	default:
		return nil, fmt.Errorf("unsupported export format %q", format)
	}
}

func sanitizeExportFilename(title string) string {
	s := strings.TrimSpace(title)
	if s == "" {
		return "conversation"
	}
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			if !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
			continue
		}
		if r == ' ' || r == '\t' {
			if !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
			continue
		}
		b.WriteRune(r)
		prevDash = false
	}
	cleaned := strings.Trim(b.String(), "-. ")
	if cleaned == "" {
		return "conversation"
	}
	if utf8.RuneCountInString(cleaned) > 64 {
		runes := []rune(cleaned)
		cleaned = strings.TrimRight(string(runes[:64]), "-. ")
	}
	if cleaned == "" {
		return "conversation"
	}
	return cleaned
}

func (a *App) ExportConversation(req ExportConversationRequest) (ExportConversationResult, error) {
	convoKey := strings.TrimSpace(req.ConvoKey)
	if convoKey == "" {
		err := fmt.Errorf("conversation key is required")
		return ExportConversationResult{OK: false, Detail: err.Error()}, err
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "md"
	}
	if format != "md" && format != "json" {
		err := fmt.Errorf("unsupported export format %q", req.Format)
		return ExportConversationResult{OK: false, Detail: err.Error()}, err
	}
	if a.ctx == nil {
		err := fmt.Errorf("application window is not ready")
		return ExportConversationResult{OK: false, Detail: err.Error()}, err
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = convoKey
	}

	a.mu.RLock()
	matched := make([]Message, 0, 64)
	for _, m := range a.messages {
		if strings.EqualFold(strings.TrimSpace(m.ConvoKey), convoKey) {
			matched = append(matched, m)
		}
	}
	a.mu.RUnlock()

	sort.SliceStable(matched, func(i, j int) bool {
		if matched[i].Date != matched[j].Date {
			return matched[i].Date < matched[j].Date
		}
		if matched[i].Time != matched[j].Time {
			return matched[i].Time < matched[j].Time
		}
		return matched[i].LogID < matched[j].LogID
	})

	var filters []runtime.FileFilter
	if format == "json" {
		filters = []runtime.FileFilter{{DisplayName: "JSON (*.json)", Pattern: "*.json"}}
	} else {
		filters = []runtime.FileFilter{{DisplayName: "Markdown (*.md)", Pattern: "*.md"}}
	}
	defaultName := fmt.Sprintf("%s-%s.%s", sanitizeExportFilename(title), time.Now().Format("2006-01-02"), format)
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export Conversation",
		DefaultFilename: defaultName,
		Filters:         filters,
	})
	if err != nil {
		return ExportConversationResult{OK: false, Detail: err.Error()}, err
	}
	savePath = strings.TrimSpace(savePath)
	if savePath == "" {
		return ExportConversationResult{OK: false, Cancelled: true}, nil
	}

	data, err := formatConversationExport(title, format, matched)
	if err != nil {
		return ExportConversationResult{OK: false, Detail: err.Error()}, err
	}
	if err := writeFileAtomic(savePath, data, 0o644); err != nil {
		return ExportConversationResult{OK: false, Detail: err.Error()}, err
	}
	return ExportConversationResult{
		OK:    true,
		Path:  savePath,
		Count: len(matched),
	}, nil
}

func (a *App) NotifyUser(title, body string, urgent bool, convoKey string) {
	a.mu.Lock()
	tray := a.tray
	enabled := a.config.DesktopNotifications
	compact := !a.config.NotificationPreview
	dnd := a.config.DoNotDisturb
	flash := a.config.FlashTaskbar
	if convoKey != "" {
		a.lastNotifConvo = convoKey
	}
	a.mu.Unlock()
	if dnd || (!enabled && !urgent) {
		return
	}
	if tray != nil {
		tray.Notify(title, body, urgent, compact)
	}
	if flash || urgent {
		FlashAppWindow("Outpost Phoenix", urgent)
	}
}

func (a *App) PopWindowForBuzz() {
	if a.ctx == nil {
		return
	}
	a.mu.RLock()
	enabled := a.config.BuzzBringToFront
	dnd := a.config.DoNotDisturb
	alwaysOnTop := a.config.AlwaysOnTop
	wasMax := a.wasMaximized
	a.mu.RUnlock()
	if !enabled || dnd {
		return
	}
	go func() {
		if runtime.WindowIsMinimised(a.ctx) {
			runtime.WindowUnminimise(a.ctx)
		}
		runtime.WindowShow(a.ctx)
		if wasMax && !runtime.WindowIsMaximised(a.ctx) {
			runtime.WindowMaximise(a.ctx)
		}
		ForcePopWindowToFront("Outpost Phoenix", alwaysOnTop)
	}()
}

func (a *App) ShakeWindow() {
	if a.ctx == nil {
		return
	}
	a.mu.RLock()
	bringToFront := a.config.BuzzBringToFront
	dnd := a.config.DoNotDisturb
	alwaysOnTop := a.config.AlwaysOnTop
	a.mu.RUnlock()
	go func() {
		if bringToFront && !dnd {
			if runtime.WindowIsMinimised(a.ctx) {
				runtime.WindowUnminimise(a.ctx)
			}
			runtime.WindowShow(a.ctx)
			ForcePopWindowToFront("Outpost Phoenix", alwaysOnTop)
		}
		FlashAppWindow("Outpost Phoenix", true)
		if runtime.WindowIsMaximised(a.ctx) {
			return
		}
		x, y := runtime.WindowGetPosition(a.ctx)
		offsets := []int{-12, 12, -10, 10, -7, 7, -4, 4, 0}
		for _, dx := range offsets {
			runtime.WindowSetPosition(a.ctx, x+dx, y)
			time.Sleep(36 * time.Millisecond)
		}
	}()
}

func (a *App) MinimizeWindow() {
	if a.ctx != nil {
		runtime.WindowMinimise(a.ctx)
	}
}

func (a *App) ToggleMaximizeWindow() {
	if a.ctx != nil {
		runtime.WindowToggleMaximise(a.ctx)
	}
}

func (a *App) CloseApp() {
	if a.ctx == nil {
		return
	}
	a.mu.RLock()
	closeToTray := a.config.CloseToTray
	a.mu.RUnlock()
	if closeToTray {
		wasMax := runtime.WindowIsMaximised(a.ctx)
		a.mu.Lock()
		a.wasMaximized = wasMax
		a.mu.Unlock()
		runtime.WindowHide(a.ctx)
		return
	}
	a.QuitApp()
}

func (a *App) QuitApp() {
	a.mu.Lock()
	a.quitting = true
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

const maxUnfurlCacheEntries = 256

func (a *App) SearchServerMessages(req ServerSearchRequest) ([]ServerSearchItem, error) {
	var results []ServerSearchItem
	if err := a.withXMPPRetry(6*time.Second, func(client *XMPPClient) error {
		var err error
		results, err = client.SearchMessages(req)
		return err
	}); err != nil {
		return nil, err
	}
	if results == nil {
		results = []ServerSearchItem{}
	}
	return results, nil
}

func (a *App) UnfurlURL(rawURL string) (LinkPreview, error) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return LinkPreview{}, fmt.Errorf("empty URL")
	}
	a.unfurlMu.Lock()
	if a.unfurlCache != nil {
		if cached, ok := a.unfurlCache[u]; ok {
			a.unfurlMu.Unlock()
			return cached, nil
		}
	}
	a.unfurlMu.Unlock()

	var preview LinkPreview
	err := a.withXMPPRetry(6*time.Second, func(client *XMPPClient) error {
		var ferr error
		preview, ferr = client.UnfurlURL(u)
		return ferr
	})
	if err != nil {
		return LinkPreview{}, err
	}

	a.unfurlMu.Lock()
	if a.unfurlCache == nil {
		a.unfurlCache = make(map[string]LinkPreview)
	}
	if _, exists := a.unfurlCache[u]; !exists {
		if len(a.unfurlCacheOrder) >= maxUnfurlCacheEntries {
			evict := a.unfurlCacheOrder[0]
			a.unfurlCacheOrder = a.unfurlCacheOrder[1:]
			delete(a.unfurlCache, evict)
		}
		a.unfurlCacheOrder = append(a.unfurlCacheOrder, u)
	}
	a.unfurlCache[u] = preview
	a.unfurlMu.Unlock()
	return preview, nil
}

func (a *App) ChangeMyPassword(currentPassword, newPassword string) (SendResult, error) {
	if currentPassword == "" || newPassword == "" {
		err := fmt.Errorf("current and new passwords are required")
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	if err := a.withXMPPRetry(6*time.Second, func(client *XMPPClient) error {
		return client.ChangePassword(currentPassword, newPassword)
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	a.mu.Lock()
	a.lastPassword = newPassword
	var cfgToSave AppConfig
	var profDir string
	shouldSave := false
	if a.config.RememberLogin {
		a.config.SavedPassword = newPassword
		cfgToSave = a.config
		profDir = a.profileDir
		shouldSave = true
	}
	a.mu.Unlock()
	if shouldSave {
		_ = saveConfigWithProfile(cfgToSave, profDir)
	}
	return SendResult{OK: true, Detail: "Password updated", Method: "xmpp"}, nil
}

func (a *App) ListMySessions() ([]ActiveSession, error) {
	var sessions []ActiveSession
	if err := a.withXMPPRetry(6*time.Second, func(client *XMPPClient) error {
		var err error
		sessions, err = client.ListSessions()
		return err
	}); err != nil {
		return nil, err
	}
	if sessions == nil {
		sessions = []ActiveSession{}
	}
	return sessions, nil
}

func (a *App) RevokeMySession(sessionID string) (SendResult, error) {
	sid := strings.TrimSpace(sessionID)
	if sid == "" {
		err := fmt.Errorf("missing session ID")
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	if err := a.withXMPPRetry(6*time.Second, func(client *XMPPClient) error {
		return client.RevokeSession(sid)
	}); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	return SendResult{OK: true, Detail: "Session revoked", Method: "xmpp"}, nil
}
