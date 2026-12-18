package main

import (
	"archive/zip"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Room profile photos mirror Output Messenger's RoomProfileHelper:
// local copies live in <profile>\Chatroom (main), Chatroom\Big (original)
// and Chatroom\Small (38px), named by the server photo key. The client
// database om_chatroom.photo_key holds the current key per room.

func loadRoomAvatarDataURL(profileDir, photoKey string) string {
	key := strings.TrimSpace(photoKey)
	if !isSafePhotoKey(key) || strings.TrimSpace(profileDir) == "" {
		return ""
	}
	base := filepath.Join(profileDir, "Chatroom")
	for _, p := range profilePhotoCandidates(base, key) {
		if !isWithinDir(base, p) {
			continue
		}
		info, err := os.Stat(p)
		if err != nil || info.IsDir() || info.Size() == 0 || info.Size() > 512*1024 {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil || len(data) == 0 {
			continue
		}
		return "data:" + detectImageMIME(data) + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
	return ""
}

func roomPhotoFileExists(profileDir, photoKey string) bool {
	return loadRoomAvatarDataURL(profileDir, photoKey) != ""
}

func writeRoomProfilePhoto(profileDir, fileName string, data []byte) {
	fileName = strings.TrimSpace(fileName)
	if strings.TrimSpace(profileDir) == "" || !isSafePhotoKey(fileName) || len(data) == 0 {
		return
	}
	for _, sub := range []string{"Chatroom", filepath.Join("Chatroom", "Big"), filepath.Join("Chatroom", "Small")} {
		dir := filepath.Join(profileDir, sub)
		target := filepath.Join(dir, fileName)
		if !isWithinDir(dir, target) {
			continue
		}
		_ = os.MkdirAll(dir, 0o755)
		_ = os.WriteFile(target, data, 0o644)
	}
}

func deleteRoomPhotoFiles(profileDir, photoKey string) {
	key := strings.TrimSpace(photoKey)
	if !isSafePhotoKey(key) || strings.TrimSpace(profileDir) == "" {
		return
	}
	for _, sub := range []string{"Chatroom", filepath.Join("Chatroom", "Big"), filepath.Join("Chatroom", "Small")} {
		dir := filepath.Join(profileDir, sub)
		target := filepath.Join(dir, key)
		if !isWithinDir(dir, target) {
			continue
		}
		_ = os.Remove(target)
	}
}

// normalizeRoomUpdatedDate converts the date shapes used by cmd44
// (updatedISO, often RFC3339) and muc#owner dt attrs (UTC "YYYY-MM-DD HH:MM:SS")
// to one comparable UTC string so the same instant never triggers a config refetch.
func normalizeRoomUpdatedDate(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			return t.UTC().Format("2006-01-02T15:04:05")
		}
	}
	return s
}

func sameRoomUpdatedDate(a, b string) bool {
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return false
	}
	return normalizeRoomUpdatedDate(a) == normalizeRoomUpdatedDate(b)
}

