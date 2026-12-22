package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const sqlitePragmaDSN = "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"

func sqliteDSN(dbPath string) string {
	return dbPath + sqlitePragmaDSN
}

func openSQLiteDirect(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", sqliteDSN(dbPath))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

var (
	omDBWriteMu  sync.Mutex
	omLogWriteMu sync.Mutex
	seenDBMu     sync.Mutex

	poolProfileMu     sync.RWMutex
	activePoolProfile string

	omDBConn      *sql.DB
	omDBConnPath  string
	omDBInited    = make(map[string]bool)

	omLogConn      *sql.DB
	omLogConnPath  string
	omLogColsCache = make(map[string]map[string]bool)

	seenDBConn     *sql.DB
	seenDBConnPath string
	seenDBInited   = make(map[string]bool)
)

func isPooledDBPath(dbPath string) bool {
	poolProfileMu.RLock()
	prof := activePoolProfile
	poolProfileMu.RUnlock()
	if prof == "" {
		return false
	}
	return isWithinDir(prof, dbPath)
}

func enableSQLitePool(profileDir string) {
	clean := ""
	if strings.TrimSpace(profileDir) != "" {
		clean = filepath.Clean(strings.TrimSpace(profileDir))
	}
	poolProfileMu.Lock()
	prev := activePoolProfile
	activePoolProfile = clean
	poolProfileMu.Unlock()
	if prev != "" && !strings.EqualFold(prev, clean) {
		closePooledSQLiteConns()
	}
}

func closeSQLitePool() {
	poolProfileMu.Lock()
	activePoolProfile = ""
	poolProfileMu.Unlock()
	closePooledSQLiteConns()
}

func closePooledSQLiteConns() {
	omDBWriteMu.Lock()
	if omDBConn != nil {
		_ = omDBConn.Close()
		omDBConn = nil
		omDBConnPath = ""
	}
	omDBInited = make(map[string]bool)
	omDBWriteMu.Unlock()

	omLogWriteMu.Lock()
	if omLogConn != nil {
		_ = omLogConn.Close()
		omLogConn = nil
		omLogConnPath = ""
	}
	omLogColsCache = make(map[string]map[string]bool)
	omLogWriteMu.Unlock()

	seenDBMu.Lock()
	if seenDBConn != nil {
		_ = seenDBConn.Close()
		seenDBConn = nil
		seenDBConnPath = ""
	}
	seenDBInited = make(map[string]bool)
	seenDBMu.Unlock()
}

// withOMDB runs fn against <profileDir>/OM.db3 under omDBWriteMu, reusing the
// persistent handle when profileDir is the active pooled profile.
func withOMDB(profileDir string, fn func(*sql.DB) error) error {
	if strings.TrimSpace(profileDir) == "" {
		return os.ErrNotExist
	}
	dbPath := filepath.Clean(filepath.Join(profileDir, "OM.db3"))
	omDBWriteMu.Lock()
	defer omDBWriteMu.Unlock()

	if isPooledDBPath(dbPath) {
		if omDBConn != nil && strings.EqualFold(omDBConnPath, dbPath) {
			return fn(omDBConn)
		}
		if _, err := os.Stat(dbPath); err != nil {
			return err
		}
		if omDBConn != nil {
			_ = omDBConn.Close()
			omDBConn = nil
			omDBConnPath = ""
		}
		db, err := openSQLiteDirect(dbPath)
		if err != nil {
			return err
		}
		omDBConn = db
		omDBConnPath = dbPath
		return fn(db)
	}

	if _, err := os.Stat(dbPath); err != nil {
		return err
	}
	db, err := openSQLiteDirect(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	return fn(db)
}

// cleanupLegacyLocalDB removes deprecated history.db cache files from Phoenix's own config dir.
func cleanupLegacyLocalDB() {
	dir := filepath.Dir(configFilePath())
	for _, name := range []string{"history.db", "history.db-wal", "history.db-shm"} {
		_ = os.Remove(filepath.Join(dir, name))
	}
}

func sanitizeProfileFolderName(username string) string {
	s := strings.TrimSpace(username)
	if s == "" {
		return "Default"
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "Default"
	}
	return strings.ToUpper(out)
}

func phoenixAppDataDir() string {
	if appData := os.Getenv("APPDATA"); appData != "" {
		return appData
	}
	if d, err := os.UserConfigDir(); err == nil && d != "" {
		return d
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "AppData", "Roaming")
	}
	return ""
}

// ensureOMDBTables creates the standalone OM.db3 tables read and written by store.go.
func ensureOMDBTables(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS om_settings (
			type TEXT PRIMARY KEY,
			value TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS om_user_master (
			user_id INTEGER PRIMARY KEY AUTOINCREMENT,
			server_user_id INTEGER UNIQUE,
			user_key TEXT,
			display_name TEXT,
			group_name TEXT,
			new_group_name TEXT,
			email TEXT,
			phone TEXT,
			personal_message TEXT,
			api_personal_message TEXT,
			status TEXT,
			is_active TEXT DEFAULT '1',
			is_hidden TEXT DEFAULT '0',
			pin_message TEXT DEFAULT '',
			draft_message TEXT DEFAULT '',
			rank INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS om_user_photo (
			user_id INTEGER,
			server_user_id INTEGER UNIQUE,
			photo_key TEXT,
			photo_format TEXT DEFAULT 'Jpeg'
		)`,
		`CREATE TABLE IF NOT EXISTS om_chatroom (
			chatroom_id INTEGER PRIMARY KEY AUTOINCREMENT,
			chatroom_name TEXT,
			chatroom_key TEXT,
			chatroom_new_name TEXT,
			chatroom_new_key TEXT,
			photo_key TEXT DEFAULT '',
			admin_only_chat TEXT DEFAULT '0',
			leave_room TEXT DEFAULT '1',
			chatroom_notification TEXT DEFAULT '1',
			updated_date TEXT DEFAULT '',
			is_remote_server TEXT DEFAULT '0',
			remote_server_id TEXT DEFAULT '0',
			pin_message TEXT DEFAULT '',
			is_active TEXT DEFAULT '1'
		)`,
		`CREATE TABLE IF NOT EXISTS om_chatroom_user (
			chatroom_id INTEGER,
			server_user_id INTEGER,
			role TEXT DEFAULT 'M',
			is_active TEXT DEFAULT '1',
			user_display_name TEXT DEFAULT ''
		)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	dedupAndIndex := []string{
		`UPDATE om_chatroom SET chatroom_key = trim(chatroom_key) WHERE chatroom_key IS NOT NULL AND chatroom_key != trim(chatroom_key)`,
		`UPDATE om_chatroom_user
		 SET chatroom_id = (
			SELECT MAX(r2.chatroom_id)
			FROM om_chatroom r2
			WHERE lower(trim(r2.chatroom_key)) = (
				SELECT lower(trim(r1.chatroom_key))
				FROM om_chatroom r1
				WHERE r1.chatroom_id = om_chatroom_user.chatroom_id
			)
		 )
		 WHERE chatroom_id IN (
			SELECT r.chatroom_id
			FROM om_chatroom r
			WHERE trim(COALESCE(r.chatroom_key, '')) != ''
			  AND r.chatroom_id NOT IN (
				SELECT MAX(chatroom_id)
				FROM om_chatroom
				WHERE trim(COALESCE(chatroom_key, '')) != ''
				GROUP BY lower(trim(chatroom_key))
			  )
		 )`,
		`DELETE FROM om_chatroom
		 WHERE trim(COALESCE(chatroom_key, '')) != ''
		   AND chatroom_id NOT IN (
			SELECT MAX(chatroom_id)
			FROM om_chatroom
			WHERE trim(COALESCE(chatroom_key, '')) != ''
			GROUP BY lower(trim(chatroom_key))
		   )`,
		`DELETE FROM om_chatroom_user
		 WHERE rowid NOT IN (
			SELECT MAX(rowid)
			FROM om_chatroom_user
			GROUP BY chatroom_id, server_user_id
		 )`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_om_chatroom_key_nocase
		 ON om_chatroom(chatroom_key COLLATE NOCASE)
		 WHERE chatroom_key != ''`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_om_chatroom_user_pair
		 ON om_chatroom_user(chatroom_id, server_user_id)`,
	}
	for _, stmt := range dedupAndIndex {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func ensureOMDBInitialized(root string) {
	if strings.TrimSpace(root) == "" {
		return
	}
	omPath := filepath.Clean(filepath.Join(root, "OM.db3"))
	omDBWriteMu.Lock()
	defer omDBWriteMu.Unlock()
	if omDBInited[omPath] {
		if _, err := os.Stat(omPath); err == nil {
			return
		}
		delete(omDBInited, omPath)
	}
	if db, err := openSQLiteDirect(omPath); err == nil {
		if ensureOMDBTables(db) == nil {
			omDBInited[omPath] = true
		}
		_ = db.Close()
	}
}

func sanitizeProfileHost(host string) string {
	s := strings.TrimSpace(host)
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-':
			b.WriteRune(r)
		case r == '.' || r == ':':
			b.WriteByte('_')
		}
	}
	return strings.ToUpper(strings.Trim(b.String(), "_-"))
}

// ensureOMProfileDir resolves or initializes a standalone Outpost Phoenix profile
// directory (OM.db3 + Log\OMLog.db3) under %APPDATA%\OutpostPhoenix\Profiles\<USER>.
func ensureOMProfileDir(preferred, username string) string {
	return ensureOMProfileDirForHost(preferred, "", username)
}

// ensureOMProfileDirForHost isolates profiles by server host + username
// (%APPDATA%\OutpostPhoenix\Profiles\<HOST>__<USER>) so the same username on
// two different servers never collides, while reusing an existing unclaimed
// legacy Profiles\<USER> directory seamlessly on upgrade.
func ensureOMProfileDirForHost(preferred, host, username string) string {
	root := strings.TrimSpace(preferred)
	user := strings.TrimSpace(username)
	normHost := strings.ToLower(strings.TrimSpace(host))
	if root == "" {
		if user == "" {
			if existing := resolveProfileDir(""); existing != "" {
				if _, err := os.Stat(filepath.Join(existing, "Log", "OMLog.db3")); err == nil {
					ensureOMDBInitialized(existing)
					return existing
				}
			}
			return ""
		}
		appData := phoenixAppDataDir()
		if appData == "" {
			return ""
		}
		profilesRoot := filepath.Join(appData, "OutpostPhoenix", "Profiles")
		userFolder := sanitizeProfileFolderName(user)
		hostFolder := sanitizeProfileHost(normHost)
		if hostFolder == "" {
			root = filepath.Join(profilesRoot, userFolder)
		} else {
			scopedDir := filepath.Join(profilesRoot, hostFolder+"__"+userFolder)
			legacyDir := filepath.Join(profilesRoot, userFolder)
			if _, err := os.Stat(filepath.Join(scopedDir, "Log", "OMLog.db3")); err == nil {
				root = scopedDir
			} else if _, err := os.Stat(filepath.Join(legacyDir, "Log", "OMLog.db3")); err == nil {
				claimPath := filepath.Join(legacyDir, ".host_claim")
				claimBytes, cErr := os.ReadFile(claimPath)
				claimedHost := strings.ToLower(strings.TrimSpace(string(claimBytes)))
				if cErr != nil || claimedHost == "" || claimedHost == normHost {
					_ = os.WriteFile(claimPath, []byte(normHost), 0o600)
					root = legacyDir
				} else {
					root = scopedDir
				}
			} else {
				root = scopedDir
			}
		}
	}

	logDir := filepath.Join(root, "Log")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return root
	}
	_ = os.MkdirAll(filepath.Join(root, "Received Files"), 0o755)

	logPath := filepath.Clean(filepath.Join(logDir, "OMLog.db3"))
	curTable := "M" + time.Now().Format("200601")
	if _, err := os.Stat(logPath); err != nil {
		if db, err := openSQLiteDirect(logPath); err == nil {
			_ = ensureOMLogMonthTable(db, curTable)
			_ = db.Close()
		}
	}
	ensureOMDBInitialized(root)
	return root
}

// ensureOMLogMonthTable creates om_starred_messages and the monthly MYYYYMM table
// using Output Messenger's exact SQLite schema when initializing a fresh DB or new month.
func ensureOMLogMonthTable(db *sql.DB, table string) error {
	if !isValidMonthTable(table) {
		return fmt.Errorf("invalid month table %q", table)
	}
	_, _ = db.Exec(`
		CREATE TABLE IF NOT EXISTS [om_starred_messages] (
			[log_id] Integer PRIMARY KEY AUTOINCREMENT Not NULL,
			[created_time] DATETIME,
			[user_id] Integer,
			[type] Char(1),
			[message_id] NVARCHAR(50),
			[message] NTEXT,
			[is_file] Boolean,
			[file_name] NTEXT,
			[file_path] NTEXT,
			[is_groupchat] Boolean,
			[is_chatroom] Boolean,
			[groupchat_key] NVARCHAR(50),
			[updated_time] DATETIME,
			[from_name] NTEXT,
			[is_offline] Boolean
		)
	`)
	_, _ = db.Exec(`
		DELETE FROM om_starred_messages
		WHERE rowid NOT IN (
			SELECT MAX(rowid)
			FROM om_starred_messages
			GROUP BY lower(COALESCE(message_id, ''))
		)
	`)
	_, _ = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_om_starred_msgid ON om_starred_messages(message_id COLLATE NOCASE)`)
	ddl := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			log_id INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
			created_date DATE, created_time NVARCHAR(8), user_id INTEGER, type CHAR(1),
			from_name NVARCHAR(50), msg_format NVARCHAR(250), to_name TEXT, message_id NVARCHAR(50),
			is_edit Boolean, message TEXT, readusers TEXT, is_unread Boolean, is_announcement Boolean,
			filesattached TEXT, is_file Boolean, file_name TEXT, file_path TEXT, files_attached_path NTEXT,
			file_size NVARCHAR(10), file_mode NVARCHAR(30), is_groupchat BOOLEAN, is_mail BOOLEAN,
			subject TEXT, ccname TEXT, groupchat_key NVARCHAR(50), is_chatroom BOOLEAN,
			is_api_notify BOOLEAN, api_color NVARCHAR(20), api_title NVARCHAR(100),
			img_width INTEGER, img_height INTEGER, is_delivered Boolean, is_server_delivered Boolean,
			min_file_name TEXT, is_groupchat_subject Boolean, is_rightside_notify Boolean,
			message_read_date DATETIME, is_voicecall Boolean, is_plugin_file Boolean,
			updated_date DATETIME, reply_message_id NVARCHAR(50), is_peer Boolean,
			is_acknowledgement Boolean, is_acknowledged Boolean, acknowledged_users TEXT,
			file_description TEXT, is_viewed_acknowledge Boolean, is_html Boolean,
			seen_date DATETIME, remoteserver_id INTEGER, reacted_users TEXT,
			is_multiple_ans Boolean, voted_users TEXT, priority NVARCHAR(5)
		)
	`, table)
	if _, err := db.Exec(ddl); err != nil {
		return err
	}
	_, _ = db.Exec(fmt.Sprintf(`
		DELETE FROM "%s"
		WHERE COALESCE(message_id, '') != ''
		  AND log_id NOT IN (
			SELECT MAX(log_id)
			FROM "%s"
			WHERE COALESCE(message_id, '') != ''
			GROUP BY lower(message_id)
		  )
	`, table, table))
	_, err := db.Exec(fmt.Sprintf(`
		CREATE UNIQUE INDEX IF NOT EXISTS "idx_%s_msgid"
		ON "%s"(message_id COLLATE NOCASE)
		WHERE COALESCE(message_id, '') != ''
	`, table, table))
	return err
}

// withOMLogWritable runs fn against OMLog.db3 while caller holds omLogWriteMu.
// Reuses the persistent handle when pooled and caches DDL/column metadata per
// (logPath, table) so normal writes do not re-run CREATE TABLE / PRAGMA table_info.
func withOMLogWritable(profileDir, username, table string, fn func(*sql.DB, map[string]bool, string)) {
	if !isValidMonthTable(table) {
		table = "M" + time.Now().Format("200601")
	}
	prof := strings.TrimSpace(profileDir)
	var logPath string
	if prof != "" {
		logPath = filepath.Clean(filepath.Join(prof, "Log", "OMLog.db3"))
		if _, err := os.Stat(logPath); err != nil {
			// Clear stale cache entries if the DB file was deleted/recreated.
			prefix := logPath + "|"
			for k := range omLogColsCache {
				if strings.HasPrefix(k, prefix) {
					delete(omLogColsCache, k)
				}
			}
			prof = ensureOMProfileDir(prof, username)
			if prof == "" {
				return
			}
			logPath = filepath.Clean(filepath.Join(prof, "Log", "OMLog.db3"))
		}
	} else {
		prof = ensureOMProfileDir(profileDir, username)
		if prof == "" {
			return
		}
		logPath = filepath.Clean(filepath.Join(prof, "Log", "OMLog.db3"))
	}

	var db *sql.DB
	pooled := isPooledDBPath(logPath)
	if pooled {
		if omLogConn != nil && strings.EqualFold(omLogConnPath, logPath) {
			db = omLogConn
		} else {
			if omLogConn != nil {
				_ = omLogConn.Close()
				omLogConn = nil
				omLogConnPath = ""
			}
			var err error
			db, err = openSQLiteDirect(logPath)
			if err != nil {
				return
			}
			omLogConn = db
			omLogConnPath = logPath
		}
	} else {
		var err error
		db, err = openSQLiteDirect(logPath)
		if err != nil {
			return
		}
		defer db.Close()
	}

	cacheKey := logPath + "|" + table
	avail, ok := omLogColsCache[cacheKey]
	if !ok {
		if err := ensureOMLogMonthTable(db, table); err != nil {
			return
		}
		rows, err := db.Query(fmt.Sprintf(`PRAGMA table_info("%s")`, table))
		if err != nil {
			return
		}
		avail = make(map[string]bool)
		for rows.Next() {
			var cid, notnull, pk int
			var name, ctype string
			var dflt sql.NullString
			if rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk) == nil {
				avail[strings.ToLower(name)] = true
			}
		}
		rows.Close()
		if len(avail) == 0 {
			return
		}
		omLogColsCache[cacheKey] = avail
	}
	fn(db, avail, table)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func upsertOMLogMessage(profileDir, username string, msg Message) {
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	withOMLogWritable(profileDir, username, msg.Table, func(db *sql.DB, avail map[string]bool, table string) {
		msgID := strings.TrimSpace(msg.MessageID)
		seen := cleanSeenDate(msg.SeenDate)
		readDate := cleanSeenDate(msg.MessageReadDate)
		if readDate == "" && seen != "" {
			readDate = seen
		}

		if msgID != "" && avail["message_id"] {
			var exists int
			if err := db.QueryRow(fmt.Sprintf(`SELECT 1 FROM "%s" WHERE message_id = ? COLLATE NOCASE LIMIT 1`, table), msgID).Scan(&exists); err == nil {
				var sets []string
				var vals []any
				if avail["user_id"] && msg.UserID > 0 {
					sets = append(sets, `"user_id" = ?`)
					vals = append(vals, msg.UserID)
				}
				if avail["is_delivered"] && msg.IsDelivered {
					sets = append(sets, `"is_delivered" = 1`)
				}
				if avail["is_server_delivered"] && msg.IsServerDelivered {
					sets = append(sets, `"is_server_delivered" = 1`)
				}
				if avail["seen_date"] && seen != "" {
					sets = append(sets, `"seen_date" = ?`)
					vals = append(vals, seen)
				}
				if avail["message_read_date"] && readDate != "" {
					sets = append(sets, `"message_read_date" = ?`)
					vals = append(vals, readDate)
				}
				if avail["is_unread"] && !msg.IsUnread {
					sets = append(sets, `"is_unread" = 0`)
				}
				if avail["reacted_users"] && msg.ReactedUsers != "" {
					sets = append(sets, `"reacted_users" = ?`)
					vals = append(vals, msg.ReactedUsers)
				}
				if avail["is_acknowledgement"] && msg.IsAcknowledgement {
					sets = append(sets, `"is_acknowledgement" = 1`)
				}
				if avail["is_acknowledged"] && msg.IsAcknowledged {
					sets = append(sets, `"is_acknowledged" = 1`)
				}
				if avail["acknowledged_users"] && msg.AcknowledgedUsers != "" {
					sets = append(sets, `"acknowledged_users" = ?`)
					vals = append(vals, msg.AcknowledgedUsers)
				}
				if avail["file_path"] && msg.FilePath != "" {
					sets = append(sets, `"file_path" = ?`)
					vals = append(vals, msg.FilePath)
				}
				if avail["file_size"] && msg.FileSize != "" {
					sets = append(sets, `"file_size" = ?`)
					vals = append(vals, msg.FileSize)
				}
				if avail["file_mode"] && msg.FileMode != "" {
					sets = append(sets, `"file_mode" = ?`)
					vals = append(vals, msg.FileMode)
				}
				if avail["file_description"] && msg.FileDescription != "" {
					sets = append(sets, `"file_description" = ?`)
					vals = append(vals, msg.FileDescription)
				}
				if len(sets) > 0 {
					vals = append(vals, msgID)
					_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET %s WHERE message_id = ? COLLATE NOCASE`, table, strings.Join(sets, ", ")), vals...)
				}
				return
			}
		}

		fileMode := strings.TrimSpace(msg.FileMode)
		if msg.IsFile && fileMode == "" {
			if msg.Type == "S" || msg.IsOutgoing {
				fileMode = "file sent"
			} else {
				fileMode = "file received"
			}
		}
		msgText := msg.Message
		if msg.IsFile && msgText == "" {
			msgText = msg.FileName
		}
		seenVal := any(seen)
		readDateVal := any(readDate)
		candidates := []struct {
			col string
			val any
		}{
			{"created_date", msg.Date},
			{"created_time", msg.Time},
			{"user_id", msg.UserID},
			{"type", msg.Type},
			{"from_name", msg.From},
			{"msg_format", ""},
			{"to_name", msg.To},
			{"message_id", msgID},
			{"is_edit", boolToInt(msg.IsEdit)},
			{"reply_message_id", msg.ReplyMessageID},
			{"message", msgText},
			{"readusers", msg.ReadUsers},
			{"is_unread", boolToInt(msg.IsUnread)},
			{"is_announcement", boolToInt(msg.IsAnnouncement)},
			{"filesattached", msg.FilesAttached},
			{"is_file", boolToInt(msg.IsFile)},
			{"file_name", msg.FileName},
			{"file_path", msg.FilePath},
			{"files_attached_path", msg.FilesAttachedPath},
			{"file_size", msg.FileSize},
			{"file_mode", fileMode},
			{"is_groupchat", boolToInt(msg.IsGroupchat || msg.IsChatroom)},
			{"is_mail", boolToInt(msg.IsMail)},
			{"subject", msg.Subject},
			{"ccname", msg.CCName},
			{"groupchat_key", msg.GroupChatKey},
			{"is_chatroom", boolToInt(msg.IsChatroom)},
			{"is_api_notify", 0},
			{"api_color", ""},
			{"api_title", ""},
			{"is_delivered", boolToInt(msg.IsDelivered)},
			{"is_server_delivered", boolToInt(msg.IsServerDelivered)},
			{"is_groupchat_subject", 0},
			{"is_rightside_notify", 0},
			{"seen_date", seenVal},
			{"message_read_date", readDateVal},
			{"is_voicecall", boolToInt(msg.IsVoiceCall)},
			{"is_plugin_file", 0},
			{"is_peer", 0},
			{"is_acknowledgement", boolToInt(msg.IsAcknowledgement)},
			{"is_acknowledged", boolToInt(msg.IsAcknowledged)},
			{"acknowledged_users", msg.AcknowledgedUsers},
			{"file_description", msg.FileDescription},
			{"img_width", msg.ImgWidth},
			{"img_height", msg.ImgHeight},
			{"is_html", boolToInt(msg.IsHTML)},
			{"remoteserver_id", msg.RemoteServerID},
			{"reacted_users", msg.ReactedUsers},
			{"is_multiple_ans", boolToInt(msg.IsMultipleAns)},
			{"voted_users", msg.VotedUsers},
			{"priority", msg.Priority},
		}
		var cols, phs []string
		var vals []any
		for _, c := range candidates {
			if avail[c.col] {
				cols = append(cols, `"`+c.col+`"`)
				phs = append(phs, "?")
				vals = append(vals, c.val)
			}
		}
		if len(cols) == 0 {
			return
		}
		_, _ = db.Exec(fmt.Sprintf(`INSERT INTO "%s" (%s) VALUES (%s)`, table, strings.Join(cols, ","), strings.Join(phs, ",")), vals...)
	})
}

func saveOMLogStarred(profileDir, username string, msg Message) {
	msgID := strings.TrimSpace(msg.MessageID)
	if msgID == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()
	withOMLogWritable(profileDir, username, "", func(db *sql.DB, _ map[string]bool, _ string) {
		var exists int
		groupKey := strings.TrimSpace(msg.GroupChatKey)
		if !msg.IsChatroom && !msg.IsGroupchat {
			groupKey = ""
		} else if groupKey == "" {
			groupKey = msg.ChatKey
		}
		if err := db.QueryRow(`SELECT 1 FROM om_starred_messages WHERE message_id = ? COLLATE NOCASE AND user_id = ? AND groupchat_key = ? LIMIT 1`, msgID, msg.UserID, groupKey).Scan(&exists); err == nil {
			_, _ = db.Exec(`UPDATE om_starred_messages SET updated_time = ? WHERE message_id = ? COLLATE NOCASE AND user_id = ? AND groupchat_key = ?`, time.Now().Format("2006-01-02 15:04:05"), msgID, msg.UserID, groupKey)
			return
		}
		typ := msg.Type
		if len(typ) > 1 {
			typ = typ[:1]
		}
		now := time.Now().Format("2006-01-02 15:04:05")
		_, _ = db.Exec(`INSERT OR REPLACE INTO om_starred_messages (created_time, user_id, type, message_id, message, is_file, file_name, file_path, is_groupchat, is_chatroom, groupchat_key, updated_time, from_name, is_offline) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`,
			msg.Date+" "+msg.Time, msg.UserID, typ, msgID, msg.Message, boolToInt(msg.IsFile), msg.FileName, msg.FilePath,
			boolToInt(msg.IsGroupchat || msg.IsChatroom), boolToInt(msg.IsChatroom), groupKey, now, msg.From)
	})
}

func deleteOMLogStarred(profileDir, username, msgID string) {
	msgID = strings.TrimSpace(msgID)
	if msgID == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()
	withOMLogWritable(profileDir, username, "", func(db *sql.DB, _ map[string]bool, _ string) {
		_, _ = db.Exec(`DELETE FROM om_starred_messages WHERE message_id = ? COLLATE NOCASE`, msgID)
	})
}

func updateOMLogReceipt(profileDir, username, table, msgID string, delivered, serverDelivered bool, seenDate, readUsers string) {
	msgID = strings.TrimSpace(msgID)
	if msgID == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] {
			return
		}
		var sets []string
		var vals []any
		if delivered && avail["is_delivered"] {
			sets = append(sets, `"is_delivered" = 1`)
		}
		if serverDelivered && avail["is_server_delivered"] {
			sets = append(sets, `"is_server_delivered" = 1`)
		}
		seen := cleanSeenDate(seenDate)
		if seen != "" {
			if avail["seen_date"] {
				sets = append(sets, `"seen_date" = ?`)
				vals = append(vals, seen)
			}
			if avail["message_read_date"] {
				sets = append(sets, `"message_read_date" = ?`)
				vals = append(vals, seen)
			}
		}
		// Seen-by list: Output Messenger leaves this column empty and never reads it,
		// so it is ours to keep; it survives a restart of Outpost's own room view.
		if ru := strings.TrimSpace(readUsers); ru != "" && avail["readusers"] {
			sets = append(sets, `"readusers" = ?`)
			vals = append(vals, ru)
		}
		if len(sets) == 0 {
			return
		}
		vals = append(vals, msgID)
		_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET %s WHERE message_id = ?`, tbl, strings.Join(sets, ", ")), vals...)
	})
}

// repairOMLogCompatibility fixes rows previously inserted by older Outpost versions that left
// Output Messenger's non-null flag/string columns as NULL or wrote user_id = 0 on outgoing DMs,
// which caused Output Messenger's SQL queries (WHERE user_id = ? AND is_mail = 0 ...) to return blank logs.
func repairOMLogCompatibility(profileDir, username string, usersByName map[string]int64) {
	if strings.TrimSpace(profileDir) == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	now := time.Now()
	tables := []string{
		"M" + now.Format("200601"),
		"M" + now.AddDate(0, -1, 0).Format("200601"),
	}
	zeroCols := []string{
		"is_edit", "is_unread", "is_announcement", "is_file", "is_groupchat", "is_mail",
		"is_chatroom", "is_api_notify", "is_delivered", "is_server_delivered",
		"is_groupchat_subject", "is_rightside_notify", "is_voicecall", "is_plugin_file",
		"is_peer", "is_acknowledgement", "is_acknowledged", "is_html", "remoteserver_id",
		"is_multiple_ans",
	}
	emptyCols := []string{
		"msg_format", "readusers", "filesattached", "file_name", "files_attached_path",
		"file_mode", "subject", "ccname", "groupchat_key", "api_color", "api_title",
		"reply_message_id", "acknowledged_users", "file_description", "reacted_users",
		"voted_users",
	}
	for _, tbl := range tables {
		withOMLogWritable(profileDir, username, tbl, func(db *sql.DB, avail map[string]bool, _ string) {
			var sets []string
			for _, c := range zeroCols {
				if avail[c] {
					sets = append(sets, fmt.Sprintf(`"%s" = COALESCE("%s", 0)`, c, c))
				}
			}
			for _, c := range emptyCols {
				if avail[c] {
					sets = append(sets, fmt.Sprintf(`"%s" = COALESCE("%s", '')`, c, c))
				}
			}
			if len(sets) > 0 {
				_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET %s WHERE is_mail IS NULL OR is_announcement IS NULL OR is_api_notify IS NULL OR is_html IS NULL OR is_edit IS NULL`, tbl, strings.Join(sets, ", ")))
			}
			// Output Messenger writes '1900-01-01 00:00:00' for unknown read/seen
			// dates and dereferences message_read_date with .Value in its recents
			// query; NULL or '' there empties the whole Recent tab. updated_date
			// stays NULL on official writes, so only blank strings convert.
			for _, c := range []string{"message_read_date", "seen_date"} {
				if avail[c] {
					_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET "%s" = '1900-01-01 00:00:00' WHERE "%s" IS NULL OR TRIM(CAST("%s" AS TEXT)) = ''`, tbl, c, c, c))
				}
			}
			if avail["updated_date"] {
				_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET "updated_date" = NULL WHERE CAST("updated_date" AS TEXT) != '' AND TRIM(CAST("updated_date" AS TEXT)) = ''`, tbl))
			}
			// Backfill user_id for rows left at 0/NULL. DM rows key off the peer
			// name; chatroom rows key off the actor (incoming: from_name, outgoing
			// type S: self in from_name). A room row keyed by a room JID localpart
			// never matches UsersByName, so it stays 0 rather than going wrong.
			if avail["user_id"] && avail["to_name"] && avail["from_name"] && avail["type"] && len(usersByName) > 0 {
				isZero := `(user_id IS NULL OR user_id = 0)`
				for _, pair := range []struct {
					rowType string
					nameCol string
					room    bool
				}{
					{"S", "to_name", false},
					{"R", "from_name", false},
					{"S", "from_name", true},
					{"R", "from_name", true},
				} {
					roomFilter := `COALESCE(is_chatroom, 0) = 0 AND COALESCE(is_groupchat, 0) = 0`
					if pair.room {
						roomFilter = `(COALESCE(is_chatroom, 0) = 1 OR COALESCE(is_groupchat, 0) = 1)`
					}
					rows, qErr := db.Query(fmt.Sprintf(`SELECT DISTINCT "%s" FROM "%s" WHERE %s AND type = ? AND %s AND "%s" != ''`, pair.nameCol, tbl, isZero, roomFilter, pair.nameCol), pair.rowType)
					if qErr == nil {
						var names []string
						for rows.Next() {
							var n string
							if rows.Scan(&n) == nil && strings.TrimSpace(n) != "" {
								names = append(names, n)
							}
						}
						_ = rows.Close()
						for _, n := range names {
							if uid, ok := usersByName[strings.ToLower(strings.TrimSpace(n))]; ok && uid > 0 {
								_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET user_id = ? WHERE %s AND type = ? AND %s AND "%s" = ?`, tbl, isZero, roomFilter, pair.nameCol), uid, pair.rowType, n)
							}
						}
					}
				}
			}
			// Official Output writes 0,0 img dims when it cannot size an image;
			// NULL dims make it decode the file itself, which throws on formats
			// GDI+ cannot read (e.g. AVIF bytes in a .jpg file). Backfill every
			// NULL row to 0,0, then fill real pixels where the local file decodes.
			if avail["img_width"] && avail["img_height"] && avail["file_path"] {
				_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET img_width = 0, img_height = 0 WHERE img_width IS NULL OR img_height IS NULL`, tbl))
				rows, qErr := db.Query(fmt.Sprintf(`SELECT message_id, file_path FROM "%s" WHERE (COALESCE(img_width, 0) = 0 OR COALESCE(img_height, 0) = 0) AND COALESCE(file_path, '') != ''`, tbl))
				if qErr == nil {
					type dimRow struct {
						id   string
						path string
					}
					var pending []dimRow
					for rows.Next() {
						var r dimRow
						if rows.Scan(&r.id, &r.path) == nil {
							pending = append(pending, r)
						}
					}
					_ = rows.Close()
					for _, r := range pending {
						w, h := decodeImageDims(r.path)
						if w > 0 && h > 0 {
							_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET img_width = ?, img_height = ? WHERE message_id = ?`, tbl), w, h, r.id)
						}
					}
				}
			}
			// Ensure chatroom rows also have is_groupchat = 1 (matching Output Messenger's M202611 schema)
			if avail["is_chatroom"] && avail["is_groupchat"] {
				_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET is_groupchat = 1 WHERE is_chatroom = 1 AND COALESCE(is_groupchat, 0) = 0`, tbl))
			}
			// Drop phantom rows from the official server misparsing
			// StarredMessages<year>.csv as offline chat rows.
			if avail["message"] && avail["message_id"] {
				rows, qErr := db.Query(fmt.Sprintf(`SELECT log_id, COALESCE(message_id, ''), COALESCE(message, '') FROM "%s"`, tbl))
				if qErr == nil {
					var bogus []int64
					for rows.Next() {
						var logID int64
						var msgID, message string
						if rows.Scan(&logID, &msgID, &message) == nil && isMisparsedStarLogMessage(msgID, message) {
							bogus = append(bogus, logID)
						}
					}
					_ = rows.Close()
					for _, id := range bogus {
						_, _ = db.Exec(fmt.Sprintf(`DELETE FROM "%s" WHERE log_id = ?`, tbl), id)
					}
				}
			}
		})
	}
}

// deleteOMLogRoomMessages purges all local OMLog.db3 entries for a deleted group chat across existing month tables.
func deleteOMLogRoomMessages(profileDir, username, roomKey string) {
	rk := strings.ToLower(bareJID(strings.TrimSpace(roomKey)))
	prof := strings.TrimSpace(profileDir)
	if prof == "" || rk == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	logPath := filepath.Clean(filepath.Join(prof, "Log", "OMLog.db3"))
	if _, err := os.Stat(logPath); err != nil {
		return
	}

	var db *sql.DB
	if isPooledDBPath(logPath) {
		if omLogConn != nil && strings.EqualFold(omLogConnPath, logPath) {
			db = omLogConn
		} else {
			if omLogConn != nil {
				_ = omLogConn.Close()
				omLogConn = nil
				omLogConnPath = ""
			}
			var err error
			db, err = openSQLiteDirect(logPath)
			if err != nil {
				return
			}
			omLogConn = db
			omLogConnPath = logPath
		}
	} else {
		var err error
		db, err = openSQLiteDirect(logPath)
		if err != nil {
			return
		}
		defer db.Close()
	}

	tables, err := listMonthTablesDesc(db)
	if err != nil {
		return
	}
	for _, tbl := range tables {
		_, _ = db.Exec(fmt.Sprintf(`DELETE FROM "%s" WHERE lower(COALESCE(groupchat_key, '')) = ?`, tbl), rk)
	}
}

func updateOMLogReaction(profileDir, username, table, msgID, reactedUsers string) {
	msgID = strings.TrimSpace(msgID)
	if msgID == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] || !avail["reacted_users"] {
			return
		}
		_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET "reacted_users" = ? WHERE message_id = ?`, tbl), reactedUsers, msgID)
	})
}

