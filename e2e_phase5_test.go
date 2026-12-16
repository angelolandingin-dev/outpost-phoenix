package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Phase 5 live E2E tests against outpost-server. They only run when
// OUTPOST_E2E_SERVER is set (for example "127.0.0.1:15121"); normal test runs
// skip them. Credentials are configurable through:
//
//	OUTPOST_E2E_USER_A / OUTPOST_E2E_PASS_A  (default admin / admin)
//	OUTPOST_E2E_USER_B / OUTPOST_E2E_PASS_B  (default bob / bob)

type e2eRoomPhoto struct {
	RoomBare string
	Key      string
	RSID     int64
}

type e2eInbox struct {
	mu           sync.Mutex
	messages     []Message
	rosters      [][]Contact
	roomPresence []XMPPRoomPresenceEvent
	roomConfigs  []XMPPRoomConfigEvent
	roomInvites  []XMPPRoomInviteEvent
	pins         []XMPPPinEvent
	stars        []XMPPStarEvent
	presences    []XMPPPresenceEvent
	reactions    []XMPPReactionEvent
	replaces     []XMPPReplaceEvent
	roomPhotos   []e2eRoomPhoto
}

func e2eEnvOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func e2eServerConfig(t *testing.T) (string, int) {
	t.Helper()
	raw := strings.TrimSpace(os.Getenv("OUTPOST_E2E_SERVER"))
	if raw == "" {
		t.Skip("OUTPOST_E2E_SERVER not set (e.g. OUTPOST_E2E_SERVER=127.0.0.1:15121)")
	}
	if raw == "1" || strings.EqualFold(raw, "true") {
		raw = "127.0.0.1:15121"
	}
	raw = strings.TrimPrefix(raw, "tcp://")
	if host, portStr, err := net.SplitHostPort(raw); err == nil {
		port, perr := strconv.Atoi(portStr)
		if perr != nil || port <= 0 {
			t.Fatalf("invalid OUTPOST_E2E_SERVER port %q", portStr)
		}
		return host, port
	}
	if strings.Contains(raw, ":") {
		t.Fatalf("invalid OUTPOST_E2E_SERVER %q (want host:port)", raw)
	}
	return raw, 15121
}

func (in *e2eInbox) callbacks() XMPPCallbacks {
	return XMPPCallbacks{
		OnRoster: func(cs []Contact) {
			cp := append([]Contact(nil), cs...)
			in.mu.Lock()
			in.rosters = append(in.rosters, cp)
			in.mu.Unlock()
		},
		OnMessage: func(m Message) {
			in.mu.Lock()
			in.messages = append(in.messages, m)
			in.mu.Unlock()
		},
		OnRoomInvite: func(ev XMPPRoomInviteEvent) {
			in.mu.Lock()
			in.roomInvites = append(in.roomInvites, ev)
			in.mu.Unlock()
		},
		OnRoomPresence: func(ev XMPPRoomPresenceEvent) {
			in.mu.Lock()
			in.roomPresence = append(in.roomPresence, ev)
			in.mu.Unlock()
		},
		OnRoomConfig: func(ev XMPPRoomConfigEvent) {
			in.mu.Lock()
			in.roomConfigs = append(in.roomConfigs, ev)
			in.mu.Unlock()
		},
		OnPinMessage: func(ev XMPPPinEvent) {
			in.mu.Lock()
			in.pins = append(in.pins, ev)
			in.mu.Unlock()
		},
		OnStarMessage: func(ev XMPPStarEvent) {
			in.mu.Lock()
			in.stars = append(in.stars, ev)
			in.mu.Unlock()
		},
		OnPresence: func(ev XMPPPresenceEvent) {
			in.mu.Lock()
			in.presences = append(in.presences, ev)
			in.mu.Unlock()
		},
		OnReaction: func(ev XMPPReactionEvent) {
			in.mu.Lock()
			in.reactions = append(in.reactions, ev)
			in.mu.Unlock()
		},
		OnReplace: func(ev XMPPReplaceEvent) {
			in.mu.Lock()
			in.replaces = append(in.replaces, ev)
			in.mu.Unlock()
		},
		OnRoomPhotoKey: func(roomBare, photoKey string, rsid int64) {
			in.mu.Lock()
			in.roomPhotos = append(in.roomPhotos, e2eRoomPhoto{RoomBare: roomBare, Key: photoKey, RSID: rsid})
			in.mu.Unlock()
		},
	}
}

