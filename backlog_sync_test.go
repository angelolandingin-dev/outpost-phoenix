package main

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestRequestBacklogPageWireFormat(t *testing.T) {
	cc := &captureConn{}
	c := &XMPPClient{conn: cc, myJID: "10@a/om", saveLogOnServer: true}

	if err := c.RequestBacklogPage(0, "", 30, true); err != nil {
		t.Fatalf("RequestBacklogPage initial: %v", err)
	}
	got := cc.buf.String()
	if !strings.Contains(got, "mt='15'") || !strings.Contains(got, "synclog='1'") || !strings.Contains(got, "mday='30'") || !strings.Contains(got, "sync_edits='1'") || !strings.Contains(got, "os='win'") {
		t.Fatalf("unexpected initial RequestBacklogPage stanza: %s", got)
	}
	if strings.Contains(got, "after_id=") || strings.Contains(got, "mcnt=") || strings.Contains(got, "tdt=") {
		t.Fatalf("initial RequestBacklogPage should omit after_id/mcnt/tdt: %s", got)
	}

	cc.buf.Reset()
	if err := c.RequestBacklogPage(420, "2026-12-20 10:00:00", 3, true); err != nil {
		t.Fatalf("RequestBacklogPage paged: %v", err)
	}
	got = cc.buf.String()
	if !strings.Contains(got, "after_id='420'") || !strings.Contains(got, "tdt='2026-12-20 10:00:00'") || !strings.Contains(got, "sync_edits='1'") {
		t.Fatalf("unexpected paged RequestBacklogPage stanza: %s", got)
	}
	if strings.Contains(got, "mday=") {
		t.Fatalf("paged RequestBacklogPage with tdt should omit mday: %s", got)
	}

	cc.buf.Reset()
	c.saveLogOnServer = false
	if err := c.RequestBacklogPage(0, "", 3, true); err != nil {
		t.Fatalf("RequestBacklogPage offline fallback: %v", err)
	}
	got = cc.buf.String()
	if !strings.Contains(got, "offline='1'") || strings.Contains(got, "after_id=") || strings.Contains(got, "mday=") {
		t.Fatalf("expected offline='1' without cursor/window when saveLogOnServer=false, got: %s", got)
	}
}

func TestHandleMessageCmd61EmitsBacklogPageEvent(t *testing.T) {
	var got XMPPBacklogPageEvent
	called := false
	c := &XMPPClient{
		cb: XMPPCallbacks{
			OnBacklogPage: func(ev XMPPBacklogPageEvent) {
				called = true
				got = ev
			},
		},
	}

	rawXML := `<message from='a' to='10@a' cmd='61' synclog='1' lastmsgid='500' next_after_id='500' has_more='1'/>`
	var rm rawMessage
	if err := xml.Unmarshal([]byte(rawXML), &rm); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	c.handleMessage(rm)
	if !called {
		t.Fatal("OnBacklogPage was not called for cmd='61'")
	}
	if !got.SyncLog || !got.HasMore || got.NextAfterID != 500 || got.LastMsgID != "500" {
		t.Fatalf("unexpected XMPPBacklogPageEvent: %+v", got)
	}
}

