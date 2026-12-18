package main

import (
	"archive/zip"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNormalizeThemeIncludesEmberAndPorcelain(t *testing.T) {
	if got := normalizeTheme("ember"); got != "ember" {
		t.Fatalf("normalizeTheme(ember) = %q, want ember", got)
	}
	if got := normalizeTheme("porcelain"); got != "porcelain" {
		t.Fatalf("normalizeTheme(porcelain) = %q, want porcelain", got)
	}
	if got := normalizeTheme("obsidian"); got != "obsidian" {
		t.Fatalf("normalizeTheme(obsidian) = %q, want obsidian", got)
	}
	if got := normalizeTheme("unknown-theme"); got != "ember" {
		t.Fatalf("normalizeTheme(unknown) = %q, want ember", got)
	}
	cfg := defaultConfig()
	normalizeConfig(&cfg)
	if cfg.Theme != "ember" {
		t.Fatalf("defaultConfig theme after normalizeConfig = %q, want ember", cfg.Theme)
	}
}

func TestReconnectLoopPersistsAcrossTransientFailures(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	var attempts atomic.Int32
	reconnectedCh := make(chan struct{}, 1)

	activeClient := &XMPPClient{myJID: "10@a/om", stopCh: make(chan struct{})}
	staleClient := &XMPPClient{myJID: "10@a/old", stopCh: make(chan struct{})}

	a := &App{
		stopCh:          make(chan struct{}),
		xmpp:            activeClient,
		lastPassword:    "secret",
		reconnectDelays: []time.Duration{5 * time.Millisecond, 5 * time.Millisecond},
		auth: AuthState{
			Authenticated: true,
			Host:          "127.0.0.1",
			Port:          15121,
			Username:      "alice",
			MyJID:         "10@a/om",
		},
		status: StatusInfo{Connected: true},
		dialXMPPFn: func(creds XMPPCredentials, cb XMPPCallbacks) (*XMPPClient, error) {
			n := attempts.Add(1)
			if n < 3 {
				return nil, errors.New("dial tcp: connection refused")
			}
			c := &XMPPClient{
				conn:   &captureConn{},
				myJID:  "10@a/om",
				stopCh: make(chan struct{}),
				cb:     cb,
			}
			select {
			case reconnectedCh <- struct{}{}:
			default:
			}
			return c, nil
		},
	}
	defer close(a.stopCh)

	// Stale client disconnect must NOT touch active session or start reconnect.
	a.handleXMPPDisconnect(staleClient, errors.New("stale EOF"))
	a.mu.RLock()
	stillActive := a.xmpp == activeClient && a.status.Connected && !a.reconnecting
	a.mu.RUnlock()
	if !stillActive {
		t.Fatal("stale client disconnect mutated active session")
	}

	// Real disconnect triggers reconnectLoop; transient errors must keep Authenticated=true until attempt 3 succeeds.
	a.handleXMPPDisconnect(activeClient, errors.New("connection reset"))

	select {
	case <-reconnectedCh:
	case <-time.After(3 * time.Second):
		t.Fatalf("reconnectLoop did not recover after transient failures (attempts=%d)", attempts.Load())
	}

	// Wait briefly for post-dial state update to land.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		a.mu.RLock()
		ok := a.auth.Authenticated && a.status.Connected && a.xmpp != nil
		a.mu.RUnlock()
		if ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	a.mu.RLock()
	authed := a.auth.Authenticated
	connected := a.status.Connected
	hasClient := a.xmpp != nil
	a.mu.RUnlock()
	if !authed || !connected || !hasClient {
		t.Fatalf("post-reconnect state authed=%v connected=%v hasClient=%v, want all true", authed, connected, hasClient)
	}
	if attempts.Load() < 3 {
		t.Fatalf("attempts = %d, want >= 3", attempts.Load())
	}
}

func TestConcurrentLoginSerialized(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	var inFlight atomic.Int32
	var maxConcurrent atomic.Int32

	a := &App{
		stopCh: make(chan struct{}),
		dialXMPPFn: func(creds XMPPCredentials, cb XMPPCallbacks) (*XMPPClient, error) {
			cur := inFlight.Add(1)
			for {
				prev := maxConcurrent.Load()
				if cur <= prev || maxConcurrent.CompareAndSwap(prev, cur) {
					break
				}
			}
			time.Sleep(25 * time.Millisecond)
			inFlight.Add(-1)
			return &XMPPClient{
				conn:   &captureConn{},
				myJID:  "10@a/om",
				stopCh: make(chan struct{}),
				cb:     cb,
			}, nil
		},
	}
	defer close(a.stopCh)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = a.Login("127.0.0.1", 15121, "alice", "pw", false)
		}()
	}
	wg.Wait()
	if got := maxConcurrent.Load(); got != 1 {
		t.Fatalf("max concurrent Login dials = %d, want 1", got)
	}
}

