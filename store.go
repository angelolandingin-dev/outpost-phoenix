package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
	_ "image/gif"
	_ "image/png"
	_ "modernc.org/sqlite"
)

type Contact struct {
	UserID          int64  `json:"userId"`
	ServerUserID    int64  `json:"serverUserId"`
	UserKey         string `json:"userKey"`
	DisplayName     string `json:"displayName"`
	GroupName       string `json:"groupName"`
	Title           string `json:"title"`
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	PersonalMessage string `json:"personalMessage"`
	Status          string `json:"status"`
	IsActive        bool   `json:"isActive"`
	IsHidden        bool   `json:"isHidden"`
	PinMessage      string `json:"pinMessage"`
	DraftMessage    string `json:"draftMessage"`
	Rank            int    `json:"rank"`
	PhotoKey        string `json:"photoKey,omitempty"`
	AvatarURL       string `json:"avatarUrl"`
}

type ChatroomMember struct {
	ServerUserID int64  `json:"serverUserId"`
	DisplayName  string `json:"displayName"`
	Role         string `json:"role"`
	IsActive     bool   `json:"isActive"`
}

type Chatroom struct {
	ChatroomID     int64            `json:"chatroomId"`
	Key            string           `json:"key"`
	NewKey         string           `json:"newKey"`
	Name           string           `json:"name"`
	PinMessage     string           `json:"pinMessage"`
	PhotoKey       string           `json:"photoKey,omitempty"`
	AvatarURL      string           `json:"avatarUrl"`
	AdminOnly      bool             `json:"adminOnly"`
	AllowLeave     bool             `json:"allowLeave"`
	Notification   bool             `json:"chatroomNotification"`
	UpdatedDate    string           `json:"updatedDate"`
	IsRemoteServer bool             `json:"isRemoteServer"`
	RemoteServerID int64            `json:"remoteServerId"`
	IsActive       bool             `json:"isActive"`
	Members        []ChatroomMember `json:"members"`
}

type PresetMessage struct {
	ID          int64  `json:"id"`
	Text        string `json:"text"`
	Shortcut    string `json:"shortcut"`
	InstantSend bool   `json:"instantSend"`
}

type Message struct {
	Table             string `json:"table"`
	LogID             int64  `json:"logId"`
	Date              string `json:"date"`
	Time              string `json:"time"`
	UserID            int64  `json:"userId"`
	Type              string `json:"type"`
	From              string `json:"from"`
	To                string `json:"to"`
	CCName            string `json:"ccName"`
	PeerName          string `json:"peerName"`
	PeerGroup         string `json:"peerGroup"`
	PeerStatus        string `json:"peerStatus"`
	ConvoKey          string `json:"convoKey"`
	ChatKey           string `json:"chatKey"`
	IsOutgoing        bool   `json:"isOutgoing"`
	Room              string `json:"room"`
	GroupChatKey      string `json:"groupChatKey"`
	MessageID         string `json:"messageId"`
	ReplyMessageID    string `json:"replyMessageId"`
	Message           string `json:"message"`
	Subject           string `json:"subject"`
	Priority          string `json:"priority"`
	IsChatroom        bool   `json:"isChatroom"`
	IsGroupchat       bool   `json:"isGroupchat"`
	IsAnnouncement    bool   `json:"isAnnouncement"`
	IsMail            bool   `json:"isMail"`
	IsEdit            bool   `json:"isEdit"`
	IsUnread          bool   `json:"isUnread"`
	IsHTML            bool   `json:"isHtml"`
	IsFile            bool   `json:"isFile"`
	IsVoiceCall       bool   `json:"isVoiceCall"`
	IsBuzz            bool   `json:"isBuzz"`
	IsDelivered       bool   `json:"isDelivered"`
	IsServerDelivered bool   `json:"isServerDelivered"`
	SeenDate          string `json:"seenDate"`
	MessageReadDate   string `json:"messageReadDate"`
	ReadUsers         string `json:"readUsers"`
	IsAcknowledgement bool   `json:"isAcknowledgement"`
	IsAcknowledged    bool   `json:"isAcknowledged"`
	AcknowledgedUsers string `json:"acknowledgedUsers"`
	ReactedUsers      string `json:"reactedUsers"`
	IsMultipleAns     bool   `json:"isMultipleAns"`
	VotedUsers        string `json:"votedUsers"`
	FileName          string `json:"fileName"`
	FilePath          string `json:"filePath"`
	FileSize          string `json:"fileSize"`
	FileMode          string `json:"fileMode"`
	FileDescription   string `json:"fileDescription"`
	FilesAttached     string `json:"filesAttached"`
	FilesAttachedPath string `json:"filesAttachedPath"`
	ImgWidth          int64  `json:"imgWidth"`
	ImgHeight         int64  `json:"imgHeight"`
	IsStarred         bool   `json:"isStarred"`
	RemoteServerID    int64  `json:"remoteServerId"`
}

type MetadataCache struct {
	Contacts            []Contact
	Chatrooms           []Chatroom
	Presets             []PresetMessage
	UsersByServerID     map[int64]Contact
	UsersByLocalID      map[int64]Contact
	UsersByName         map[string]Contact
	RoomsByKey          map[string]Chatroom
	RoomCanonicalKey    map[string]string
	SelfName            string
	StarredMsgIDs       map[string]bool
	PhotoKeysByServerID map[int64]string
}

func (m *MetadataCache) ensureIndexes() {
	if m == nil {
		return
	}
	if m.UsersByName == nil {
		m.UsersByName = make(map[string]Contact)
	}
	if m.UsersByServerID == nil {
		m.UsersByServerID = make(map[int64]Contact)
	}
	if m.UsersByLocalID == nil {
		m.UsersByLocalID = make(map[int64]Contact)
	}
	if m.RoomsByKey == nil {
		m.RoomsByKey = make(map[string]Chatroom)
	}
	if m.RoomCanonicalKey == nil {
		m.RoomCanonicalKey = make(map[string]string)
	}
	if m.StarredMsgIDs == nil {
		m.StarredMsgIDs = make(map[string]bool)
	}
	if m.PhotoKeysByServerID == nil {
		m.PhotoKeysByServerID = make(map[int64]string)
	}
	for _, c := range m.Contacts {
		if c.ServerUserID > 0 {
			if _, ok := m.UsersByServerID[c.ServerUserID]; !ok {
				m.UsersByServerID[c.ServerUserID] = c
			}
		}
		if dn := strings.TrimSpace(c.DisplayName); dn != "" {
			if _, ok := m.UsersByName[strings.ToLower(dn)]; !ok {
				m.UsersByName[strings.ToLower(dn)] = c
			}
		}
	}
}

func newMetadataCache() *MetadataCache {
	return &MetadataCache{
		Contacts:            []Contact{},
		Chatrooms:           []Chatroom{},
		Presets:             []PresetMessage{},
		UsersByServerID:     make(map[int64]Contact),
		UsersByLocalID:      make(map[int64]Contact),
		UsersByName:         make(map[string]Contact),
		RoomsByKey:          make(map[string]Chatroom),
		RoomCanonicalKey:    make(map[string]string),
		StarredMsgIDs:       make(map[string]bool),
		PhotoKeysByServerID: make(map[int64]string),
	}
}

func detectImageMIME(data []byte) string {
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg"
	}
	if len(data) >= 8 && data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
		return "image/png"
	}
	if len(data) >= 6 && string(data[:3]) == "GIF" {
		return "image/gif"
	}
	if len(data) >= 2 && data[0] == 0x42 && data[1] == 0x4D {
		return "image/bmp"
	}
	return "image/jpeg"
}

func omProfileBaseDirs() []string {
	return []string{
		filepath.Join(filepath.Dir(configFilePath()), "Profile"),
	}
}

func profilePhotoCandidates(base, photoKey string) []string {
	key := strings.TrimSpace(photoKey)
	if !isSafePhotoKey(key) {
		return nil
	}
	raw := []string{
		filepath.Join(base, "Small", key),
		filepath.Join(base, "Small", key+".jpg"),
		filepath.Join(base, "Small", key+".png"),
		filepath.Join(base, key),
		filepath.Join(base, key+".jpg"),
		filepath.Join(base, key+".png"),
		filepath.Join(base, "Big", key+".jpg"),
		filepath.Join(base, "Big", key+".png"),
	}
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		if isWithinDir(base, p) {
			out = append(out, p)
		}
	}
	return out
}