func (in *e2eInbox) messagesSnapshot() []Message {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]Message(nil), in.messages...)
}

func (in *e2eInbox) pinSnapshot() []XMPPPinEvent {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]XMPPPinEvent(nil), in.pins...)
}

func (in *e2eInbox) starSnapshot() []XMPPStarEvent {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]XMPPStarEvent(nil), in.stars...)
}

func (in *e2eInbox) presenceSnapshot() []XMPPPresenceEvent {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]XMPPPresenceEvent(nil), in.presences...)
}

func (in *e2eInbox) reactionSnapshot() []XMPPReactionEvent {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]XMPPReactionEvent(nil), in.reactions...)
}

func (in *e2eInbox) replaceSnapshot() []XMPPReplaceEvent {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]XMPPReplaceEvent(nil), in.replaces...)
}

func (in *e2eInbox) roomPhotoSnapshot() []e2eRoomPhoto {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]e2eRoomPhoto(nil), in.roomPhotos...)
}

func (in *e2eInbox) roomPresenceSnapshot() []XMPPRoomPresenceEvent {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]XMPPRoomPresenceEvent(nil), in.roomPresence...)
}

func (in *e2eInbox) roomConfigSnapshot() []XMPPRoomConfigEvent {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]XMPPRoomConfigEvent(nil), in.roomConfigs...)
}

func (in *e2eInbox) roomInviteSnapshot() []XMPPRoomInviteEvent {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]XMPPRoomInviteEvent(nil), in.roomInvites...)
}

func (in *e2eInbox) hasRoster() bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	for i := len(in.rosters) - 1; i >= 0; i-- {
		if len(in.rosters[i]) > 0 {
			return true
		}
	}
	return false
}

func e2eWait(t *testing.T, timeout time.Duration, desc string, cond func() bool) {
	t.Helper()
	if !e2ePoll(timeout, cond) {
		t.Fatalf("timed out after %s waiting for %s", timeout, desc)
	}
}

