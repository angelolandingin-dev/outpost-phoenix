package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func makeTestCertDER(t *testing.T, serial int64, parent *x509.Certificate, parentKey *ecdsa.PrivateKey, isCA bool, dnsNames []string, ips []net.IP) ([]byte, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(serial),
		Subject:               pkix.Name{CommonName: "outpost-test"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  isCA,
		DNSNames:              dnsNames,
		IPAddresses:           ips,
	}
	signer := tmpl
	signerKey := key
	if parent != nil {
		signer = parent
		signerKey = parentKey
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, signer, &key.PublicKey, signerKey)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	return der, key
}

func TestServerCertificateTOFUPin(t *testing.T) {
	t.Setenv("OUTPOST_TLS_CA_FILE", "")
	dir := t.TempDir()
	ip := []net.IP{net.ParseIP("127.0.0.1")}
	der1, _ := makeTestCertDER(t, 1, nil, nil, false, []string{"localhost"}, ip)
	if err := verifyServerCertificate(dir, "127.0.0.1", [][]byte{der1}); err != nil {
		t.Fatalf("first self-signed verify: %v", err)
	}
	pinData, err := os.ReadFile(tlsPinFilePath(dir, "127.0.0.1"))
	if err != nil || strings.TrimSpace(string(pinData)) == "" {
		t.Fatalf("pin not written: %v %q", err, pinData)
	}
	if err := verifyServerCertificate(dir, "127.0.0.1", [][]byte{der1}); err != nil {
		t.Fatalf("matching pin verify: %v", err)
	}
	der2, _ := makeTestCertDER(t, 2, nil, nil, false, []string{"localhost"}, ip)
	if err := verifyServerCertificate(dir, "127.0.0.1", [][]byte{der2}); err == nil || !strings.Contains(err.Error(), "pin mismatch") {
		t.Fatalf("changed cert error = %v, want pin mismatch", err)
	}
	// Per-host pin isolation: a different server host gets its own pin file.
	if err := verifyServerCertificate(dir, "chat.example.com", [][]byte{der2}); err != nil {
		t.Fatalf("second host self-signed verify: %v", err)
	}
}

func TestServerCertificateTOFULegacyFallbackAndExpiredAndSNI(t *testing.T) {
	t.Setenv("OUTPOST_TLS_CA_FILE", "")
	dir := t.TempDir()

	// SNI: set for hostnames, empty for IP literals.
	if cfg := newServerTLSConfig(dir, "chat.example.com"); cfg.ServerName != "chat.example.com" {
		t.Fatalf("ServerName for hostname = %q, want chat.example.com", cfg.ServerName)
	}
	if cfg := newServerTLSConfig(dir, "127.0.0.1"); cfg.ServerName != "" {
		t.Fatalf("ServerName for IP = %q, want empty", cfg.ServerName)
	}

	// Expired cert must be rejected even under TOFU.
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	expiredTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(42),
		Subject:               pkix.Name{CommonName: "expired-test"},
		NotBefore:             time.Now().Add(-48 * time.Hour),
		NotAfter:              time.Now().Add(-24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	expiredDER, err := x509.CreateCertificate(rand.Reader, expiredTmpl, expiredTmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyServerCertificate(dir, "expired.local", [][]byte{expiredDER}); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expired cert error = %v, want expired rejection", err)
	}

	// Legacy unscoped server-cert.sha256 fallback read.
	der1, _ := makeTestCertDER(t, 50, nil, nil, false, []string{"legacy.local"}, nil)
	der2, _ := makeTestCertDER(t, 51, nil, nil, false, []string{"legacy.local"}, nil)
	legacyDir := t.TempDir()
	// First verify with empty host to write legacy file, or write directly.
	if err := verifyServerCertificate(legacyDir, "", [][]byte{der1}); err != nil {
		t.Fatalf("write legacy pin: %v", err)
	}
	if err := verifyServerCertificate(legacyDir, "legacy.local", [][]byte{der2}); err == nil || !strings.Contains(err.Error(), "pin mismatch") {
		t.Fatalf("legacy mismatch error = %v, want pin mismatch", err)
	}
	if err := verifyServerCertificate(legacyDir, "legacy.local", [][]byte{der1}); err != nil {
		t.Fatalf("legacy matching cert rejected: %v", err)
	}
}

func TestServerCertificateCustomCA(t *testing.T) {
	caDER, caKey := makeTestCertDER(t, 10, nil, nil, true, nil, nil)
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatalf("parse CA: %v", err)
	}
	leafDER, _ := makeTestCertDER(t, 11, caCert, caKey, false, []string{"localhost"}, []net.IP{net.ParseIP("127.0.0.1")})
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}), 0o600); err != nil {
		t.Fatalf("write CA: %v", err)
	}
	t.Setenv("OUTPOST_TLS_CA_FILE", caPath)
	dir := t.TempDir()
	if err := verifyServerCertificate(dir, "127.0.0.1", [][]byte{leafDER}); err != nil {
		t.Fatalf("CA verify: %v", err)
	}
	if err := verifyServerCertificate(dir, "192.0.2.1", [][]byte{leafDER}); err == nil {
		t.Fatal("hostname mismatch accepted with custom CA")
	}
	if _, err := os.Stat(tlsPinFilePath(dir, "127.0.0.1")); !os.IsNotExist(err) {
		t.Fatalf("pin file written despite custom CA: %v", err)
	}
	if err := verifyServerCertificate(dir, "127.0.0.1", [][]byte{mustSelfSigned(t)}); err == nil {
		t.Fatal("untrusted cert accepted with custom CA")
	}
}

func mustSelfSigned(t *testing.T) []byte {
	t.Helper()
	der, _ := makeTestCertDER(t, 99, nil, nil, false, []string{"localhost"}, []net.IP{net.ParseIP("127.0.0.1")})
	return der
}
