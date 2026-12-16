//go:build !windows

package main

import "fmt"

type SendRequest struct {
	TargetName string `json:"targetName"`
	TargetKey  string `json:"targetKey"`
	TargetType string `json:"targetType"`
	Message    string `json:"message"`
	ReplyToID  string `json:"replyToId"`
	Mode       string `json:"mode"`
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
	return fmt.Errorf("opening local files is only supported on Windows")
}

func revealLocalFile(cleanPath string) error {
	return fmt.Errorf("revealing local files is only supported on Windows")
}
