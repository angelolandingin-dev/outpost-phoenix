package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWaveBDirectWALReadWithActiveWriter(t *testing.T) {
	// Include spaces in the profile path to verify direct WAL reads work cleanly on Windows.
	prof := filepath.Join(t.TempDir(), "Profile With Spaces", "ALICE")
	if got := ensureOMProfileDir(prof, "alice"); got != prof {
		t.Fatalf("ensureOMProfileDir = %q, want %q", got, prof)
	}
	enableSQLitePool(prof)
	defer closeSQLitePool()

	// Seed metadata and initial message via pooled writers.
	upsertOMDBUser(prof, Contact{
		ServerUserID: 42,
		UserKey:      "bob@example.com",
		DisplayName:  "Bob",
		GroupName:    "Engineering",
		Status:       "Online",
		IsActive:     true,
	})
	curTable := "M" + time.Now().Format("200601")
	upsertOMLogMessage(prof, "alice", Message{
		Table:     curTable,
		Date:      time.Now().Format("2006-01-02"),
		Time:      "10:00:00",
		UserID:    42,
		Type:      "R",
		From:      "Bob",
		To:        "Alice",
		MessageID: "seed-msg",
		Message:   "initial",
	})

	// Missing file returns os.ErrNotExist.
	if err := withDBReadOnly(filepath.Join(prof, "does-not-exist.db3"), func(*sql.DB) error { return nil }); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist for missing DB, got %v", err)
	}

	// Verify read-only connection rejects writes.
	logPath := filepath.Join(prof, "Log", "OMLog.db3")
	if err := withDBReadOnly(logPath, func(db *sql.DB) error {
		_, err := db.Exec(`CREATE TABLE should_fail (id INTEGER)`)
		return err
	}); err == nil {
		t.Fatalf("expected write on withDBReadOnly connection to fail")
	}

	// Concurrently write via pooled writers while reading via loadMetadataSnapshot and fetchMonthsMessages.
	const iterations = 25
	errCh := make(chan error, 3)
	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		today := time.Now().Format("2006-01-02")
		for i := 0; i < iterations; i++ {
			upsertOMLogMessage(prof, "alice", Message{
				Table:     curTable,
				Date:      today,
				Time:      fmt.Sprintf("10:01:%02d", i%60),
				UserID:    42,
				Type:      "S",
				From:      "Alice",
				To:        "Bob",
				MessageID: fmt.Sprintf("wal-msg-%d", i),
				Message:   fmt.Sprintf("hello %d", i),
			})
			upsertOMDBUser(prof, Contact{
				ServerUserID: 42,
				UserKey:      "bob@example.com",
				DisplayName:  "Bob",
				GroupName:    "Engineering",
				Status:       "Online",
				IsActive:     true,
			})
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			meta, err := loadMetadataSnapshot(prof)
			if err != nil {
				errCh <- fmt.Errorf("loadMetadataSnapshot iter %d: %w", i, err)
				return
			}
			if len(meta.Contacts) == 0 {
				errCh <- fmt.Errorf("loadMetadataSnapshot iter %d returned 0 contacts", i)
				return
			}
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			_, _, msgs, err := fetchMonthsMessages(prof, newMetadataCache(), 2)
			if err != nil {
				errCh <- fmt.Errorf("fetchMonthsMessages iter %d: %w", i, err)
				return
			}
			if len(msgs) == 0 {
				errCh <- fmt.Errorf("fetchMonthsMessages iter %d returned 0 messages", i)
				return
			}
		}
	}()

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	// Final read sees all written messages.
	_, _, msgs, err := fetchMonthsMessages(prof, newMetadataCache(), 2)
	if err != nil {
		t.Fatalf("final fetchMonthsMessages: %v", err)
	}
	if len(msgs) != iterations+1 {
		t.Fatalf("expected %d messages after concurrent WAL writes, got %d", iterations+1, len(msgs))
	}
}

