package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Legacy local group-seen store beside the official databases.
//
// The official Output Messenger server does not relay group read receipts, so
// older builds cached readers here. Outpost Server now provides server-backed
// per-reader room receipts (live push + cmd89 sync + readusers backlog attr),
// which are persisted in OMLog.db3's readusers column instead. This engine is
// retained only to merge any pre-existing outpost_seen.db3 data on load.

// mergeReadUsersList merges comma-separated reader display names without
// duplicates, preserving first-seen order.
func mergeReadUsersList(existing, extra string) string {
	seen := map[string]bool{}
	var out []string
	for _, list := range []string{existing, extra} {
		for _, part := range strings.Split(list, ",") {
			part = strings.TrimSpace(part)
			if part == "" || strings.Contains(part, "@") {
				continue
			}
			key := strings.ToLower(part)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, part)
		}
	}
	return strings.Join(out, ", ")
}

func seenDBPath(profileDir string) string {
	return filepath.Join(profileDir, "outpost_seen.db3")
}

func openSeenDB(profileDir string) (*sql.DB, error) {
	if strings.TrimSpace(profileDir) == "" {
		return nil, os.ErrNotExist
	}
	if err := os.MkdirAll(profileDir, 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", seenDBPath(profileDir)+"?_busy_timeout=2000")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS room_seen (
		room_key TEXT NOT NULL,
		message_id TEXT NOT NULL,
		reader TEXT NOT NULL,
		seen_at TEXT NOT NULL,
		PRIMARY KEY (room_key, message_id, reader)
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// recordRoomSeen appends one displayed receipt. Idempotent per reader.
func recordRoomSeen(profileDir, roomKey, messageID, reader string) {
	roomKey = strings.TrimSpace(roomKey)
	messageID = strings.TrimSpace(messageID)
	reader = strings.TrimSpace(reader)
	if roomKey == "" || messageID == "" || reader == "" || strings.Contains(reader, "@") {
		return
	}
	db, err := openSeenDB(profileDir)
	if err != nil {
		return
	}
	defer db.Close()
	_, _ = db.Exec(
		`INSERT OR IGNORE INTO room_seen (room_key, message_id, reader, seen_at) VALUES (?, ?, ?, ?)`,
		roomKey, messageID, reader, time.Now().Format("2006-01-02 15:04:05"),
	)
}

// loadRoomSeenReaders returns "room|message" (both lowercased) -> readers in
// first-seen order.
func loadRoomSeenReaders(profileDir string) map[string][]string {
	out := map[string][]string{}
	if strings.TrimSpace(profileDir) == "" {
		return out
	}
	if _, err := os.Stat(seenDBPath(profileDir)); err != nil {
		return out
	}
	db, err := sql.Open("sqlite", seenDBPath(profileDir)+"?_busy_timeout=2000")
	if err != nil {
		return out
	}
	defer db.Close()
	rows, err := db.Query(`SELECT room_key, message_id, reader FROM room_seen ORDER BY seen_at, rowid`)
	if err != nil {
		return out
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var room, msg, reader string
		if err := rows.Scan(&room, &msg, &reader); err != nil {
			continue
		}
		reader = strings.TrimSpace(reader)
		if reader == "" {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(room)) + "|" + strings.ToLower(strings.TrimSpace(msg))
		dedupe := key + "|" + strings.ToLower(reader)
		if seen[dedupe] {
			continue
		}
		seen[dedupe] = true
		out[key] = append(out[key], reader)
	}
	return out
}

// mergeSeenReaders unions stored readers into ReadUsers of chatroom messages.
func mergeSeenReaders(profileDir string, msgs []Message) {
	readersByKey := loadRoomSeenReaders(profileDir)
	if len(readersByKey) == 0 {
		return
	}
	for i := range msgs {
		m := &msgs[i]
		if !m.IsChatroom && !m.IsGroupchat {
			continue
		}
		room := strings.TrimSpace(m.GroupChatKey)
		if room == "" {
			continue
		}
		extra := readersByKey[strings.ToLower(room)+"|"+strings.ToLower(strings.TrimSpace(m.MessageID))]
		if len(extra) == 0 {
			continue
		}
		if m.ReadUsers != "" {
			extra = append(strings.Split(m.ReadUsers, ","), extra...)
		}
		seen := map[string]bool{}
		var clean []string
		for _, p := range extra {
			p = strings.TrimSpace(p)
			if p == "" || seen[strings.ToLower(p)] {
				continue
			}
			seen[strings.ToLower(p)] = true
			clean = append(clean, p)
		}
		m.ReadUsers = strings.Join(clean, ", ")
	}
}