func e2ePoll(timeout time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for {
		if cond() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func e2eLogin(t *testing.T, host string, port int, user, pass, selfName, profileDir string) (*XMPPClient, *e2eInbox) {
	t.Helper()
	inbox := &e2eInbox{}
	c, err := DialAndLoginXMPP(XMPPCredentials{
		Host: host, Port: port, Username: user, Password: pass,
		SelfName: selfName, ProfileDir: profileDir,
	}, inbox.callbacks())
	if err != nil {
		t.Fatalf("E2E login %q at %s:%d failed: %v", user, host, port, err)
	}
	t.Cleanup(c.Close)
	return c, inbox
}

func e2eWaitRoster(t *testing.T, client *XMPPClient, inbox *e2eInbox, desc string) {
	t.Helper()
	e2eWait(t, 8*time.Second, desc+" roster", inbox.hasRoster)
}

func TestPhase5E2ERooms(t *testing.T) {
	host, port := e2eServerConfig(t)
	userA, passA := e2eEnvOr("OUTPOST_E2E_USER_A", "admin"), e2eEnvOr("OUTPOST_E2E_PASS_A", "admin")
	userB, passB := e2eEnvOr("OUTPOST_E2E_USER_B", "bob"), e2eEnvOr("OUTPOST_E2E_PASS_B", "bob")
	profA := ensureOMProfileDir(t.TempDir(), userA)
	profB := ensureOMProfileDir(t.TempDir(), userB)

	alice, aliceIn := e2eLogin(t, host, port, userA, passA, userA, profA)
	bob, bobIn := e2eLogin(t, host, port, userB, passB, userB, profB)
	e2eWaitRoster(t, alice, aliceIn, "Alice")
	e2eWaitRoster(t, bob, bobIn, "Bob")

	aliceUID := jidLocalPart(bareJID(alice.myJID))
	bobUID := jidLocalPart(bareJID(bob.myJID))
	bobBare := bareJID(bob.myJID)
	domain := jidDomain(alice.myJID)
	if domain == "" {
		t.Fatalf("Alice bound JID %q has no domain", alice.myJID)
	}
	bobName := strings.TrimSpace(bob.SelfDisplayName())
	if bobName == "" {
		bobName = userB
	}
	bobNick := bob.roomOccupantNick()
	roomName := "Phase 5 E2E " + time.Now().Format("150405.000")
	roomJID := fmt.Sprintf("e2e_%d@conference.%s", time.Now().UnixNano(), domain)

	if err := alice.CreateGroupChat(roomJID, roomName, aliceUID, []string{aliceUID, bobUID}, []GroupInviteTarget{{
		JID: bobBare, DisplayName: bobName,
	}}); err != nil {
		t.Fatalf("CreateGroupChat(%s): %v", roomJID, err)
	}

	e2eWait(t, 10*time.Second, "Bob room invite", func() bool {
		for _, ev := range bobIn.roomInviteSnapshot() {
			if strings.EqualFold(bareJID(ev.RoomJID), roomJID) {
				return true
			}
		}
		return false
	})

	aliceNick := alice.roomOccupantNick()
	e2eWait(t, 10*time.Second, "Alice room join presence from Bob", func() bool {
		for _, ev := range aliceIn.roomPresenceSnapshot() {
			if !strings.EqualFold(bareJID(ev.RoomJID), roomJID) || !ev.Available {
				continue
			}
			nick := strings.TrimSpace(ev.Nick)
			if nick == "" {
				continue
			}
			if strings.EqualFold(nick, aliceNick) || strings.EqualFold(nick, aliceUID) {
				continue
			}
			return true
		}
		return false
	})
	e2eWait(t, 10*time.Second, "Bob room presence", func() bool {
		for _, ev := range bobIn.roomPresenceSnapshot() {
			if strings.EqualFold(bareJID(ev.RoomJID), roomJID) && ev.Available {
				if n := strings.TrimSpace(ev.Nick); n == "" || strings.EqualFold(n, bobNick) || strings.EqualFold(n, bobUID) {
					continue
				}
				return true
			}
		}
		// Some servers echo only the joiner's own presence; accept that as joined too.
		for _, ev := range bobIn.roomPresenceSnapshot() {
			if strings.EqualFold(bareJID(ev.RoomJID), roomJID) && ev.Available {
				return true
			}
		}
		return false
	})

	roomTextA := "phase5 room hello from Alice " + time.Now().Format("15:04:05.000")
	if _, err := alice.SendChat(roomJID, roomTextA, "", true, false, 0); err != nil {
		t.Fatalf("Alice room SendChat: %v", err)
	}
	e2eWait(t, 10*time.Second, "Bob receives Alice room message", func() bool {
		for _, m := range bobIn.messagesSnapshot() {
			if m.IsChatroom && strings.TrimSpace(m.Message) == roomTextA && strings.EqualFold(bareJID(m.ChatKey), roomJID) {
				return true
			}
		}
		return false
	})

	roomTextB := "phase5 room reply from Bob " + time.Now().Format("15:04:05.000")
	if _, err := bob.SendChat(roomJID, roomTextB, "", true, false, 0); err != nil {
		t.Fatalf("Bob room SendChat: %v", err)
	}
	e2eWait(t, 10*time.Second, "Alice receives Bob room message", func() bool {
		for _, m := range aliceIn.messagesSnapshot() {
			if m.IsChatroom && strings.TrimSpace(m.Message) == roomTextB && strings.EqualFold(bareJID(m.ChatKey), roomJID) {
				return true
			}
		}
		return false
	})

	updatedName := roomName + " Updated"
	aliceBare := bareJID(alice.myJID)
	if err := alice.SubmitRoomSettingsForm(roomJID, updatedName, []string{aliceBare}, nil, []string{bobBare}, true, false, false, true); err != nil {
		t.Fatalf("SubmitRoomSettingsForm: %v", err)
	}
	e2eWait(t, 10*time.Second, "roomconfig broadcast reflects updated settings", func() bool {
		check := func(evs []XMPPRoomConfigEvent) bool {
			for _, ev := range evs {
				if !strings.EqualFold(bareJID(ev.RoomBare), roomJID) {
					continue
				}
				if strings.TrimSpace(ev.Name) == updatedName && ev.AdminOnly && !ev.LeaveRoom {
					return true
				}
			}
			return false
		}
		return check(aliceIn.roomConfigSnapshot()) || check(bobIn.roomConfigSnapshot())
	})

	// Room file send: Alice uploads a file to the room; Bob approves the SI
	// offer and receives the bytes through the relay.
	roomFileDir := t.TempDir()
	// The long filename pushes the comma-separated relay routing token past
	// SOCKS5's 255-byte domain limit, exercising the raw-token plain path.
	roomFileName := "phase5-room-" + strings.Repeat("longname-", 12) + "file.txt"
	roomFilePath := filepath.Join(roomFileDir, roomFileName)
	roomContent := []byte("outpost server room file " + time.Now().Format(time.RFC3339Nano) + "\n")
	if err := os.WriteFile(roomFilePath, roomContent, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := alice.SendFile(roomJID, roomFilePath, "room file caption", true, false); err != nil {
		t.Fatalf("Alice room SendFile: %v", err)
	}
	var roomGot Message
	e2eWait(t, 20*time.Second, "Bob receives room file", func() bool {
		for _, m := range bobIn.messagesSnapshot() {
			if m.IsChatroom && m.IsFile && !m.IsOutgoing &&
				(strings.Contains(m.FileName, "phase5-room") || strings.Contains(m.Message, "phase5-room")) {
				roomGot = m
				return true
			}
		}
		return false
	})
	if strings.TrimSpace(roomGot.FilePath) == "" {
		t.Fatalf("room file message has no local path: %+v", roomGot)
	}
	roomData, err := os.ReadFile(roomGot.FilePath)
	if err != nil || !bytes.Equal(roomData, roomContent) {
		t.Fatalf("room file content mismatch err=%v got=%d want=%d", err, len(roomData), len(roomContent))
	}

	// Room photo upload: Alice uploads a JPEG; active member Bob receives the
	// cmd=114 photo key broadcast.
	photoDir := t.TempDir()
	roomPhotoKey := "C1E2E20261216.jpg"
	roomPhotoPath := filepath.Join(photoDir, roomPhotoKey)
	roomJPEG := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x11}, 300)...)
	if err := os.WriteFile(roomPhotoPath, roomJPEG, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := alice.UploadRoomProfilePhoto(roomJID, roomPhotoPath); err != nil {
		t.Fatalf("Alice UploadRoomProfilePhoto: %v", err)
	}
	e2eWait(t, 10*time.Second, "Bob receives cmd114 room photo key", func() bool {
		for _, ev := range bobIn.roomPhotoSnapshot() {
			if strings.EqualFold(bareJID(ev.RoomBare), roomJID) && ev.Key == roomPhotoKey {
				return true
			}
		}
		return false
	})
}

func TestPhase5E2EHistoryAndPins(t *testing.T) {
	host, port := e2eServerConfig(t)
	userA, passA := e2eEnvOr("OUTPOST_E2E_USER_A", "admin"), e2eEnvOr("OUTPOST_E2E_PASS_A", "admin")
	userB, passB := e2eEnvOr("OUTPOST_E2E_USER_B", "bob"), e2eEnvOr("OUTPOST_E2E_PASS_B", "bob")
	profA := ensureOMProfileDir(t.TempDir(), userA)
	profB := ensureOMProfileDir(t.TempDir(), userB)

	alice, aliceIn := e2eLogin(t, host, port, userA, passA, userA, profA)
	bob, bobIn := e2eLogin(t, host, port, userB, passB, userB, profB)
	e2eWaitRoster(t, alice, aliceIn, "Alice")
	e2eWaitRoster(t, bob, bobIn, "Bob")

	aliceBare := bareJID(alice.myJID)
	bobBare := bareJID(bob.myJID)
	bobUIDInt, _ := strconv.ParseInt(jidLocalPart(bobBare), 10, 64)

	dmA := "phase5 dm Alice to Bob " + time.Now().Format("15:04:05.000")
	if _, err := alice.SendChat(bobBare, dmA, "", false, false, 0); err != nil {
		t.Fatalf("Alice DM SendChat: %v", err)
	}
	var dmAID string
	e2eWait(t, 10*time.Second, "Bob receives Alice DM", func() bool {
		for _, m := range bobIn.messagesSnapshot() {
			if !m.IsChatroom && !m.IsOutgoing && strings.TrimSpace(m.Message) == dmA {
				dmAID = strings.TrimSpace(m.MessageID)
				return true
			}
		}
		return false
	})
	if dmAID == "" {
		t.Fatalf("Bob live DM %q has no message ID", dmA)
	}

	dmB := "phase5 dm Bob to Alice " + time.Now().Format("15:04:05.000")
	if _, err := bob.SendChat(aliceBare, dmB, "", false, false, 0); err != nil {
		t.Fatalf("Bob DM SendChat: %v", err)
	}
	e2eWait(t, 10*time.Second, "Alice receives Bob DM", func() bool {
		for _, m := range aliceIn.messagesSnapshot() {
			if !m.IsChatroom && !m.IsOutgoing && strings.TrimSpace(m.Message) == dmB {
				return true
			}
		}
		return false
	})

	// Live edit + reaction: Alice edits and reacts to her DM; Bob receives
	// the replace and reaction events.
	editTable := "M" + time.Now().Format("200601")
	editedA := dmA + " (edited)"
	if err := alice.SendEditMessage(bobBare, dmAID, editedA, editTable, false, 0); err != nil {
		t.Fatalf("Alice SendEditMessage: %v", err)
	}
	e2eWait(t, 10*time.Second, "Bob receives edit replace", func() bool {
		for _, ev := range bobIn.replaceSnapshot() {
			if ev.MessageID == dmAID && strings.TrimSpace(ev.NewBody) == editedA && !ev.IsDelete {
				return true
			}
		}
		return false
	})
	if err := alice.SendReaction(bobBare, dmAID, "👍", editTable, false, 0); err != nil {
		t.Fatalf("Alice SendReaction: %v", err)
	}
	e2eWait(t, 10*time.Second, "Bob receives reaction", func() bool {
		for _, ev := range bobIn.reactionSnapshot() {
			if ev.MessageID == dmAID && ev.Emoji == "👍" {
				return true
			}
		}
		return false
	})

	// Star sync: star DM A as Bob, then verify the type=star row reaches a
	// fresh Bob session on SyncBacklog.
	if err := bob.SendStarMessage(aliceBare, dmAID, "R", dmA, time.Now().UTC().Format("2006-01-02 15:04:05"), false, false, true); err != nil {
		t.Fatalf("Bob SendStarMessage: %v", err)
	}

	// DM pin sync: Alice pins DM A for Bob (personal pin stored server-side),
	// then reconnects with a fresh profile and receives it via the login
	// cmd151 mode=GET JSON-array reply.
	pinPayloadBytes, err := json.Marshal(map[string]any{
		"UserID":      bobUIDInt,
		"DisplayName": userB,
		"MessageID":   dmAID,
		"Message":     "phase5 pin " + time.Now().Format("15:04:05"),
		"MessageDate": time.Now().UTC().Format("2006-01-02 15:04:05"),
	})
	if err != nil {
		t.Fatal(err)
	}
	pinPayload := string(pinPayloadBytes)
	if err := alice.SendPinMessage(bobBare, false, pinPayload, 0); err != nil {
		t.Fatalf("Alice SendPinMessage: %v", err)
	}
	// Live echo may or may not target the originating connection; wait briefly
	// for either the live Add echo or server processing before reconnecting.
	_ = e2ePoll(1500*time.Millisecond, func() bool {
		for _, ev := range aliceIn.pinSnapshot() {
			if !ev.IsRoom && ev.PinMessage == pinPayload {
				return true
			}
		}
		return false
	})
	time.Sleep(250 * time.Millisecond)

	alice.Close()
	bob.Close()
	time.Sleep(250 * time.Millisecond)

	// Fresh Alice profile + login: handshake sends cmd151 mode=GET syncdate=''.
	profA2 := ensureOMProfileDir(t.TempDir(), userA)
	alice2, alice2In := e2eLogin(t, host, port, userA, passA, userA, profA2)
	e2eWait(t, 10*time.Second, "Alice fresh-login cmd151 DM pin sync", func() bool {
		for _, ev := range alice2In.pinSnapshot() {
			if !ev.IsRoom && ev.PinMessage == pinPayload && strings.EqualFold(bareJID(ev.FromJID), bobBare) {
				return true
			}
		}
		return false
	})
	_ = alice2

	// Fresh Bob profile + login: SyncBacklog sends mt15 synclog=1 history and
	// mtype=star requests; both batches end with cmd=61 markers.
	profB2 := ensureOMProfileDir(t.TempDir(), userB)
	bob2, bob2In := e2eLogin(t, host, port, userB, passB, userB, profB2)
	if !bob2.saveLogOnServer {
		t.Fatalf("server login Detail[31] saveLogOnServer is false; Phase 5B history sync disabled")
	}
	app := &App{
		xmpp:       bob2,
		profileDir: profB2,
		status:     StatusInfo{Connected: true},
		meta:       newMetadataCache(),
		auth:       AuthState{Username: userB, MyJID: bob2.myJID},
	}
	if err := app.SyncBacklog(3); err != nil {
		t.Fatalf("SyncBacklog: %v", err)
	}
	var histA Message
	e2eWait(t, 12*time.Second, "Bob SyncBacklog history row for Alice DM", func() bool {
		for _, m := range bob2In.messagesSnapshot() {
			if !m.IsChatroom && !m.IsOutgoing && (strings.TrimSpace(m.Message) == dmA || strings.TrimSpace(m.Message) == editedA) {
				histA = m
				return true
			}
		}
		return false
	})
	if histA.IsUnread {
		t.Fatalf("history row %q from mt15 sync is marked unread: %+v", dmA, histA)
	}
	e2eWait(t, 12*time.Second, "Bob SyncBacklog history row for own DM reply", func() bool {
		for _, m := range bob2In.messagesSnapshot() {
			if !m.IsChatroom && m.IsOutgoing && strings.TrimSpace(m.Message) == dmB {
				return true
			}
		}
		return false
	})
	e2eWait(t, 12*time.Second, "Bob SyncBacklog star sync row", func() bool {
		for _, ev := range bob2In.starSnapshot() {
			if strings.TrimSpace(ev.MessageID) == dmAID && strings.TrimSpace(ev.Body) == dmA {
				return true
			}
		}
		return false
	})
	if !strings.EqualFold(bareJID(alice2.myJID), aliceBare) {
		t.Fatalf("fresh Alice session JID %q differs from %q", alice2.myJID, aliceBare)
	}
}

func TestPhase5E2ERelayAndFile(t *testing.T) {
	host, port := e2eServerConfig(t)
	userA, passA := e2eEnvOr("OUTPOST_E2E_USER_A", "admin"), e2eEnvOr("OUTPOST_E2E_PASS_A", "admin")
	userB, passB := e2eEnvOr("OUTPOST_E2E_USER_B", "bob"), e2eEnvOr("OUTPOST_E2E_PASS_B", "bob")
	profA := ensureOMProfileDir(t.TempDir(), userA)
	profB := ensureOMProfileDir(t.TempDir(), userB)

	alice, aliceIn := e2eLogin(t, host, port, userA, passA, userA, profA)
	bob, bobIn := e2eLogin(t, host, port, userB, passB, userB, profB)
	e2eWaitRoster(t, alice, aliceIn, "Alice")
	e2eWaitRoster(t, bob, bobIn, "Bob")

	alice.discoverStreamHost()
	alice.streamMu.RLock()
	streamerJID := alice.streamerJID
	streamHost := alice.streamHost
	streamPort := alice.streamPort
	streamSSL := alice.streamSSL
	alice.streamMu.RUnlock()
	if streamerJID == "" || streamPort == 0 {
		t.Fatalf("discoverStreamHost found no streamhost (jid=%q host=%q port=%d)", streamerJID, streamHost, streamPort)
	}
	if streamHost != "127.0.0.1" && !(host != "" && streamHost == host) {
		t.Fatalf("discoverStreamHost host = %q, want 127.0.0.1 (server host %q)", streamHost, host)
	}
	if streamPort != 15135 && streamPort != 15122 {
		t.Fatalf("discoverStreamHost port = %d, want plain 15135 or TLS 15122", streamPort)
	}
	if streamPort == 15122 && !streamSSL {
		t.Fatalf("discoverStreamHost selected 15122 without SSL flag (jid=%s)", streamerJID)
	}
	t.Logf("discoverStreamHost: jid=%s host=%s port=%d ssl=%v", streamerJID, streamHost, streamPort, streamSSL)

	fileDir := t.TempDir()
	filePath := filepath.Join(fileDir, "phase5-e2e.txt")
	content := []byte("outpost phoenix phase 5c file relay " + time.Now().Format(time.RFC3339Nano) + "\n")
	if err := os.WriteFile(filePath, content, 0o644); err != nil {
		t.Fatal(err)
	}
	bobBare := bareJID(bob.myJID)
	if _, err := alice.SendFile(bobBare, filePath, "phase5 caption", false, false); err != nil {
		t.Fatalf("Alice SendFile to Bob: %v", err)
	}
	var got Message
	e2eWait(t, 20*time.Second, "Bob receives relayed DM file", func() bool {
		for _, m := range bobIn.messagesSnapshot() {
			if m.IsFile && !m.IsOutgoing && !m.IsChatroom &&
				(strings.Contains(m.FileName, "phase5-e2e") || strings.Contains(m.Message, "phase5-e2e")) {
				got = m
				return true
			}
		}
		return false
	})
	if strings.TrimSpace(got.FilePath) == "" {
		t.Fatalf("received file message has no local payload: %+v", got)
	}
	data, err := os.ReadFile(got.FilePath)
	if err != nil {
		t.Fatalf("read received file %q: %v", got.FilePath, err)
	}
	if !bytes.Equal(data, content) {
		t.Fatalf("received file content mismatch: got %d bytes %q, want %d bytes %q", len(data), data, len(content), content)
	}

	// Profile photo upload: Alice uploads a JPEG (uploadprofile='1'); Bob
	// receives the profile-update presence carrying the new photo key.
	photoDir := t.TempDir()
	photoKey := "U1E2E20261216"
	profilePhotoPath := filepath.Join(photoDir, photoKey+".jpg")
	photoBytes := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x22}, 300)...)
	if err := os.WriteFile(profilePhotoPath, photoBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := alice.UploadProfilePhoto(profilePhotoPath); err != nil {
		t.Fatalf("Alice UploadProfilePhoto: %v", err)
	}
	aliceBare := bareJID(alice.myJID)
	e2eWait(t, 10*time.Second, "Bob receives profile photo update presence", func() bool {
		for _, ev := range bobIn.presenceSnapshot() {
			if strings.EqualFold(bareJID(ev.FromJID), aliceBare) && ev.PhotoKey == photoKey {
				return true
			}
		}
		return false
	})

	// Offline file: Bob disconnects; Alice uploads a file to offline Bob; the
	// server stores it and a fresh Bob login downloads it via the queued offer.
	bob.Close()
	time.Sleep(400 * time.Millisecond)
	offDir := t.TempDir()
	offPath := filepath.Join(offDir, "phase5-offline.txt")
	offContent := []byte("outpost server offline file " + time.Now().Format(time.RFC3339Nano) + "\n")
	if err := os.WriteFile(offPath, offContent, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := alice.SendFile(bobBare, offPath, "offline caption", false, false); err != nil {
		t.Fatalf("Alice offline SendFile: %v", err)
	}
	profB2 := ensureOMProfileDir(t.TempDir(), userB)
	bob2, bob2In := e2eLogin(t, host, port, userB, passB, userB, profB2)
	var offGot Message
	e2eWait(t, 20*time.Second, "Bob fresh login receives offline file", func() bool {
		for _, m := range bob2In.messagesSnapshot() {
			if m.IsFile && !m.IsOutgoing && !m.IsChatroom &&
				(strings.Contains(m.FileName, "phase5-offline") || strings.Contains(m.Message, "phase5-offline")) {
				offGot = m
				return true
			}
		}
		return false
	})
	if strings.TrimSpace(offGot.FilePath) == "" {
		t.Fatalf("offline file message has no local path: %+v", offGot)
	}
	offData, err := os.ReadFile(offGot.FilePath)
	if err != nil || !bytes.Equal(offData, offContent) {
		t.Fatalf("offline file content mismatch err=%v got=%d want=%d", err, len(offData), len(offContent))
	}
	_ = bob2
}
