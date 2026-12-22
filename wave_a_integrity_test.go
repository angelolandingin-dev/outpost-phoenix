package main

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestWaveACanonicalDMConvoKeyAndRename(t *testing.T) {
	oldAlex := Contact{
		ServerUserID: 4,
		UserKey:      "4@a",
		DisplayName:  "Alex",
		GroupName:    "TestDept",
	}
	a := &App{
		meta: &MetadataCache{
			Contacts:        []Contact{oldAlex},
			UsersByServerID: map[int64]Contact{4: oldAlex},
			UsersByName:     map[string]Contact{"alex": oldAlex},
			RoomsByKey:      map[string]Chatroom{},
		},
		auth:   AuthState{MyJID: "2@a/om", Username: "self_user", DisplayName: "Self User"},
		status: StatusInfo{SelfName: "Self User"},
	}

	inMsg := Message{
		Type:   "R",
		UserID: 4,
		From:   "Alex",
		To:     "Self User",
	}
	resolveMessageIdentity(&inMsg, a.meta, "Self User")
	if inMsg.ConvoKey != "dm:uid:4" || inMsg.PeerName != "Alex" {
		t.Fatalf("before rename: convoKey=%q peer=%q, want dm:uid:4 / Alex", inMsg.ConvoKey, inMsg.PeerName)
	}

	outMsg := Message{
		Type:   "S",
		UserID: 4,
		From:   "Self User",
		To:     "Alex",
	}
	resolveMessageIdentity(&outMsg, a.meta, "Self User")
	if outMsg.ConvoKey != "dm:uid:4" || outMsg.PeerName != "Alex" {
		t.Fatalf("before rename out: convoKey=%q peer=%q, want dm:uid:4 / Alex", outMsg.ConvoKey, outMsg.PeerName)
	}

	// Fallback when UserID == 0 keeps dm:<lowercase name>.
	unknown := Message{Type: "R", From: "Mystery Guest", To: "Self User"}
	resolveMessageIdentity(&unknown, a.meta, "Self User")
	if unknown.ConvoKey != "dm:mystery guest" {
		t.Fatalf("fallback convoKey=%q, want dm:mystery guest", unknown.ConvoKey)
	}

	a.messages = []Message{inMsg, outMsg}

	// Roster renames Alex -> Alex Soriano.
	a.handleXMPPRoster([]Contact{
		{ServerUserID: 4, UserKey: "4@a", DisplayName: "Alex Soriano", GroupName: "TestDept"},
		{ServerUserID: 2, UserKey: "2@a", DisplayName: "Self User", GroupName: "Dev"},
	})

	if len(a.messages) != 2 {
		t.Fatalf("messages len = %d, want 2", len(a.messages))
	}
	if a.messages[0].ConvoKey != "dm:uid:4" || a.messages[0].PeerName != "Alex Soriano" || a.messages[0].From != "Alex Soriano" {
		t.Fatalf("incoming after rename = %+v", a.messages[0])
	}
	if a.messages[1].ConvoKey != "dm:uid:4" || a.messages[1].PeerName != "Alex Soriano" || a.messages[1].To != "Alex Soriano" {
		t.Fatalf("outgoing after rename = %+v", a.messages[1])
	}

	if got := a.resolveTargetJID("", "dm:uid:4", false); got != "4@a" {
		t.Fatalf("resolveTargetJID(dm:uid:4) = %q, want 4@a", got)
	}
	if got := a.resolveTargetJID("Stale Name", "dm:uid:4", false); got != "4@a" {
		t.Fatalf("resolveTargetJID(stale, dm:uid:4) = %q, want 4@a", got)
	}
}

