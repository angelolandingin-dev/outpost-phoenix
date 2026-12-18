package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	maxAvatarZipEntries     = 500
	maxAvatarZipTotalBytes  = 64 * 1024 * 1024
	maxImageDecodeDimension = 8192
	maxImageDecodePixels    = 40_000_000
)

func (a *App) handleProfileZip(zipPath string) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return
	}
	defer r.Close()

	a.mu.RLock()
	profDir := a.profileDir
	existingKeys := make(map[int64]string)
	if a.meta != nil {
		for k, v := range a.meta.PhotoKeysByServerID {
			existingKeys[k] = v
		}
	}
	a.mu.RUnlock()

	updated := make(map[int64]string)
	updatedKeys := make(map[int64]string)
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
		stem := strings.TrimSuffix(base, filepath.Ext(base))
		parts := strings.SplitN(stem, "_", 2)
		if len(parts) == 0 {
			continue
		}
		uid, parseErr := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		if parseErr != nil || uid <= 0 {
			continue
		}
		rc, openErr := f.Open()
		if openErr != nil {
			continue
		}
		remain := maxAvatarZipTotalBytes - totalBytes
		entryLimit := int64(512 * 1024)
		if remain < entryLimit {
			entryLimit = remain
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, entryLimit+1))
		_ = rc.Close()
		if readErr != nil || len(data) == 0 || int64(len(data)) > entryLimit {
			continue
		}
		totalBytes += int64(len(data))
		photoKey := ""
		if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
			photoKey = strings.TrimSpace(parts[1])
		} else if k := existingKeys[uid]; k != "" {
			photoKey = k
		} else {
			photoKey = fmt.Sprintf("U%d", uid)
		}
		if !isSafePhotoKey(photoKey) {
			continue
		}
		writeOMProfilePhoto(profDir, uid, photoKey, data)
		mime := detectImageMIME(data)
		updated[uid] = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
		updatedKeys[uid] = photoKey
	}
	if len(updated) == 0 {
		return
	}

	a.mu.Lock()
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	if a.meta != nil {
		for uid, key := range updatedKeys {
			a.meta.PhotoKeysByServerID[uid] = key
		}
		for i := range a.meta.Contacts {
			c := &a.meta.Contacts[i]
			if dataURL, ok := updated[c.ServerUserID]; ok {
				c.AvatarURL = dataURL
				if key := updatedKeys[c.ServerUserID]; key != "" {
					c.PhotoKey = key
				}
				a.meta.UsersByServerID[c.ServerUserID] = *c
				if c.DisplayName != "" {
					a.meta.UsersByName[strings.ToLower(strings.TrimSpace(c.DisplayName))] = *c
				}
			}
		}
		contactsCopy = append([]Contact(nil), a.meta.Contacts...)
		roomsCopy = append([]Chatroom(nil), a.meta.Chatrooms...)
	}
	a.mu.Unlock()

	if a.ctx != nil && len(contactsCopy) > 0 {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
}

type ProfileData struct {
	DisplayName     string `json:"displayName"`
	GroupName       string `json:"groupName"`
	Title           string `json:"title"`
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	PersonalMessage string `json:"personalMessage"`
	Status          string `json:"status"`
	AvatarURL       string `json:"avatarUrl"`
	IsSelf          bool   `json:"isSelf"`
}