// handleRoomListSync processes the cmd='44' reply (ChatRoom.RequestChatRoomLog):
// entries are "roomKey|updatedDate|photoKey|lastMsgDate". This is how official
// learns server photo keys the local DB does not have yet.
func (a *App) handleRoomListSync(body string, rsid int64) {
	type pending struct{ roomBare, serverKey string }
	var updates []pending
	a.mu.Lock()
	profDir := a.profileDir
	if a.meta == nil {
		a.mu.Unlock()
		return
	}
	var entries []string
	if trimmed := strings.TrimSpace(body); trimmed != "" {
		entries = strings.Split(trimmed, ",")
	}
	var addedRooms []Chatroom
	serverKeys := make(map[string]bool)
	for _, e := range entries {
		k := strings.TrimSpace(e)
		if idx := strings.Index(k, "|"); idx >= 0 {
			k = k[:idx]
		}
		if kb := strings.ToLower(bareJID(strings.TrimSpace(k))); kb != "" {
			serverKeys[kb] = true
		}
	}
	var configFetches []string
	var deletedRooms []Chatroom
	for _, e := range entries {
		f := strings.Split(strings.TrimSpace(e), "|")
		if len(f) < 3 {
			continue
		}
		roomKey := strings.TrimSpace(f[0])
		updatedDate := strings.TrimSpace(f[1])
		serverKey := strings.TrimSpace(f[2])
		if serverKey != "" && !isSafePhotoKey(serverKey) {
			serverKey = ""
		}
		if roomKey == "" {
			continue
		}
		found := false
		for i := range a.meta.Chatrooms {
			rc := &a.meta.Chatrooms[i]
			if !strings.EqualFold(bareJID(rc.Key), bareJID(roomKey)) && !strings.EqualFold(bareJID(rc.NewKey), bareJID(roomKey)) {
				continue
			}
			found = true
			if serverKey == "" {
				if rc.PhotoKey != "" {
					rc.PhotoKey = ""
					rc.AvatarURL = ""
					updates = append(updates, pending{roomBare: roomKey})
				}
			} else if !strings.EqualFold(rc.PhotoKey, serverKey) || !roomPhotoFileExists(profDir, serverKey) {
				rc.PhotoKey = serverKey
				rc.AvatarURL = loadRoomAvatarDataURL(profDir, serverKey)
				updates = append(updates, pending{roomBare: roomKey, serverKey: serverKey})
			}
			if !sameRoomUpdatedDate(updatedDate, rc.UpdatedDate) {
				configFetches = append(configFetches, roomKey)
			}
			break
		}
		if found {
			continue
		}
		// Room the server knows but OM.db3 does not (e.g. an empty group
		// created in the official client, which writes no message rows):
		// register it locally so it shows up in Messages, and persist it
		// below. cmd44 carries no name/members, so the title stays the
		// room key's local part until an invite/message names it properly.
		name := jidLocalPart(roomKey)
		if name == "" {
			name = roomKey
		}
		nr := Chatroom{
			Key:        roomKey,
			NewKey:     roomKey,
			Name:       name,
			PhotoKey:   serverKey,
			AllowLeave: true,
			IsActive:   true,
			Members:    []ChatroomMember{},
		}
		if serverKey != "" {
			nr.AvatarURL = loadRoomAvatarDataURL(profDir, serverKey)
			updates = append(updates, pending{roomBare: roomKey, serverKey: serverKey})
		}
		a.meta.Chatrooms = append(a.meta.Chatrooms, nr)
		a.meta.RoomsByKey[roomKey] = nr
		a.meta.RoomCanonicalKey[roomKey] = roomKey
		addedRooms = append(addedRooms, nr)
		configFetches = append(configFetches, roomKey)
	}
	kept := a.meta.Chatrooms[:0]
	for _, rc := range a.meta.Chatrooms {
		inScope := (rsid == 0 && !rc.IsRemoteServer) || (rsid > 0 && rc.RemoteServerID == rsid)
		canon := strings.ToLower(bareJID(rc.Key))
		if canon == "" {
			canon = strings.ToLower(bareJID(rc.NewKey))
		}
		if inScope && (canon == "" || !serverKeys[canon]) {
			deletedRooms = append(deletedRooms, rc)
			continue
		}
		kept = append(kept, rc)
	}
	if len(deletedRooms) > 0 {
		a.meta.Chatrooms = kept
		a.meta.RoomsByKey = make(map[string]Chatroom)
		a.meta.RoomCanonicalKey = make(map[string]string)
		for _, rc := range kept {
			if rc.Key != "" {
				a.meta.RoomsByKey[rc.Key] = rc
				a.meta.RoomCanonicalKey[rc.Key] = rc.Key
			}
			if rc.NewKey != "" {
				a.meta.RoomsByKey[rc.NewKey] = rc
				a.meta.RoomCanonicalKey[rc.NewKey] = rc.Key
			}
		}
	}
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	if len(updates) > 0 || len(addedRooms) > 0 || len(deletedRooms) > 0 {
		roomsCopy = append([]Chatroom(nil), a.meta.Chatrooms...)
		contactsCopy = append([]Contact(nil), a.meta.Contacts...)
	}
	client := a.xmpp
	a.mu.Unlock()

	logFileRxLine("ROOMLIST sync entries=%d updates=%d added=%d deleted=%d fetches=%d rsid=%d", len(entries), len(updates), len(addedRooms), len(deletedRooms), len(configFetches), rsid)
	for _, dr := range deletedRooms {
		go deleteOMDBChatRoom(profDir, dr.ChatroomID, dr.Key)
		if dr.PhotoKey != "" {
			deleteRoomPhotoFiles(profDir, dr.PhotoKey)
		}
	}
	if len(updates) == 0 && len(addedRooms) == 0 && len(deletedRooms) == 0 && len(configFetches) == 0 {
		return
	}
	for _, nr := range addedRooms {
		_ = insertOMDBChatRoom(profDir, nr)
	}
	var downloads []RoomPhotoDownload
	for _, up := range updates {
		updateOMDBChatRoomPhotoKey(profDir, up.roomBare, up.serverKey)
		if up.serverKey != "" {
			downloads = append(downloads, RoomPhotoDownload{RoomBare: up.roomBare, RSID: rsid})
		}
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
	if client != nil && len(downloads) > 0 {
		_ = client.RequestDownloadRoomProfiles(downloads)
	}
	if client != nil {
		for _, rk := range configFetches {
			_ = client.RequestRoomConfig(rk, rsid)
		}
	}
}

// handleRoomProfileZip processes a cmd='115' download ZIP. Entries are named
// "<roomKey>@D@<photoKey>" per ChatRoomProfileHelper.MakeZipFile server-side.
func (a *App) handleRoomProfileZip(zipPath string) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return
	}
	defer r.Close()

	a.mu.RLock()
	profDir := a.profileDir
	a.mu.RUnlock()

	type roomPhotoUpdate struct {
		roomKey  string
		photoKey string
		dataURL  string
	}
	var updates []roomPhotoUpdate
	entryCount := 0
	var totalBytes int64
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		entryCount++
		if entryCount > maxAvatarZipEntries {
			break
		}
		if totalBytes >= maxAvatarZipTotalBytes {
			break
		}
		base := filepath.Base(f.Name)
		parts := strings.SplitN(base, "@D@", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			continue
		}
		roomKey := strings.TrimSpace(parts[0])
		photoKey := strings.TrimSpace(parts[1])
		if !isSafePhotoKey(photoKey) {
			continue
		}
		rc, openErr := f.Open()
		if openErr != nil {
			continue
		}
		remain := maxAvatarZipTotalBytes - totalBytes
		entryLimit := int64(2 * 1024 * 1024)
		if remain < entryLimit {
			entryLimit = remain
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, entryLimit+1))
		_ = rc.Close()
		if readErr != nil || len(data) == 0 || int64(len(data)) > entryLimit {
			continue
		}
		totalBytes += int64(len(data))
		writeRoomProfilePhoto(profDir, photoKey, data)
		updateOMDBChatRoomPhotoKey(profDir, roomKey, photoKey)
		updates = append(updates, roomPhotoUpdate{
			roomKey:  roomKey,
			photoKey: photoKey,
			dataURL:  "data:" + detectImageMIME(data) + ";base64," + base64.StdEncoding.EncodeToString(data),
		})
	}
	if len(updates) == 0 {
		return
	}
	logFileRxLine("ROOMPHOTO zip applied=%d", len(updates))

	a.mu.Lock()
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	if a.meta != nil {
		for _, up := range updates {
			for i := range a.meta.Chatrooms {
				rc := &a.meta.Chatrooms[i]
				if strings.EqualFold(bareJID(rc.Key), bareJID(up.roomKey)) || strings.EqualFold(bareJID(rc.NewKey), bareJID(up.roomKey)) {
					rc.PhotoKey = up.photoKey
					rc.AvatarURL = up.dataURL
					if rc.Key != "" {
						a.meta.RoomsByKey[rc.Key] = *rc
					}
					if rc.NewKey != "" {
						a.meta.RoomsByKey[rc.NewKey] = *rc
					}
				}
			}
		}
		contactsCopy = append([]Contact(nil), a.meta.Contacts...)
		roomsCopy = append([]Chatroom(nil), a.meta.Chatrooms...)
	}
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
}

