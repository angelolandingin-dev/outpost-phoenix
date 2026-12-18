package main

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const tlsPinFileName = "server-cert.sha256"

var tlsPinMu sync.Mutex

// newServerTLSConfig verifies the server certificate against the system or
// custom CA roots when a chain exists, and otherwise pins the leaf certificate
// fingerprint per host inside the profile directory (trust on first use).
// Verification runs in VerifyPeerCertificate so self-signed outpost-server
// deployments work while still rejecting expired or changed certificates.
func newServerTLSConfig(profileDir, serverName string) *tls.Config {
	serverName = strings.TrimSpace(serverName)
	cfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		// Verification is implemented in VerifyPeerCertificate below.
		InsecureSkipVerify: true,
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			return verifyServerCertificate(profileDir, serverName, rawCerts)
		},
	}
	if serverName != "" && net.ParseIP(strings.Trim(serverName, "[]")) == nil {
		cfg.ServerName = serverName
	}
	return cfg
}

// tlsPinFilePath returns a per-host pin file path inside profileDir so connecting
// to different servers with the same profile never collides on one pin file.
func tlsPinFilePath(profileDir, serverName string) string {
	host := strings.ToLower(strings.Trim(strings.TrimSpace(serverName), "[]"))
	if host == "" {
		return filepath.Join(profileDir, tlsPinFileName)
	}
	var safe strings.Builder
	for _, r := range host {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' {
			safe.WriteRune(r)
		} else {
			safe.WriteByte('_')
		}
	}
	label := safe.String()
	if len(label) > 48 {
		label = label[:48]
	}
	h := sha256.Sum256([]byte(host))
	return filepath.Join(profileDir, fmt.Sprintf("server-cert-%s-%s.sha256", label, hex.EncodeToString(h[:4])))
}

func verifyServerCertificate(profileDir, serverName string, rawCerts [][]byte) error {
	if len(rawCerts) == 0 {
		return errors.New("tls: server presented no certificate")
	}
	leaf, err := x509.ParseCertificate(rawCerts[0])
	if err != nil {
		return fmt.Errorf("tls: parse server certificate: %w", err)
	}
	now := time.Now()
	if now.Before(leaf.NotBefore) {
		return fmt.Errorf("tls: server certificate is not yet valid (not before %s)", leaf.NotBefore.Format(time.RFC3339))
	}
	if now.After(leaf.NotAfter) {
		return fmt.Errorf("tls: server certificate has expired (not after %s)", leaf.NotAfter.Format(time.RFC3339))
	}
	roots, customCA, err := tlsRootPool()
	if err != nil {
		return err
	}
	inter := x509.NewCertPool()
	for _, der := range rawCerts[1:] {
		if c, err := x509.ParseCertificate(der); err == nil {
			inter.AddCert(c)
		}
	}
	opts := x509.VerifyOptions{
		Roots:         roots,
		Intermediates: inter,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	if _, chainErr := leaf.Verify(opts); chainErr == nil {
		if serverName == "" {
			return nil
		}
		if hostErr := leaf.VerifyHostname(serverName); hostErr != nil {
			return fmt.Errorf("tls: server certificate does not match %s: %w", serverName, hostErr)
		}
		return nil
	} else if customCA {
		return fmt.Errorf("tls: server certificate failed CA verification: %w", chainErr)
	}

	sum := sha256.Sum256(rawCerts[0])
	fp := hex.EncodeToString(sum[:])
	if strings.TrimSpace(profileDir) == "" {
		return errors.New("tls: self-signed server certificate with no profile directory for pinning")
	}
	tlsPinMu.Lock()
	defer tlsPinMu.Unlock()
	pinPath := tlsPinFilePath(profileDir, serverName)
	if data, err := os.ReadFile(pinPath); err == nil {
		pinned := strings.ToLower(strings.TrimSpace(string(data)))
		if pinned == fp {
			return nil
		}
		return fmt.Errorf("tls: server certificate pin mismatch: pinned %s, got %s", pinned, fp)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("tls: read certificate pin: %w", err)
	}
	// Legacy fallback: honor an existing unscoped server-cert.sha256 pin if present,
	// migrating it to the per-host pin path on match.
	legacyPath := filepath.Join(profileDir, tlsPinFileName)
	if !strings.EqualFold(pinPath, legacyPath) {
		if data, err := os.ReadFile(legacyPath); err == nil {
			pinned := strings.ToLower(strings.TrimSpace(string(data)))
			if pinned != "" {
				if pinned != fp {
					return fmt.Errorf("tls: server certificate pin mismatch: pinned %s, got %s", pinned, fp)
				}
				_ = writeFileAtomic(pinPath, []byte(fp+"\n"), 0o600)
				return nil
			}
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("tls: read legacy certificate pin: %w", err)
		}
	}
	if err := writeFileAtomic(pinPath, []byte(fp+"\n"), 0o600); err != nil {
		return fmt.Errorf("tls: store certificate pin: %w", err)
	}
	return nil
}

// tlsRootPool loads system roots and, when OUTPOST_TLS_CA_FILE is set, the PEM
// certificates from that file. customCA is true when the environment supplied
// extra roots, which disables the TOFU pin fallback.
func tlsRootPool() (*x509.CertPool, bool, error) {
	pool, _ := x509.SystemCertPool()
	if pool == nil {
		pool = x509.NewCertPool()
	}
	caFile := strings.TrimSpace(os.Getenv("OUTPOST_TLS_CA_FILE"))
	if caFile == "" {
		return pool, false, nil
	}
	pemData, err := os.ReadFile(caFile)
	if err != nil {
		return nil, true, fmt.Errorf("tls: read OUTPOST_TLS_CA_FILE: %w", err)
	}
	if ok := pool.AppendCertsFromPEM(pemData); !ok {
		return nil, true, errors.New("tls: OUTPOST_TLS_CA_FILE contains no PEM certificates")
	}
	return pool, true, nil
}

func dialServerTLS(profileDir, serverName, addr string, timeout time.Duration) (net.Conn, error) {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return tls.DialWithDialer(&net.Dialer{Timeout: timeout}, "tcp", addr, newServerTLSConfig(profileDir, serverName))
}
