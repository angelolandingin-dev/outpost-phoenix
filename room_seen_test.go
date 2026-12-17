package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func roomSeenTestProfile(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "outpost-room-seen-")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() {
		time.Sleep(60 * time.Millisecond)
		for i := 0; i < 40; i++ {
			if err := os.RemoveAll(dir); err == nil {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
	})
	return dir
}

func TestRoomMessageReadUsersAttrParsed(t *testing.T) {
	var got Message
	c := &XMPPClient{myJID: "1@a/om", selfName: "Alice"}
	c.cb.OnMessage = func(m Message) { got = m }
	c.handleMessage(rawMessage{
		Type:          "groupchat",
		From:          "room1@conference.a/Alice",
		Chatroom:      "1",
		ID:            "rmsg1",
		DT:            "2026-12-16 10:00:00",
		ReadUsersAttr: "Bob, Carol",
		Body:          "hello room",
	})
	if got.ReadUsers != "Bob, Carol" {
		t.Fatalf("Message.ReadUsers = %q, want Bob, Carol", got.ReadUsers)
	}
}

func TestHandleXMPPReadSyncRoomReaders(t *testing.T) {
	a := &App{profileDir: roomSeenTestProfile(t), auth: AuthState{Username: "alice"}, messages: []Message{{
		Table:      "M202612",
		MessageID:  "rmsg1",
		IsChatroom: true,
		IsOutgoing: true,
	}}}
	a.status.SelfName = "Alice"

	entry := func(code, msgID, actorUID, name string) XMPPReadEntry {
		return XMPPReadEntry{Fields: []string{code, msgID, "2026-12-16 10:00:00", actorUID, "room1@conference.a", "M202612", name}}
	}
	a.handleXMPPReadSync(XMPPReadSyncEvent{
		Cmd:      89,
		Chatroom: true,
		Entries: []XMPPReadEntry{
			entry("R", "rmsg1", "2", "Bob"),
			entry("R", "rmsg1", "3", "Carol"),
			entry("R", "rmsg1", "2", "Bob"),
		},
	})
	if a.messages[0].ReadUsers != "Bob, Carol" {
		t.Fatalf("ReadUsers after cmd89 = %q, want Bob, Carol", a.messages[0].ReadUsers)
	}
	a.handleXMPPReadSync(XMPPReadSyncEvent{Cmd: 89, Chatroom: true, Entries: []XMPPReadEntry{entry("GA", "rmsg1", "2", "Bob")}})
	if a.messages[0].ReadUsers != "Bob, Carol" {
		t.Fatalf("GA changed ReadUsers to %q", a.messages[0].ReadUsers)
	}
}

func TestHandleXMPPReceiptRoomSeenBy(t *testing.T) {
	a := &App{profileDir: roomSeenTestProfile(t), auth: AuthState{Username: "alice"}, messages: []Message{{
		Table:      "M202612",
		MessageID:  "rmsg1",
		IsChatroom: true,
		IsOutgoing: true,
	}}}
	a.status.SelfName = "Alice"
	a.handleXMPPReceipt(XMPPReceiptEvent{
		MessageID:  "rmsg1",
		FromJID:    "room1@conference.a/Bob",
		ReaderName: "Bob",
		Displayed:  true,
	})
	if a.messages[0].ReadUsers != "Bob" {
		t.Fatalf("ReadUsers after live receipt = %q, want Bob", a.messages[0].ReadUsers)
	}
	if !strings.Contains(a.messages[0].SeenDate, "-") {
		t.Fatalf("SeenDate not updated: %q", a.messages[0].SeenDate)
	}
}
