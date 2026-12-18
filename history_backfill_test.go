package main

import (
	"strings"
	"testing"
	"time"
)

func TestRequestBacklogSyncWindowWithoutCursor(t *testing.T) {
	cc := &captureConn{}
	c := &XMPPClient{conn: cc, myJID: "4@a/om", saveLogOnServer: true}
	if err := c.RequestBacklogSync("", "", 3); err != nil {
		t.Fatalf("RequestBacklogSync: %v", err)
	}
	got := cc.buf.String()
	for _, want := range []string{"mt='15'", "synclog='1'", "mday='3'", "os='win'"} {
		if !strings.Contains(got, want) {
			t.Fatalf("window backlog stanza missing %q: %s", want, got)
		}
	}
	for _, bad := range []string{"mcnt=", "offline=", "mid=", "tdt="} {
		if strings.Contains(got, bad) {
			t.Fatalf("window backlog stanza must not contain %q: %s", bad, got)
		}
	}
}

func TestRequestBacklogSyncSaveLogShape(t *testing.T) {
	cc := &captureConn{}
	c := &XMPPClient{conn: cc, myJID: "4@a/om", saveLogOnServer: true}
	if err := c.RequestBacklogSync("m1", "2026-12-18 04:39:31", 3); err != nil {
		t.Fatalf("RequestBacklogSync: %v", err)
	}
	got := cc.buf.String()
	for _, want := range []string{"mid='m1'", "tdt='2026-12-18 04:39:31'", "synclog='1'", "os='win'"} {
		if !strings.Contains(got, want) {
			t.Fatalf("cursor backlog stanza missing %q: %s", want, got)
		}
	}
	for _, bad := range []string{"mcnt=", "offline="} {
		if strings.Contains(got, bad) {
			t.Fatalf("cursor backlog stanza must not contain %q: %s", bad, got)
		}
	}
}

func TestSyncBacklogIgnoresLocalCursor(t *testing.T) {
	cc := &captureConn{}
	c := &XMPPClient{
		conn:               cc,
		myJID:              "4@a/om",
		selfName:           "Alex",
		saveLogOnServer:    true,
		peerResources:      map[string]string{},
		joinedRooms:        map[string]string{},
		lastRoomTypingSent: map[string]time.Time{},
	}
	a := &App{
		xmpp:     c,
		status:   StatusInfo{Connected: true},
		auth:     AuthState{MyJID: "4@a/om", Username: "alex_test"},
		messages: []Message{{MessageID: "FYGI7Z20261218123931", Date: "2026-12-18", Time: "12:39:31", Table: "M202612", LogID: 1}},
	}
	if err := a.SyncBacklog(3); err != nil {
		t.Fatalf("SyncBacklog: %v", err)
	}
	got := cc.buf.String()
	var backlog string
	for _, part := range strings.Split(got, "<message") {
		if strings.Contains(part, "mt='15' synclog='1'") {
			backlog = part
			break
		}
	}
	if backlog == "" || !strings.Contains(backlog, "mday='3'") {
		t.Fatalf("SyncBacklog did not request a recent window: %s", got)
	}
	for _, bad := range []string{"mid=", "tdt=", "mcnt=", "offline="} {
		if strings.Contains(backlog, bad) {
			t.Fatalf("SyncBacklog sent local cursor %q: %s", bad, backlog)
		}
	}
}

func TestFetchMonthsMessagesOrdersBackfilledRows(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	prof := ensureOMProfileDir("", "alex_test")
	if prof == "" {
		t.Fatal("failed to init profile dir")
	}
	tbl := "M" + time.Now().Format("200601")
	now := time.Now()
	upsertOMLogMessage(prof, "alex_test", Message{
		Table: tbl, Date: now.Format("2006-01-02"), Time: "12:39:31", UserID: 2, Type: "R",
		From: "Mark Angelo Landingin", To: "Alex", MessageID: "new1", Message: "today",
	})
	upsertOMLogMessage(prof, "alex_test", Message{
		Table: tbl, Date: now.AddDate(0, 0, -1).Format("2006-01-02"), Time: "11:05:34", UserID: 2, Type: "R",
		From: "Mark Angelo Landingin", To: "Alex", MessageID: "old1", Message: "yesterday",
	})
	_, _, msgs, err := fetchMonthsMessages(prof, nil, 1)
	if err != nil {
		t.Fatalf("fetchMonthsMessages: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("loaded %d messages, want 2: %+v", len(msgs), msgs)
	}
	if msgs[0].Message != "yesterday" || msgs[1].Message != "today" {
		t.Fatalf("messages out of order: %+v", msgs)
	}
}

func TestLoginNeedsHistoryReloadUsesPreDialState(t *testing.T) {
	if !loginNeedsHistoryReload(false, `C:\profiles\ALEX_TEST`, "alex_test", "alex_test") {
		t.Fatal("logout clears messages; login must reload disk history even if a live message arrives during dial")
	}
	if loginNeedsHistoryReload(true, `C:\profiles\ALEX_TEST`, "alex_test", "alex_test") {
		t.Fatal("reconnect with loaded messages should not reload disk history")
	}
	if !loginNeedsHistoryReload(true, `C:\profiles\ALEX_TEST`, "alex_test", "other_user") {
		t.Fatal("account switch must reload disk history")
	}
	if !loginNeedsHistoryReload(true, "", "alex_test", "alex_test") {
		t.Fatal("empty profile dir must reload disk history")
	}
}

func TestInsertMessageChronologically(t *testing.T) {
	msgs := []Message{
		{MessageID: "new", Date: "2026-12-18", Time: "12:39:31", LogID: 1},
	}
	msgs = insertMessageChronologically(msgs, Message{MessageID: "old", Date: "2026-12-17", Time: "11:05:34", LogID: 2})
	msgs = insertMessageChronologically(msgs, Message{MessageID: "newer", Date: "2026-12-18", Time: "12:40:00", LogID: 3})
	if len(msgs) != 3 || msgs[0].MessageID != "old" || msgs[1].MessageID != "new" || msgs[2].MessageID != "newer" {
		t.Fatalf("messages out of order: %+v", msgs)
	}
}
