//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

type SendRequest struct {
	TargetName string `json:"targetName"`
	TargetKey  string `json:"targetKey"`
	TargetType string `json:"targetType"` // "dm" or "room"
	Message    string `json:"message"`
	ReplyToID  string `json:"replyToId"`
	Mode       string `json:"mode"` // "chat", "buzz", "ack", "status"
	FilePath   string `json:"filePath"`
	StatusText string `json:"statusText"`
	NeedAck    bool   `json:"needAck"`
}

type AckRequest struct {
	ChatKey   string `json:"chatKey"`
	MessageID string `json:"messageId"`
	Table     string `json:"table"`
	IsRoom    bool   `json:"isRoom"`
	Mode      string `json:"mode"`
}

type DeleteRequest struct {
	ChatKey   string `json:"chatKey"`
	MessageID string `json:"messageId"`
	Table     string `json:"table"`
	IsRoom    bool   `json:"isRoom"`
	IsFile    bool   `json:"isFile"`
}

type EditRequest struct {
	ChatKey   string `json:"chatKey"`
	MessageID string `json:"messageId"`
	NewBody   string `json:"newBody"`
	Table     string `json:"table"`
	IsRoom    bool   `json:"isRoom"`
}

type ReactRequest struct {
	ChatKey   string `json:"chatKey"`
	MessageID string `json:"messageId"`
	Emoji     string `json:"emoji"`
	Date      string `json:"date"`
	Table     string `json:"table"`
	IsRoom    bool   `json:"isRoom"`
}

type SendResult struct {
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
	Window string `json:"window"`
	Method string `json:"method"`
}

func openLocalFile(cleanPath string) error {
	if !isSafeExplorerPath(cleanPath) {
		return fmt.Errorf("refusing to open unsafe file path")
	}
	shell32 := syscall.NewLazyDLL("shell32.dll")
	shellExec := shell32.NewProc("ShellExecuteW")
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := syscall.UTF16PtrFromString(cleanPath)
	if err != nil {
		return err
	}
	dir, err := syscall.UTF16PtrFromString(filepath.Dir(cleanPath))
	if err != nil {
		return err
	}
	r, _, _ := shellExec.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		0,
		uintptr(unsafe.Pointer(dir)),
		1, // SW_SHOWNORMAL
	)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW failed with code %d for %s", r, cleanPath)
	}
	return nil
}

func revealLocalFile(cleanPath string) error {
	if !isSafeExplorerPath(cleanPath) {
		return fmt.Errorf("refusing to reveal unsafe file path")
	}
	if _, err := os.Stat(cleanPath); err == nil {
		cmd := exec.Command("explorer.exe")
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine: fmt.Sprintf(`explorer.exe /select,"%s"`, cleanPath),
		}
		return cmd.Start()
	}
	dir := filepath.Dir(cleanPath)
	if isSafeExplorerPath(dir) {
		if _, err := os.Stat(dir); err == nil {
			cmd := exec.Command("explorer.exe")
			cmd.SysProcAttr = &syscall.SysProcAttr{
				CmdLine: fmt.Sprintf(`explorer.exe "%s"`, dir),
			}
			return cmd.Start()
		}
	}
	return fmt.Errorf("file not found on disk: %s", cleanPath)
}