// hookCaptureConn invokes onWrite when Write is called, allowing deterministic
// simulation of concurrent state changes during blocking network I/O.
type hookCaptureConn struct {
	captureConn
	onWrite func()
	once    sync.Once
}

func (h *hookCaptureConn) Write(p []byte) (int, error) {
	if h.onWrite != nil {
		h.once.Do(h.onWrite)
	}
	return h.captureConn.Write(p)
}

func TestUpdateRoomSettingsSurvivesConcurrentRoomSliceShift(t *testing.T) {
	prof := ensureOMProfileDir(t.TempDir(), "alice")
	roomA := "room_a@conference.a"
	roomB := "room_b@conference.a"
	roomC := "room_c@conference.a"

	initialB := Chatroom{
		Key: roomB, NewKey: roomB, Name: "Old B", IsActive: true, AllowLeave: true,
		Members: []ChatroomMember{
			{ServerUserID: 10, DisplayName: "Alice", Role: "O", IsActive: true},
			{ServerUserID: 20, DisplayName: "Bob", Role: "M", IsActive: true},
		},
	}
	insertOMDBChatRoom(prof, initialB)

	meta := newMetadataCache()
	meta.Contacts = []Contact{
		{ServerUserID: 10, UserKey: "10@a", DisplayName: "Alice"},
		{ServerUserID: 20, UserKey: "20@a", DisplayName: "Bob"},
		{ServerUserID: 30, UserKey: "30@a", DisplayName: "Carol"},
	}
	meta.Chatrooms = []Chatroom{
		{Key: roomA, NewKey: roomA, Name: "Room A", IsActive: true},
		initialB,
	}
	meta.RoomsByKey[roomA] = meta.Chatrooms[0]
	meta.RoomsByKey[roomB] = meta.Chatrooms[1]

	var a *App
	hc := &hookCaptureConn{
		onWrite: func() {
			// Shift slice so roomB moves from index 1 to index 0 (and shrink slice length to 1)
			// while SubmitRoomSettingsForm is mid-flight; stale roomIdx=1 would panic!
			a.mu.Lock()
			a.meta.Chatrooms = []Chatroom{
				{Key: roomC, NewKey: roomC, Name: "Room C", IsActive: true},
				a.meta.Chatrooms[1],
			}
			// Now move roomB to index 0 and drop length to 1 so index 1 is out-of-bounds.
			a.meta.Chatrooms = []Chatroom{a.meta.Chatrooms[1]}
			a.mu.Unlock()
		},
	}
	client := &XMPPClient{conn: hc, myJID: "10@a/om", selfName: "Alice", stopCh: make(chan struct{})}
	a = &App{
		profileDir: prof,
		meta:       meta,
		xmpp:       client,
		auth:       AuthState{MyJID: "10@a/om", Username: "alice"},
		status:     StatusInfo{SelfName: "Alice"},
	}

	res, err := a.UpdateRoomSettings(RoomSettingsRequest{
		ChatKey:    roomB,
		Name:       "Renamed B",
		MemberIDs:  []int64{10, 30},
		AdminOnly:  true,
		AllowLeave: false,
	})
	if err != nil || !res.OK {
		t.Fatalf("UpdateRoomSettings failed: res=%+v err=%v", res, err)
	}

	if a.meta.Chatrooms[0].Name != "Renamed B" {
		t.Fatalf("in-memory room name = %q, want Renamed B", a.meta.Chatrooms[0].Name)
	}
	if a.meta.RoomsByKey[roomB].Name != "Renamed B" {
		t.Fatalf("RoomsByKey[%s].Name = %q, want Renamed B", roomB, a.meta.RoomsByKey[roomB].Name)
	}

	// Verify Name and Members persisted to OM.db3.
	loaded, err := loadMetadataSnapshot(prof)
	if err != nil {
		t.Fatalf("loadMetadataSnapshot: %v", err)
	}
	var persisted *Chatroom
	for i := range loaded.Chatrooms {
		if loaded.Chatrooms[i].Key == roomB {
			persisted = &loaded.Chatrooms[i]
			break
		}
	}
	if persisted == nil {
		t.Fatalf("room %s not found in OM.db3", roomB)
	}
	if persisted.Name != "Renamed B" || !persisted.AdminOnly || persisted.AllowLeave {
		t.Fatalf("persisted room = %+v, want Renamed B / AdminOnly=true / AllowLeave=false", persisted)
	}
	foundCarol := false
	foundBob := false
	for _, m := range persisted.Members {
		if m.ServerUserID == 30 {
			foundCarol = true
		}
		if m.ServerUserID == 20 {
			foundBob = true
		}
	}
	if !foundCarol || foundBob {
		t.Fatalf("persisted members = %+v, want Carol(30) present and Bob(20) removed", persisted.Members)
	}
}