func TestWaveBNoSentinelDatesAndUniqueMessageID(t *testing.T) {
	prof := filepath.Join(t.TempDir(), "ALICE")
	ensureOMProfileDir(prof, "alice")
	tbl := "M" + time.Now().Format("200601")

	upsertOMLogMessage(prof, "alice", Message{
		Table:           tbl,
		Date:            "2026-12-22",
		Time:            "23:59:59",
		UserID:          10,
		Type:            "S",
		From:            "Alice",
		To:              "Bob",
		MessageID:       "unique-msg-1",
		Message:         "hello",
		SeenDate:        "",
		MessageReadDate: "",
	})

	// Upsert the same MessageID with a different UserID and next-day date (midnight rollover).
	upsertOMLogMessage(prof, "alice", Message{
		Table:             tbl,
		Date:              "2026-12-23",
		Time:              "00:00:01",
		UserID:            99,
		Type:              "S",
		From:              "Alice",
		To:                "Bob",
		MessageID:         "UNIQUE-MSG-1",
		Message:           "hello",
		IsDelivered:       true,
		IsServerDelivered: true,
	})

	logPath := filepath.Join(prof, "Log", "OMLog.db3")
	err := withDBReadOnly(logPath, func(db *sql.DB) error {
		var count int
		if err := db.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM "%s" WHERE lower(message_id) = 'unique-msg-1'`, tbl)).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			t.Fatalf("expected 1 row for unique-msg-1 after upsert with different user_id/date, got %d", count)
		}

		var uid int64
		var seenDate, readDate sql.NullString
		var delivered int
		if err := db.QueryRow(fmt.Sprintf(`SELECT user_id, seen_date, message_read_date, is_delivered FROM "%s" WHERE lower(message_id) = 'unique-msg-1'`, tbl)).Scan(&uid, &seenDate, &readDate, &delivered); err != nil {
			return err
		}
		if uid != 99 {
			t.Fatalf("expected updated user_id=99, got %d", uid)
		}
		if delivered != 1 {
			t.Fatalf("expected is_delivered=1, got %d", delivered)
		}
		if strings.Contains(seenDate.String, "1900-01-01") || seenDate.String != "" {
			t.Fatalf("expected empty/NULL seen_date, got %q (valid=%v)", seenDate.String, seenDate.Valid)
		}
		if strings.Contains(readDate.String, "1900-01-01") || readDate.String != "" {
			t.Fatalf("expected empty/NULL message_read_date, got %q (valid=%v)", readDate.String, readDate.Valid)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("withDBReadOnly: %v", err)
	}
}

func TestWaveBDeleteRoomMessagesDoesNotCreateEmptyMonthTables(t *testing.T) {
	prof := filepath.Join(t.TempDir(), "ALICE")
	ensureOMProfileDir(prof, "alice")
	curTable := "M" + time.Now().Format("200601")

	// Insert one room message and one DM message into the single existing month table.
	upsertOMLogMessage(prof, "alice", Message{
		Table:        curTable,
		Date:         time.Now().Format("2006-01-02"),
		Time:         "12:00:00",
		UserID:       7,
		Type:         "R",
		From:         "Bob",
		MessageID:    "room-msg-1",
		Message:      "room hello",
		IsChatroom:   true,
		IsGroupchat:  true,
		GroupChatKey: "team@conference.a",
	})
	upsertOMLogMessage(prof, "alice", Message{
		Table:     curTable,
		Date:      time.Now().Format("2006-01-02"),
		Time:      "12:01:00",
		UserID:    7,
		Type:      "R",
		From:      "Bob",
		To:        "Alice",
		MessageID: "dm-msg-1",
		Message:   "dm hello",
	})

	deleteOMLogRoomMessages(prof, "alice", "team@conference.a")

	logPath := filepath.Join(prof, "Log", "OMLog.db3")
	err := withDBReadOnly(logPath, func(db *sql.DB) error {
		tables, err := listMonthTablesDesc(db)
		if err != nil {
			return err
		}
		if len(tables) != 1 || tables[0] != curTable {
			t.Fatalf("expected only existing month table [%s], got %v", curTable, tables)
		}
		var roomCount, dmCount int
		if err := db.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM "%s" WHERE lower(COALESCE(groupchat_key, '')) = 'team@conference.a'`, curTable)).Scan(&roomCount); err != nil {
			return err
		}
		if roomCount != 0 {
			t.Fatalf("expected 0 room messages remaining, got %d", roomCount)
		}
		if err := db.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM "%s" WHERE message_id = 'dm-msg-1'`, curTable)).Scan(&dmCount); err != nil {
			return err
		}
		if dmCount != 1 {
			t.Fatalf("expected DM message to remain untouched, got %d", dmCount)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("withDBReadOnly: %v", err)
	}
}

func TestWaveBExportUnescapesLegacyEntities(t *testing.T) {
	msgs := []Message{
		{
			Date:      "2026-12-22",
			Time:      "11:00:00",
			From:      "Alice",
			To:        "Bob",
			MessageID: "e1",
			Message:   "a &lt; b &amp; c &gt; d",
		},
	}

	mdBytes, err := formatConversationExport("Test Chat", "md", msgs)
	if err != nil {
		t.Fatalf("formatConversationExport(md): %v", err)
	}
	md := string(mdBytes)
	if !strings.Contains(md, "a < b & c > d") {
		t.Fatalf("expected markdown export to contain unescaped text, got:\n%s", md)
	}
	if strings.Contains(md, "&lt;") || strings.Contains(md, "&gt;") || strings.Contains(md, "&amp;") {
		t.Fatalf("markdown export still contains HTML entities:\n%s", md)
	}

	jsonBytes, err := formatConversationExport("Test Chat", "json", msgs)
	if err != nil {
		t.Fatalf("formatConversationExport(json): %v", err)
	}
	if !strings.Contains(string(jsonBytes), `"a < b & c > d"`) {
		t.Fatalf("expected raw JSON export to contain clean UTF-8 text, got:\n%s", string(jsonBytes))
	}
	var parsed exportedConversationJSON
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("unmarshal json export: %v", err)
	}
	if len(parsed.Messages) != 1 || parsed.Messages[0].Message != "a < b & c > d" {
		t.Fatalf("unexpected JSON exported message: %+v", parsed.Messages)
	}
}

func TestWaveBConfigReencryptsPlaintextOnLoad(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DPAPI re-encryption applies on Windows")
	}
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("AppData", appData)
	if !strings.HasPrefix(strings.ToLower(configFilePath()), strings.ToLower(appData)) {
		t.Skip("could not redirect config directory")
	}

	rawCfg := map[string]any{
		"serverHost":    "127.0.0.1",
		"serverPort":    15121,
		"username":      "alice",
		"savedPassword": "legacy-plaintext-password",
		"rememberLogin": true,
	}
	data, _ := json.MarshalIndent(rawCfg, "", "  ")
	if err := os.MkdirAll(filepath.Dir(configFilePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configFilePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}

	loaded := loadConfig()
	if loaded.SavedPassword != "legacy-plaintext-password" {
		t.Fatalf("loadConfig SavedPassword = %q, want legacy-plaintext-password", loaded.SavedPassword)
	}

	// Without any explicit save, config.json on disk must already be re-encrypted with dpapi:.
	diskData, err := os.ReadFile(configFilePath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(diskData), "legacy-plaintext-password") {
		t.Fatalf("config.json still contains plaintext password after loadConfig(): %s", diskData)
	}
	if !strings.Contains(string(diskData), dpapiPrefix) {
		t.Fatalf("config.json missing %q prefix after loadConfig(): %s", dpapiPrefix, diskData)
	}
}