func profilePhotoFileExists(photoKey string) bool {
	key := strings.TrimSpace(photoKey)
	if key == "" {
		return false
	}
	for _, base := range omProfileBaseDirs() {
		for _, p := range profilePhotoCandidates(base, key) {
			if info, err := os.Stat(p); err == nil && !info.IsDir() && info.Size() > 0 {
				return true
			}
		}
	}
	return false
}

func writeOMProfilePhoto(profileDir string, serverUserID int64, photoKey string, data []byte) {
	key := strings.TrimSpace(photoKey)
	if !isSafePhotoKey(key) || len(data) == 0 {
		return
	}
	midJPEG, smallJPEG := resizeProfileVariants(data)
	for _, base := range omProfileBaseDirs() {
		smallDir := filepath.Join(base, "Small")
		bigDir := filepath.Join(base, "Big")
		bigTarget := filepath.Join(bigDir, key+".jpg")
		midTarget := filepath.Join(base, key)
		smallTarget := filepath.Join(smallDir, key)
		if !isWithinDir(bigDir, bigTarget) || !isWithinDir(base, midTarget) || !isWithinDir(smallDir, smallTarget) {
			continue
		}
		if err := os.MkdirAll(smallDir, 0o755); err != nil {
			continue
		}
		if err := os.MkdirAll(bigDir, 0o755); err != nil {
			continue
		}
		if err := os.WriteFile(bigTarget, data, 0o644); err != nil {
			continue
		}
		mid := midJPEG
		if mid == nil {
			mid = data
		}
		_ = os.WriteFile(midTarget, mid, 0o644)
		small := smallJPEG
		if small == nil {
			small = mid
		}
		_ = os.WriteFile(smallTarget, small, 0o644)
		break
	}
	if serverUserID > 0 && strings.TrimSpace(profileDir) != "" {
		upsertOMDBUserPhoto(profileDir, serverUserID, key)
	}
}

// resizeProfileVariants mirrors official ImageHelper.Resize: fit-inside
// 200x200 for Profile\<key> and fit-inside 38x38 for Small\<key>, JPEG q90.
func resizeProfileVariants(data []byte) (mid, small []byte) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil || img == nil {
		return nil, nil
	}
	mid = fitJPEG(img, 200, 200)
	var src image.Image = img
	if decoded, _, derr := image.Decode(bytes.NewReader(mid)); derr == nil && decoded != nil {
		src = decoded
	}
	small = fitJPEG(src, 38, 38)
	return mid, small
}

func fitSize(w, h, maxW, maxH int) (int, int) {
	if w <= 0 || h <= 0 {
		return 0, 0
	}
	if w <= maxW && h <= maxH {
		return w, h
	}
	scale := math.Min(float64(maxW)/float64(w), float64(maxH)/float64(h))
	nw := int(math.Round(float64(w) * scale))
	nh := int(math.Round(float64(h) * scale))
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	return nw, nh
}

func fitJPEG(img image.Image, maxW, maxH int) []byte {
	b := img.Bounds()
	w, h := fitSize(b.Dx(), b.Dy(), maxW, maxH)
	if w <= 0 || h <= 0 {
		return nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.Black, image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 90}); err != nil {
		return nil
	}
	return buf.Bytes()
}

// decodeImageDims returns pixel size for formats Go can decode (jpeg/png/gif).
// AVIF and other undecodable image files return 0,0; callers write 0,0 so
// official Output never tries to decode the file itself.
func decodeImageDims(path string) (int64, int64) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0
	}
	return int64(cfg.Width), int64(cfg.Height)
}

func decodeImageDimsBytes(data []byte) (int64, int64) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return int64(cfg.Width), int64(cfg.Height)
}

// repairProfileSmallThumbs rewrites Small\<key> files that Outpost previously
// wrote at full size. Official Output renders Small at intrinsic size with
// no width/height attributes, so an oversized Small file shows as a giant
// avatar circle. Regenerates 38px thumbs from Profile\<key> (or Big).
func repairProfileSmallThumbs() {
	for _, base := range omProfileBaseDirs() {
		smallDir := filepath.Join(base, "Small")
		entries, err := os.ReadDir(smallDir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			key := e.Name()
			smallPath := filepath.Join(smallDir, key)
			sw, sh := decodeImageDims(smallPath)
			if sw > 0 && sw <= 38 && sh > 0 && sh <= 38 {
				continue
			}
			srcPath := filepath.Join(base, key)
			data, err := os.ReadFile(srcPath)
			if err != nil || len(data) == 0 {
				data, err = os.ReadFile(filepath.Join(base, "Big", key+".jpg"))
				if err != nil || len(data) == 0 {
					continue
				}
			}
			_, small := resizeProfileVariants(data)
			if len(small) == 0 {
				continue
			}
			_ = os.WriteFile(smallPath, small, 0o644)
		}
	}
}

func removeOMProfilePhoto(profileDir string, serverUserID int64, photoKey string) {
	key := strings.TrimSpace(photoKey)
	if !isSafePhotoKey(key) {
		return
	}
	for _, base := range omProfileBaseDirs() {
		for _, p := range profilePhotoCandidates(base, key) {
			if isWithinDir(base, p) {
				_ = os.Remove(p)
			}
		}
	}
}

func getOMDBSetting(profileDir, typ string) string {
	if strings.TrimSpace(profileDir) == "" || strings.TrimSpace(typ) == "" {
		return ""
	}
	var v string
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		_ = db.QueryRow(`SELECT COALESCE(value,'') FROM om_settings WHERE type = ? LIMIT 1`, typ).Scan(&v)
		return nil
	})
	return v
}

func updateOMDBPinMessage(profileDir string, serverUserID int64, roomKey string, pin string) {
	if strings.TrimSpace(profileDir) == "" {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		if serverUserID > 0 {
			_, _ = db.Exec(`UPDATE om_user_master SET pin_message = ? WHERE server_user_id = ?`, pin, serverUserID)
			return nil
		}
		key := strings.TrimSpace(roomKey)
		if key != "" {
			_, _ = db.Exec(`UPDATE om_chatroom SET pin_message = ? WHERE chatroom_key = ? OR chatroom_new_key = ?`, pin, key, key)
		}
		return nil
	})
}

func upsertOMDBUserExec(exec interface {
	Exec(query string, args ...any) (sql.Result, error)
}, c Contact) {
	if c.ServerUserID <= 0 {
		return
	}
	hidden := "0"
	if c.IsHidden {
		hidden = "1"
	}
	active := "0"
	if c.IsActive {
		active = "1"
	}
	res, err := exec.Exec(`UPDATE om_user_master SET display_name = ?, group_name = ?, new_group_name = ?, user_key = ?, personal_message = ?, pin_message = ?, is_hidden = ?, is_active = ?, rank = ?, email = COALESCE(NULLIF(?, ''), email), phone = COALESCE(NULLIF(?, ''), phone) WHERE server_user_id = ?`,
		c.DisplayName, c.GroupName, c.GroupName, c.UserKey, c.PersonalMessage, c.PinMessage, hidden, active, c.Rank, c.Email, c.Phone, c.ServerUserID)
	if err != nil {
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		_, _ = exec.Exec(`INSERT INTO om_user_master (server_user_id, user_key, display_name, group_name, new_group_name, email, phone, personal_message, api_personal_message, status, is_active, is_hidden, pin_message, draft_message, rank) VALUES (?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?, ?, ?, ?, ?)`,
			c.ServerUserID, c.UserKey, c.DisplayName, c.GroupName, c.GroupName, c.Email, c.Phone, c.PersonalMessage, c.Status, active, hidden, c.PinMessage, c.DraftMessage, c.Rank)
	}
}

// upsertOMDBUser persists roster fields official writes via AddUsersToDB.
// Email/phone only overwrite when non-empty so a roster item lacking them
// does not blank values official set from the vCard.
func upsertOMDBUser(profileDir string, c Contact) {
	if c.ServerUserID <= 0 || strings.TrimSpace(profileDir) == "" {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		upsertOMDBUserExec(db, c)
		return nil
	})
}

// upsertOMDBUsersBatch persists a slice of contacts in a single transaction so
// roster syncs do not spawn N concurrent SQLite connections.
func upsertOMDBUsersBatch(profileDir string, contacts []Contact) {
	if len(contacts) == 0 || strings.TrimSpace(profileDir) == "" {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		tx, err := db.Begin()
		if err != nil {
			for _, c := range contacts {
				upsertOMDBUserExec(db, c)
			}
			return nil
		}
		for _, c := range contacts {
			upsertOMDBUserExec(tx, c)
		}
		return tx.Commit()
	})
}