func TestHandleXMPPReadSyncRaceSafetyAndNoTrailingSpace(t *testing.T) {
	prof := ensureOMProfileDir(t.TempDir(), "alice")
	meta := newMetadataCache()
	meta.UsersByServerID[2] = Contact{ServerUserID: 2, DisplayName: "Bob"}
	meta.UsersByServerID[3] = Contact{ServerUserID: 3, DisplayName: "Carol"}
	a := &App{
		profileDir: prof,
		meta:       meta,
		auth:       AuthState{Username: "alice"},
		messages: []Message{
			{MessageID: "rm1", Table: "M202612", IsChatroom: true, GroupChatKey: "r@conference.a"},
		},
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 40; i++ {
			a.mu.Lock()
			a.meta.UsersByServerID[int64(100+i)] = Contact{ServerUserID: int64(100 + i), DisplayName: fmt.Sprintf("User%d", i)}
			a.mu.Unlock()
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			a.handleXMPPReadSync(XMPPReadSyncEvent{
				Cmd:      89,
				Chatroom: true,
				Entries: []XMPPReadEntry{
					{Fields: []string{"R", "rm1", "", "2", "", "M202612", ""}},
					{Fields: []string{"GA", "rm1", "", "3", "", "M202612", ""}},
				},
			})
		}
	}()
	wg.Wait()

	// Trigger non-room cmd=89 to verify LastSyncActivityMessageID (no trailing space).
	a.handleXMPPReadSync(XMPPReadSyncEvent{
		Cmd:     89,
		Matched: true,
		Entries: []XMPPReadEntry{{Fields: []string{"S", "sync_msg_99"}}},
	})
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if got := getOMDBSetting(prof, "LastSyncActivityMessageID"); got == "sync_msg_99" {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("LastSyncActivityMessageID = %q (with space=%q), want sync_msg_99",
		getOMDBSetting(prof, "LastSyncActivityMessageID"),
		getOMDBSetting(prof, "LastSyncActivityMessageID "))
}

func TestDecryptOMEncryptedFileStreaming(t *testing.T) {
	dir := t.TempDir()
	encKey := "0123456789abcdef" // 16-byte IV

	encrypt := func(plain []byte) []byte {
		block, err := aes.NewCipher(omFileAESKey)
		if err != nil {
			t.Fatal(err)
		}
		padLen := aes.BlockSize - (len(plain) % aes.BlockSize)
		padded := append(append([]byte(nil), plain...), bytes.Repeat([]byte{byte(padLen)}, padLen)...)
		out := make([]byte, len(padded))
		cipher.NewCBCEncrypter(block, []byte(encKey)).CryptBlocks(out, padded)
		return out
	}

	// Test multi-chunk (>64 KiB), exact block multiple, and 1-byte inputs.
	sizes := []int{1, 16, 65536, 150000}
	for _, sz := range sizes {
		plain := make([]byte, sz)
		for i := range plain {
			plain[i] = byte((i*31 + 7) & 0xff)
		}
		src := filepath.Join(dir, fmt.Sprintf("enc_%d.bin", sz))
		dst := filepath.Join(dir, fmt.Sprintf("dec_%d.bin", sz))
		if err := os.WriteFile(src, encrypt(plain), 0o600); err != nil {
			t.Fatal(err)
		}
		n, err := decryptOMEncryptedFile(src, dst, encKey)
		if err != nil {
			t.Fatalf("size %d decrypt failed: %v", sz, err)
		}
		if n != int64(sz) {
			t.Fatalf("size %d decrypted len = %d", sz, n)
		}
		got, err := os.ReadFile(dst)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, plain) {
			t.Fatalf("size %d decrypted payload mismatch", sz)
		}
	}

	// Bad padding must fail and leave no output file.
	badSrc := filepath.Join(dir, "bad.bin")
	badDst := filepath.Join(dir, "bad_out.bin")
	if err := os.WriteFile(badSrc, bytes.Repeat([]byte{0x42}, 32), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := decryptOMEncryptedFile(badSrc, badDst, encKey); err == nil {
		t.Fatal("expected bad padding error, got nil")
	}
	if _, err := os.Stat(badDst); !os.IsNotExist(err) {
		t.Fatalf("failed decrypt left partial output file: %v", err)
	}
}

func TestOMDBBusyTimeoutWALPoolDeleteAndAtomicWrites(t *testing.T) {
	cfgRoot := t.TempDir()
	t.Setenv("APPDATA", cfgRoot)
	t.Setenv("LOCALAPPDATA", cfgRoot)

	// 1. Atomic config.json and outbox.json writes leave no .tmp files.
	cfg := defaultConfig()
	cfg.Username = "alice"
	cfg.Theme = "porcelain"
	if err := saveConfigFile(cfg); err != nil {
		t.Fatalf("saveConfigFile: %v", err)
	}
	loaded := loadConfig()
	if loaded.Theme != "porcelain" || loaded.Username != "alice" {
		t.Fatalf("loaded config = %+v", loaded)
	}
	saveOutboxFile([]QueuedMessage{{Username: "alice", MessageID: "q1", Body: "hi", AtNotifyIDs: "20"}})
	outbox := loadOutboxFile()
	if len(outbox) != 1 || outbox[0].AtNotifyIDs != "20" {
		t.Fatalf("loaded outbox = %+v", outbox)
	}
	entries, _ := os.ReadDir(filepath.Dir(configFilePath()))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("leftover temp file after atomic write: %s", e.Name())
		}
	}

	// 2. Verify SQLite PRAGMA busy_timeout=5000 and journal_mode=wal + pool reuse.
	prof := ensureOMProfileDir(t.TempDir(), "alice")
	enableSQLitePool(prof)
	defer closeSQLitePool()

	var busyTimeout int
	var journalMode string
	if err := withOMDB(prof, func(db *sql.DB) error {
		if err := db.QueryRow(`PRAGMA busy_timeout`).Scan(&busyTimeout); err != nil {
			return err
		}
		return db.QueryRow(`PRAGMA journal_mode`).Scan(&journalMode)
	}); err != nil {
		t.Fatalf("withOMDB pragma check: %v", err)
	}
	if busyTimeout != 5000 {
		t.Fatalf("busy_timeout = %d, want 5000", busyTimeout)
	}
	if !strings.EqualFold(journalMode, "wal") {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}

	// 3. Batch contact upsert and deleteOMDBChatRoom cleaning om_chatroom_user.
	upsertOMDBUsersBatch(prof, []Contact{
		{ServerUserID: 10, UserKey: "10@a", DisplayName: "Alice", IsActive: true},
		{ServerUserID: 20, UserKey: "20@a", DisplayName: "Bob", IsActive: true},
	})
	roomID := insertOMDBChatRoom(prof, Chatroom{
		Key: "del_1@conference.a", NewKey: "del_1@conference.a", Name: "Temp", IsActive: true,
		Members: []ChatroomMember{
			{ServerUserID: 10, DisplayName: "Alice", Role: "O", IsActive: true},
			{ServerUserID: 20, DisplayName: "Bob", Role: "M", IsActive: true},
		},
	})
	if roomID == 0 {
		t.Fatal("insertOMDBChatRoom returned 0")
	}
	deleteOMDBChatRoom(prof, roomID, "del_1@conference.a")
	var orphanCount int
	_ = withOMDB(prof, func(db *sql.DB) error {
		return db.QueryRow(`SELECT COUNT(*) FROM om_chatroom_user WHERE chatroom_id = ?`, roomID).Scan(&orphanCount)
	})
	if orphanCount != 0 {
		t.Fatalf("om_chatroom_user orphan count = %d, want 0", orphanCount)
	}
}

