package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoomSeenEngine(t *testing.T) {
	dir := t.TempDir()

	// Missing DB is a no-op, not an error.
	mergeSeenReaders(dir, []Message{{IsChatroom: true, GroupChatKey: "r1@x", MessageID: "m1"}})

	recordRoomSeen(dir, "r1@x", "M1", "Alice")
	recordRoomSeen(dir, "r1@x", "m1", "Alice") // duplicate, case differs
	recordRoomSeen(dir, "r1@x", "m1", "Bob")
	recordRoomSeen(dir, "r1@x", "m1", "bad@jid") // rejected
	recordRoomSeen(dir, "r2@x", "m9", "Carol")   // other room
	recordRoomSeen(dir, "", "m1", "Dave")        // rejected

	if _, err := os.Stat(filepath.Join(dir, "outpost_seen.db3")); err != nil {
		t.Fatalf("seen db not created: %v", err)
	}

	msgs := []Message{
		{IsChatroom: true, GroupChatKey: "R1@X", MessageID: "m1", ReadUsers: "Bob"},
		{IsChatroom: true, GroupChatKey: "r1@x", MessageID: "m2"},
		{GroupChatKey: "r1@x", MessageID: "m1"}, // DM-shaped: untouched
	}
	mergeSeenReaders(dir, msgs)

	if got := msgs[0].ReadUsers; got != "Bob, Alice" {
		t.Fatalf("room msg readers = %q, want Bob, Alice", got)
	}
	if msgs[1].ReadUsers != "" {
		t.Fatalf("unseen msg got readers %q", msgs[1].ReadUsers)
	}
	if msgs[2].ReadUsers != "" {
		t.Fatalf("DM msg got readers %q", msgs[2].ReadUsers)
	}

	readers := loadRoomSeenReaders(dir)
	key := "r1@x|m1"
	if len(readers[key]) != 2 || strings.Join(readers[key], ",") != "Alice,Bob" {
		t.Fatalf("stored readers = %v", readers[key])
	}
}