func TestWaveAEnsureOMDBTablesDeduplicatesChatroomsAndEnforcesUnique(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "OM.db3")
	db, err := openSQLiteDirect(dbPath)
	if err != nil {
		t.Fatalf("openSQLiteDirect: %v", err)
	}

	// Seed legacy tables without unique indexes and 3 duplicate room rows.
	for _, stmt := range []string{
		`CREATE TABLE om_chatroom (
			chatroom_id INTEGER PRIMARY KEY AUTOINCREMENT,
			chatroom_name TEXT,
			chatroom_key TEXT,
			chatroom_new_name TEXT,
			chatroom_new_key TEXT,
			photo_key TEXT DEFAULT '',
			admin_only_chat TEXT DEFAULT '0',
			leave_room TEXT DEFAULT '1',
			chatroom_notification TEXT DEFAULT '1',
			updated_date TEXT DEFAULT '',
			is_remote_server TEXT DEFAULT '0',
			remote_server_id TEXT DEFAULT '0',
			pin_message TEXT DEFAULT '',
			is_active TEXT DEFAULT '1'
		)`,
		`CREATE TABLE om_chatroom_user (
			chatroom_id INTEGER,
			server_user_id INTEGER,
			role TEXT DEFAULT 'M',
			is_active TEXT DEFAULT '1',
			user_display_name TEXT DEFAULT ''
		)`,
		`INSERT INTO om_chatroom (chatroom_id, chatroom_name, chatroom_key, chatroom_new_name, chatroom_new_key, is_active) VALUES (1, 'Old 1', 'room_dup@conference.a', 'Old 1', 'room_dup@conference.a', '1')`,
		`INSERT INTO om_chatroom (chatroom_id, chatroom_name, chatroom_key, chatroom_new_name, chatroom_new_key, is_active) VALUES (2, 'Old 2', 'ROOM_DUP@conference.a', 'Old 2', 'ROOM_DUP@conference.a', '1')`,
		`INSERT INTO om_chatroom (chatroom_id, chatroom_name, chatroom_key, chatroom_new_name, chatroom_new_key, is_active) VALUES (3, 'Newest', ' room_dup@conference.a ', 'Newest', 'room_dup@conference.a', '1')`,
		`INSERT INTO om_chatroom_user (chatroom_id, server_user_id, role, is_active, user_display_name) VALUES (1, 10, 'O', '1', 'Owner')`,
		`INSERT INTO om_chatroom_user (chatroom_id, server_user_id, role, is_active, user_display_name) VALUES (2, 10, 'O', '1', 'Owner')`,
		`INSERT INTO om_chatroom_user (chatroom_id, server_user_id, role, is_active, user_display_name) VALUES (2, 11, 'M', '1', 'Member')`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			db.Close()
			t.Fatalf("seed %q: %v", stmt, err)
		}
	}

	if err := ensureOMDBTables(db); err != nil {
		db.Close()
		t.Fatalf("ensureOMDBTables: %v", err)
	}

	var roomCount int
	var survivorID int64
	if err := db.QueryRow(`SELECT COUNT(*), COALESCE(MAX(chatroom_id), 0) FROM om_chatroom`).Scan(&roomCount, &survivorID); err != nil {
		db.Close()
		t.Fatalf("count rooms: %v", err)
	}
	if roomCount != 1 || survivorID != 3 {
		db.Close()
		t.Fatalf("after dedup: count=%d survivor=%d, want 1 / 3", roomCount, survivorID)
	}

	var memberCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM om_chatroom_user WHERE chatroom_id = 3`).Scan(&memberCount); err != nil {
		db.Close()
		t.Fatalf("count members: %v", err)
	}
	if memberCount != 2 {
		db.Close()
		t.Fatalf("repointed unique members = %d, want 2", memberCount)
	}

	// Direct duplicate insert must be rejected by the unique index.
	if _, err := db.Exec(`INSERT INTO om_chatroom (chatroom_name, chatroom_key, chatroom_new_name, chatroom_new_key, is_active) VALUES ('Dup', 'ROOM_DUP@CONFERENCE.A', 'Dup', 'ROOM_DUP@CONFERENCE.A', '1')`); err == nil {
		db.Close()
		t.Fatal("expected unique index violation on case-insensitive duplicate chatroom_key")
	}
	db.Close()

	// Subsequent insertOMDBChatRoom with mixed casing and resource must update the survivor row.
	gotID := insertOMDBChatRoom(dir, Chatroom{
		Key:      "ROOM_DUP@Conference.A/nick",
		NewKey:   "ROOM_DUP@Conference.A/nick",
		Name:     "Updated Name",
		IsActive: true,
		Members: []ChatroomMember{
			{ServerUserID: 10, DisplayName: "Owner", Role: "O", IsActive: true},
			{ServerUserID: 10, DisplayName: "Owner", Role: "O", IsActive: true},
		},
	})
	if gotID != 3 {
		t.Fatalf("insertOMDBChatRoom mixed-case/resource id = %d, want 3", gotID)
	}

	meta, err := loadMetadataSnapshot(dir)
	if err != nil {
		t.Fatalf("loadMetadataSnapshot: %v", err)
	}
	if len(meta.Chatrooms) != 1 || meta.Chatrooms[0].Name != "Updated Name" {
		t.Fatalf("loaded chatrooms = %+v, want single Updated Name", meta.Chatrooms)
	}
}

func TestWaveAFlushOMLogQueueDrainsBeforeCloseSQLitePool(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	prof := ensureOMProfileDir("", "wavea_flush")
	enableSQLitePool(prof)

	now := time.Now()
	tbl := "M" + now.Format("200601")
	const count = 8
	for i := 0; i < count; i++ {
		enqueueOMLogUpsert(prof, "wavea_flush", Message{
			Table:      tbl,
			Date:       now.Format("2006-01-02"),
			Time:       now.Format("15:04:05"),
			Type:       "R",
			UserID:     4,
			From:       "Alex",
			To:         "Self",
			MessageID:  "FLUSH-MSG-" + string(rune('A'+i)),
			Message:    "queued payload",
			IsOutgoing: false,
		})
	}

	flushOMLogQueue()
	closeSQLitePool()

	// Verify pool init caches were cleared by closePooledSQLiteConns.
	omDBWriteMu.Lock()
	omDBCacheLen := len(omDBInited)
	omDBWriteMu.Unlock()
	omLogWriteMu.Lock()
	omLogCacheLen := len(omLogColsCache)
	omLogWriteMu.Unlock()
	seenDBMu.Lock()
	seenCacheLen := len(seenDBInited)
	seenDBMu.Unlock()
	if omDBCacheLen != 0 || omLogCacheLen != 0 || seenCacheLen != 0 {
		t.Fatalf("pool caches not cleared: omDB=%d omLog=%d seen=%d", omDBCacheLen, omLogCacheLen, seenCacheLen)
	}

	db, err := sql.Open("sqlite", filepath.Join(prof, "Log", "OMLog.db3"))
	if err != nil {
		t.Fatalf("open OMLog.db3: %v", err)
	}
	defer db.Close()

	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ` + tbl + ` WHERE message_id LIKE 'FLUSH-MSG-%'`).Scan(&rows); err != nil {
		t.Fatalf("count flushed rows: %v", err)
	}
	if rows != count {
		t.Fatalf("flushed rows = %d, want %d", rows, count)
	}
}
