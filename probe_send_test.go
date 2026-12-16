//go:build probe

package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
		"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Probe harness: logs in as the configured account from a throwaway session and
// sends one stanza into a room, so sync behaviour can be observed in the
// official client without driving the Wails UI. Never runs in a normal go test.
func probeLogin(t *testing.T) (*XMPPClient, func()) {
	t.Helper()
	path := filepath.Join(os.Getenv("APPDATA"), "outpost-phoenix", "config.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var cfg struct {
		ServerHost    string `json:"serverHost"`
		ServerPort    int    `json:"serverPort"`
		Username      string `json:"username"`
		SavedPassword string `json:"savedPassword"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse config: %v", err)
	}
	creds := XMPPCredentials{
		Host:     cfg.ServerHost,
		Port:     cfg.ServerPort,
		Username: cfg.Username,
		Password: cfg.SavedPassword,
		SelfName: envOr("PROBE_NICK", "Mark Angelo Landingin"),
	}
	c, err := DialAndLoginXMPP(creds, XMPPCallbacks{})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	time.Sleep(1500 * time.Millisecond)
	return c, func() { c.Close() }
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func TestProbeSendRoomMessage(t *testing.T) {
	room := envOr("PROBE_ROOM", "a_20261210145541@conference.100.110.197.61")
	body := envOr("PROBE_BODY", "probe "+time.Now().Format("15:04:05"))

	c, done := probeLogin(t)
	defer done()

	if err := c.EnsureJoinedRoom(room); err != nil {
		t.Fatalf("join room: %v", err)
	}
	time.Sleep(500 * time.Millisecond)

	id, err := c.SendChat(room, body, "", true, false, 0)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	t.Logf("sent %q to %s id=%s", body, room, id)
	time.Sleep(3 * time.Second)
}

// Sends an arbitrary raw stanza after login; used to probe whether a command
// or synclog message makes the official client reload a room.
func TestProbeRawStanza(t *testing.T) {
	raw := os.Getenv("PROBE_RAW")
	if raw == "" {
		t.Skip("PROBE_RAW not set")
	}
	c, done := probeLogin(t)
	defer done()
	if room := os.Getenv("PROBE_ROOM"); room != "" {
		if err := c.EnsureJoinedRoom(room); err != nil {
			t.Fatalf("join room: %v", err)
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err := c.sendRaw(raw); err != nil {
		t.Fatalf("send raw: %v", err)
	}
	t.Logf("sent raw stanza (%d bytes)", len(raw))
	time.Sleep(3 * time.Second)
}

// Sends the same room typing notification in several shapes and reports what the
// server hands back to a room member, so the form that keeps the sender's name
// can be chosen instead of guessed.
func TestProbeTypingVariants(t *testing.T) {
	room := envOr("PROBE_ROOM", "a_20261210145541@conference.100.110.197.61")

	path := filepath.Join(os.Getenv("APPDATA"), "outpost-phoenix", "config.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var cfg struct {
		ServerHost    string `json:"serverHost"`
		ServerPort    int    `json:"serverPort"`
		Username      string `json:"username"`
		SavedPassword string `json:"savedPassword"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse config: %v", err)
	}

	events := make(chan string, 64)
	creds := XMPPCredentials{
		Host: cfg.ServerHost, Port: cfg.ServerPort,
		Username: cfg.Username, Password: cfg.SavedPassword,
		SelfName: envOr("PROBE_NICK", "Mark Angelo Landingin"),
	}
	c, err := DialAndLoginXMPP(creds, XMPPCallbacks{
		OnTyping: func(ev XMPPTypingEvent) {
			events <- fmt.Sprintf("from=%q name=%q room=%v typing=%v", ev.FromJID, ev.SenderName, ev.IsRoom, ev.Typing)
		},
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer c.Close()
	time.Sleep(1200 * time.Millisecond)
	if err := c.EnsureJoinedRoom(room); err != nil {
		t.Fatalf("join: %v", err)
	}
	time.Sleep(400 * time.Millisecond)

	uid := jidLocalPart(c.myJID)
	nick := strings.TrimSpace(c.selfName)
	// The client drops what looks like its own echo; disable that here so every
	// shape is reported instead of swallowed.
	c.selfName = "probe filter off"

	variants := []struct{ label, stanza string }{
		{"A current: from=me", fmt.Sprintf(`<message to='%s' from='%s' type='groupchat' chatroom='1'/>`, room, c.myJID)},
		{"B no from", fmt.Sprintf(`<message to='%s' type='groupchat' chatroom='1'/>`, room)},
		{"C from=room/nick", fmt.Sprintf(`<message to='%s' from='%s/%s' type='groupchat' chatroom='1'/>`, room, room, nick)},
		{"D fu+fromname", fmt.Sprintf(`<message to='%s' type='groupchat' chatroom='1' fu='%s' fromname='%s'/>`, room, uid, nick)},
		{"E from=me+fu", fmt.Sprintf(`<message to='%s' from='%s' type='groupchat' chatroom='1' fu='%s'/>`, room, c.myJID, uid)},
	}

	for _, v := range variants {
		// Keep the self-echo timer out of the way; the filter is disabled anyway.
		c.roomsMu.Lock()
		if c.lastRoomTypingSent == nil {
			c.lastRoomTypingSent = map[string]time.Time{}
		}
		c.lastRoomTypingSent[strings.ToLower(bareJID(room))] = time.Now()
		c.roomsMu.Unlock()

		if err := c.sendRaw(v.stanza); err != nil {
			t.Logf("%s -> send error: %v", v.label, err)
			continue
		}
		time.Sleep(1100 * time.Millisecond)
		var got []string
	drain:
		for {
			select {
			case ev := <-events:
				got = append(got, ev)
			default:
				break drain
			}
		}
		t.Logf("%s -> %d echo(s): %s", v.label, len(got), strings.Join(got, " | "))
	}
}

func probeOMLogPath() string {
	return filepath.Join(os.Getenv("APPDATA"), "Output Messenger", "IHAAA", "Log", "OMLog.db3")
}

// Writes a log row straight into the room table the way Outpost does, without
// sending anything over the wire. Isolates "does the official client re-read
// the DB" from "does it receive the stanza".
func TestProbeInsertLogRow(t *testing.T) {
	db, err := sql.Open("sqlite", probeOMLogPath()+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	var key, fname string
	var uid int
	err = db.QueryRow(`SELECT groupchat_key, user_id, from_name FROM M202612
		WHERE message LIKE 'group output sync%' ORDER BY log_id DESC LIMIT 1`).Scan(&key, &uid, &fname)
	if err != nil {
		t.Fatalf("read room row shape: %v", err)
	}

	now := time.Now()
	body := envOr("PROBE_DB_BODY", "dbonly probe "+now.Format("15:04:05"))
	id := fmt.Sprintf("DBONLY%s", now.Format("20060102150405"))
	stamp := now.Format("2006-01-02 15:04:05")
	_, err = db.Exec(`INSERT OR REPLACE INTO M202612
		(created_date, created_time, user_id, type, from_name, message, message_id,
		 is_groupchat, is_chatroom, groupchat_key, readusers, is_unread,
		 is_delivered, is_server_delivered, seen_date, message_read_date)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		now.Format("2006-01-02"), now.Format("15:04:05"), uid, "S", fname, body, id,
		1, 1, key, "", 0, 1, 1, stamp, stamp)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	t.Logf("inserted id=%s key=%q uid=%d from=%q body=%q", id, key, uid, fname, body)
	time.Sleep(time.Second)
}

func TestProbeCleanLogRows(t *testing.T) {
	db, err := sql.Open("sqlite", probeOMLogPath()+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	res, err := db.Exec(`DELETE FROM M202612 WHERE message_id LIKE 'DBONLY%'`)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	n, _ := res.RowsAffected()
	t.Logf("deleted %d probe rows", n)
}

// Joins the room and sends nothing. Joining is what makes the server push
// cmd='112' to the other occupant, so this isolates the effect of that command.
func TestProbeJoinRoom(t *testing.T) {
	room := envOr("PROBE_ROOM", "a_20261210145541@conference.100.110.197.61")
	c, done := probeLogin(t)
	defer done()
	if err := c.EnsureJoinedRoom(room); err != nil {
		t.Fatalf("join room: %v", err)
	}
	t.Logf("joined %s without sending", room)
	time.Sleep(3 * time.Second)
}

// Sends a room displayed report for a message another member wrote, then reads
// back what the official client persisted, to learn the readusers format.
func TestProbeSeenByRoundtrip(t *testing.T) {
	room := envOr("PROBE_ROOM", "a_20261210145541@conference.100.110.197.61")
	tbl := envOr("PROBE_TABLE", "M202612")
	db, err := sql.Open("sqlite", probeOMLogPath()+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	var id, body, before, beforeSeen string
	target := strings.TrimSpace(os.Getenv("PROBE_TARGET_ID"))
	if target == "" {
		q := fmt.Sprintf(`SELECT COALESCE(message_id,''), COALESCE(message,''), COALESCE(readusers,''), COALESCE(seen_date,'')
			FROM %s WHERE user_id = 87 AND is_chatroom = 1 AND COALESCE(message_id,'') <> ''
			ORDER BY log_id DESC LIMIT 1`, tbl)
		if err := db.QueryRow(q).Scan(&id, &body, &before, &beforeSeen); err != nil {
			t.Fatalf("pick message: %v", err)
		}
	} else {
		q := fmt.Sprintf(`SELECT COALESCE(message_id,''), COALESCE(message,''), COALESCE(readusers,''), COALESCE(seen_date,'')
			FROM %s WHERE message_id = ? ORDER BY log_id DESC LIMIT 1`, tbl)
		if err := db.QueryRow(q, target).Scan(&id, &body, &before, &beforeSeen); err != nil {
			t.Fatalf("read target: %v", err)
		}
	}
	t.Logf("target id=%s body=%q readusers=%q seen=%q", id, body, before, beforeSeen)

	c, done := probeLogin(t)
	defer done()
	if err := c.EnsureJoinedRoom(room); err != nil {
		t.Fatalf("join: %v", err)
	}
	if err := c.SendReadReceipt(room, id, tbl, true); err != nil {
		t.Fatalf("send displayed: %v", err)
	}
	t.Logf("sent displayed report for %s", id)
	time.Sleep(4 * time.Second)

	var after, afterSeen string
	q2 := fmt.Sprintf(`SELECT COALESCE(readusers,''), COALESCE(seen_date,'') FROM %s WHERE message_id = ? ORDER BY log_id DESC LIMIT 1`, tbl)
	if err := db.QueryRow(q2, id).Scan(&after, &afterSeen); err != nil {
		t.Fatalf("read back: %v", err)
	}
	t.Logf("after: readusers=%q seen=%q", after, afterSeen)
}

func TestProbeDumpReadUsers(t *testing.T) {
	db, err := sql.Open("sqlite", probeOMLogPath()+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	var total, nonEmpty int
	if err := db.QueryRow(`SELECT COUNT(*), SUM(CASE WHEN COALESCE(readusers,'') <> '' THEN 1 ELSE 0 END) FROM M202612`).Scan(&total, &nonEmpty); err != nil {
		t.Fatalf("count: %v", err)
	}
	t.Logf("M202612 rows=%d readusers_nonempty=%d", total, nonEmpty)

	rows, err := db.Query(`SELECT log_id, user_id, is_chatroom, COALESCE(readusers,''), COALESCE(acknowledged_users,''), substr(COALESCE(message,''),1,40)
		FROM M202612 WHERE COALESCE(readusers,'') <> '' ORDER BY log_id DESC LIMIT 5`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var lid, uid int
		var chat int
		var ru, ack, msg string
		if err := rows.Scan(&lid, &uid, &chat, &ru, &ack, &msg); err != nil {
			t.Fatalf("scan: %v", err)
		}
		t.Logf("row=%d uid=%d chat=%d readusers=%q ack=%q msg=%q", lid, uid, chat, ru, ack, msg)
	}
}

func TestProbeUpdateCheck(t *testing.T) {
	for _, include := range []bool{false, true} {
		info := fetchLatestReleaseInfo(include)
		t.Logf("includePrereleases=%v latest=%q hasUpdate=%v asset=%q url=%q err=%q",
			include, info.LatestVersion, info.HasUpdate, info.AssetName, info.DownloadURL, info.Error)
	}
}
