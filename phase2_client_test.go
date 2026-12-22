package main

import (
	"bufio"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newMockIQClient(t *testing.T, handler func(reqXML string) string) (*XMPPClient, func()) {
	t.Helper()
	clientConn, serverConn := net.Pipe()
	c := &XMPPClient{
		conn:      clientConn,
		reader:    bufio.NewReader(clientConn),
		stopCh:    make(chan struct{}),
		iqWaiters: make(map[string]chan rawIQ),
		myJID:     "alice@a/om",
		selfName:  "Alice",
	}

	// Stream raw stanzas directly (handshake already consumed <stream:stream>).
	go func() {
		defer serverConn.Close()
		dec := xml.NewDecoder(serverConn)
		for {
			tok, err := dec.Token()
			if err != nil {
				return
			}
			se, ok := tok.(xml.StartElement)
			if !ok {
				continue
			}
			if se.Name.Local == "iq" {
				var raw struct {
					XMLName  xml.Name   `xml:"iq"`
					Attrs    []xml.Attr `xml:",any,attr"`
					InnerXML string     `xml:",innerxml"`
				}
				if err := dec.DecodeElement(&raw, &se); err != nil {
					return
				}
				var b strings.Builder
				b.WriteString("<iq")
				for _, a := range raw.Attrs {
					b.WriteString(fmt.Sprintf(" %s='%s'", a.Name.Local, xmlEscape(a.Value)))
				}
				b.WriteString(">")
				b.WriteString(raw.InnerXML)
				b.WriteString("</iq>")
				if reply := handler(b.String()); reply != "" {
					_, _ = io.WriteString(serverConn, reply)
				}
			}
		}
	}()

	go c.readLoop()

	cleanup := func() {
		c.Close()
		_ = serverConn.Close()
	}
	return c, cleanup
}

func extractIQID(t *testing.T, reqXML string) string {
	t.Helper()
	var iq struct {
		ID string `xml:"id,attr"`
	}
	if err := xml.Unmarshal([]byte(reqXML), &iq); err != nil {
		t.Fatalf("unmarshal req IQ: %v (%s)", err, reqXML)
	}
	if iq.ID == "" {
		t.Fatalf("missing id attr in req IQ: %s", reqXML)
	}
	return iq.ID
}

func TestPhase2MultiReactionPerUser(t *testing.T) {
	ts1 := "2026-12-22 01:00:00"
	ts2 := "2026-12-22 01:01:00"
	ts3 := "2026-12-22 01:02:00"

	// Add multiple distinct emojis by the same user and another user.
	cur := applyReactionEntry("", "Alice", "👍", ts1)
	if cur != "Alice||👍||"+ts1 {
		t.Fatalf("unexpected first reaction: %q", cur)
	}
	cur = applyReactionEntry(cur, "Alice", "❤️", ts2)
	if cur != "Alice||👍||"+ts1+";Alice||❤️||"+ts2 {
		t.Fatalf("expected both Alice emojis kept, got %q", cur)
	}
	cur = applyReactionEntry(cur, "Bob", "👍", ts3)
	if cur != "Alice||👍||"+ts1+";Alice||❤️||"+ts2+";Bob||👍||"+ts3 {
		t.Fatalf("expected Bob emoji appended, got %q", cur)
	}

	// Individual emoji toggle-off (case-insensitive reactor match, exact emoji match).
	cur = applyReactionEntry(cur, "alice", "👍", "2026-12-22 01:03:00")
	if cur != "Alice||❤️||"+ts2+";Bob||👍||"+ts3 {
		t.Fatalf("expected only (Alice, 👍) removed, got %q", cur)
	}

	// Explicit clear (emoji == "") removes all entries for Alice while preserving Bob.
	cur = applyReactionEntry(cur, "Alice", "🎉", "2026-12-22 01:04:00")
	if strings.Count(cur, ";") != 2 {
		t.Fatalf("expected 3 entries before clear, got %q", cur)
	}
	cur = applyReactionEntry(cur, "alice", "", "2026-12-22 01:05:00")
	if cur != "Bob||👍||"+ts3 {
		t.Fatalf("expected explicit clear to remove all Alice entries and keep Bob, got %q", cur)
	}

	// Also verify handleXMPPReaction end-to-end on App.
	a := &App{
		auth:   AuthState{Username: "alice01", DisplayName: "Alice"},
		status: StatusInfo{SelfName: "Alice"},
		messages: []Message{{
			MessageID:    "m100",
			Table:        "M202612",
			ReactedUsers: "Alice||👍||" + ts1,
		}},
	}
	a.handleXMPPReaction(XMPPReactionEvent{
		FromJID:   "room1@conference.a/Alice",
		ChatKey:   "room1@conference.a",
		MessageID: "m100",
		Emoji:     "🔥",
		IsRoom:    true,
	})
	got := a.messages[0].ReactedUsers
	if !strings.Contains(got, "Alice||👍||") || !strings.Contains(got, "Alice||🔥||") {
		t.Fatalf("expected both 👍 and 🔥 on message, got %q", got)
	}
	// Toggle off 🔥 only
	a.handleXMPPReaction(XMPPReactionEvent{
		FromJID:   "room1@conference.a/Alice",
		ChatKey:   "room1@conference.a",
		MessageID: "m100",
		Emoji:     "🔥",
		IsRoom:    true,
	})
	got = a.messages[0].ReactedUsers
	if !strings.Contains(got, "Alice||👍||") || strings.Contains(got, "🔥") {
		t.Fatalf("expected 🔥 toggled off while keeping 👍, got %q", got)
	}
	// Explicit clear
	a.handleXMPPReaction(XMPPReactionEvent{
		FromJID:   "room1@conference.a/Alice",
		ChatKey:   "room1@conference.a",
		MessageID: "m100",
		Emoji:     "",
		IsRoom:    true,
	})
	if a.messages[0].ReactedUsers != "" {
		t.Fatalf("expected empty ReactedUsers after explicit clear, got %q", a.messages[0].ReactedUsers)
	}
}

func TestPhase2SearchServerMessagesIQ(t *testing.T) {
	var capturedReq string
	client, cleanup := newMockIQClient(t, func(reqXML string) string {
		capturedReq = reqXML
		id := extractIQID(t, reqXML)
		return fmt.Sprintf(
			`<iq type='result' id='%s'><query xmlns='outpost:search'>`+
				`<item mid='m1' dt='2026-12-20 14:30:00' from='alice@a' to='bob@a' room='' body='hello world' is_file='0' file_name=''/>`+
				`<item mid='m2' dt='2026-12-21T08:15:45Z' from='bob@a' to='' room='dev@conference.a' body='see file' is_file='1' file_name='spec.pdf'/>`+
				`</query></iq>`,
			xmlEscape(id),
		)
	})
	defer cleanup()

	app := &App{
		xmpp:         client,
		auth:         AuthState{Authenticated: true, Username: "alice"},
		lastPassword: "secret",
	}

	items, err := app.SearchServerMessages(ServerSearchRequest{
		Query:   "spec",
		From:    "bob@a",
		HasFile: true,
		Limit:   25,
	})
	if err != nil {
		t.Fatalf("SearchServerMessages error: %v", err)
	}
	// Check request XML omitted empty attrs and included non-empty ones.
	for _, want := range []string{`xmlns="outpost:search"`, `q="spec"`, `from="bob@a"`, `has_file="1"`, `limit="25"`} {
		if !strings.Contains(capturedReq, want) && !strings.Contains(capturedReq, strings.ReplaceAll(want, `"`, `'`)) {
			t.Fatalf("request IQ missing %s: %s", want, capturedReq)
		}
	}
	for _, absent := range []string{"convo=", "has_link=", "before=", "after="} {
		if strings.Contains(capturedReq, absent) {
			t.Fatalf("request IQ should omit empty attr %s: %s", absent, capturedReq)
		}
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].MessageID != "m1" || items[0].Body != "hello world" || items[0].IsFile {
		t.Fatalf("unexpected item[0]: %+v", items[0])
	}
	wantT0 := time.Date(2026, 12, 20, 14, 30, 0, 0, time.UTC).In(time.Local)
	if items[0].Date != wantT0.Format("2006-01-02") || items[0].Time != wantT0.Format("15:04:05") {
		t.Fatalf("item[0] local date/time = %s %s, want %s %s", items[0].Date, items[0].Time, wantT0.Format("2006-01-02"), wantT0.Format("15:04:05"))
	}
	if items[1].MessageID != "m2" || items[1].Room != "dev@conference.a" || !items[1].IsFile || items[1].FileName != "spec.pdf" {
		t.Fatalf("unexpected item[1]: %+v", items[1])
	}
	wantT1 := time.Date(2026, 12, 21, 8, 15, 45, 0, time.UTC).In(time.Local)
	if items[1].Date != wantT1.Format("2006-01-02") || items[1].Time != wantT1.Format("15:04:05") {
		t.Fatalf("item[1] local date/time = %s %s, want %s %s", items[1].Date, items[1].Time, wantT1.Format("2006-01-02"), wantT1.Format("15:04:05"))
	}
}

func TestPhase2UnfurlURLAndCache(t *testing.T) {
	var hits atomic.Int32
	client, cleanup := newMockIQClient(t, func(reqXML string) string {
		hits.Add(1)
		id := extractIQID(t, reqXML)
		if strings.Contains(reqXML, "empty.example") {
			return fmt.Sprintf(`<iq type='result' id='%s'><query xmlns='outpost:unfurl' url='https://empty.example'/></iq>`, xmlEscape(id))
		}
		return fmt.Sprintf(
			`<iq type='result' id='%s'><query xmlns='outpost:unfurl' url='https://outpost.dev' title='Outpost' description='Team chat' image='https://outpost.dev/og.png' site='Outpost'/></iq>`,
			xmlEscape(id),
		)
	})
	defer cleanup()

	app := &App{
		xmpp:         client,
		auth:         AuthState{Authenticated: true, Username: "alice"},
		lastPassword: "secret",
	}

	p1, err := app.UnfurlURL("https://outpost.dev")
	if err != nil {
		t.Fatalf("UnfurlURL error: %v", err)
	}
	if p1.Title != "Outpost" || p1.Description != "Team chat" || p1.Image != "https://outpost.dev/og.png" || p1.Site != "Outpost" {
		t.Fatalf("unexpected preview: %+v", p1)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected 1 server hit, got %d", hits.Load())
	}

	// Second call must hit cache, not server.
	p2, err := app.UnfurlURL("https://outpost.dev")
	if err != nil {
		t.Fatalf("cached UnfurlURL error: %v", err)
	}
	if p2 != p1 {
		t.Fatalf("cached preview mismatch: %+v vs %+v", p2, p1)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected cache hit with still 1 server hit, got %d", hits.Load())
	}

	// Negative/empty result is also cached.
	pe1, err := app.UnfurlURL("https://empty.example")
	if err != nil {
		t.Fatalf("empty UnfurlURL error: %v", err)
	}
	if pe1.Title != "" || pe1.URL != "https://empty.example" {
		t.Fatalf("unexpected empty preview: %+v", pe1)
	}
	_, err = app.UnfurlURL("https://empty.example")
	if err != nil {
		t.Fatalf("cached empty UnfurlURL error: %v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("expected negative result cached (2 total hits), got %d", hits.Load())
	}
}

func TestPhase2ChangeMyPasswordIQ(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	var capturedReq string
	client, cleanup := newMockIQClient(t, func(reqXML string) string {
		capturedReq = reqXML
		id := extractIQID(t, reqXML)
		if strings.Contains(reqXML, "wrong-old") {
			return fmt.Sprintf(`<iq type='error' id='%s'><error type='auth' code='401'><text>current password incorrect</text></error></iq>`, xmlEscape(id))
		}
		return fmt.Sprintf(`<iq type='result' id='%s'><query xmlns='outpost:password' ok='1'/></iq>`, xmlEscape(id))
	})
	defer cleanup()

	app := &App{
		xmpp:         client,
		auth:         AuthState{Authenticated: true, Username: "alice"},
		lastPassword: "old-password",
		config: AppConfig{
			RememberLogin: true,
			SavedPassword: "old-password",
		},
	}

	// Error case must not update saved password.
	res, err := app.ChangeMyPassword("wrong-old", "new-password")
	if err == nil || res.OK {
		t.Fatalf("expected error on wrong current password, got res=%+v err=%v", res, err)
	}
	if !strings.Contains(err.Error(), "current password incorrect") {
		t.Fatalf("unexpected error message: %v", err)
	}
	if app.lastPassword != "old-password" || app.config.SavedPassword != "old-password" {
		t.Fatalf("password should not have changed on error")
	}

	// Success case updates lastPassword and SavedPassword.
	res, err = app.ChangeMyPassword("old-password", "new-password")
	if err != nil || !res.OK {
		t.Fatalf("ChangeMyPassword failed: res=%+v err=%v", res, err)
	}
	if !strings.Contains(capturedReq, `current="old-password"`) && !strings.Contains(capturedReq, `current='old-password'`) {
		t.Fatalf("request IQ missing current attr: %s", capturedReq)
	}
	if !strings.Contains(capturedReq, `next="new-password"`) && !strings.Contains(capturedReq, `next='new-password'`) {
		t.Fatalf("request IQ missing next attr: %s", capturedReq)
	}
	if app.lastPassword != "new-password" {
		t.Fatalf("expected lastPassword updated to new-password, got %q", app.lastPassword)
	}
	if app.config.SavedPassword != "new-password" {
		t.Fatalf("expected SavedPassword updated to new-password, got %q", app.config.SavedPassword)
	}
}

func TestPhase2SessionsListAndRevokeIQ(t *testing.T) {
	var lastReq string
	client, cleanup := newMockIQClient(t, func(reqXML string) string {
		lastReq = reqXML
		id := extractIQID(t, reqXML)
		if strings.Contains(reqXML, "action=") {
			return fmt.Sprintf(`<iq type='result' id='%s'><query xmlns='outpost:sessions' revoked='1'/></iq>`, xmlEscape(id))
		}
		return fmt.Sprintf(
			`<iq type='result' id='%s'><query xmlns='outpost:sessions'>`+
				`<session id='s1' resource='om' remote='10.0.0.5:51234' connected_at='2026-12-22 00:10:00' current='1'/>`+
				`<session id='s2' resource='om-mobile' remote='10.0.0.9:43210' connected_at='2026-12-21 22:00:00' current='0'/>`+
				`</query></iq>`,
			xmlEscape(id),
		)
	})
	defer cleanup()

	app := &App{
		xmpp:         client,
		auth:         AuthState{Authenticated: true, Username: "alice"},
		lastPassword: "secret",
	}

	sessions, err := app.ListMySessions()
	if err != nil {
		t.Fatalf("ListMySessions error: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}
	if sessions[0].ID != "s1" || sessions[0].Resource != "om" || sessions[0].Remote != "10.0.0.5:51234" || !sessions[0].Current {
		t.Fatalf("unexpected session[0]: %+v", sessions[0])
	}
	if sessions[1].ID != "s2" || sessions[1].Resource != "om-mobile" || sessions[1].Current {
		t.Fatalf("unexpected session[1]: %+v", sessions[1])
	}

	res, err := app.RevokeMySession("s2")
	if err != nil || !res.OK {
		t.Fatalf("RevokeMySession failed: res=%+v err=%v", res, err)
	}
	if (!strings.Contains(lastReq, `action="revoke"`) && !strings.Contains(lastReq, `action='revoke'`)) ||
		(!strings.Contains(lastReq, `session_id="s2"`) && !strings.Contains(lastReq, `session_id='s2'`)) {
		t.Fatalf("unexpected revoke IQ: %s", lastReq)
	}
}
