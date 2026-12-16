package main

import "testing"
// Room receipts and reactions reach us either MUC-style (room/nick) or as a
// server relay carrying the reader's full JID (<uid>@a/om). Only the first form
// has a person in the resource; the second must survive intact so the uid can be
// resolved to a display name.
func TestRoomActorLabel(t *testing.T) {
	cases := []struct {
		name string
		from string
		fu   string
		want string
	}{
		{"muc nick", "a_2026@conference.100.110.197.61/Alexander James Soriano", "", "Alexander James Soriano"},
		{"muc nick beats fu", "a_2026@conference.100.110.197.61/Alexander James Soriano", "12", "Alexander James Soriano"},
		{"receipt relay", "12@a/om", "", "12@a/om"},
		{"receipt relay with fu", "12@a/om", "12", "12"},
		{"bare room with fu", "a_2026@conference.100.110.197.61", "87", "87"},
		{"bare room", "a_2026@conference.100.110.197.61", "", "a_2026@conference.100.110.197.61"},
	}
	for _, c := range cases {
		if got := roomActorLabel(c.from, c.fu); got != c.want {
			t.Errorf("%s: roomActorLabel(%q, %q) = %q, want %q", c.name, c.from, c.fu, got, c.want)
		}
	}
}

// The relay form has to resolve through the contact index, otherwise the
// seen-by list would show "om" for every reader.
func TestResolveRoomSenderRelayedJID(t *testing.T) {
	meta := &MetadataCache{
		Contacts:        []Contact{{ServerUserID: 12, DisplayName: "Alexander James Soriano"}},
		UsersByServerID: map[int64]Contact{12: {ServerUserID: 12, DisplayName: "Alexander James Soriano"}},
		UsersByName:     map[string]Contact{"alexander james soriano": {ServerUserID: 12, DisplayName: "Alexander James Soriano"}},
	}
	for _, raw := range []string{"12@a/om", "12", "Alexander James Soriano"} {
		uid, name := resolveRoomSender(meta, roomActorLabel(raw, ""))
		if uid != 12 || name != "Alexander James Soriano" {
			t.Errorf("resolveRoomSender(%q) = (%d, %q), want (12, %q)", raw, uid, name, "Alexander James Soriano")
		}
	}
}

// A room receipt must survive handleMessage with the reader intact, in both
// shapes the server uses, and must fan out one event per batched message id.
func TestHandleMessageRoomReceipt(t *testing.T) {
	var got []XMPPReceiptEvent
	c := &XMPPClient{myJID: "87@a/om", selfName: "Mark Angelo Landingin"}
	c.cb.OnReceipt = func(ev XMPPReceiptEvent) { got = append(got, ev) }

	c.handleMessage(rawMessage{
		Type:     "groupchat",
		From:     "12@a/om",
		Chatroom: "1",
		MTable:   "M202612",
		XList:    []rawXEvent{{Displayed: &struct{}{}, ID: "abc123,def456"}},
	})
	if len(got) != 2 {
		t.Fatalf("relayed receipt produced %d events, want 2: %+v", len(got), got)
	}
	if got[0].ReaderName != "12@a/om" || !got[0].Displayed || got[0].MessageID != "abc123" {
		t.Errorf("relayed receipt = %+v, want reader 12@a/om displayed abc123", got[0])
	}
	if got[1].MessageID != "def456" {
		t.Errorf("second batched id = %q, want def456", got[1].MessageID)
	}

	got = nil
	c.handleMessage(rawMessage{
		Type:     "groupchat",
		From:     "a_2026@conference.100.110.197.61/Alexander James Soriano",
		Chatroom: "1",
		XList:    []rawXEvent{{Displayed: &struct{}{}, ID: "xyz789"}},
	})
	if len(got) != 1 || got[0].ReaderName != "Alexander James Soriano" || !got[0].Displayed {
		t.Errorf("muc receipt = %+v, want reader by nick", got)
	}
}

// Room typing reaches the UI with the sender's nickname, so the bar can name the
// person instead of falling back to "Someone".
func TestHandleMessageRoomTyping(t *testing.T) {
	var typing []XMPPTypingEvent
	c := &XMPPClient{myJID: "87@a/om", selfName: "Mark Angelo Landingin"}
	c.cb.OnTyping = func(ev XMPPTypingEvent) { typing = append(typing, ev) }

	c.handleMessage(rawMessage{
		Type:     "groupchat",
		From:     "a_2026@conference.100.110.197.61/Alexander James Soriano",
		Chatroom: "1",
		MT:       "5",
	})
	if len(typing) != 1 {
		t.Fatalf("room typing produced %d events, want 1", len(typing))
	}
	if !typing[0].IsRoom || !typing[0].Typing || typing[0].SenderName != "Alexander James Soriano" {
		t.Errorf("room typing = %+v, want named room typing", typing[0])
	}

	// Our own typing echoed back by the server carries the account nickname and
	// must not raise a bar for ourselves.
	typing = nil
	c.handleMessage(rawMessage{
		Type:     "groupchat",
		From:     "a_2026@conference.100.110.197.61/Mark Angelo Landingin",
		Chatroom: "1",
		MT:       "5",
	})
	if len(typing) != 0 {
		t.Errorf("self typing echo leaked: %+v", typing)
	}
}