// updateOMLogFilePath patches the file_path column of an existing row.
// When official saves its self-echo copy of an Outpost-sent file it writes
// file_path NULL, which breaks image previews on reload in both clients.
func updateOMLogFilePath(profileDir, username, table, msgID, filePath string) {
	msgID = strings.TrimSpace(msgID)
	filePath = strings.TrimSpace(filePath)
	if msgID == "" || filePath == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] || !avail["file_path"] {
			return
		}
		_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET "file_path" = ? WHERE message_id = ? AND (file_path IS NULL OR file_path = '')`, tbl), filePath, msgID)
	})
}

func omLogReactedUsers(profileDir, username, table, msgID string) string {
	msgID = strings.TrimSpace(msgID)
	if msgID == "" {
		return ""
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	var v string
	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] || !avail["reacted_users"] {
			return
		}
		_ = db.QueryRow(fmt.Sprintf(`SELECT COALESCE(reacted_users,'') FROM "%s" WHERE message_id = ? LIMIT 1`, tbl), msgID).Scan(&v)
	})
	return v
}

// updateOMLogVote appends one vote entry to a message's voted_users column,
// mirroring official UpdateVoteMessageUsers (Actions.cs:12033).
func updateOMLogVote(profileDir, username, table, msgID, vote string) {
	msgID = strings.TrimSpace(msgID)
	vote = strings.TrimSpace(vote)
	if msgID == "" || vote == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] || !avail["voted_users"] {
			return
		}
		var cur string
		_ = db.QueryRow(fmt.Sprintf(`SELECT COALESCE(voted_users,'') FROM "%s" WHERE message_id = ? LIMIT 1`, tbl), msgID).Scan(&cur)
		next := vote
		if strings.TrimSpace(cur) != "" {
			if !strings.Contains(cur, vote) {
				next = cur + ";" + vote
			} else {
				next = cur
			}
		}
		_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET "voted_users" = ? WHERE message_id = ?`, tbl), next, msgID)
	})
}

