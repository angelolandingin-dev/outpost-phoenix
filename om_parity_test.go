package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"net"
	"strings"
	"testing"
	"time"
)

// This server drops SI offers hashed sid-only for conference targets even though
// OM.Client.Func.BuildHash uses that shortcut. sid+from+to is answered (observed live).
func TestBuildFileHash(t *testing.T) {
	sid := "3f6b2a90-1234-4abc-8def-0123456789ab"
	for _, to := range []string{"room@conference.host", "files@groupfile.host", "88@a/om"} {
		want := sha1.Sum([]byte(sid + "87@a/om" + to))
		if got := buildFileHash(sid, "87@a/om", to); got != hex.EncodeToString(want[:]) {
			t.Fatalf("hash for %s = %s, want sha1(sid+from+to)", to, got)
		}
	}
}

// Official menu mapping: Idle tag is "away", Stepped Out tag is "xa", Online is no <show>.
func TestPresenceArgsIdleAndSteppedOut(t *testing.T) {
	cases := map[string]string{
		"Online":      "",
		"Idle":        "away",
		"Away":        "xa",
		"Stepped Out": "xa",
		"Lunch":       "lunch",
		"Meeting":     "meet",
		"Busy":        "dnd",
	}
	for status, wantShow := range cases {
		presType, show := presenceArgsForStatus(status)
		if show != wantShow || presType != "" {
			t.Fatalf("presenceArgsForStatus(%q) = (%q, %q), want (\"\", %q)", status, presType, show, wantShow)
		}
	}
}

func TestGenerateGUIDFormat(t *testing.T) {
	a, b := generateGUID(), generateGUID()
	if len(a) != 36 || a[14] != '4' {
		t.Fatalf("guid %q malformed (want version-4 uuid)", a)
	}
	if a == b {
		t.Fatalf("guids collide: %q", a)
	}
}

func TestReadStreamFeatures(t *testing.T) {
	sample := `<stream:features xmlns:stream='http://etherx.jabber.org/streams'><register xmlns='http://jabber.org/features/iq-register'/><starttls xmlns='urn:ietf:params:xml:ns:xmpp-tls'/><mechanisms xmlns='urn:ietf:params:xml:ns:xmpp-sasl'><mechanism>PLAIN</mechanism></mechanisms><bind xmlns='urn:ietf:params:xml:ns:xmpp-bind'/><session xmlns='urn:ietf:params:xml:ns:xmpp-session'/></stream:features>`
	dec := xml.NewDecoder(strings.NewReader(sample))
	feats, err := readStreamFeatures(dec)
	if err != nil {
		t.Fatalf("readStreamFeatures: %v", err)
	}
	for _, want := range []string{"starttls", "register", "mechanisms", "bind", "session"} {
		if !feats[want] {
			t.Fatalf("features missing %q in %v", want, feats)
		}
	}
	if feats["mechanism"] {
		t.Fatalf("nested mechanism leaked into top-level features: %v", feats)
	}
}

type captureConn struct {
	buf bytes.Buffer
}

func (c *captureConn) Read(b []byte) (int, error)         { return 0, nil }
func (c *captureConn) Write(b []byte) (int, error)        { return c.buf.Write(b) }
func (c *captureConn) Close() error                       { return nil }
func (c *captureConn) LocalAddr() net.Addr                { return nil }
func (c *captureConn) RemoteAddr() net.Addr               { return nil }
func (c *captureConn) SetDeadline(t time.Time) error      { return nil }
func (c *captureConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *captureConn) SetWriteDeadline(t time.Time) error { return nil }

// Room pins are cmd 142 without from; DM pins are cmd 151 chatroom='0' with from.
func TestSendPinMessageCmdSelection(t *testing.T) {
	cc := &captureConn{}
	c := &XMPPClient{
		conn:        cc,
		myJID:       "87@a/om",
		selfName:    "Tester",
		joinedRooms: map[string]string{"room@conference.host": "Tester"},
	}
	if err := c.SendPinMessage("88@a/om", false, "{}", 0); err != nil {
		t.Fatalf("dm pin: %v", err)
	}
	dm := cc.buf.String()
	if !strings.Contains(dm, "cmd='151'") || !strings.Contains(dm, "chatroom='0'") || !strings.Contains(dm, "from='87@a'") || !strings.Contains(dm, "to='88@a'") {
		t.Fatalf("dm pin stanza wrong:\n%s", dm)
	}
	cc.buf.Reset()
	if err := c.SendPinMessage("room@conference.host", true, "{}", 0); err != nil {
		t.Fatalf("room pin: %v", err)
	}
	room := cc.buf.String()
	if !strings.Contains(room, "cmd='142'") || !strings.Contains(room, "chatroom='1'") || !strings.Contains(room, "to='room@conference.host/Tester'") || strings.Contains(room, "from=") {
		t.Fatalf("room pin stanza wrong:\n%s", room)
	}
}
