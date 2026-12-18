package main

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConfigPasswordUsesDPAPI(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("AppData", appData)
	if !strings.HasPrefix(strings.ToLower(configFilePath()), strings.ToLower(appData)) {
		t.Skip("could not redirect config directory")
	}

	cfg := defaultConfig()
	cfg.SavedPassword = "super-secret-password"
	if err := saveConfigFile(cfg); err != nil {
		t.Fatalf("saveConfigFile: %v", err)
	}
	raw, err := os.ReadFile(configFilePath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), cfg.SavedPassword) {
		t.Fatalf("config.json contains plaintext password: %s", raw)
	}
	if !strings.Contains(string(raw), dpapiPrefix) {
		t.Fatalf("config.json missing DPAPI prefix: %s", raw)
	}
	if got := loadConfig().SavedPassword; got != cfg.SavedPassword {
		t.Fatalf("loadConfig password = %q, want %q", got, cfg.SavedPassword)
	}

	// Legacy plaintext configs still load and are re-encrypted on the next save.
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatal(err)
	}
	obj["savedPassword"] = "legacy-plaintext"
	legacyRaw, _ := json.MarshalIndent(obj, "", "  ")
	if err := os.WriteFile(configFilePath(), legacyRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	legacy := loadConfig()
	if legacy.SavedPassword != "legacy-plaintext" {
		t.Fatalf("legacy password = %q, want legacy-plaintext", legacy.SavedPassword)
	}
	if err := saveConfigFile(legacy); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(configFilePath())
	if strings.Contains(string(raw), "legacy-plaintext") {
		t.Fatalf("legacy password remained plaintext after save: %s", raw)
	}
	if got := loadConfig().SavedPassword; got != "legacy-plaintext" {
		t.Fatalf("migrated password = %q, want legacy-plaintext", got)
	}
}

func TestParseSHA256Sums(t *testing.T) {
	sum := strings.Repeat("a", 64)
	raw := "# comment\n" + sum + "  Outpost-Phoenix-windows-amd64.exe\n" + strings.Repeat("b", 64) + " *Outpost-Phoenix-Setup-v1.exe\n"
	got, err := parseSHA256Sums(raw, "Outpost-Phoenix-windows-amd64.exe")
	if err != nil || got != sum {
		t.Fatalf("parseSHA256Sums = %q, %v", got, err)
	}
	got, err = parseSHA256Sums(raw, "Outpost-Phoenix-Setup-v1.exe")
	if err != nil || got != strings.Repeat("b", 64) {
		t.Fatalf("parseSHA256Sums wildcard = %q, %v", got, err)
	}
	if _, err := parseSHA256Sums(raw, "missing.exe"); err == nil {
		t.Fatal("missing asset should fail")
	}
	if _, err := parseSHA256Sums("nothex Outpost-Phoenix-windows-amd64.exe", "Outpost-Phoenix-windows-amd64.exe"); err == nil {
		t.Fatal("malformed checksum should fail")
	}
}

func TestHandshakeRefusesPlaintextWithoutSTARTTLS(t *testing.T) {
	t.Setenv("OUTPOST_ALLOW_INSECURE_PLAINTEXT", "")
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()
	c := &XMPPClient{
		conn:       clientConn,
		reader:     bufio.NewReaderSize(clientConn, 4096),
		host:       "example.test",
		port:       15121,
		profileDir: t.TempDir(),
	}
	done := make(chan error, 1)
	go func() { done <- c.handshake("alice", "secret") }()

	serverConn.SetReadDeadline(time.Now().Add(time.Second))
	_ = serverConn.SetWriteDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 4096)
	if _, err := serverConn.Read(buf); err != nil {
		t.Fatalf("server read stream open: %v", err)
	}
	greeting := `<stream:stream xmlns:stream="http://etherx.jabber.org/streams" xmlns="jabber:client">` +
		`<stream:features><mechanisms xmlns="urn:ietf:params:xml:ns:xmpp-sasl"><mechanism>PLAIN</mechanism></mechanisms></stream:features>`
	if _, err := serverConn.Write([]byte(greeting)); err != nil {
		t.Fatalf("server write greeting: %v", err)
	}
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
			t.Fatalf("handshake error = %v, want STARTTLS refusal", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("handshake did not return")
	}
	_ = serverConn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	n, err := serverConn.Read(buf)
	if err == nil && strings.Contains(string(buf[:n]), "<auth") {
		t.Fatalf("client sent AUTH without TLS: %s", string(buf[:n]))
	}
}

func TestConfigFilePathUsesAppData(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	path := configFilePath()
	if !strings.HasPrefix(strings.ToLower(path), strings.ToLower(dir)) {
		t.Skipf("UserConfigDir not redirected: %s", path)
	}
	if filepath.Base(path) != "config.json" {
		t.Fatalf("config path = %q", path)
	}
}