func updateOMDBUserPersonalMessage(profileDir string, serverUserID int64, pmsg string) {
	if serverUserID <= 0 || strings.TrimSpace(profileDir) == "" {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		_, _ = db.Exec(`UPDATE om_user_master SET personal_message = ? WHERE server_user_id = ?`, pmsg, serverUserID)
		return nil
	})
}

func upsertOMDBSetting(profileDir, typ, val string) {
	if strings.TrimSpace(profileDir) == "" || strings.TrimSpace(typ) == "" {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		res, err := db.Exec(`UPDATE om_settings SET value = ? WHERE type = ?`, val, typ)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			_, _ = db.Exec(`INSERT INTO om_settings (type, value) VALUES (?, ?)`, typ, val)
		}
		return nil
	})
}

func updateOMDBChatRoomMeta(profileDir, roomKey string, notification bool, dt string, remote bool, rsid int64) {
	key := strings.ToLower(bareJID(strings.TrimSpace(roomKey)))
	if strings.TrimSpace(profileDir) == "" || key == "" {
		return
	}
	n := "0"
	if notification {
		n = "1"
	}
	r := "0"
	if remote {
		r = "1"
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		_, _ = db.Exec(`UPDATE om_chatroom SET chatroom_notification = ?, updated_date = COALESCE(NULLIF(?, ''), updated_date), is_remote_server = ?, remote_server_id = ? WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE)`, n, strings.TrimSpace(dt), r, strconv.FormatInt(rsid, 10), key, key)
		return nil
	})
}

func deleteOMDBChatRoom(profileDir string, chatroomID int64, key string) {
	if strings.TrimSpace(profileDir) == "" {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		if chatroomID > 0 {
			_, _ = db.Exec(`DELETE FROM om_chatroom_user WHERE chatroom_id = ?`, chatroomID)
			_, _ = db.Exec(`DELETE FROM om_chatroom WHERE chatroom_id = ?`, chatroomID)
			return nil
		}
		k := strings.ToLower(bareJID(strings.TrimSpace(key)))
		if k != "" {
			_, _ = db.Exec(`DELETE FROM om_chatroom_user WHERE chatroom_id IN (SELECT chatroom_id FROM om_chatroom WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE))`, k, k)
			_, _ = db.Exec(`DELETE FROM om_chatroom WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE)`, k, k)
		}
		return nil
	})
}

func deleteOMDBChatRoomMember(profileDir string, chatroomID int64, key string, serverUserID int64) {
	if strings.TrimSpace(profileDir) == "" || serverUserID <= 0 {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		if chatroomID > 0 {
			_, _ = db.Exec(`DELETE FROM om_chatroom_user WHERE server_user_id = ? AND chatroom_id = ?`, serverUserID, chatroomID)
			return nil
		}
		k := strings.ToLower(bareJID(strings.TrimSpace(key)))
		if k != "" {
			_, _ = db.Exec(`DELETE FROM om_chatroom_user WHERE server_user_id = ? AND chatroom_id IN (SELECT chatroom_id FROM om_chatroom WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE))`, serverUserID, k, k)
		}
		return nil
	})
}

func updateOMDBChatRoomPhotoKey(profileDir, roomKey, photoKey string) {
	key := strings.ToLower(bareJID(strings.TrimSpace(roomKey)))
	if strings.TrimSpace(profileDir) == "" || key == "" {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		_, _ = db.Exec(`UPDATE om_chatroom SET photo_key = ? WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE)`, strings.TrimSpace(photoKey), key, key)
		return nil
	})
}

func updateOMDBChatRoomName(profileDir, roomKey, name string) {
	key := strings.TrimSpace(roomKey)
	name = strings.TrimSpace(name)
	if strings.TrimSpace(profileDir) == "" || key == "" || name == "" {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		_, _ = db.Exec(`UPDATE om_chatroom SET chatroom_name = ?, chatroom_new_name = ? WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE)`, name, name, key, key)
		return nil
	})
}

func replaceOMDBChatRoomMembers(profileDir, roomKey string, members []ChatroomMember) {
	key := strings.TrimSpace(roomKey)
	if strings.TrimSpace(profileDir) == "" || key == "" {
		return
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		var roomID int64
		if err := db.QueryRow(`SELECT chatroom_id FROM om_chatroom WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE) LIMIT 1`, key, key).Scan(&roomID); err != nil || roomID <= 0 {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			_, _ = db.Exec(`DELETE FROM om_chatroom_user WHERE chatroom_id = ?`, roomID)
			for _, m := range members {
				insertOMDBChatRoomMemberExec(db, roomID, m)
			}
			return nil
		}
		_, _ = tx.Exec(`DELETE FROM om_chatroom_user WHERE chatroom_id = ?`, roomID)
		for _, m := range members {
			insertOMDBChatRoomMemberExec(tx, roomID, m)
		}
		return tx.Commit()
	})
}

// insertOMDBChatRoom persists a chatroom (and its members, when provided)
// into the shared OM.db3 so the room survives reloads/restarts like a room
// the official client created. Existing rows are reactivated and only get
// name/photo filled when empty. Returns the chatroom_id (0 on failure).
func insertOMDBChatRoom(profileDir string, room Chatroom) int64 {
	key := strings.ToLower(bareJID(strings.TrimSpace(room.Key)))
	if key == "" {
		key = strings.ToLower(bareJID(strings.TrimSpace(room.NewKey)))
	}
	if strings.TrimSpace(profileDir) == "" || key == "" {
		return 0
	}
	var resultID int64
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		newKey := strings.ToLower(bareJID(strings.TrimSpace(room.NewKey)))
		if newKey == "" {
			newKey = key
		}
		name := strings.TrimSpace(room.Name)
		if name == "" {
			name = jidLocalPart(key)
		}
		if name == "" {
			name = key
		}
		adminOnly := "0"
		if room.AdminOnly {
			adminOnly = "1"
		}
		allowLeave := "0"
		if room.AllowLeave {
			allowLeave = "1"
		}

		var existingID int64
		err := db.QueryRow(`SELECT chatroom_id FROM om_chatroom WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE) LIMIT 1`, key, newKey).Scan(&existingID)
		if err == nil && existingID > 0 {
			_, _ = db.Exec(`UPDATE om_chatroom SET is_active = 1,
				chatroom_name = ?,
				chatroom_new_name = ?,
				chatroom_key = COALESCE(NULLIF(chatroom_key, ''), ?),
				chatroom_new_key = COALESCE(NULLIF(chatroom_new_key, ''), ?)
				WHERE chatroom_id = ?`, name, name, key, newKey, existingID)
			if len(room.Members) > 0 {
				_, _ = db.Exec(`DELETE FROM om_chatroom_user WHERE chatroom_id = ?`, existingID)
				for _, m := range room.Members {
					insertOMDBChatRoomMemberExec(db, existingID, m)
				}
			}
			resultID = existingID
			return nil
		}

		notification := "0"
		if room.Notification {
			notification = "1"
		}
		remoteServer := "0"
		if room.IsRemoteServer {
			remoteServer = "1"
		}
		res, err := db.Exec(`INSERT INTO om_chatroom (chatroom_name, chatroom_key, chatroom_new_name, chatroom_new_key, photo_key, admin_only_chat, leave_room, chatroom_notification, updated_date, is_remote_server, remote_server_id, pin_message, is_active) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '1')`,
			name, key, name, newKey, strings.TrimSpace(room.PhotoKey), adminOnly, allowLeave, notification, strings.TrimSpace(room.UpdatedDate), remoteServer, strconv.FormatInt(room.RemoteServerID, 10), strings.TrimSpace(room.PinMessage))
		if err != nil {
			// Older OM.db3 without om_chatroom.leave_room, then without photo_key.
			res, err = db.Exec(`INSERT INTO om_chatroom (chatroom_name, chatroom_key, chatroom_new_name, chatroom_new_key, photo_key, admin_only_chat, is_active) VALUES (?, ?, ?, ?, ?, ?, '1')`,
				name, key, name, newKey, strings.TrimSpace(room.PhotoKey), adminOnly)
		}
		if err != nil {
			res, err = db.Exec(`INSERT INTO om_chatroom (chatroom_name, chatroom_key, chatroom_new_name, chatroom_new_key, admin_only_chat, leave_room, is_active) VALUES (?, ?, ?, ?, ?, ?, '1')`,
				name, key, name, newKey, adminOnly, allowLeave)
		}
		if err != nil {
			res, err = db.Exec(`INSERT INTO om_chatroom (chatroom_name, chatroom_key, chatroom_new_name, chatroom_new_key, admin_only_chat, is_active) VALUES (?, ?, ?, ?, ?, '1')`,
				name, key, name, newKey, adminOnly)
			if err != nil {
				return err
			}
		}
		roomID, err := res.LastInsertId()
		if err != nil || roomID == 0 {
			return err
		}
		for _, m := range room.Members {
			insertOMDBChatRoomMemberExec(db, roomID, m)
		}
		resultID = roomID
		return nil
	})
	return resultID
}

