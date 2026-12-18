package main

import (
	"strings"
	"testing"
	"time"
)

func newPhase5TestClient() *XMPPClient {
	return &XMPPClient{
		myJID:         "10@a/om",
		selfName:      "Alice",
		peerResources: make(map[string]string),
		joinedRooms:   make(map[string]string),
	}
}

func TestHandleMessageBacklogOfflineAndOldDT(t *testing.T) {
	var msgs []Message
	c := newPhase5TestClient()
	c.cb.OnMessage = func(m Message) { msgs = append(msgs, m) }

	c.handleMessage(rawMessage{
		Type: "chat", From: "20@a/om", To: "10@a", ID: "hist1",
		DT: "2020-01-01 00:00:00", Body: "old dt history",
	})
	if len(msgs) != 1 {
		t.Fatalf("old dt history produced %d messages, want 1", len(msgs))
	}
	if msgs[0].IsUnread {
		t.Fatal("old dt history row must be stored without unread flag")
	}

	nowUTC := time.Now().UTC().Format("2006-01-02 15:04:05")
	c.handleMessage(rawMessage{
		Type: "chat", From: "20@a/om", To: "10@a", ID: "hist2",
		DT: nowUTC, Offline: "true", Body: "offline=true history row",
	})
	if len(msgs) != 2 || msgs[1].IsUnread {
		t.Fatalf("offline=true row = %+v (count=%d), want backlog non-unread", msgs[len(msgs)-1], len(msgs))
	}

	c.handleMessage(rawMessage{
		Type: "chat", From: "20@a/om", To: "10@a", ID: "hist3",
		Offline: "1", Body: "offline=1 history row",
	})
	if len(msgs) != 3 || msgs[2].IsUnread {
		t.Fatalf("offline=1 row = %+v (count=%d), want backlog non-unread", msgs[len(msgs)-1], len(msgs))
	}

	c.handleMessage(rawMessage{
		Type: "chat", From: "20@a/om", To: "10@a", ID: "live1",
		Body: "live direct message",
	})
	if len(msgs) != 4 || !msgs[3].IsUnread {
		t.Fatalf("live incoming DM = %+v (count=%d), want unread", msgs[len(msgs)-1], len(msgs))
	}

	// History/star end markers are never chat rows.
	c.handleMessage(rawMessage{Type: "custom", Cmd: "61"})
	c.handleMessage(rawMessage{Type: "chat", Cmd: "61", From: "20@a", ID: "ignored", Body: "marker"})
	if len(msgs) != 4 {
		t.Fatalf("cmd=61 markers leaked into messages: count=%d", len(msgs))
	}
}

func TestHandleMessageHistoryRoomRows(t *testing.T) {
	var msgs []Message
	c := newPhase5TestClient()
	c.cb.OnMessage = func(m Message) { msgs = append(msgs, m) }

	c.handleMessage(rawMessage{
		Type: "groupchat", From: "20@a", To: "10@a/om", ID: "rh1",
		DT: "2020-01-01 00:00:00", Offline: "true",
		GCKey: "room1@conference.a", Body: "room history with gckey",
	})
	if len(msgs) != 1 {
		t.Fatalf("gckey history row produced %d messages, want 1", len(msgs))
	}
	if !msgs[0].IsChatroom || msgs[0].ChatKey != "room1@conference.a" || msgs[0].GroupChatKey != "room1@conference.a" {
		t.Fatalf("gckey history row room keys wrong: %+v", msgs[0])
	}
	if msgs[0].IsUnread {
		t.Fatalf("room backlog row must not be unread: %+v", msgs[0])
	}

	c.handleMessage(rawMessage{
		Type: "chat", Chatroom: "1", From: "20@a", To: "10@a/om", ID: "rh2",
		DT: "2020-01-01 00:00:01", Offline: "1", F: "room2@conference.a", Body: "room history with f",
	})
	if len(msgs) != 2 || msgs[1].ChatKey != "room2@conference.a" {
		t.Fatalf("f attr history row room key wrong: %+v", msgs[len(msgs)-1])
	}
}

func TestHandleMessageStarSyncAndFiAttr(t *testing.T) {
	var stars []XMPPStarEvent
	c := newPhase5TestClient()
	c.cb.OnStarMessage = func(ev XMPPStarEvent) { stars = append(stars, ev) }

	c.handleMessage(rawMessage{
		Type: "star", ID: "m1", From: "20@a", To: "10@a", MType: "R",
		DT: "2026-12-16 10:00:00", FiAttr: "1", Body: "starred hello",
	})
	if len(stars) != 1 {
		t.Fatalf("star row produced %d events, want 1", len(stars))
	}
	if stars[0].MessageID != "m1" || stars[0].Body != "starred hello" || stars[0].MType != "R" || !stars[0].IsFile || stars[0].IsRoom {
		t.Fatalf("star row = %+v, want m1/R/file/DM", stars[0])
	}

	c.handleMessage(rawMessage{
		Type: "star", ID: "r1", From: "room@conference.a", To: "10@a",
		MType: "groupchat", Chatroom: "1", Body: "room star",
	})
	if len(stars) != 2 || !stars[1].IsRoom {
		t.Fatalf("room star row = %+v, want IsRoom=true", stars[len(stars)-1])
	}

	// Empty body row is an unstar notification and must still reach the app.
	c.handleMessage(rawMessage{Type: "star", ID: "m2", From: "20@a", To: "10@a"})
	if len(stars) != 3 || stars[2].MessageID != "m2" || stars[2].Body != "" {
		t.Fatalf("unstar row = %+v, want empty body event", stars[len(stars)-1])
	}
}

