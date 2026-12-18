package main

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestIsMisparsedStarLogMessage(t *testing.T) {
	cases := []struct {
		id, body string
		want     bool
	}{
		{"2026-12-17T05:37:00", "2026-12-16T21:22:46", true},
		{"2026-01-01T00:00:00", "2026-12-31T23:59:59", true},
		{"4S40US20261218110558", "2026-12-16T21:22:46", false},
		{"2026-12-17T05:37:00", "?", false},
		{"2026-12-17T05:37:00", "wat", false},
		{"2026-13-17T05:37:00", "2026-12-16T21:22:46", false},
		{"2026-12-17T05:37:00", "2026-12-16T25:22:46", false},
		{"", "2026-12-16T21:22:46", false},
		{"2026-12-17T05:37:00", "", false},
		{"2026-12-17 05:37:00", "2026-12-16 21:22:46", false},
	}
	for _, c := range cases {
		if got := isMisparsedStarLogMessage(c.id, c.body); got != c.want {
			t.Errorf("isMisparsedStarLogMessage(%q, %q) = %v, want %v", c.id, c.body, got, c.want)
		}
	}
}

func TestHandleMessageSkipsMisparsedStarLogRow(t *testing.T) {
	var msgs []Message
	c := newPhase5TestClient()
	c.myJID = "101@a/om"
	c.selfName = "Alexander James Soriano"
	c.cb.OnMessage = func(m Message) { msgs = append(msgs, m) }

	c.handleMessage(rawMessage{
		Type: "chat", From: "87@a/om", To: "101@a/om",
		ID: "2026-12-17T05:37:00", Body: "2026-12-16T21:22:46",
	})
	if len(msgs) != 0 {
		t.Fatalf("misparsed star-log row delivered %d messages: %+v", len(msgs), msgs)
	}

	c.handleMessage(rawMessage{
		Type: "chat", From: "87@a/om", To: "101@a/om",
		ID: "10U6N320261218110551", Body: "?",
	})
	c.handleMessage(rawMessage{
		Type: "chat", From: "87@a/om", To: "101@a/om",
		ID: "JR243L20261218110554", Body: "2026-12-16T21:22:46",
	})
	if len(msgs) != 2 {
		t.Fatalf("real messages delivered %d, want 2: %+v", len(msgs), msgs)
	}
	if msgs[0].MessageID != "10U6N320261218110551" || msgs[0].Message != "?" {
		t.Errorf("first real message = %+v", msgs[0])
	}
	if msgs[1].MessageID != "JR243L20261218110554" || msgs[1].Message != "2026-12-16T21:22:46" {
		t.Errorf("timestamp-bodied real message = %+v", msgs[1])
	}
}

func TestOMLogSkipsAndRepairsMisparsedStarLogRows(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	prof := ensureOMProfileDir("", "alexander")
	if prof == "" {
		t.Fatal("failed to init profile dir")
	}
	tbl := "M" + time.Now().Format("200601")
	date := time.Now().Format("2006-01-02")
	rows := []Message{
		{Table: tbl, Date: date, Time: "11:05:00", UserID: 87, Type: "R", From: "Mark Angelo Landingin", To: "Alexander James Soriano", MessageID: "2026-12-17T05:37:00", Message: "2026-12-16T21:22:46"},
		{Table: tbl, Date: date, Time: "11:05:01", UserID: 87, Type: "R", From: "Mark Angelo Landingin", To: "Alexander James Soriano", MessageID: "10U6N320261218110551", Message: "?"},
		{Table: tbl, Date: date, Time: "11:05:02", UserID: 87, Type: "R", From: "Mark Angelo Landingin", To: "Alexander James Soriano", MessageID: "JR243L20261218110554", Message: "2026-12-16T21:22:46"},
	}
	for _, m := range rows {
		upsertOMLogMessage(prof, "alexander", m)
	}

	_, _, msgs, err := fetchMonthsMessages(prof, nil, 1)
	if err != nil {
		t.Fatalf("fetchMonthsMessages: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("fetchMonthsMessages returned %d rows, want 2: %+v", len(msgs), msgs)
	}
	for _, m := range msgs {
		if m.MessageID == "2026-12-17T05:37:00" {
			t.Fatalf("misparsed star-log row leaked into history: %+v", m)
		}
	}

	repairOMLogCompatibility(prof, "alexander", nil)
	db, err := sql.Open("sqlite", filepath.Join(prof, "Log", "OMLog.db3"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var bogus, real int
	if err := db.QueryRow(`SELECT COUNT(*) FROM "`+tbl+`" WHERE message_id = ?`, "2026-12-17T05:37:00").Scan(&bogus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM "`+tbl+`" WHERE message_id <> ?`, "2026-12-17T05:37:00").Scan(&real); err != nil {
		t.Fatal(err)
	}
	if bogus != 0 || real != 2 {
		t.Fatalf("after repair: bogus rows=%d real rows=%d, want 0 and 2", bogus, real)
	}
}