func insertOMDBChatRoomMemberExec(exec interface {
	Exec(query string, args ...any) (sql.Result, error)
}, roomID int64, m ChatroomMember) {
	if m.ServerUserID <= 0 {
		return
	}
	role := strings.TrimSpace(strings.ToUpper(m.Role))
	if role == "" {
		role = "M"
	}
	isActive := "1"
	if !m.IsActive {
		// Members passed for a brand-new room are active by construction;
		// only honor an explicit false when a role was also supplied.
		if m.Role != "" {
			isActive = "0"
		}
	}
	_, _ = exec.Exec(`INSERT OR REPLACE INTO om_chatroom_user (chatroom_id, server_user_id, role, is_active, user_display_name) VALUES (?, ?, ?, ?, ?)`,
		roomID, m.ServerUserID, role, isActive, strings.TrimSpace(m.DisplayName))
}

func updateOMDBChatRoomAdminOnly(profileDir, roomKey string, adminOnly bool) {
	key := strings.ToLower(bareJID(strings.TrimSpace(roomKey)))
	if strings.TrimSpace(profileDir) == "" || key == "" {
		return
	}
	v := "0"
	if adminOnly {
		v = "1"
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		_, _ = db.Exec(`UPDATE om_chatroom SET admin_only_chat = ? WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE)`, v, key, key)
		return nil
	})
}

func updateOMDBChatRoomLeaveRoom(profileDir, roomKey string, allowLeave bool) {
	key := strings.ToLower(bareJID(strings.TrimSpace(roomKey)))
	if strings.TrimSpace(profileDir) == "" || key == "" {
		return
	}
	v := "0"
	if allowLeave {
		v = "1"
	}
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		_, _ = db.Exec(`UPDATE om_chatroom SET leave_room = ? WHERE chatroom_key = (? COLLATE NOCASE) OR chatroom_new_key = (? COLLATE NOCASE)`, v, key, key)
		return nil
	})
}

func upsertOMDBUserPhoto(profileDir string, serverUserID int64, photoKey string) {
	_ = withOMDB(profileDir, func(db *sql.DB) error {
		res, err := db.Exec(`UPDATE om_user_photo SET photo_key = ?, photo_format = 'Jpeg' WHERE server_user_id = ?`, photoKey, serverUserID)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				return nil
			}
		}
		_, _ = db.Exec(
			`INSERT INTO om_user_photo (user_id, server_user_id, photo_key, photo_format) VALUES (COALESCE((SELECT user_id FROM om_user_master WHERE server_user_id = ? LIMIT 1), 0), ?, ?, 'Jpeg')`,
			serverUserID, serverUserID, photoKey,
		)
		return nil
	})
}

func normalizeDBStatus(raw string) string {
	s := strings.TrimSpace(raw)
	switch strings.ToLower(s) {
	case "", "f", "false", "0", "offline", "unavailable":
		return "Offline"
	case "t", "true", "1", "available", "online", "chat", "none":
		return "Online"
	case "away":
		return "Away"
	case "xa", "idle":
		return "Idle"
	case "dnd", "busy":
		return "Busy"
	case "lunch":
		return "Lunch"
	case "meet", "meeting":
		return "Meeting"
	case "mobile":
		return "Mobile"
	case "invisible":
		return "Invisible"
	default:
		return s
	}
}

func loadAvatarDataURL(photoKey string, serverUserID int64) string {
	key := strings.TrimSpace(photoKey)
	if key == "" {
		return ""
	}
	for _, base := range omProfileBaseDirs() {
		for _, p := range profilePhotoCandidates(base, key) {
			info, err := os.Stat(p)
			if err != nil || info.IsDir() || info.Size() == 0 || info.Size() > 512*1024 {
				continue
			}
			data, err := os.ReadFile(p)
			if err != nil || len(data) == 0 {
				continue
			}
			mime := detectImageMIME(data)
			return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
		}
	}
	return ""
}

func listProfileDirs() []string {
	var roots []string
	if appData := os.Getenv("APPDATA"); appData != "" {
		roots = append(roots, filepath.Join(appData, "OutpostPhoenix", "Profiles"))
	} else if d, err := os.UserConfigDir(); err == nil && d != "" {
		roots = append(roots, filepath.Join(d, "OutpostPhoenix", "Profiles"))
	}
	if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
		roots = append(roots, filepath.Join(localApp, "OutpostPhoenix", "Profiles"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		roots = append(roots, filepath.Join(home, "Documents", "OutpostPhoenix", "Profiles"))
	}

	type candidate struct {
		dir     string
		modTime int64
	}
	seenDirs := make(map[string]bool)
	var found []candidate
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			dir := filepath.Join(root, entry.Name())
			lowDir := strings.ToLower(dir)
			if seenDirs[lowDir] {
				continue
			}
			logDB := filepath.Join(dir, "Log", "OMLog.db3")
			if info, err := os.Stat(logDB); err == nil && !info.IsDir() {
				seenDirs[lowDir] = true
				found = append(found, candidate{dir: dir, modTime: info.ModTime().UnixNano()})
			}
		}
	}
	sort.Slice(found, func(i, j int) bool {
		return found[i].modTime > found[j].modTime
	})
	out := make([]string, 0, len(found))
	for _, c := range found {
		out = append(out, c.dir)
	}
	return out
}

func resolveProfileDir(preferred string) string {
	preferred = strings.TrimSpace(preferred)
	if preferred != "" {
		if _, err := os.Stat(filepath.Join(preferred, "Log", "OMLog.db3")); err == nil {
			return preferred
		}
	}
	dirs := listProfileDirs()
	if len(dirs) > 0 {
		return dirs[0]
	}
	return preferred
}