func TestHandleMessageDMPinSyncAndLive(t *testing.T) {
	var pins []XMPPPinEvent
	c := newPhase5TestClient()
	c.cb.OnPinMessage = func(ev XMPPPinEvent) { pins = append(pins, ev) }

	body := `[{"pin_id":1,"user_id":10,"pin_user_id":20,"Message":"pin A","modified_date":"2026-12-16 09:00:00"},` +
		`{"pin_id":2,"user_id":30,"pin_user_id":40,"Message":"pin B","modified_date":"2026-12-16 09:05:00"}]`
	c.handleMessage(rawMessage{
		Cmd: "151", Type: "custom", Mode: "GET", SyncDate: "2026-12-16 10:00:00",
		From: "10@a/om", To: "10@a/om", Body: body,
	})
	if len(pins) != 2 {
		t.Fatalf("cmd151 GET array produced %d pin events, want 2: %+v", len(pins), pins)
	}
	if pins[0].FromJID != "20@a" || pins[0].PinMessage != "pin A" || pins[0].IsRoom || pins[0].SyncDate != "2026-12-16 10:00:00" {
		t.Fatalf("pin A event = %+v", pins[0])
	}
	if pins[1].FromJID != "30@a" || pins[1].PinMessage != "pin B" || pins[1].IsRoom {
		t.Fatalf("pin B event = %+v", pins[1])
	}

	// Live add echo to the sender's own session: party is in top-level To.
	c.handleMessage(rawMessage{
		Cmd: "151", Type: "custom", Mode: "Add", From: "10@a/om", To: "20@a",
		Body: `{"UserID":20,"Message":"live pin"}`,
	})
	if len(pins) != 3 || pins[2].FromJID != "20@a" || pins[2].PinMessage != `{"UserID":20,"Message":"live pin"}` || pins[2].IsRoom {
		t.Fatalf("live self echo pin = %+v", pins[len(pins)-1])
	}

	// Live add relayed from the peer.
	c.handleMessage(rawMessage{
		Cmd: "151", Type: "custom", Mode: "Add", From: "20@a/om", To: "10@a",
		Body: `{"UserID":10,"Message":"from peer"}`,
	})
	if len(pins) != 4 || pins[3].FromJID != "20@a" || pins[3].PinMessage != `{"UserID":10,"Message":"from peer"}` {
		t.Fatalf("live peer pin = %+v", pins[len(pins)-1])
	}

	// Live unpin echo has an empty body and must clear the peer's pin.
	c.handleMessage(rawMessage{
		Cmd: "151", Type: "custom", Mode: "Add", From: "10@a", To: "20@a", Body: "",
	})
	if len(pins) != 5 || pins[4].FromJID != "20@a" || pins[4].PinMessage != "" {
		t.Fatalf("live unpin echo = %+v", pins[len(pins)-1])
	}
}

func TestParseRoomConfigIQDisplayValue(t *testing.T) {
	s := `<iq id='a4' from='room1@conference.a' type='set'>` +
		`<query xmlns='http://jabber.org/protocol/muc#owner'><x xmlns='jabber:x:data' type='submit'>` +
		`<field var='muc#roomconfig_roomowners'><value>87@a||Alice||alice</value></field>` +
		`<field var='muc#roomconfig_roommembers'><value>88@a||Bob||bob</value></field>` +
		`</x></query></iq>`
	ev, ok := parseRoomConfigIQ(mustParseIQ(t, s))
	if !ok {
		t.Fatal("parse returned ok=false")
	}
	if len(ev.Owners) != 1 || ev.Owners[0] != "87@a" {
		t.Fatalf("Owners = %v, want [87@a]", ev.Owners)
	}
	if ev.OwnersDisplay["87@a"] != "Alice" {
		t.Fatalf("OwnersDisplay[87@a] = %q, want Alice", ev.OwnersDisplay["87@a"])
	}
	if len(ev.Members) != 1 || ev.MembersDisplay["88@a"] != "Bob" {
		t.Fatalf("Members/Display = %v / %v, want [88@a] / Bob", ev.Members, ev.MembersDisplay)
	}
}