func updateOMLogRead(profileDir, username, table, msgID string) {
	msgID = strings.TrimSpace(msgID)
	if msgID == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] || !avail["is_unread"] {
			return
		}
		_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET "is_unread" = 0 WHERE message_id = ?`, tbl), msgID)
	})
}

func updateOMLogAck(profileDir, username, table, msgID, acknowledgedUsers string) {
	msgID = strings.TrimSpace(msgID)
	if msgID == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] {
			return
		}
		var sets []string
		var vals []any
		if avail["is_acknowledged"] {
			sets = append(sets, `"is_acknowledged" = 1`)
		}
		if avail["acknowledged_users"] {
			sets = append(sets, `"acknowledged_users" = ?`)
			vals = append(vals, acknowledgedUsers)
		}
		if len(sets) == 0 {
			return
		}
		vals = append(vals, msgID)
		_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET %s WHERE message_id = ?`, tbl, strings.Join(sets, ", ")), vals...)
	})
}

func updateOMLogAckRequest(profileDir, username, table, msgID string) {
	msgID = strings.TrimSpace(msgID)
	if msgID == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] || !avail["is_acknowledgement"] {
			return
		}
		_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET "is_acknowledgement" = 1 WHERE message_id = ?`, tbl), msgID)
	})
}

func omLogMessageExists(profileDir, username, table, msgID string) bool {
	if strings.TrimSpace(msgID) == "" {
		return false
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()
	found := false
	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] {
			return
		}
		var exists int
		if err := db.QueryRow(fmt.Sprintf(`SELECT 1 FROM "%s" WHERE message_id = ? LIMIT 1`, tbl), msgID).Scan(&exists); err == nil {
			found = true
		}
	})
	return found
}

func updateOMLogReplace(profileDir, username, table, msgID, newBody string, isDelete bool) {
	msgID = strings.TrimSpace(msgID)
	if msgID == "" {
		return
	}
	omLogWriteMu.Lock()
	defer omLogWriteMu.Unlock()

	withOMLogWritable(profileDir, username, table, func(db *sql.DB, avail map[string]bool, tbl string) {
		if !avail["message_id"] {
			return
		}
		var sets []string
		var vals []any
		if avail["is_edit"] {
			sets = append(sets, `"is_edit" = 1`)
		}
		if avail["message"] {
			sets = append(sets, `"message" = ?`)
			if isDelete {
				vals = append(vals, "")
			} else {
				vals = append(vals, newBody)
			}
		}
		if isDelete {
			if avail["is_file"] {
				sets = append(sets, `"is_file" = 0`)
			}
			for _, col := range []string{"file_name", "file_path", "file_size", "file_mode", "file_description"} {
				if avail[col] {
					sets = append(sets, fmt.Sprintf(`"%s" = ''`, col))
				}
			}
		}
		if len(sets) > 0 {
			vals = append(vals, msgID)
			_, _ = db.Exec(fmt.Sprintf(`UPDATE "%s" SET %s WHERE message_id = ? COLLATE NOCASE`, tbl, strings.Join(sets, ", ")), vals...)
		}
		if isDelete {
			_, _ = db.Exec(`DELETE FROM om_starred_messages WHERE message_id = ? COLLATE NOCASE`, msgID)
		}
	})
}