func TestEmptyRoomListSyncClearsRemovedRooms(t *testing.T) {
	prof := ensureOMProfileDir(t.TempDir(), "alice")
	room := "last_room@conference.a"
	insertOMDBChatRoom(prof, Chatroom{Key: room, NewKey: room, Name: "Last Room", IsActive: true})
	meta := newMetadataCache()
	meta.Chatrooms = []Chatroom{{Key: room, NewKey: room, Name: "Last Room", IsActive: true}}
	meta.RoomsByKey[room] = meta.Chatrooms[0]
	a := &App{profileDir: prof, meta: meta}

	a.handleRoomListSync("", 0)
	if len(a.meta.Chatrooms) != 0 {
		t.Fatalf("empty cmd44 left %d rooms, want 0", len(a.meta.Chatrooms))
	}
	var dbRooms int
	if err := withOMDB(prof, func(db *sql.DB) error {
		return db.QueryRow(`SELECT COUNT(*) FROM om_chatroom WHERE chatroom_key = ?`, room).Scan(&dbRooms)
	}); err != nil {
		t.Fatalf("check om_chatroom: %v", err)
	}
	if dbRooms != 0 {
		t.Fatalf("om_chatroom still has %d rows for %s, want 0", dbRooms, room)
	}
}

func TestPhotoKeyBroadcastZipCapsImageDimsAndPresence(t *testing.T) {
	// 1. BroadcastPhotoKey emits vcard-temp:x:update with photoKey.
	cc := &captureConn{}
	c := &XMPPClient{conn: cc, myJID: "10@a/om", stopCh: make(chan struct{})}
	if err := c.BroadcastPhotoKey("", "away", "BRB", "U10123456"); err != nil {
		t.Fatalf("BroadcastPhotoKey: %v", err)
	}
	if got := cc.buf.String(); !strings.Contains(got, "<photo>U10123456</photo>") {
		t.Fatalf("BroadcastPhotoKey wire = %s, want <photo>U10123456</photo>", got)
	}
	cc.buf.Reset()
	if err := c.BroadcastPhotoKey("", "", "", ""); err != nil {
		t.Fatalf("BroadcastPhotoKey empty: %v", err)
	}
	if got := cc.buf.String(); !strings.Contains(got, "<photo/>") {
		t.Fatalf("BroadcastPhotoKey clear wire = %s, want <photo/>", got)
	}

	// 2. Profile ZIP cap rejects >maxAvatarZipEntries and unsafe photoKeys.
	zipPath := filepath.Join(t.TempDir(), "avatars.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	// Unsafe traversal photoKey entry
	wBad, _ := zw.Create("10_..\\evil.jpg")
	_, _ = wBad.Write([]byte("\xff\xd8\xff\xe0test"))
	// >maxAvatarZipEntries valid entries
	for i := 1; i <= maxAvatarZipEntries+25; i++ {
		w, _ := zw.Create(fmt.Sprintf("%d_U%d.jpg", i, i))
		_, _ = w.Write([]byte("\xff\xd8\xff\xe0img"))
	}
	_ = zw.Close()
	_ = zf.Close()

	prof := ensureOMProfileDir(t.TempDir(), "alice")
	meta := newMetadataCache()
	a := &App{profileDir: prof, meta: meta}
	a.handleProfileZip(zipPath)
	if len(a.meta.PhotoKeysByServerID) > maxAvatarZipEntries {
		t.Fatalf("processed %d zip entries, want <= %d", len(a.meta.PhotoKeysByServerID), maxAvatarZipEntries)
	}

	// 3. buildScaledThumbnail rejects oversized PNG dimensions via DecodeConfig before Decode.
	hugePNG := makeFakePNGHeader(20000, 20000)
	if _, _, ok := buildScaledThumbnail(hugePNG, "image/png", 256); ok {
		t.Fatal("buildScaledThumbnail accepted 20000x20000 PNG")
	}

	// 4. Offline presence does NOT wipe PersonalMessage.
	a.meta.Contacts = []Contact{{ServerUserID: 20, UserKey: "20@a", DisplayName: "Bob", Status: "Online", PersonalMessage: "Heads down"}}
	a.handleXMPPPresence(XMPPPresenceEvent{FromJID: "20@a", Status: "Offline", StatusText: ""})
	if a.meta.Contacts[0].PersonalMessage != "Heads down" {
		t.Fatalf("Offline presence wiped PersonalMessage: %q", a.meta.Contacts[0].PersonalMessage)
	}

	// 5. Close() closes tracked active file-transfer sockets.
	s1, s2 := net.Pipe()
	defer s2.Close()
	c2 := &XMPPClient{conn: &captureConn{}, stopCh: make(chan struct{})}
	if !c2.trackTransferConn(s1) {
		t.Fatal("trackTransferConn returned false on open client")
	}
	c2.Close()
	if _, err := s1.Write([]byte("x")); err == nil {
		t.Fatal("expected tracked transfer socket to be closed after client.Close()")
	}
}

// makeFakePNGHeader constructs a minimal PNG signature + IHDR chunk with arbitrary dimensions.
func makeFakePNGHeader(w, h uint32) []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], w)
	binary.BigEndian.PutUint32(ihdr[4:8], h)
	ihdr[8] = 8 // bit depth
	ihdr[9] = 2 // RGB
	chunk := append([]byte("IHDR"), ihdr...)
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(ihdr)))
	buf.Write(lenBuf[:])
	buf.Write(chunk)
	var crcBuf [4]byte
	binary.BigEndian.PutUint32(crcBuf[:], crc32.ChecksumIEEE(chunk))
	buf.Write(crcBuf[:])
	return buf.Bytes()
}

