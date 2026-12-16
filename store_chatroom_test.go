package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// An empty group created in Outpost must persist to OM.db3 like an
// official-created room, or it vanishes on the next reload (rooms load
// only from om_chatroom).
func TestInsertOMDBChatRoomPersistsEmptyGroup(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "OM.db3"))
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`CREATE TABLE om_chatroom (
			chatroom_id INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
			chatroom_name NVARCHAR(50), chatroom_key NVARCHAR(50),
			chatroom_new_name NVARCHAR(100), photo_key NVARCHAR(100),
			chatroom_new_key NVARCHAR(100), admin_only_chat BOOLEAN,
			leave_room BOOLEAN,
			chatroom_notification BOOLEAN, updated_date NVARCHAR(50),
			is_remote_server BOOLEAN, remote_server_id INTEGER,
			is_active BOOLEAN, pin_message NTEXT)`,
		`CREATE TABLE om_chatroom_user (
			chatroom_user_id INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
			chatroom_id INTEGER, server_user_id INTEGER, role text,
			is_active BOOLEAN, user_display_name NVARCHAR(50))`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()

	room := Chatroom{
		Key:      "a_20261212090000@conference.100.110.197.61",
		NewKey:   "a_20261212090000@conference.100.110.197.61",
		Name:     "Empty Group",
		IsActive: true,
		Members: []ChatroomMember{
			{ServerUserID: 87, DisplayName: "Owner", Role: "O", IsActive: true},
			{ServerUserID: 101, DisplayName: "Member", Role: "M", IsActive: true},
		},
	}
	id := insertOMDBChatRoom(dir, room)
	if id == 0 {
		t.Fatal("insert returned 0 id")
	}

	meta, err := loadMetadataSnapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(meta.Chatrooms) != 1 {
		t.Fatalf("loaded %d rooms, want 1", len(meta.Chatrooms))
	}
	got := meta.Chatrooms[0]
	if got.Name != "Empty Group" || !got.IsActive || got.ChatroomID != id {
		t.Fatalf("room = %+v", got)
	}
	if got.AllowLeave {
		t.Fatalf("allowLeave = true, want false (inserted zero value)")
	}
	if len(got.Members) != 2 || got.Members[1].ServerUserID != 101 {
		t.Fatalf("members = %+v", got.Members)
	}

	// Re-inserting the same key (invite/cmd44 path) must not duplicate the
	// row, must reactivate it, and overwrites the stored name like
	// official's AddChatRoom upsert does on every roomconfig.
	db2, _ := sql.Open("sqlite", filepath.Join(dir, "OM.db3"))
	_, _ = db2.Exec(`UPDATE om_chatroom SET is_active = 0`)
	db2.Close()
	again := room
	again.Name = "Group with Someone"
	again.Members = nil
	if id2 := insertOMDBChatRoom(dir, again); id2 != id {
		t.Fatalf("re-insert id = %d, want %d", id2, id)
	}
	meta, _ = loadMetadataSnapshot(dir)
	if len(meta.Chatrooms) != 1 || meta.Chatrooms[0].Name != "Group with Someone" || !meta.Chatrooms[0].IsActive {
		t.Fatalf("after re-insert: %+v", meta.Chatrooms)
	}
	if len(meta.Chatrooms[0].Members) != 2 {
		t.Fatalf("members clobbered by empty re-insert: %+v", meta.Chatrooms[0].Members)
	}

	// leave_room round-trips through the dedicated updater, and a NULL
	// leave_room (official rows predating the flag) loads as allowed.
	updateOMDBChatRoomLeaveRoom(dir, room.Key, true)
	db3, _ := sql.Open("sqlite", filepath.Join(dir, "OM.db3"))
	if _, err := db3.Exec(`INSERT INTO om_chatroom (chatroom_name, chatroom_key, chatroom_new_name, chatroom_new_key, admin_only_chat, leave_room, is_active) VALUES ('Null Room', 'null_1@conference.x', 'Null Room', 'null_1@conference.x', '0', NULL, '1')`); err != nil {
		t.Fatal(err)
	}
	db3.Close()
	meta, err = loadMetadataSnapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]Chatroom{}
	for _, r := range meta.Chatrooms {
		byKey[r.Key] = r
	}
	if !byKey[room.Key].AllowLeave {
		t.Fatalf("allowLeave after updater = false, want true")
	}
	if nr, ok := byKey["null_1@conference.x"]; !ok || !nr.AllowLeave {
		t.Fatalf("NULL leave_room room = %+v (present=%v), want AllowLeave true", nr, ok)
	}
}