// handleRoomPhotoKey processes a cmd='114' broadcast: the server announces a
// new photo key for a room. Update local state and pull the file if missing.
func (a *App) handleRoomPhotoKey(roomBare, photoKey string, rsid int64) {
	roomBare = strings.TrimSpace(roomBare)
	photoKey = strings.TrimSpace(photoKey)
	if roomBare == "" || !isSafePhotoKey(photoKey) {
		return
	}
	logFileRxLine("ROOMPHOTO cmd114 room=%s key=%s", roomBare, photoKey)

	a.mu.Lock()
	profDir := a.profileDir
	changed := false
	if a.meta != nil {
		for i := range a.meta.Chatrooms {
			rc := &a.meta.Chatrooms[i]
			if strings.EqualFold(bareJID(rc.Key), bareJID(roomBare)) || strings.EqualFold(bareJID(rc.NewKey), bareJID(roomBare)) {
				rc.PhotoKey = photoKey
				rc.AvatarURL = loadRoomAvatarDataURL(profDir, photoKey)
				if rc.Key != "" {
					a.meta.RoomsByKey[rc.Key] = *rc
				}
				if rc.NewKey != "" {
					a.meta.RoomsByKey[rc.NewKey] = *rc
				}
				changed = true
			}
		}
	}
	var roomsCopy []Chatroom
	var contactsCopy []Contact
	if a.meta != nil {
		roomsCopy = append([]Chatroom(nil), a.meta.Chatrooms...)
		contactsCopy = append([]Contact(nil), a.meta.Contacts...)
	}
	client := a.xmpp
	a.mu.Unlock()

	if changed {
		updateOMDBChatRoomPhotoKey(profDir, roomBare, photoKey)
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
				"contacts":  contactsCopy,
				"chatrooms": roomsCopy,
			})
		}
	}
	if client != nil && !roomPhotoFileExists(profDir, photoKey) {
		_ = client.RequestDownloadRoomProfiles([]RoomPhotoDownload{{RoomBare: roomBare, RSID: rsid}})
	}
}