func resolveSharedFilesDir(profileDir, subFolder, fallbackSub string) string {
	prof := ensureOMProfileDir(profileDir, "")
	if prof != "" {
		if info, err := os.Stat(prof); err == nil && info.IsDir() {
			dir := filepath.Join(prof, subFolder)
			if err := os.MkdirAll(dir, 0o755); err == nil {
				return dir
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dir := filepath.Join(home, "Downloads", fallbackSub)
		if err := os.MkdirAll(dir, 0o755); err == nil {
			return dir
		}
	}
	dir := filepath.Join(os.TempDir(), fallbackSub)
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func copyFileShared(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func withDBSnapshot(srcPath, tag string, fn func(*sql.DB) error) error {
	snapDir, err := os.MkdirTemp("", "outpost-snap-"+tag+"-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(snapDir)
	dstPath := filepath.Join(snapDir, tag+".db3")

	// Serialize snapshot copy against our own SQLite writers so -wal/-shm are
	// never copied mid-commit.
	var copyMu *sync.Mutex
	base := strings.ToLower(filepath.Base(srcPath))
	switch {
	case tag == "log" || base == "omlog.db3":
		copyMu = &omLogWriteMu
	case tag == "main" || base == "om.db3":
		copyMu = &omDBWriteMu
	}
	if copyMu != nil {
		copyMu.Lock()
	}
	copyErr := copyFileShared(srcPath, dstPath)
	if copyErr == nil {
		for _, suffix := range []string{"-wal", "-shm"} {
			if _, err := os.Stat(srcPath + suffix); err == nil {
				_ = copyFileShared(srcPath+suffix, dstPath+suffix)
			}
		}
	}
	if copyMu != nil {
		copyMu.Unlock()
	}
	if copyErr != nil {
		return copyErr
	}

	db, err := sql.Open("sqlite", dstPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	return fn(db)
}

func toBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func loadMetadataSnapshot(profileDir string) (*MetadataCache, error) {
	cache := newMetadataCache()
	mainDB := filepath.Join(profileDir, "OM.db3")
	if _, err := os.Stat(mainDB); err != nil {
		return cache, err
	}

	err := withDBSnapshot(mainDB, "main", func(db *sql.DB) error {
		// 0. User profile photo keys (om_user_photo)
		if pRows, pErr := db.Query(`
			SELECT COALESCE(server_user_id, 0), CAST(COALESCE(photo_key, '') AS TEXT)
			FROM om_user_photo
		`); pErr == nil {
			for pRows.Next() {
				var sid int64
				var key string
				if pRows.Scan(&sid, &key) == nil && sid > 0 && strings.TrimSpace(key) != "" {
					cache.PhotoKeysByServerID[sid] = strings.TrimSpace(key)
				}
			}
			pRows.Close()
		}

		// 1. Contacts (om_user_master)
		rows, err := db.Query(`
			SELECT
				COALESCE(user_id, 0),
				COALESCE(server_user_id, 0),
				CAST(COALESCE(user_key, '') AS TEXT),
				CAST(COALESCE(display_name, '') AS TEXT),
				CAST(COALESCE(NULLIF(TRIM(new_group_name), ''), COALESCE(group_name, '')) AS TEXT),
				CAST(COALESCE(email, '') AS TEXT),
				CAST(COALESCE(phone, '') AS TEXT),
				CAST(COALESCE(NULLIF(TRIM(personal_message), ''), COALESCE(api_personal_message, '')) AS TEXT),
				CAST(COALESCE(status, '') AS TEXT),
				CAST(COALESCE(is_active, '1') AS TEXT),
				CAST(COALESCE(is_hidden, '0') AS TEXT),
				CAST(COALESCE(pin_message, '') AS TEXT),
				CAST(COALESCE(draft_message, '') AS TEXT),
				COALESCE(rank, 0)
			FROM om_user_master
			ORDER BY LOWER(COALESCE(display_name, '')) ASC
		`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var c Contact
				var isAct, isHid string
				if scanErr := rows.Scan(
					&c.UserID,
					&c.ServerUserID,
					&c.UserKey,
					&c.DisplayName,
					&c.GroupName,
					&c.Email,
					&c.Phone,
					&c.PersonalMessage,
					&c.Status,
					&isAct,
					&isHid,
					&c.PinMessage,
					&c.DraftMessage,
					&c.Rank,
				); scanErr == nil {
					c.DisplayName = strings.TrimSpace(c.DisplayName)
					c.GroupName = strings.TrimSpace(c.GroupName)
					c.Status = normalizeDBStatus(c.Status)
					c.IsActive = toBool(isAct)
					c.IsHidden = toBool(isHid)
					if c.ServerUserID > 0 {
						if key := cache.PhotoKeysByServerID[c.ServerUserID]; key != "" {
							c.PhotoKey = key
							c.AvatarURL = loadAvatarDataURL(key, c.ServerUserID)
						}
					}

					if c.DisplayName != "" {
						cache.Contacts = append(cache.Contacts, c)
						cache.UsersByName[strings.ToLower(c.DisplayName)] = c
					}
					if c.ServerUserID > 0 {
						cache.UsersByServerID[c.ServerUserID] = c
					}
					if c.UserID > 0 {
						cache.UsersByLocalID[c.UserID] = c
					}
				}
			}
		}

		// 2. Chatrooms + Members
		membersByRoomID := make(map[int64][]ChatroomMember)
		mRows, err := db.Query(`
			SELECT
				COALESCE(chatroom_id, 0),
				COALESCE(server_user_id, 0),
				CAST(COALESCE(user_display_name, '') AS TEXT),
				CAST(COALESCE(role, '') AS TEXT),
				CAST(COALESCE(is_active, '1') AS TEXT)
			FROM om_chatroom_user
		`)
		if err == nil {
			defer mRows.Close()
			for mRows.Next() {
				var roomID int64
				var m ChatroomMember
				var isAct string
				if sErr := mRows.Scan(&roomID, &m.ServerUserID, &m.DisplayName, &m.Role, &isAct); sErr == nil {
					m.IsActive = toBool(isAct)
					if strings.TrimSpace(m.DisplayName) == "" {
						if c, ok := cache.UsersByServerID[m.ServerUserID]; ok {
							m.DisplayName = c.DisplayName
						}
					}
					membersByRoomID[roomID] = append(membersByRoomID[roomID], m)
				}
			}
		}

		roomRows, err := db.Query(`
			SELECT
				COALESCE(chatroom_id, 0),
				CAST(COALESCE(chatroom_key, '') AS TEXT),
				CAST(COALESCE(chatroom_new_key, '') AS TEXT),
				CAST(COALESCE(chatroom_name, '') AS TEXT),
				CAST(COALESCE(chatroom_new_name, '') AS TEXT),
				CAST(COALESCE(pin_message, '') AS TEXT),
				CAST(COALESCE(admin_only_chat, '0') AS TEXT),
				CAST(COALESCE(is_active, '1') AS TEXT),
				CAST(COALESCE(photo_key, '') AS TEXT),
				CAST(COALESCE(leave_room, '1') AS TEXT),
				CAST(COALESCE(chatroom_notification, '1') AS TEXT),
				CAST(COALESCE(updated_date, '') AS TEXT),
				CAST(COALESCE(is_remote_server, '0') AS TEXT),
				CAST(COALESCE(remote_server_id, '0') AS TEXT)
			FROM om_chatroom
		`)
		if err != nil {
			// Older OM.db3 without om_chatroom.leave_room, then without photo_key.
			roomRows, err = db.Query(`
				SELECT
					COALESCE(chatroom_id, 0),
					CAST(COALESCE(chatroom_key, '') AS TEXT),
					CAST(COALESCE(chatroom_new_key, '') AS TEXT),
					CAST(COALESCE(chatroom_name, '') AS TEXT),
					CAST(COALESCE(chatroom_new_name, '') AS TEXT),
					CAST(COALESCE(pin_message, '') AS TEXT),
					CAST(COALESCE(admin_only_chat, '0') AS TEXT),
					CAST(COALESCE(is_active, '1') AS TEXT),
					CAST(COALESCE(photo_key, '') AS TEXT),
					'1' AS leave_room,
					'1' AS chatroom_notification,
					'' AS updated_date,
					'0' AS is_remote_server,
					'0' AS remote_server_id
				FROM om_chatroom
			`)
		}
		if err != nil {
			roomRows, err = db.Query(`
				SELECT
					COALESCE(chatroom_id, 0),
					CAST(COALESCE(chatroom_key, '') AS TEXT),
					CAST(COALESCE(chatroom_new_key, '') AS TEXT),
					CAST(COALESCE(chatroom_name, '') AS TEXT),
					CAST(COALESCE(chatroom_new_name, '') AS TEXT),
					CAST(COALESCE(pin_message, '') AS TEXT),
					CAST(COALESCE(admin_only_chat, '0') AS TEXT),
					CAST(COALESCE(is_active, '1') AS TEXT),
					'' AS photo_key,
					'1' AS leave_room,
					'1' AS chatroom_notification,
					'' AS updated_date,
					'0' AS is_remote_server,
					'0' AS remote_server_id
				FROM om_chatroom
			`)
		}
		if err == nil {
			defer roomRows.Close()
			roomIndexByKey := make(map[string]int)
			for roomRows.Next() {
				var r Chatroom
				var oldName, newName, adminOnly, isAct, leaveRoom, notif, updDate, isRemote, remoteIDStr string
				if sErr := roomRows.Scan(
					&r.ChatroomID, &r.Key, &r.NewKey, &oldName, &newName, &r.PinMessage, &adminOnly, &isAct, &r.PhotoKey, &leaveRoom, &notif, &updDate, &isRemote, &remoteIDStr,
				); sErr == nil {
					r.PhotoKey = strings.TrimSpace(r.PhotoKey)
					r.AvatarURL = loadRoomAvatarDataURL(profileDir, r.PhotoKey)
					r.Name = strings.TrimSpace(newName)
					if r.Name == "" {
						r.Name = strings.TrimSpace(oldName)
					}
					if r.Name == "" {
						r.Name = r.Key
					}
					r.AdminOnly = toBool(adminOnly)
					r.AllowLeave = toBool(leaveRoom)
					r.Notification = toBool(notif)
					r.UpdatedDate = strings.TrimSpace(updDate)
					r.IsRemoteServer = toBool(isRemote)
					r.RemoteServerID, _ = strconv.ParseInt(strings.TrimSpace(remoteIDStr), 10, 64)
					r.IsActive = toBool(isAct)
					r.Members = membersByRoomID[r.ChatroomID]
					if r.Members == nil {
						r.Members = []ChatroomMember{}
					}

					canonical := r.Key
					if canonical == "" {
						canonical = r.NewKey
					}
					normKey := strings.ToLower(bareJID(strings.TrimSpace(canonical)))
					if normKey != "" {
						if idx, exists := roomIndexByKey[normKey]; exists {
							if r.ChatroomID < cache.Chatrooms[idx].ChatroomID {
								continue
							}
							cache.Chatrooms[idx] = r
						} else {
							roomIndexByKey[normKey] = len(cache.Chatrooms)
							cache.Chatrooms = append(cache.Chatrooms, r)
						}
					} else {
						cache.Chatrooms = append(cache.Chatrooms, r)
					}
					if r.Key != "" {
						cache.RoomsByKey[r.Key] = r
						cache.RoomCanonicalKey[r.Key] = canonical
					}
					if r.NewKey != "" {
						cache.RoomsByKey[r.NewKey] = r
						cache.RoomCanonicalKey[r.NewKey] = canonical
					}
				}
			}
		}

		// 3. Preset messages
		pRows, err := db.Query(`
			SELECT
				COALESCE(presetmsg_id, 0),
				CAST(COALESCE(presetmsg, '') AS TEXT),
				CAST(COALESCE(shortcut, '') AS TEXT),
				CAST(COALESCE(instantsend, '0') AS TEXT)
			FROM om_preset_message
		`)
		if err == nil {
			defer pRows.Close()
			for pRows.Next() {
				var p PresetMessage
				var inst string
				if sErr := pRows.Scan(&p.ID, &p.Text, &p.Shortcut, &inst); sErr == nil {
					p.InstantSend = toBool(inst)
					if strings.TrimSpace(p.Text) != "" {
						cache.Presets = append(cache.Presets, p)
					}
				}
			}
		}

		// 4. Try to detect logged-in user's own display name from om_settings
		sRows, err := db.Query(`
			SELECT LOWER(CAST(COALESCE(type, '') AS TEXT)), CAST(COALESCE(value, '') AS TEXT)
			FROM om_settings
		`)
		if err == nil {
			defer sRows.Close()
			for sRows.Next() {
				var k, v string
				if sErr := sRows.Scan(&k, &v); sErr == nil {
					v = strings.TrimSpace(v)
					if v == "" {
						continue
					}
					switch k {
					case "display_name", "displayname", "user_display_name", "my_display_name", "self_display_name":
						cache.SelfName = v
					case "username", "user_name", "login_user":
						if cache.SelfName == "" {
							cache.SelfName = v
						}
					}
				}
			}
		}

		return nil
	})
	return cache, err
}

func loadStarredMsgIDs(db *sql.DB) map[string]bool {
	starred := make(map[string]bool)
	rows, err := db.Query(`SELECT CAST(COALESCE(message_id, '') AS TEXT) FROM om_starred_messages`)
	if err != nil {
		return starred
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil && strings.TrimSpace(id) != "" {
			starred[strings.TrimSpace(id)] = true
		}
	}
	return starred
}

func listMonthTablesDesc(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`
		SELECT name FROM sqlite_master
		WHERE type='table' AND name GLOB 'M[0-9][0-9][0-9][0-9][0-9][0-9]'
		ORDER BY name DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil && isValidMonthTable(name) {
			names = append(names, name)
		}
	}
	return names, rows.Err()
}

func isValidMonthTable(name string) bool {
	if len(name) != 7 || name[0] != 'M' {
		return false
	}
	_, err := strconv.Atoi(name[1:])
	return err == nil
}

func buildSelectMessageCols(db *sql.DB, tableName string) string {
	have := make(map[string]bool)
	rows, err := db.Query(fmt.Sprintf(`PRAGMA table_info("%s")`, tableName))
	if err == nil {
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt sql.NullString
			if rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk) == nil {
				have[strings.ToLower(strings.TrimSpace(name))] = true
			}
		}
		rows.Close()
	}
	if len(have) == 0 {
		return selectMessageCols
	}
	intCol := func(c string) string {
		if have[c] {
			return fmt.Sprintf("COALESCE(%s, 0)", c)
		}
		return "0"
	}
	txtCol := func(c, def string) string {
		if have[c] {
			return fmt.Sprintf("CAST(COALESCE(%s, '%s') AS TEXT)", c, def)
		}
		return fmt.Sprintf("'%s'", def)
	}
	return strings.Join([]string{
		intCol("log_id"),
		txtCol("created_date", ""),
		txtCol("created_time", ""),
		intCol("user_id"),
		txtCol("type", ""),
		txtCol("from_name", ""),
		txtCol("to_name", ""),
		txtCol("ccname", ""),
		txtCol("message_id", ""),
		txtCol("reply_message_id", ""),
		txtCol("message", ""),
		txtCol("subject", ""),
		txtCol("priority", ""),
		txtCol("groupchat_key", ""),
		txtCol("is_chatroom", "0"),
		txtCol("is_groupchat", "0"),
		txtCol("is_announcement", "0"),
		txtCol("is_mail", "0"),
		txtCol("is_edit", "0"),
		txtCol("is_unread", "0"),
		txtCol("is_html", "0"),
		txtCol("is_file", "0"),
		txtCol("is_voicecall", "0"),
		txtCol("is_delivered", "0"),
		txtCol("is_server_delivered", "0"),
		txtCol("seen_date", ""),
		txtCol("message_read_date", ""),
		txtCol("readusers", ""),
		txtCol("is_acknowledgement", "0"),
		txtCol("is_acknowledged", "0"),
		txtCol("acknowledged_users", ""),
		txtCol("reacted_users", ""),
		txtCol("is_multiple_ans", "0"),
		txtCol("voted_users", ""),
		txtCol("file_name", ""),
		txtCol("file_path", ""),
		txtCol("file_size", ""),
		txtCol("file_mode", ""),
		txtCol("file_description", ""),
		txtCol("filesattached", ""),
		txtCol("files_attached_path", ""),
		intCol("img_width"),
		intCol("img_height"),
	}, ",\n\t")
}

const selectMessageCols = `
	COALESCE(log_id, 0),
	CAST(COALESCE(created_date, '') AS TEXT),
	CAST(COALESCE(created_time, '') AS TEXT),
	COALESCE(user_id, 0),
	CAST(COALESCE(type, '') AS TEXT),
	CAST(COALESCE(from_name, '') AS TEXT),
	CAST(COALESCE(to_name, '') AS TEXT),
	CAST(COALESCE(ccname, '') AS TEXT),
	CAST(COALESCE(message_id, '') AS TEXT),
	CAST(COALESCE(reply_message_id, '') AS TEXT),
	CAST(COALESCE(message, '') AS TEXT),
	CAST(COALESCE(subject, '') AS TEXT),
	CAST(COALESCE(priority, '') AS TEXT),
	CAST(COALESCE(groupchat_key, '') AS TEXT),
	CAST(COALESCE(is_chatroom, '0') AS TEXT),
	CAST(COALESCE(is_groupchat, '0') AS TEXT),
	CAST(COALESCE(is_announcement, '0') AS TEXT),
	CAST(COALESCE(is_mail, '0') AS TEXT),
	CAST(COALESCE(is_edit, '0') AS TEXT),
	CAST(COALESCE(is_unread, '0') AS TEXT),
	CAST(COALESCE(is_html, '0') AS TEXT),
	CAST(COALESCE(is_file, '0') AS TEXT),
	CAST(COALESCE(is_voicecall, '0') AS TEXT),
	CAST(COALESCE(is_delivered, '0') AS TEXT),
	CAST(COALESCE(is_server_delivered, '0') AS TEXT),
	CAST(COALESCE(seen_date, '') AS TEXT),
	CAST(COALESCE(message_read_date, '') AS TEXT),
	CAST(COALESCE(readusers, '') AS TEXT),
	CAST(COALESCE(is_acknowledgement, '0') AS TEXT),
	CAST(COALESCE(is_acknowledged, '0') AS TEXT),
	CAST(COALESCE(acknowledged_users, '') AS TEXT),
	CAST(COALESCE(reacted_users, '') AS TEXT),
	CAST(COALESCE(is_multiple_ans, '0') AS TEXT),
	CAST(COALESCE(voted_users, '') AS TEXT),
	CAST(COALESCE(file_name, '') AS TEXT),
	CAST(COALESCE(file_path, '') AS TEXT),
	CAST(COALESCE(file_size, '') AS TEXT),
	CAST(COALESCE(file_mode, '') AS TEXT),
	CAST(COALESCE(file_description, '') AS TEXT),
	CAST(COALESCE(filesattached, '') AS TEXT),
	CAST(COALESCE(files_attached_path, '') AS TEXT),
	COALESCE(img_width, 0),
	COALESCE(img_height, 0)
`

func inferSelfNameFromMessages(msgs []Message, fallback string) string {
	if strings.TrimSpace(fallback) != "" {
		return strings.TrimSpace(fallback)
	}
	counts := make(map[string]int)
	for _, m := range msgs {
		if m.IsChatroom || m.IsGroupchat {
			continue
		}
		t := strings.ToUpper(strings.TrimSpace(m.Type))
		if (t == "S" || t == "O" || t == "T") && strings.TrimSpace(m.From) != "" {
			counts[strings.TrimSpace(m.From)] += 2
		}
		if (t == "R" || t == "I" || t == "F") && strings.TrimSpace(m.To) != "" {
			// Single recipient in DM
			if !strings.Contains(m.To, ",") && !strings.Contains(m.To, ";") {
				counts[strings.TrimSpace(m.To)]++
			}
		}
	}
	bestName := ""
	bestScore := 0
	for name, score := range counts {
		if score > bestScore {
			bestScore = score
			bestName = name
		}
	}
	return bestName
}

func resolveMessageIdentity(m *Message, meta *MetadataCache, selfName string) {
	m.From = strings.TrimSpace(m.From)
	m.To = strings.TrimSpace(m.To)

	// 1. Determine outgoing vs incoming accurately
	t := strings.ToUpper(strings.TrimSpace(m.Type))
	switch t {
	case "S", "O", "T", "OUT":
		m.IsOutgoing = true
	case "R", "I", "F", "IN":
		m.IsOutgoing = false
	default:
		if selfName != "" && strings.EqualFold(m.From, selfName) {
			m.IsOutgoing = true
		} else if selfName != "" && strings.EqualFold(m.To, selfName) {
			m.IsOutgoing = false
		}
	}

	// 2. Room / Group chat identity
	if m.IsChatroom || m.IsGroupchat || strings.TrimSpace(m.GroupChatKey) != "" {
		gk := strings.TrimSpace(m.GroupChatKey)
		if meta != nil && gk != "" {
			if r, ok := meta.RoomsByKey[gk]; ok && strings.TrimSpace(r.Name) != "" {
				m.Room = r.Name
			} else if strings.TrimSpace(m.Room) == "" {
				m.Room = gk
			}
			if canon, ok := meta.RoomCanonicalKey[gk]; ok && canon != "" {
				m.ConvoKey = "room:" + canon
				m.ChatKey = canon
			} else {
				m.ConvoKey = "room:" + gk
				m.ChatKey = gk
			}
		} else {
			if m.Room == "" {
				m.Room = gk
			}
			m.ConvoKey = "room:" + gk
			m.ChatKey = gk
		}
		// Official OMLog user_id is the sender's server_user_id. Resolve the
		// actor name (from_name for incoming, self for outgoing type S).
		if meta != nil && m.UserID <= 0 {
			actor := m.From
			if m.IsOutgoing || strings.EqualFold(m.Type, "S") {
				actor = selfName
				if actor == "" {
					actor = m.From
				}
			}
			if actor != "" {
				if c, ok := meta.UsersByName[strings.ToLower(strings.TrimSpace(actor))]; ok && c.ServerUserID > 0 {
					m.UserID = c.ServerUserID
				} else if uid := parseNumericPeerID(actor); uid > 0 {
					m.UserID = uid
				}
			}
		}
		if m.From == "" && meta != nil {
			if c, ok := meta.UsersByServerID[m.UserID]; ok && c.DisplayName != "" {
				m.From = c.DisplayName
			} else if c, ok := meta.UsersByLocalID[m.UserID]; ok && c.DisplayName != "" {
				m.From = c.DisplayName
			}
		}
		if m.From == "" {
			m.From = "System"
		}
		return
	}

	// 3. Direct Message identity — NEVER mix local user_id with server_user_id!
	// Ground truth for DM peer name is the message row's From (when incoming) or To (when outgoing).
	peer := ""
	if !m.IsOutgoing && m.From != "" {
		peer = m.From
	} else if m.IsOutgoing && m.To != "" {
		// If multi-recipient broadcast, keep first or full label
		peer = m.To
	}

	peerUID := parseNumericPeerID(peer)
	peerIsNumeric := peerUID > 0
	var matchedContact *Contact
	if meta != nil {
		// In Outpost Phoenix, user_id is the canonical ServerUserID. Prefer matching
		// by ServerUserID first so renaming a contact merges all historical rows into
		// one conversation instead of splitting old vs new display names.
		if m.UserID > 0 {
			if cSrv, okSrv := meta.UsersByServerID[m.UserID]; okSrv && cSrv.DisplayName != "" {
				copyC := cSrv
				matchedContact = &copyC
			}
		}
		if matchedContact == nil && peerUID > 0 {
			if cSrv, okSrv := meta.UsersByServerID[peerUID]; okSrv {
				copyC := cSrv
				matchedContact = &copyC
			}
		}
		if matchedContact == nil && peer != "" && !peerIsNumeric {
			if c, ok := meta.UsersByName[strings.ToLower(peer)]; ok {
				copyC := c
				matchedContact = &copyC
			}
		}
		if matchedContact == nil && m.UserID > 0 {
			if cLoc, okLoc := meta.UsersByLocalID[m.UserID]; okLoc && (peer == "" || strings.EqualFold(cLoc.DisplayName, peer)) {
				copyC := cLoc
				matchedContact = &copyC
			}
		}
	}

	if matchedContact != nil && matchedContact.DisplayName != "" {
		peer = matchedContact.DisplayName
		if !m.IsOutgoing && (parseNumericPeerID(m.From) > 0 || m.UserID > 0) {
			m.From = matchedContact.DisplayName
		} else if m.IsOutgoing && (parseNumericPeerID(m.To) > 0 || m.UserID > 0) {
			m.To = matchedContact.DisplayName
		}
	}
	if peer == "" {
		if m.UserID > 0 {
			peer = fmt.Sprintf("User #%d", m.UserID)
		} else {
			peer = "System"
		}
	}

	m.PeerName = peer
	if matchedContact != nil {
		m.PeerGroup = matchedContact.GroupName
		m.PeerStatus = matchedContact.Status
		m.ChatKey = matchedContact.UserKey
	}
	if m.From == "" {
		if m.IsOutgoing && selfName != "" {
			m.From = selfName
		} else {
			m.From = peer
		}
	}
	uid := m.UserID
	if matchedContact != nil && matchedContact.ServerUserID > 0 {
		uid = matchedContact.ServerUserID
		m.UserID = uid
	}
	m.ConvoKey = dmConvoKey(uid, peer)
}

func dmConvoKey(uid int64, fallbackPeer string) string {
	if uid > 0 {
		return fmt.Sprintf("dm:uid:%d", uid)
	}
	return "dm:" + strings.ToLower(strings.TrimSpace(fallbackPeer))
}

func parseNumericPeerID(raw string) int64 {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0
	}
	if at := strings.IndexByte(s, '@'); at > 0 {
		s = s[:at]
	}
	if strings.HasPrefix(strings.ToLower(s), "user #") {
		s = strings.TrimSpace(s[6:])
	}
	if s == "" {
		return 0
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
	}
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

func cleanSeenDate(s string) string {
	v := strings.TrimSpace(s)
	if v == "" {
		return ""
	}
	lower := strings.ToLower(v)
	if lower == "null" || lower == "0" ||
		strings.HasPrefix(v, "1900-01-01") ||
		strings.HasPrefix(v, "0001-01-01") ||
		strings.HasPrefix(v, "0000-00-00") ||
		strings.HasPrefix(v, "1970-01-01") {
		return ""
	}
	return v
}

func scanMessagesRaw(rows *sql.Rows, tableName string, starredIDs map[string]bool) ([]Message, error) {
	var out []Message
	for rows.Next() {
		var (
			m                                                                Message
			isChat, isGroup, isAnn, isMail, isEdit, isUnread, isHTML, isFile string
			isVoice, isDel, isSrvDel, isAckReq, isAcked, isMultiAns          string
		)
		err := rows.Scan(
			&m.LogID,
			&m.Date,
			&m.Time,
			&m.UserID,
			&m.Type,
			&m.From,
			&m.To,
			&m.CCName,
			&m.MessageID,
			&m.ReplyMessageID,
			&m.Message,
			&m.Subject,
			&m.Priority,
			&m.GroupChatKey,
			&isChat,
			&isGroup,
			&isAnn,
			&isMail,
			&isEdit,
			&isUnread,
			&isHTML,
			&isFile,
			&isVoice,
			&isDel,
			&isSrvDel,
			&m.SeenDate,
			&m.MessageReadDate,
			&m.ReadUsers,
			&isAckReq,
			&isAcked,
			&m.AcknowledgedUsers,
			&m.ReactedUsers,
			&isMultiAns,
			&m.VotedUsers,
			&m.FileName,
			&m.FilePath,
			&m.FileSize,
			&m.FileMode,
			&m.FileDescription,
			&m.FilesAttached,
			&m.FilesAttachedPath,
			&m.ImgWidth,
			&m.ImgHeight,
		)
		if err != nil {
			return nil, err
		}
		m.Table = tableName
		m.IsChatroom = toBool(isChat)
		m.IsGroupchat = toBool(isGroup)
		m.IsAnnouncement = toBool(isAnn)
		m.IsMail = toBool(isMail)
		m.IsEdit = toBool(isEdit)
		m.IsUnread = toBool(isUnread)
		m.IsHTML = toBool(isHTML)
		m.IsFile = toBool(isFile)
		m.IsVoiceCall = toBool(isVoice)
		m.IsDelivered = toBool(isDel)
		m.IsServerDelivered = toBool(isSrvDel)
		m.SeenDate = cleanSeenDate(m.SeenDate)
		m.MessageReadDate = cleanSeenDate(m.MessageReadDate)
		m.FileMode = strings.TrimSpace(m.FileMode)
		m.IsAcknowledgement = toBool(isAckReq)
		m.IsAcknowledged = toBool(isAcked)
		m.IsMultipleAns = toBool(isMultiAns)
		if starredIDs != nil && m.MessageID != "" && starredIDs[m.MessageID] {
			m.IsStarred = true
		}
		if isMisparsedStarLogMessage(m.MessageID, m.Message) {
			continue
		}
		if m.IsFile && isSyntheticReceivedBin(m.FileName) {
			continue
		}

		out = append(out, m)
	}
	return out, rows.Err()
}

// isSyntheticReceivedBin matches Outpost's legacy unsolicited-bytestream fallback
// filename ("received_" + 6 hex chars + ".bin") without touching real user files.
func isSyntheticReceivedBin(name string) bool {
	s := strings.ToLower(strings.TrimSpace(filepath.Base(name)))
	if len(s) != 19 || !strings.HasPrefix(s, "received_") || !strings.HasSuffix(s, ".bin") {
		return false
	}
	for _, ch := range s[9:15] {
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f')) {
			return false
		}
	}
	return true
}

func reverseMessages(list []Message) {
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
}

func fetchMonthsMessages(profileDir string, meta *MetadataCache, monthCount int) ([]string, []string, []Message, error) {
	logDB := filepath.Join(profileDir, "Log", "OMLog.db3")
	var allTables []string
	var loadedTables []string
	var messages []Message

	err := withDBSnapshot(logDB, "log", func(db *sql.DB) error {
		tables, err := listMonthTablesDesc(db)
		if err != nil {
			return err
		}
		if len(tables) == 0 {
			return fmt.Errorf("no monthly message tables found in OMLog.db3")
		}
		allTables = tables

		starredIDs := loadStarredMsgIDs(db)
		if meta != nil {
			meta.StarredMsgIDs = starredIDs
		}

		if monthCount < 1 {
			monthCount = 2
		}
		if monthCount > len(tables) {
			monthCount = len(tables)
		}

		// Load oldest -> newest among the selected recent months
		selected := make([]string, monthCount)
		copy(selected, tables[:monthCount])
		loadedTables = append([]string{}, selected...)

		for i := len(selected) - 1; i >= 0; i-- {
			tbl := selected[i]
			colsSQL := buildSelectMessageCols(db, tbl)
			query := fmt.Sprintf(`SELECT %s FROM "%s" ORDER BY COALESCE(created_date, '') ASC, COALESCE(created_time, '') ASC, log_id ASC`, colsSQL, tbl)
			rows, qErr := db.Query(query)
			if qErr != nil {
				continue
			}
			chunk, sErr := scanMessagesRaw(rows, tbl, starredIDs)
			rows.Close()
			if sErr != nil {
				continue
			}
			messages = append(messages, chunk...)
		}

		fallbackSelf := ""
		if meta != nil {
			fallbackSelf = meta.SelfName
		}
		selfName := inferSelfNameFromMessages(messages, fallbackSelf)
		if meta != nil && selfName != "" {
			meta.SelfName = selfName
		}
		for i := range messages {
			resolveMessageIdentity(&messages[i], meta, selfName)
		}
		messages = dedupeOMLogFileRows(messages)
		sort.SliceStable(messages, func(i, j int) bool {
			return messageOrderKey(messages[i]) < messageOrderKey(messages[j])
		})
		return nil
	})
	return allTables, loadedTables, messages, err
}

func dedupeOMLogFileRows(msgs []Message) []Message {
	if len(msgs) < 2 {
		return msgs
	}
	out := make([]Message, 0, len(msgs))
	byFileKey := make(map[string]int, 64)
	for _, m := range msgs {
		if m.IsFile && strings.TrimSpace(m.FileName) != "" {
			side := "R"
			if m.IsOutgoing || m.Type == "S" {
				side = "S"
			}
			key := strings.ToLower(m.ConvoKey + "|" + side + "|" + m.Date + "|" + strings.TrimSpace(m.FileName))
			if prevIdx, ok := byFileKey[key]; ok {
				prev := &out[prevIdx]
				if prev.FilePath == "" && m.FilePath != "" {
					prev.FilePath = m.FilePath
				}
				if prev.FileSize == "" && m.FileSize != "" {
					prev.FileSize = m.FileSize
				}
				if prev.FileMode == "" && m.FileMode != "" {
					prev.FileMode = m.FileMode
				}
				if prev.FileDescription == "" && m.FileDescription != "" {
					prev.FileDescription = m.FileDescription
				}
				if m.IsDelivered {
					prev.IsDelivered = true
				}
				if m.IsServerDelivered {
					prev.IsServerDelivered = true
				}
				if prev.SeenDate == "" && m.SeenDate != "" {
					prev.SeenDate = m.SeenDate
				}
				if prev.MessageReadDate == "" && m.MessageReadDate != "" {
					prev.MessageReadDate = m.MessageReadDate
				}
				if prev.ReactedUsers == "" && m.ReactedUsers != "" {
					prev.ReactedUsers = m.ReactedUsers
				}
				if m.IsStarred {
					prev.IsStarred = true
				}
				continue
			}
			byFileKey[key] = len(out)
		}
		out = append(out, m)
	}
	return out
}

func fetchNewMessages(profileDir, currentTable string, lastLogID int64, meta *MetadataCache) (string, []Message, error) {
	logDB := filepath.Join(profileDir, "Log", "OMLog.db3")
	var activeTable string
	var messages []Message

	err := withDBSnapshot(logDB, "log", func(db *sql.DB) error {
		tables, err := listMonthTablesDesc(db)
		if err != nil {
			return err
		}
		if len(tables) == 0 {
			return nil
		}
		activeTable = tables[0]

		cursor := lastLogID
		if activeTable != currentTable {
			cursor = 0
		}

		var starredIDs map[string]bool
		if meta != nil {
			starredIDs = meta.StarredMsgIDs
		}

		colsSQL := buildSelectMessageCols(db, activeTable)
		query := fmt.Sprintf(`SELECT %s FROM "%s" WHERE log_id > ? ORDER BY log_id ASC`, colsSQL, activeTable)
		rows, err := db.Query(query, cursor)
		if err != nil {
			return err
		}
		defer rows.Close()

		list, err := scanMessagesRaw(rows, activeTable, starredIDs)
		if err != nil {
			return err
		}
		selfName := ""
		if meta != nil {
			selfName = meta.SelfName
		}
		for i := range list {
			resolveMessageIdentity(&list[i], meta, selfName)
		}
		messages = list
		return nil
	})
	return activeTable, messages, err
}

func fileFingerprint(profileDir string) string {
	logDB := filepath.Join(profileDir, "Log", "OMLog.db3")
	var b strings.Builder
	for _, suffix := range []string{"", "-wal"} {
		info, err := os.Stat(logDB + suffix)
		if err == nil {
			fmt.Fprintf(&b, "%s:%d:%d|", suffix, info.Size(), info.ModTime().UnixNano())
		}
	}
	return b.String()
}