func TestSameRoomUpdatedDate(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"2026-12-16T12:00:00Z", "2026-12-16 12:00:00", true},
		{"2026-12-16T12:00:00.000Z", "2026-12-16 12:00:00", true},
		{"2026-12-16T20:00:00+08:00", "2026-12-16T12:00:00Z", true},
		{"2026-12-16T12:00:00Z", "2026-12-16T12:00:01Z", false},
		{"", "2026-12-16 12:00:00", false},
		{"2026-12-16 12:00:00", "", false},
	}
	for _, tc := range cases {
		if got := sameRoomUpdatedDate(tc.a, tc.b); got != tc.want {
			t.Errorf("sameRoomUpdatedDate(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestRoomListSyncDoesNotRefetchEqualUpdatedDate(t *testing.T) {
	prof := ensureOMProfileDir(t.TempDir(), "alice")
	cc := &captureConn{}
	client := &XMPPClient{conn: cc, myJID: "10@a/om", profileDir: prof}
	a := &App{
		profileDir: prof,
		meta:       newMetadataCache(),
		xmpp:       client,
		auth:       AuthState{MyJID: "10@a/om", Username: "alice"},
	}
	room := "e2e_1@conference.a"
	a.handleRoomConfig(XMPPRoomConfigEvent{
		RoomBare: room, Name: "Team", LeaveRoom: true,
		DT: "2026-12-16T12:00:00Z", Owners: []string{"10@a"},
	})
	cc.buf.Reset()

	// cmd44 uses the UTC space format while the muc#owner IQ used RFC3339;
	// the same instant must not trigger another config refetch (loop guard).
	a.handleRoomListSync(room+"|2026-12-16 12:00:00||", 0)
	if got := cc.buf.String(); strings.Contains(got, "muc#owner") {
		t.Fatalf("cmd44 refetched config for equal updated date: %s", got)
	}

	// A genuinely newer updatedDate still requests the updated form.
	cc.buf.Reset()
	a.handleRoomListSync(room+"|2026-12-16T13:00:00Z||", 0)
	got := cc.buf.String()
	if !strings.Contains(got, "muc#owner") || !strings.Contains(got, "type='get'") {
		t.Fatalf("cmd44 did not refetch changed config: %s", got)
	}
}

func TestHandleXMPPRoomPresenceJoinUpdatesDirectoryMap(t *testing.T) {
	room := "room1@conference.a"
	meta := newMetadataCache()
	meta.Contacts = []Contact{{ServerUserID: 88, UserKey: "88@a", DisplayName: "Bob"}}
	meta.Chatrooms = []Chatroom{{
		Key: room, NewKey: room, Name: "Team", AllowLeave: true, IsActive: true,
		Members: []ChatroomMember{{ServerUserID: 88, DisplayName: "Bob", Role: "M", IsActive: false}},
	}}
	a := &App{meta: meta, auth: AuthState{MyJID: "10@a/om"}, status: StatusInfo{SelfName: "Alice"}}

	a.handleXMPPRoomPresence(XMPPRoomPresenceEvent{RoomJID: room, Nick: "Bob", Available: true})
	if !a.meta.Chatrooms[0].Members[0].IsActive {
		t.Fatal("join echo did not activate existing member")
	}
	if !a.meta.RoomsByKey[room].Members[0].IsActive {
		t.Fatal("join echo did not update RoomsByKey snapshot")
	}

	a.handleXMPPRoomPresence(XMPPRoomPresenceEvent{RoomJID: room, Nick: "Carol", Available: true})
	if len(a.meta.RoomsByKey[room].Members) != 2 {
		t.Fatalf("join echo for new occupant not added to RoomsByKey: %+v", a.meta.RoomsByKey[room].Members)
	}
}

func TestMergeMessageMetadataKeepsStar(t *testing.T) {
	cur := Message{MessageID: "m1", Message: "hello"}
	incoming := Message{MessageID: "m1", IsStarred: true}
	if !mergeMessageMetadata(&cur, incoming) {
		t.Fatal("expected star flag merge to report updated=true")
	}
	if !cur.IsStarred {
		t.Fatal("star flag lost while merging echoed/history row")
	}
}

func TestSyncBacklogOfflineWhenSaveLogOff(t *testing.T) {
	cc := &captureConn{}
	c := &XMPPClient{conn: cc, myJID: "10@a/om"}
	a := &App{xmpp: c, status: StatusInfo{Connected: true}}
	if err := a.SyncBacklog(3); err != nil {
		t.Fatalf("SyncBacklog with saveLogOnServer=false failed: %v", err)
	}
	got := cc.buf.String()
	if !strings.Contains(got, "offline='1'") {
		t.Fatalf("expected offline='1' pull when saveLogOnServer=false, got: %s", got)
	}
	if strings.Contains(got, "mday=") || strings.Contains(got, "cmd='74'") || strings.Contains(got, "cmd='89'") {
		t.Fatalf("unexpected server-log sync stanza when saveLogOnServer=false: %s", got)
	}

	cc.buf.Reset()
	c.saveLogOnServer = true
	if err := a.SyncBacklog(3); err != nil {
		t.Fatalf("SyncBacklog with saveLogOnServer=true failed: %v", err)
	}
	got = cc.buf.String()
	if !strings.Contains(got, "mday='3'") {
		t.Fatalf("expected mday='3' when saveLogOnServer=true, got: %s", got)
	}
}