// requestMissingRoomPhotos sends the cmd='115' sync for rooms whose photo key
// is known but whose file is not present locally.
func (a *App) requestMissingRoomPhotos() {
	a.mu.RLock()
	profDir := a.profileDir
	client := a.xmpp
	var reqs []RoomPhotoDownload
	if a.meta != nil {
		for _, rc := range a.meta.Chatrooms {
			if strings.TrimSpace(rc.PhotoKey) == "" {
				continue
			}
			if rc.AvatarURL != "" || roomPhotoFileExists(profDir, rc.PhotoKey) {
				continue
			}
			key := bareJID(rc.Key)
			if key == "" {
				key = bareJID(rc.NewKey)
			}
			if key != "" {
				rsid := int64(0)
				if rc.IsRemoteServer {
					rsid = rc.RemoteServerID
				}
				reqs = append(reqs, RoomPhotoDownload{RoomBare: key, RSID: rsid})
			}
		}
	}
	a.mu.RUnlock()
	if client != nil && len(reqs) > 0 {
		logFileRxLine("ROOMPHOTO sync request=%d", len(reqs))
		_ = client.RequestDownloadRoomProfiles(reqs)
	}
}

type RoomSettingsRequest struct {
	ChatKey     string  `json:"chatKey"`
	Name        string  `json:"name"`
	MemberIDs   []int64 `json:"memberIds"`
	AdminOnly   bool    `json:"adminOnly"`
	AllowLeave  bool    `json:"allowLeave"`
	RemovePhoto bool    `json:"removePhoto"`
	PhotoPath   string  `json:"photoPath"`
}

