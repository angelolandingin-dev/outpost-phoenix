//go:build windows

package main

import (
	"encoding/base64"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	dpapiPrefix             = "dpapi:"
	cryptProtectUIForbidden = 0x1
)

// protectSecret encrypts a saved credential with the current Windows user's
// DPAPI key so config.json never stores the password in plaintext.
func protectSecret(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	data := []byte(plain)
	var in windows.DataBlob
	in.Size = uint32(len(data))
	in.Data = &data[0]
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, cryptProtectUIForbidden, &out); err != nil {
		return "", fmt.Errorf("DPAPI protect failed: %w", err)
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
	if out.Data == nil || out.Size == 0 {
		return "", fmt.Errorf("DPAPI protect returned empty blob")
	}
	blob := unsafe.Slice(out.Data, int(out.Size))
	return dpapiPrefix + base64.StdEncoding.EncodeToString(blob), nil
}

func unprotectSecret(stored string) (string, error) {
	if stored == "" {
		return "", nil
	}
	if !strings.HasPrefix(stored, dpapiPrefix) {
		// Older configs stored plaintext; accept once and re-encrypt on next save.
		return stored, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, dpapiPrefix))
	if err != nil {
		return "", fmt.Errorf("invalid DPAPI blob: %w", err)
	}
	if len(raw) == 0 {
		return "", nil
	}
	var in windows.DataBlob
	in.Size = uint32(len(raw))
	in.Data = &raw[0]
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, cryptProtectUIForbidden, &out); err != nil {
		return "", fmt.Errorf("DPAPI unprotect failed: %w", err)
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
	if out.Data == nil || out.Size == 0 {
		return "", nil
	}
	return string(unsafe.Slice(out.Data, int(out.Size))), nil
}