type ProfileUpdateRequest struct {
	Title       string `json:"title"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	PhotoPath   string `json:"photoPath"`
	RemovePhoto bool   `json:"removePhoto"`
}

// encodeProfileJPEG loads a PNG/JPEG image, center-crops it to a square,
// scales it down to 256x256 (nearest/bilinear), and encodes as JPEG for Output Messenger vCard/profile upload.
func encodeProfileJPEG(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, fmt.Errorf("unsupported image format (use PNG or JPG): %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxImageDecodeDimension || cfg.Height > maxImageDecodeDimension ||
		int64(cfg.Width)*int64(cfg.Height) > maxImageDecodePixels {
		return nil, fmt.Errorf("image dimensions too large (%dx%d)", cfg.Width, cfg.Height)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	src, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("unsupported image format (use PNG or JPG): %w", err)
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid image dimensions")
	}

	side := w
	if h < side {
		side = h
	}
	offX := b.Min.X + (w-side)/2
	offY := b.Min.Y + (h-side)/2

	const dstSize = 256
	outSize := side
	if outSize > dstSize {
		outSize = dstSize
	}
	dst := image.NewRGBA(image.Rect(0, 0, outSize, outSize))
	for y := 0; y < outSize; y++ {
		sy := offY + (y*side)/outSize
		for x := 0; x < outSize; x++ {
			sx := offX + (x*side)/outSize
			dst.Set(x, y, src.At(sx, sy))
		}
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 86}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// PreviewImageDataURL returns a downscaled JPEG data URL for an image file,
// used to preview a picked photo before it is uploaded.
func (a *App) PreviewImageDataURL(path string) (string, error) {
	clean := filepath.Clean(strings.TrimSpace(path))
	if !a.isAllowedLocalPath(clean) {
		return "", fmt.Errorf("image path not allowed")
	}
	data, err := encodeProfileJPEG(clean)
	if err != nil {
		return "", err
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(data), nil
}

func (a *App) PickProfilePhoto() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("window not ready")
	}
	picked, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Choose Profile Picture",
		Filters: []runtime.FileFilter{
			{DisplayName: "Images (*.png;*.jpg;*.jpeg)", Pattern: "*.png;*.jpg;*.jpeg"},
		},
	})
	if err == nil && strings.TrimSpace(picked) != "" {
		a.allowLocalPath(picked)
	}
	return picked, err
}

func (a *App) GetUserProfile(chatKey, displayName string) ProfileData {
	chatKey = strings.TrimSpace(chatKey)
	displayName = strings.TrimSpace(displayName)

	a.mu.RLock()
	client := a.xmpp
	myBare := bareJID(a.auth.MyJID)
	selfName := a.status.SelfName
	if selfName == "" {
		selfName = a.auth.DisplayName
	}
	targetJID := bareJID(chatKey)
	if targetJID == "" && displayName == "" {
		targetJID = myBare
		displayName = selfName
	}
	out := ProfileData{DisplayName: displayName}
	if a.meta != nil {
		for _, c := range a.meta.Contacts {
			cBare := bareJID(c.UserKey)
			if (targetJID != "" && strings.EqualFold(cBare, targetJID)) ||
				(displayName != "" && strings.EqualFold(strings.TrimSpace(c.DisplayName), displayName)) {
				if targetJID == "" && cBare != "" {
					targetJID = cBare
				}
				if out.DisplayName == "" {
					out.DisplayName = c.DisplayName
				}
				out.GroupName = c.GroupName
				out.Title = c.Title
				out.Email = c.Email
				out.Phone = c.Phone
				out.PersonalMessage = c.PersonalMessage
				out.Status = c.Status
				out.AvatarURL = c.AvatarURL
				break
			}
		}
	}
	out.IsSelf = (myBare != "" && strings.EqualFold(targetJID, myBare)) ||
		(selfName != "" && strings.EqualFold(out.DisplayName, selfName))
	if out.IsSelf {
		if out.PersonalMessage == "" {
			out.PersonalMessage = a.status.PersonalMessage
		}
		if out.Status == "" {
			out.Status = a.status.MyStatus
		}
	}
	a.mu.RUnlock()

	if client != nil && targetJID != "" {
		if vc, err := client.FetchVCard(targetJID); err == nil {
			if vc.Title != "" {
				out.Title = vc.Title
			}
			if vc.Email != "" {
				out.Email = vc.Email
			}
			if vc.Phone != "" {
				out.Phone = vc.Phone
			}
			if vc.GroupName != "" && out.GroupName == "" {
				out.GroupName = vc.GroupName
			}
			if vc.PhotoDataURL != "" {
				out.AvatarURL = vc.PhotoDataURL
			}
			// Cache fetched vCard fields back into a.meta.Contacts
			var refreshUID int64
			a.mu.Lock()
			if a.meta != nil {
				for i := range a.meta.Contacts {
					c := &a.meta.Contacts[i]
					if strings.EqualFold(bareJID(c.UserKey), targetJID) ||
						(out.DisplayName != "" && strings.EqualFold(strings.TrimSpace(c.DisplayName), out.DisplayName)) {
						if out.Title != "" {
							c.Title = out.Title
						}
						if out.Email != "" {
							c.Email = out.Email
						}
						if out.Phone != "" {
							c.Phone = out.Phone
						}
						if out.AvatarURL != "" {
							c.AvatarURL = out.AvatarURL
						}
						if c.ServerUserID > 0 {
							if vc.PhotoKey != "" && a.meta.PhotoKeysByServerID[c.ServerUserID] != vc.PhotoKey {
								a.meta.PhotoKeysByServerID[c.ServerUserID] = vc.PhotoKey
								refreshUID = c.ServerUserID
							} else if c.AvatarURL == "" {
								refreshUID = c.ServerUserID
							}
							a.meta.UsersByServerID[c.ServerUserID] = *c
						}
						if c.DisplayName != "" {
							a.meta.UsersByName[strings.ToLower(strings.TrimSpace(c.DisplayName))] = *c
						}
					}
				}
			}
			a.mu.Unlock()
			if refreshUID > 0 {
				go func(uid int64) {
					_ = client.RequestDownloadProfiles([]int64{uid})
				}(refreshUID)
			}
		}
	}
	return out
}

func (a *App) GetMyProfile() ProfileData {
	a.mu.RLock()
	myBare := bareJID(a.auth.MyJID)
	selfName := a.status.SelfName
	if selfName == "" {
		selfName = a.auth.DisplayName
	}
	a.mu.RUnlock()
	return a.GetUserProfile(myBare, selfName)
}

func (a *App) SaveMyProfile(req ProfileUpdateRequest) (SendResult, error) {
	a.mu.RLock()
	client := a.xmpp
	a.mu.RUnlock()
	if client == nil {
		return SendResult{OK: false, Detail: "Not signed in"}, fmt.Errorf("not signed in")
	}

	title := strings.TrimSpace(req.Title)
	email := strings.TrimSpace(req.Email)
	phone := strings.TrimSpace(req.Phone)

	var photoJPEG []byte
	var avatarDataURL string
	if !req.RemovePhoto && strings.TrimSpace(req.PhotoPath) != "" {
		photoPath := filepath.Clean(strings.TrimSpace(req.PhotoPath))
		if !a.isAllowedLocalPath(photoPath) {
			return SendResult{OK: false, Detail: "Profile photo path not allowed"}, fmt.Errorf("profile photo path not allowed")
		}
		var err error
		photoJPEG, err = encodeProfileJPEG(photoPath)
		if err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		avatarDataURL = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(photoJPEG)
	}

	// Resolve our numeric server user ID, profileDir, current status, and old photoKey
	a.mu.RLock()
	myBare := bareJID(a.auth.MyJID)
	selfLower := strings.ToLower(strings.TrimSpace(a.status.SelfName))
	profDir := a.profileDir
	myStatus := a.status.MyStatus
	myPersonalMsg := a.status.PersonalMessage
	var myServerID int64
	var oldPhotoKey string
	if a.meta != nil {
		for _, c := range a.meta.Contacts {
			if (myBare != "" && strings.EqualFold(bareJID(c.UserKey), myBare)) ||
				(selfLower != "" && strings.EqualFold(strings.TrimSpace(c.DisplayName), selfLower)) {
				if c.ServerUserID > 0 {
					myServerID = c.ServerUserID
					oldPhotoKey = a.meta.PhotoKeysByServerID[c.ServerUserID]
					break
				}
			}
		}
	}
	a.mu.RUnlock()
	if myServerID == 0 {
		myServerID, _ = strconv.ParseInt(jidLocalPart(bareJID(client.myJID)), 10, 64)
	}

	newPhotoKey := ""
	if len(photoJPEG) > 0 {
		// Output Messenger >1.8.1 uploads profile photos via SI file transfer (uploadprofile='1' silent='true')
		// named U<UserID><MMddhhmmss>.jpg and omits <PHOTO> from the <vCard> set stanza.
		uidPart := jidLocalPart(bareJID(client.myJID))
		if myServerID > 0 {
			uidPart = strconv.FormatInt(myServerID, 10)
		}
		newPhotoKey = fmt.Sprintf("U%s%s", uidPart, time.Now().Format("0102150405"))
		photoFileName := newPhotoKey + ".jpg"
		tmpDir := filepath.Join(os.TempDir(), "outpost-phoenix")
		if err := os.MkdirAll(tmpDir, 0o755); err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		tmpPhoto := filepath.Join(tmpDir, photoFileName)
		if err := os.WriteFile(tmpPhoto, photoJPEG, 0o600); err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		uploadErr := client.UploadProfilePhoto(tmpPhoto)
		_ = os.Remove(tmpPhoto)
		if uploadErr != nil {
			// Fallback for <=1.8.1 servers that expect <PHOTO> inside <vCard>
			if vcErr := client.UpdateMyVCard(title, email, phone, photoJPEG, false); vcErr != nil {
				return SendResult{OK: false, Detail: uploadErr.Error()}, uploadErr
			}
		} else {
			if err := client.UpdateMyVCard(title, email, phone, nil, false); err != nil {
				return SendResult{OK: false, Detail: err.Error()}, err
			}
		}
		writeOMProfilePhoto(profDir, myServerID, newPhotoKey, photoJPEG)
		presType, show := presenceArgsForStatus(myStatus)
		_ = client.BroadcastPhotoKey(presType, show, myPersonalMsg, newPhotoKey)
	} else {
		if err := client.UpdateMyVCard(title, email, phone, nil, req.RemovePhoto); err != nil {
			return SendResult{OK: false, Detail: err.Error()}, err
		}
		if req.RemovePhoto {
			removeOMProfilePhoto(profDir, myServerID, oldPhotoKey)
			presType, show := presenceArgsForStatus(myStatus)
			_ = client.BroadcastPhotoKey(presType, show, myPersonalMsg, "")
		}
	}

	a.mu.Lock()
	var contactsCopy []Contact
	var roomsCopy []Chatroom
	if a.meta != nil {
		if myServerID > 0 {
			if req.RemovePhoto {
				delete(a.meta.PhotoKeysByServerID, myServerID)
			} else if newPhotoKey != "" {
				a.meta.PhotoKeysByServerID[myServerID] = newPhotoKey
			}
		}
		for i := range a.meta.Contacts {
			c := &a.meta.Contacts[i]
			if (myServerID > 0 && c.ServerUserID == myServerID) ||
				(myBare != "" && strings.EqualFold(bareJID(c.UserKey), myBare)) ||
				(selfLower != "" && strings.EqualFold(strings.TrimSpace(c.DisplayName), selfLower)) {
				c.Title = title
				c.Email = email
				c.Phone = phone
				if req.RemovePhoto {
					c.AvatarURL = ""
					c.PhotoKey = ""
				} else if avatarDataURL != "" {
					c.AvatarURL = avatarDataURL
					if newPhotoKey != "" {
						c.PhotoKey = newPhotoKey
					}
				}
				if c.ServerUserID > 0 {
					a.meta.UsersByServerID[c.ServerUserID] = *c
				}
				if c.DisplayName != "" {
					a.meta.UsersByName[strings.ToLower(strings.TrimSpace(c.DisplayName))] = *c
				}
			}
		}
		contactsCopy = append([]Contact(nil), a.meta.Contacts...)
		roomsCopy = append([]Chatroom(nil), a.meta.Chatrooms...)
	}
	a.mu.Unlock()

	if a.ctx != nil && len(contactsCopy) > 0 {
		runtime.EventsEmit(a.ctx, "om:directory", map[string]any{
			"contacts":  contactsCopy,
			"chatrooms": roomsCopy,
		})
	}
	return SendResult{OK: true, Detail: "Profile updated", Method: "xmpp"}, nil
}