// UpdateRoomSettings mirrors the official Edit Chat Room save
// (frmCustomGroups.SubmitChatRoomForm + SendProfileAsFile/pkey="").
func (a *App) UpdateRoomSettings(req RoomSettingsRequest) (SendResult, error) {
	a.mu.RLock()
	client := a.xmpp
	profDir := a.profileDir
	selfBare := bareJID(a.auth.MyJID)
	selfName := strings.TrimSpace(a.status.SelfName)
	var roomIdx = -1
	var roomBare string
	roleByID := map[int64]string{}
	nameByID := map[int64]string{}
	keyByID := map[int64]string{}
	var selfRole string
	var selfMember *ChatroomMember
	if a.meta != nil {
		want := strings.ToLower(strings.TrimSpace(req.ChatKey))
		for i := range a.meta.Chatrooms {
			rc := &a.meta.Chatrooms[i]
			if strings.EqualFold(bareJID(rc.Key), want) || strings.EqualFold(bareJID(rc.NewKey), want) || strings.EqualFold(rc.Key, want) || strings.EqualFold(rc.NewKey, want) {
				roomIdx = i
				roomBare = bareJID(rc.Key)
				if roomBare == "" {
					roomBare = bareJID(rc.NewKey)
				}
				for _, m := range rc.Members {
					if m.ServerUserID > 0 {
						roleByID[m.ServerUserID] = strings.ToUpper(strings.TrimSpace(m.Role))
						nameByID[m.ServerUserID] = m.DisplayName
					}
				}
				break
			}
		}
		for _, c := range a.meta.Contacts {
			if c.ServerUserID > 0 {
				keyByID[c.ServerUserID] = bareJID(c.UserKey)
				if nameByID[c.ServerUserID] == "" {
					nameByID[c.ServerUserID] = c.DisplayName
				}
			}
		}
		if roomIdx >= 0 {
			for j := range a.meta.Chatrooms[roomIdx].Members {
				m := &a.meta.Chatrooms[roomIdx].Members[j]
				isSelf := (selfBare != "" && keyByID[m.ServerUserID] != "" && strings.EqualFold(keyByID[m.ServerUserID], selfBare)) ||
					(selfName != "" && strings.EqualFold(strings.TrimSpace(m.DisplayName), selfName))
				if isSelf {
					selfRole = strings.ToUpper(strings.TrimSpace(m.Role))
					mc := *m
					selfMember = &mc
					break
				}
			}
		}
	}
	a.mu.RUnlock()
	if client == nil {
		return SendResult{OK: false, Detail: "Not signed in"}, fmt.Errorf("not signed in")
	}
	if roomIdx < 0 || roomBare == "" {
		return SendResult{OK: false, Detail: "Unknown room"}, fmt.Errorf("unknown room")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return SendResult{OK: false, Detail: "Missing group name"}, fmt.Errorf("missing group name")
	}

	// Photo first, mirroring official Save order.
	if strings.TrimSpace(req.PhotoPath) != "" {
		if res, err := a.UploadRoomPhoto(RoomPhotoUploadRequest{ChatKey: roomBare, FilePath: strings.TrimSpace(req.PhotoPath)}); err != nil {
			return res, err
		}
	}

	selected := map[int64]bool{}
	for _, id := range req.MemberIDs {
		if id > 0 {
			selected[id] = true
		}
	}
	var owners, admins, members []string
	ownerKey := ""
	for id, role := range roleByID {
		if role == "O" && keyByID[id] != "" {
			ownerKey = keyByID[id]
			break
		}
	}
	if ownerKey == "" {
		ownerKey = selfBare
	}
	if ownerKey != "" {
		owners = append(owners, ownerKey)
	}
	for id := range selected {
		jid := keyByID[id]
		if jid == "" || (selfBare != "" && strings.EqualFold(jid, selfBare)) {
			continue
		}
		switch roleByID[id] {
		case "A":
			admins = append(admins, jid)
		default:
			members = append(members, jid)
		}
	}
	// Official re-adds self when self is admin/member (owner is already in owners).
	if selfBare != "" && !strings.EqualFold(ownerKey, selfBare) {
		switch selfRole {
		case "A":
			admins = append(admins, selfBare)
		case "M":
			members = append(members, selfBare)
		}
	}
	if err := client.SubmitRoomSettingsForm(roomBare, name, owners, admins, members, req.AdminOnly, req.AllowLeave, req.RemovePhoto, true); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}

	a.mu.Lock()
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	var persistedMembers []ChatroomMember
	updatedRoom := false
	if a.meta != nil {
		// Re-find by roomBare under lock because Chatrooms slice may have mutated
		// while UploadRoomPhoto / SubmitRoomSettingsForm blocked on network I/O.
		var rc *Chatroom
		for i := range a.meta.Chatrooms {
			cand := &a.meta.Chatrooms[i]
			if strings.EqualFold(bareJID(cand.Key), roomBare) || strings.EqualFold(bareJID(cand.NewKey), roomBare) {
				rc = cand
				break
			}
		}
		if rc != nil {
			updatedRoom = true
			rc.Name = name
			rc.AdminOnly = req.AdminOnly
			rc.AllowLeave = req.AllowLeave
			if req.RemovePhoto {
				rc.PhotoKey = ""
				rc.AvatarURL = ""
			}
			// Rebuild member list from the selected set, preserving roles.
			rebuilt := []ChatroomMember{}
			if selfMember != nil {
				rebuilt = append(rebuilt, *selfMember)
			}
			for id := range selected {
				jid := keyByID[id]
				if selfBare != "" && strings.EqualFold(jid, selfBare) {
					continue
				}
				role := roleByID[id]
				if role == "" || role == "O" {
					role = "M"
				}
				rebuilt = append(rebuilt, ChatroomMember{ServerUserID: id, DisplayName: nameByID[id], Role: role, IsActive: true})
			}
			// Keep an owner entry even when the owner is not in the selection payload.
			hasOwner := false
			for _, m := range rebuilt {
				if strings.EqualFold(strings.TrimSpace(m.Role), "O") {
					hasOwner = true
					break
				}
			}
			if !hasOwner {
				for id, role := range roleByID {
					if role == "O" {
						rebuilt = append([]ChatroomMember{{ServerUserID: id, DisplayName: nameByID[id], Role: "O", IsActive: true}}, rebuilt...)
						break
					}
				}
			}
			rc.Members = rebuilt
			persistedMembers = append([]ChatroomMember(nil), rebuilt...)
			if rc.Key != "" {
				a.meta.RoomsByKey[rc.Key] = *rc
			}
			if rc.NewKey != "" {
				a.meta.RoomsByKey[rc.NewKey] = *rc
			}
			contactsCopy = append([]Contact(nil), a.meta.Contacts...)
			roomsCopy = append([]Chatroom(nil), a.meta.Chatrooms...)
		}
	}
	a.mu.Unlock()
	if updatedRoom {
		updateOMDBChatRoomName(profDir, roomBare, name)
		replaceOMDBChatRoomMembers(profDir, roomBare, persistedMembers)
		updateOMDBChatRoomAdminOnly(profDir, roomBare, req.AdminOnly)
		updateOMDBChatRoomLeaveRoom(profDir, roomBare, req.AllowLeave)
		if req.RemovePhoto {
			updateOMDBChatRoomPhotoKey(profDir, roomBare, "")
		}
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
				"contacts":  contactsCopy,
				"chatrooms": roomsCopy,
			})
		}
	}
	return SendResult{OK: true}, nil
}