func TestSyncBacklogCursorPaginationAndLastSyncPersistence(t *testing.T) {
	prof := ensureOMProfileDir(t.TempDir(), "alice")
	cc := &captureConn{}
	client := &XMPPClient{conn: cc, myJID: "10@a/om", profileDir: prof, saveLogOnServer: true}
	a := &App{
		profileDir: prof,
		meta:       newMetadataCache(),
		xmpp:       client,
		auth:       AuthState{MyJID: "10@a/om", Username: "alice"},
		status:     StatusInfo{Connected: true},
	}

	// Fresh profile: SyncBacklog(30) should request 30-day backfill with sync_edits='1'.
	if err := a.SyncBacklog(30); err != nil {
		t.Fatalf("SyncBacklog: %v", err)
	}
	got := cc.buf.String()
	if !strings.Contains(got, "synclog='1'") || !strings.Contains(got, "mday='30'") || !strings.Contains(got, "sync_edits='1'") {
		t.Fatalf("fresh SyncBacklog stanza mismatch: %s", got)
	}

	// Non-synclog cmd='61' must be ignored and not persist LastSyncUTC.
	cc.buf.Reset()
	a.handleXMPPBacklogPage(XMPPBacklogPageEvent{SyncLog: false, HasMore: false})
	if saved := getOMDBSetting(prof, "LastSyncUTC"); saved != "" {
		t.Fatalf("non-synclog cmd='61' unexpectedly persisted LastSyncUTC=%q", saved)
	}

	// Page 1 has_more='1', next_after_id=250 -> must request page 2 with after_id='250'.
	cc.buf.Reset()
	a.handleXMPPBacklogPage(XMPPBacklogPageEvent{SyncLog: true, HasMore: true, NextAfterID: 250})
	got = cc.buf.String()
	if !strings.Contains(got, "after_id='250'") || !strings.Contains(got, "mday='30'") || !strings.Contains(got, "sync_edits='1'") {
		t.Fatalf("page 2 stanza mismatch: %s", got)
	}
	if saved := getOMDBSetting(prof, "LastSyncUTC"); saved != "" {
		t.Fatalf("intermediate page unexpectedly persisted LastSyncUTC=%q", saved)
	}

	// Final page has_more='0' -> must stop paging and persist LastSyncUTC.
	cc.buf.Reset()
	a.handleXMPPBacklogPage(XMPPBacklogPageEvent{SyncLog: true, HasMore: false, NextAfterID: 300})
	if cc.buf.Len() != 0 {
		t.Fatalf("final page should not send another request, sent: %s", cc.buf.String())
	}
	saved := getOMDBSetting(prof, "LastSyncUTC")
	if saved == "" {
		t.Fatal("final page did not persist LastSyncUTC in OM.db3")
	}

	// Subsequent SyncBacklog must use tdt = LastSyncUTC - 60s instead of mday.
	cc.buf.Reset()
	if err := a.SyncBacklog(3); err != nil {
		t.Fatalf("second SyncBacklog: %v", err)
	}
	got = cc.buf.String()
	if !strings.Contains(got, "tdt='") || strings.Contains(got, "mday='") || !strings.Contains(got, "sync_edits='1'") {
		t.Fatalf("incremental SyncBacklog should use tdt and sync_edits, got: %s", got)
	}
}

func TestLoadOMLogMessagesSortsChronologicallyAcrossOutOfOrderLogIDs(t *testing.T) {
	prof := ensureOMProfileDir(t.TempDir(), "alice")
	later := Message{
		MessageID:  "msg-later",
		ConvoKey:   "room:r1@conference.a",
		IsChatroom: true,
		Room:       "r1@conference.a",
		From:       "Bob",
		To:         "r1@conference.a",
		Date:       "2026-12-21",
		Time:       "08:01:00",
		Message:    "Monday morning",
	}
	earlier := Message{
		MessageID:  "msg-earlier",
		ConvoKey:   "room:r1@conference.a",
		IsChatroom: true,
		Room:       "r1@conference.a",
		From:       "Regine",
		To:         "r1@conference.a",
		Date:       "2026-12-19",
		Time:       "16:55:00",
		Message:    "Saturday afternoon",
	}
	// Insert Monday first so it gets a lower log_id than Saturday (backfill order).
	upsertOMLogMessage(prof, "alice", later)
	upsertOMLogMessage(prof, "alice", earlier)

	_, _, msgs, err := fetchMonthsMessages(prof, newMetadataCache(), 1)
	if err != nil {
		t.Fatalf("fetchMonthsMessages: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("loaded %d messages, want 2", len(msgs))
	}
	if msgs[0].MessageID != "msg-earlier" || msgs[1].MessageID != "msg-later" {
		t.Fatalf("messages not sorted chronologically: got [%s (%s %s), %s (%s %s)]",
			msgs[0].MessageID, msgs[0].Date, msgs[0].Time,
			msgs[1].MessageID, msgs[1].Date, msgs[1].Time)
	}
}
