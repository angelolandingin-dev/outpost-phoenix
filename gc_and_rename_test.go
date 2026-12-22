package main

import (
	"testing"
	"time"
)

func TestRepairOMLogCompatibilityPreservesConferenceARooms(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	prof := ensureOMProfileDir("", "alice")

	now := time.Now()
	msg := Message{
		Table:        "M" + now.Format("200601"),
		Date:         now.Format("2006-01-02"),
		Time:         now.Format("15:04:05"),
		Type:         "R",
		From:         "Bob",
		To:           "a_20261217110529@conference.a",
		Room:         "Phoenix Test GC",
		GroupChatKey: "a_20261217110529@conference.a",
		IsChatroom:   true,
		IsGroupchat:  true,
		MessageID:    "GC-KEEP-1",
		Message:      "do not wipe me",
	}
	upsertOMLogMessage(prof, "alice", msg)

	repairOMLogCompatibility(prof, "alice", map[string]int64{"bob": 4})

	_, _, msgs, err := fetchMonthsMessages(prof, newMetadataCache(), 1)
	if err != nil {
		t.Fatalf("fetchMonthsMessages: %v", err)
	}
	if len(msgs) != 1 || msgs[0].MessageID != "GC-KEEP-1" {
		t.Fatalf("expected @conference.a room message to survive repairOMLogCompatibility, got %+v", msgs)
	}
}

func TestResolveMessageIdentityMergesRenamedDMContactByServerUserID(t *testing.T) {
	meta := newMetadataCache()
	alex := Contact{
		ServerUserID: 4,
		UserKey:      "4@a",
		DisplayName:  "Alex Soriano",
	}
	meta.Contacts = []Contact{alex}
	meta.UsersByServerID[4] = alex
	meta.UsersByName["alex soriano"] = alex

	oldMsg := Message{
		Type:   "R",
		UserID: 4,
		From:   "Alex",
		To:     "Mark Angelo Landingin",
	}
	newMsg := Message{
		Type:   "R",
		UserID: 4,
		From:   "4",
		To:     "Mark Angelo Landingin",
	}
	outOld := Message{
		Type:   "S",
		UserID: 4,
		From:   "Mark Angelo Landingin",
		To:     "Alex",
	}

	resolveMessageIdentity(&oldMsg, meta, "Mark Angelo Landingin")
	resolveMessageIdentity(&newMsg, meta, "Mark Angelo Landingin")
	resolveMessageIdentity(&outOld, meta, "Mark Angelo Landingin")

	for name, m := range map[string]Message{"oldMsg": oldMsg, "newMsg": newMsg, "outOld": outOld} {
		if m.ConvoKey != "dm:alex soriano" || m.PeerName != "Alex Soriano" {
			t.Fatalf("%s resolved to convoKey=%q peer=%q, want dm:alex soriano / Alex Soriano", name, m.ConvoKey, m.PeerName)
		}
	}
}