func TestFlushOutboxPreservesMentionsAndSentReadIDsFIFO(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	cc := &captureConn{}
	c := &XMPPClient{conn: cc, myJID: "10@a/om", selfName: "Alice", stopCh: make(chan struct{})}
	a := &App{
		xmpp:   c,
		auth:   AuthState{Username: "alice", MyJID: "10@a/om"},
		status: StatusInfo{Connected: true},
		sentReadIDs: make(map[string]bool),
	}

	saveOutboxFile([]QueuedMessage{{
		Username:    "alice",
		MessageID:   "out1",
		ToJID:       "r@conference.a",
		TargetName:  "Team",
		Body:        "hello @Bob",
		IsRoom:      true,
		AtNotifyIDs: "20",
	}})
	a.flushOutbox()
	if got := cc.buf.String(); !strings.Contains(got, "atnotification='20'") {
		t.Fatalf("flushOutbox dropped atnotification: %s", got)
	}

	// Verify sentReadIDs evicts oldest entries without wiping recent ones.
	a.sentReadIDs = make(map[string]bool, 5000)
	a.sentReadOrder = make([]string, 0, 5000)
	for i := 0; i < 5000; i++ {
		id := fmt.Sprintf("old_%d", i)
		a.sentReadIDs[id] = true
		a.sentReadOrder = append(a.sentReadOrder, id)
	}
	if sent := a.MarkMessagesRead("20@a", "Bob", false, []string{"new_1", "new_2"}); sent != 2 {
		t.Fatalf("MarkMessagesRead sent = %d, want 2", sent)
	}
	if len(a.sentReadIDs) != 5000 {
		t.Fatalf("sentReadIDs len = %d, want 5000 (FIFO bounded)", len(a.sentReadIDs))
	}
	if a.sentReadIDs["old_0"] || a.sentReadIDs["old_1"] {
		t.Fatal("oldest entries were not evicted")
	}
	if !a.sentReadIDs["old_4999"] || !a.sentReadIDs["new_1"] || !a.sentReadIDs["new_2"] {
		t.Fatal("recent entries were lost during eviction")
	}
}