type RoomPhotoUploadRequest struct {
	ChatKey  string `json:"chatKey"`
	FilePath string `json:"filePath"`
}

// UploadRoomPhoto changes a room's display photo (RoomProfileHelper.SendProfileAsFile).
func (a *App) UploadRoomPhoto(req RoomPhotoUploadRequest) (SendResult, error) {
	a.mu.RLock()
	client := a.xmpp
	profDir := a.profileDir
	myIDPart := jidLocalPart(bareJID(a.auth.MyJID))
	roomBare := ""
	if a.meta != nil {
		want := strings.ToLower(strings.TrimSpace(req.ChatKey))
		for _, rc := range a.meta.Chatrooms {
			if strings.EqualFold(bareJID(rc.Key), want) || strings.EqualFold(bareJID(rc.NewKey), want) || strings.EqualFold(rc.Key, want) || strings.EqualFold(rc.NewKey, want) {
				roomBare = bareJID(rc.Key)
				if roomBare == "" {
					roomBare = bareJID(rc.NewKey)
				}
				break
			}
		}
	}
	a.mu.RUnlock()
	if client == nil {
		return SendResult{OK: false, Detail: "Not signed in"}, fmt.Errorf("not signed in")
	}
	if roomBare == "" {
		return SendResult{OK: false, Detail: "Unknown room"}, fmt.Errorf("unknown room")
	}
	photoPath := filepath.Clean(strings.TrimSpace(req.FilePath))
	if !a.isAllowedLocalPath(photoPath) {
		return SendResult{OK: false, Detail: "Room photo path not allowed"}, fmt.Errorf("room photo path not allowed")
	}
	photoJPEG, err := encodeProfileJPEG(photoPath)
	if err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	// Official key pattern: C{UserId}{MMddhhmmss}.jpg; the server stores the
	// file under the sent filename and broadcasts it as the new key.
	if myIDPart == "" {
		myIDPart = generateHexID(6)
	}
	photoKey := fmt.Sprintf("C%s%s.jpg", myIDPart, time.Now().Format("0102150405"))
	tmpDir := filepath.Join(os.TempDir(), "outpost-phoenix")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	tmpPhoto := filepath.Join(tmpDir, photoKey)
	if err := os.WriteFile(tmpPhoto, photoJPEG, 0o600); err != nil {
		return SendResult{OK: false, Detail: err.Error()}, err
	}
	uploadErr := client.UploadRoomProfilePhoto(roomBare, tmpPhoto)
	_ = os.Remove(tmpPhoto)
	if uploadErr != nil {
		return SendResult{OK: false, Detail: uploadErr.Error()}, uploadErr
	}
	writeRoomProfilePhoto(profDir, photoKey, photoJPEG)
	updateOMDBChatRoomPhotoKey(profDir, roomBare, photoKey)
	dataURL := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(photoJPEG)

	a.mu.Lock()
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	if a.meta != nil {
		for i := range a.meta.Chatrooms {
			rc := &a.meta.Chatrooms[i]
			if strings.EqualFold(bareJID(rc.Key), bareJID(roomBare)) || strings.EqualFold(bareJID(rc.NewKey), bareJID(roomBare)) {
				rc.PhotoKey = photoKey
				rc.AvatarURL = dataURL
			}
		}
		contactsCopy = append([]Contact(nil), a.meta.Contacts...)
		roomsCopy = append([]Chatroom(nil), a.meta.Chatrooms...)
	}
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
	return SendResult{OK: true, Detail: "Room photo updated", Method: "xmpp"}, nil
}
