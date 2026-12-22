package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var liveLogIDCounter int64

// nextLiveLogID returns a strictly increasing, JS-safe (< 2^53) LogID so multiple
// messages or files sent/received within the same second never collide on table:logId.
func nextLiveLogID() int64 {
	nowUs := time.Now().UnixMicro()
	for {
		prev := atomic.LoadInt64(&liveLogIDCounter)
		next := nowUs
		if next <= prev {
			next = prev + 1
		}
		if atomic.CompareAndSwapInt64(&liveLogIDCounter, prev, next) {
			return next
		}
	}
}

type XMPPCredentials struct {
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	SelfName   string `json:"selfName,omitempty"`
	ProfileDir string `json:"profileDir,omitempty"`
}

type XMPPReactionEvent struct {
	FromJID     string
	ChatKey     string
	MessageID   string
	Emoji       string
	IsRoom      bool
	ReactorName string
	ActorID     string
}

type XMPPPresenceEvent struct {
	FromJID             string
	Status              string
	StatusText          string
	PhotoKey            string
	Chatroom            bool
	Bulk                bool
	SyncPersonalMessage bool
	Profile             bool
	TClient             string
	NID                 string
}

type XMPPTypingEvent struct {
	FromJID    string
	SenderName string
	IsRoom     bool
	Typing     bool
}

type XMPPReceiptEvent struct {
	MessageID       string
	FromJID         string
	ReaderName      string
	Delivered       bool
	ServerDelivered bool
	Displayed       bool
}

type XMPPAckEvent struct {
	FromJID   string
	ChatKey   string
	MessageID string
	IsRoom    bool
}

type XMPPReplaceEvent struct {
	FromJID   string
	ChatKey   string
	MessageID string
	NewBody   string
	Table     string
	IsRoom    bool
	IsDelete  bool
}

type XMPPPinEvent struct {
	FromJID    string
	PinMessage string
	IsRoom     bool
	SyncDate   string
}

// XMPPReadEntry is one comma-separated entry of a cmd=74/cmd=89 body,
// split on '|'.
type XMPPReadEntry struct {
	Fields []string
}

// XMPPReadSyncEvent mirrors one cmd=74 (read-state sync reply) or
// cmd=89 (activity log) message.
type XMPPReadSyncEvent struct {
	Cmd        int // 74 or 89
	RMType     string
	Matched    bool
	Chatroom   bool
	Entries    []XMPPReadEntry
	LastSyncID string
}

type XMPPStarEvent struct {
	FromJID   string
	MessageID string
	Body      string
	MType     string
	DT        string
	IsFile    bool
	IsRoom    bool
}

type XMPPRoomInviteEvent struct {
	RoomJID    string
	InviterJID string
	Reason     string
}

type XMPPRoomPresenceEvent struct {
	RoomJID   string
	Nick      string
	Available bool
}

// XMPPRoomConfigEvent mirrors the fields official ChatRoom.CreateChatRoom
// reads from a muc#owner roomconfig IQ relayed by the server.
type XMPPRoomConfigEvent struct {
	RoomBare       string
	Name           string
	LeaveRoom      bool
	AdminOnly      bool
	PhotoKey       *string // nil when the pkey attr is absent
	PinMessage     *string // nil when the pinmsg attr is absent
	DT             string
	Notify         *bool // nil when the notify attr is absent
	RemoteServer   bool
	RemoteServerID int64
	Owners         []string
	Admins         []string
	Members        []string
	OwnersDisplay  map[string]string
	AdminsDisplay  map[string]string
	MembersDisplay map[string]string
}

type XMPPBacklogPageEvent struct {
	NextAfterID int64
	HasMore     bool
	LastMsgID   string
	SyncLog     bool
}

type XMPPFileFetchServeEvent struct {
	MsgID     string
	Requester string
	IsRoom    bool
	RoomKey   string
}

type XMPPCallbacks struct {
	OnRoster           func(contacts []Contact)
	OnMessage          func(msg Message)
	OnBacklogPage      func(ev XMPPBacklogPageEvent)
	OnFileFetchServe   func(ev XMPPFileFetchServeEvent)
	OnReaction         func(ev XMPPReactionEvent)
	OnAck              func(ev XMPPAckEvent)
	OnAckRequest       func(ev XMPPAckEvent)
	OnReplace          func(ev XMPPReplaceEvent)
	OnPinMessage       func(ev XMPPPinEvent)
	OnStarMessage      func(ev XMPPStarEvent)
	OnRoomInvite       func(ev XMPPRoomInviteEvent)
	OnRoomPresence     func(ev XMPPRoomPresenceEvent)
	OnPresence         func(ev XMPPPresenceEvent)
	OnPresenceSnapshot func(events []XMPPPresenceEvent)
	OnTyping           func(ev XMPPTypingEvent)
	OnReceipt          func(ev XMPPReceiptEvent)
	OnProfileZip       func(zipPath string)
	OnRoomProfileZip   func(zipPath string)
	OnRoomPhotoKey     func(roomBare, photoKey string, rsid int64)
	OnRoomListSync     func(body string, rsid int64)
	OnRoomConfig       func(ev XMPPRoomConfigEvent)
	OnReadSync         func(ev XMPPReadSyncEvent)
	OnDisconnected     func(client *XMPPClient, err error)
}

type XMPPClient struct {
	conn    net.Conn
	reader  *bufio.Reader
	writeMu sync.Mutex
	stopCh  chan struct{}
	closed  bool
	closeMu sync.Mutex

	host            string
	port            int
	username        string
	myJID           string
	selfName        string
	selfDisplayName string
	selfProfile     SelfProfile
	profileDir      string
	cb              XMPPCallbacks

	serverVersion       string
	saveLogOnServer     bool
	displayMobileOnline bool
	ipRangeEnabled      bool
	networkID           int64

	iqMu      sync.Mutex
	iqWaiters map[string]chan rawIQ

	streamMu    sync.RWMutex
	streamerJID string
	streamHost  string
	streamPort  int
	streamSSL   bool
	sessionID   string

	incomingMu    sync.Mutex
	incomingFiles map[string]pendingIncomingFile
	incomingSem   chan struct{}

	transferMu      sync.Mutex
	activeTransfers map[net.Conn]struct{}

	peerResMu          sync.RWMutex
	peerResources      map[string]string
	roomsMu            sync.Mutex
	joinedRooms        map[string]string
	roomNames          map[string]string
	lastRoomTypingSent map[string]time.Time
}

const (
	maxAutoAcceptFileBytes       int64 = 256 * 1024 * 1024
	maxAutoAcceptProfileZipBytes int64 = 32 * 1024 * 1024
	maxPendingIncomingFiles            = 64
	maxConcurrentIncomingFiles         = 4
)

func (c *XMPPClient) getSelfName() string {
	c.roomsMu.Lock()
	n := c.selfName
	c.roomsMu.Unlock()
	return n
}

func (c *XMPPClient) isClosed() bool {
	c.closeMu.Lock()
	cl := c.closed
	c.closeMu.Unlock()
	return cl
}

func (c *XMPPClient) trackTransferConn(conn net.Conn) bool {
	if conn == nil {
		return false
	}
	c.transferMu.Lock()
	if c.isClosed() {
		c.transferMu.Unlock()
		_ = conn.Close()
		return false
	}
	if c.activeTransfers == nil {
		c.activeTransfers = make(map[net.Conn]struct{})
	}
	c.activeTransfers[conn] = struct{}{}
	c.transferMu.Unlock()
	return true
}

func (c *XMPPClient) untrackTransferConn(conn net.Conn) {
	if conn == nil {
		return
	}
	c.transferMu.Lock()
	delete(c.activeTransfers, conn)
	c.transferMu.Unlock()
}

func (c *XMPPClient) closeActiveTransfers() {
	c.transferMu.Lock()
	conns := make([]net.Conn, 0, len(c.activeTransfers))
	for conn := range c.activeTransfers {
		conns = append(conns, conn)
	}
	c.activeTransfers = nil
	c.transferMu.Unlock()
	for _, conn := range conns {
		_ = conn.Close()
	}
}

func (c *XMPPClient) acquireIncomingSlot() (func(), bool) {
	c.incomingMu.Lock()
	if c.incomingSem == nil {
		c.incomingSem = make(chan struct{}, maxConcurrentIncomingFiles)
	}
	sem := c.incomingSem
	c.incomingMu.Unlock()
	select {
	case sem <- struct{}{}:
		return func() { <-sem }, true
	case <-c.stopCh:
		return nil, false
	case <-time.After(30 * time.Second):
		return nil, false
	}
}

type pendingIncomingFile struct {
	SID                   string
	Hash                  string
	FromJID               string
	FileName              string
	FileDescription       string
	Size                  int64
	MessageID             string
	ReplyMessageID        string
	DT                    string
	IsRoom                bool
	ChatroomKey           string
	NeedAck               bool
	IsDownloadProfile     bool
	IsDownloadRoomProfile bool
	IsOffline             bool
	SessionID             string
	EncKey                string
	EncFileSize           int64
	CreatedAt             time.Time
}

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

func cleanFileDescription(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.Contains(s, "<") && strings.Contains(s, ">") {
		s = strings.ReplaceAll(s, "<br/>", "\n")
		s = strings.ReplaceAll(s, "<br />", "\n")
		s = strings.ReplaceAll(s, "<br>", "\n")
		s = strings.ReplaceAll(s, "</p>", "\n")
		s = strings.ReplaceAll(s, "</div>", "\n")
		s = htmlTagRe.ReplaceAllString(s, "")
		s = html.UnescapeString(s)
		s = strings.TrimSpace(s)
	}
	return s
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// xmlTextEscape mirrors the official packet writer for text nodes: XmlTextWriter.WriteString
// escapes only &, < and >; quotes stay literal. Go's xml.EscapeText also escapes quotes
// (&#34;/&#39;), which corrupts JSON bodies (pin payloads) if anything downstream
// extracts body text without full XML entity decoding.
var xmlTextReplacer = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func xmlTextEscape(s string) string {
	return xmlTextReplacer.Replace(s)
}

func generateMessageID() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	for i := range buf {
		buf[i] = chars[int(buf[i])%len(chars)]
	}
	return string(buf) + time.Now().Format("20060102150405")
}

const omStarLogTimestampLayout = "2006-01-02T15:04:05"

// isMisparsedStarLogMessage detects phantom chat rows produced when the official
// Output Messenger server has chat-log saving disabled: StarredMessages<year>.csv
// rows are written into the offline-message folder and then parsed as
// CsvLogDetails, so the message id becomes the star-log CreatedTime and the body
// becomes MessageCreatedTime, both "yyyy-MM-ddTHH:mm:ss" timestamps.
func isMisparsedStarLogMessage(msgID, body string) bool {
	id := strings.TrimSpace(msgID)
	text := strings.TrimSpace(body)
	if len(id) != len(omStarLogTimestampLayout) || len(text) != len(omStarLogTimestampLayout) {
		return false
	}
	_, idErr := time.Parse(omStarLogTimestampLayout, id)
	_, bodyErr := time.Parse(omStarLogTimestampLayout, text)
	return idErr == nil && bodyErr == nil
}

func bareJID(jid string) string {
	if idx := strings.IndexByte(jid, '/'); idx != -1 {
		return jid[:idx]
	}
	return jid
}

func jidLocalPart(jid string) string {
	b := bareJID(jid)
	if idx := strings.IndexByte(b, '@'); idx != -1 {
		return b[:idx]
	}
	return b
}

// roomSenderName resolves the sender for a room stanza the same way normal
// message parsing does: resource after '/', then fu, fromname, sender, userid.
// Bare typing stanzas arrive without a resource, so fu is the only carrier.
func roomSenderName(rm rawMessage, isRoom bool) string {
	if !isRoom {
		return ""
	}
	if idx := strings.IndexByte(rm.From, '/'); idx != -1 && idx+1 < len(rm.From) {
		if res := strings.TrimSpace(rm.From[idx+1:]); res != "" {
			return res
		}
	}
	if fu := strings.TrimSpace(rm.FU); fu != "" {
		return fu
	}
	if fn := strings.TrimSpace(rm.FromName); fn != "" {
		return fn
	}
	if sn := strings.TrimSpace(rm.Sender); sn != "" {
		return sn
	}
	return strings.TrimSpace(rm.UserIDAttr)
}

// roomActorLabel names the person behind a room action (receipt, reaction).
// MUC traffic carries the person in the resource (room@conference.../Nick), but
// the server relays receipts and acks as from='<uid>@domain/resource' where the
// resource is the protocol token ("om"), not a person. In that form return the
// whole JID so resolveRoomSender can map the uid to a display name.
func roomActorLabel(from, fu string) string {
	f := strings.TrimSpace(from)
	if idx := strings.IndexByte(f, '/'); idx != -1 && idx+1 < len(f) {
		bare := strings.ToLower(f[:idx])
		if strings.Contains(bare, "@conference.") || strings.Contains(bare, "@muc.") {
			if res := strings.TrimSpace(f[idx+1:]); res != "" {
				return res
			}
		}
	}
	if v := strings.TrimSpace(fu); v != "" {
		return v
	}
	return f
}

var groupWireLogMu sync.Mutex

func debugWireLogEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("OUTPOST_DEBUG_WIRE_LOG")))
	return v == "1" || v == "true" || v == "yes"
}

func logGroupWireAttrs(dir, tag string, attrs []xml.Attr) {
	if !debugWireLogEnabled() {
		return
	}
	hasConf := false
	for _, a := range attrs {
		if strings.Contains(strings.ToLower(a.Value), "@conference.") {
			hasConf = true
			break
		}
	}
	if !hasConf {
		return
	}
	var b strings.Builder
	b.WriteString(dir)
	b.WriteString(" <")
	b.WriteString(tag)
	for _, a := range attrs {
		b.WriteByte(' ')
		b.WriteString(a.Name.Local)
		b.WriteString("='")
		b.WriteString(a.Value)
		b.WriteByte('\'')
	}
	b.WriteByte('>')
	logGroupWireLine(b.String())
}

func logGroupWireLine(line string) {
	if !debugWireLogEnabled() {
		return
	}
	groupWireLogMu.Lock()
	defer groupWireLogMu.Unlock()
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return
	}
	dir := filepath.Join(base, "outpost-phoenix")
	_ = os.MkdirAll(dir, 0o700)
	p := filepath.Join(dir, "group_wire.log")
	if fi, err := os.Stat(p); err == nil && fi.Size() > 64*1024 {
		_ = os.Remove(p)
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format("15:04:05.000"), line)
}

func logFileRxLine(format string, args ...any) {
	if !debugWireLogEnabled() {
		return
	}
	groupWireLogMu.Lock()
	defer groupWireLogMu.Unlock()
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return
	}
	dir := filepath.Join(base, "outpost-phoenix")
	_ = os.MkdirAll(dir, 0o700)
	p := filepath.Join(dir, "file_rx.log")
	if fi, err := os.Stat(p); err == nil && fi.Size() > 256*1024 {
		_ = os.Remove(p)
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
}

func (c *XMPPClient) sendRaw(s string) error {
	if strings.Contains(strings.ToLower(s), "@conference.") {
		if end := strings.IndexByte(s, '>'); end > 0 {
			logGroupWireLine("TX " + s[:end+1])
		}
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.conn == nil {
		return errors.New("not connected")
	}
	_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := io.WriteString(c.conn, s)
	_ = c.conn.SetWriteDeadline(time.Time{})
	return err
}

func DialAndLoginXMPP(creds XMPPCredentials, cb XMPPCallbacks) (*XMPPClient, error) {
	host := strings.TrimSpace(creds.Host)
	if host == "" {
		return nil, errors.New("server host is required")
	}
	port := creds.Port
	if port <= 0 {
		port = 15121
	}
	user := strings.TrimSpace(creds.Username)
	if user == "" || creds.Password == "" {
		return nil, errors.New("username and password are required")
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to %s: %w", addr, err)
	}

	selfName := strings.TrimSpace(creds.SelfName)
	if selfName == "" {
		selfName = user
	}
	c := &XMPPClient{
		conn:               conn,
		reader:             bufio.NewReaderSize(conn, 32*1024),
		stopCh:             make(chan struct{}),
		host:               host,
		port:               port,
		username:           user,
		selfName:           selfName,
		profileDir:         strings.TrimSpace(creds.ProfileDir),
		cb:                 cb,
		iqWaiters:          make(map[string]chan rawIQ),
		incomingFiles:      make(map[string]pendingIncomingFile),
		incomingSem:        make(chan struct{}, maxConcurrentIncomingFiles),
		activeTransfers:    make(map[net.Conn]struct{}),
		peerResources:      make(map[string]string),
		joinedRooms:        make(map[string]string),
		lastRoomTypingSent: make(map[string]time.Time),
	}

	if err := c.handshake(user, creds.Password); err != nil {
		_ = conn.Close()
		return nil, err
	}

	go c.keepaliveLoop()
	go c.readLoop()
	go c.discoverStreamHost()

	return c, nil
}

func allowInsecurePlaintext() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("OUTPOST_ALLOW_INSECURE_PLAINTEXT"))) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func (c *XMPPClient) openStream() error {
	hdr := fmt.Sprintf(
		`<stream:stream to='%s' xmlns='jabber:client' xmlns:stream='http://etherx.jabber.org/streams' version='1.0'>`,
		xmlEscape(c.host),
	)
	return c.sendRaw(hdr)
}

func (c *XMPPClient) handshake(user, password string) error {
	_ = c.conn.SetDeadline(time.Now().Add(15 * time.Second))
	defer func() { _ = c.conn.SetDeadline(time.Time{}) }()

	if err := c.openStream(); err != nil {
		return fmt.Errorf("stream open failed: %w", err)
	}

	dec := xml.NewDecoder(c.reader)
	features, err := readStreamFeatures(dec)
	if err != nil {
		return fmt.Errorf("server greeting failed: %w", err)
	}
	if !features["starttls"] {
		if !allowInsecurePlaintext() {
			return errors.New("server does not offer STARTTLS; refusing to send credentials in plaintext")
		}
	} else {
		// Negotiate STARTTLS whenever offered; never fall back to plaintext AUTH.
		if err := c.sendRaw(`<starttls xmlns='urn:ietf:params:xml:ns:xmpp-tls'/>`); err != nil {
			return fmt.Errorf("starttls send failed: %w", err)
		}
		if err := waitForElement(dec, "proceed"); err != nil {
			return fmt.Errorf("starttls negotiation failed: %w", err)
		}
		// Validate the server certificate against CA roots, falling back to a
		// per-profile pin on first use for self-signed outpost-server certs.
		tlsConn := tls.Client(c.conn, newServerTLSConfig(c.profileDir, c.host))
		if err := tlsConn.Handshake(); err != nil {
			return fmt.Errorf("tls handshake failed: %w", err)
		}
		c.conn = tlsConn
		c.reader = bufio.NewReaderSize(tlsConn, 32*1024)
		if err := c.openStream(); err != nil {
			return fmt.Errorf("post-tls stream open failed: %w", err)
		}
		dec = xml.NewDecoder(c.reader)
		if _, err := readStreamFeatures(dec); err != nil {
			return fmt.Errorf("post-tls features failed: %w", err)
		}
	}

	// SASL PLAIN (OM.Client.SaslHandler.CustomAuthMessage): the product build puts no os/device attrs on the wire.
	plain := base64.StdEncoding.EncodeToString([]byte("\x00" + user + "\x00" + password))
	authStanza := fmt.Sprintf(
		`<auth xmlns='urn:ietf:params:xml:ns:xmpp-sasl' mechanism='PLAIN' notwowayauth='1'>%s</auth>`,
		plain,
	)
	if err := c.sendRaw(authStanza); err != nil {
		return fmt.Errorf("failed to send credentials: %w", err)
	}

	for {
		tok, err := dec.Token()
		if err != nil {
			return fmt.Errorf("authentication response error: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if se.Name.Local == "success" {
			c.applyLoginSettings(extractSuccessDetail(dec, se))
			break
		}
		if se.Name.Local == "failure" {
			detail := parseAuthFailure(dec, se)
			return errors.New(detail)
		}
	}

	// Reopen stream after SASL success
	if err := c.openStream(); err != nil {
		return fmt.Errorf("post-auth stream reopen failed: %w", err)
	}
	dec = xml.NewDecoder(c.reader)
	if err := waitForElement(dec, "features"); err != nil {
		return fmt.Errorf("post-auth features failed: %w", err)
	}

	// Resource bind — prefer 'om' (Output Messenger's standard desktop resource so SI file offers
	// addressed to bare/om route directly); fall back to 'om-receiver' if 'om' is already active.
	tryBind := func(resource string) (string, error) {
		bindIQ := fmt.Sprintf(`<iq type='set' id='bind_1'><bind xmlns='urn:ietf:params:xml:ns:xmpp-bind'><resource>%s</resource></bind></iq>`, resource)
		if err := c.sendRaw(bindIQ); err != nil {
			return "", fmt.Errorf("bind send failed: %w", err)
		}
		for {
			tok, err := dec.Token()
			if err != nil {
				return "", fmt.Errorf("bind response failed: %w", err)
			}
			se, ok := tok.(xml.StartElement)
			if !ok {
				continue
			}
			if se.Name.Local == "iq" {
				var iq rawIQ
				if err := dec.DecodeElement(&iq, &se); err != nil {
					return "", fmt.Errorf("bind decode failed: %w", err)
				}
				if iq.Type == "error" {
					return "", errors.New("server rejected resource bind (account may be active elsewhere)")
				}
				if iq.Bind != nil && iq.Bind.JID != "" {
					c.sessionID = strings.TrimSpace(iq.SessionID)
					return iq.Bind.JID, nil
				}
				return "", nil
			}
		}
	}
	boundJID, err := tryBind("om")
	if err != nil {
		boundJID, err = tryBind("om-phoenix")
		if err != nil {
			return err
		}
	}
	if boundJID != "" {
		c.myJID = boundJID
	}
	if c.myJID == "" {
		c.myJID = user + "@a/om"
	}
	logFileRxLine("BIND jid=%s hasSession=%v", c.myJID, c.sessionID != "")

	// Session IQ: Output Messenger awaits the session result before roster/presence.
	if err := c.sendRaw(`<iq type='set' id='sess_1'><session xmlns='urn:ietf:params:xml:ns:xmpp-session'/></iq>`); err != nil {
		return fmt.Errorf("session send failed: %w", err)
	}
	if err := waitForIQResult(dec, "sess_1"); err != nil {
		return err
	}
	// Roster IQ (OM.Client.XMPPClient.RequestRoster: minify & syncpersonalmessage on <iq> trigger pk + cmd='46')
	_ = c.sendRaw(`<iq id='roster_1' type='get' userupdateddate='' groupupdateddate='' refreshdate='' minify='1' syncpersonalmessage='1'><query xmlns='jabber:iq:roster'/></iq>`)
	// Initial presence with Output Messenger's default priority 5
	_ = c.sendRaw(`<presence><priority>5</priority></presence>`)

	// DM pin sync (Actions.RequestPinMessage): server persists DM pins and only
	// echoes them to the sender's own connections. Recipients catch up via this
	// GET on login. Full sync (syncdate='') every login.
	if c.sessionID != "" {
		pinSync := fmt.Sprintf(`<message id='%s' from='%s' type='custom' mt='5' cmd='151' sessionid='%s' mode='GET' syncdate=''/>`, xmlEscape(generateMessageID()), xmlEscape(c.myJID), xmlEscape(c.sessionID))
		_ = c.sendRaw(pinSync)
		// Room list sync (Actions.RequestChatrooms): reply body carries each
		// room's server photo key, which the local DB may not know yet.
		roomSync := fmt.Sprintf(`<message id='%s' from='%s' type='custom' mt='5' cmd='44' sessionid='%s'/>`, xmlEscape(generateMessageID()), xmlEscape(c.myJID), xmlEscape(c.sessionID))
		_ = c.sendRaw(roomSync)
	}

	return nil
}

// RequestReadMessages mirrors Actions.RequestReadMessages (cmd=74 read-state
// sync request): rmtype S/R/A, mid = first id (+"|"+ackUID for A), amid = all ids.
func (c *XMPPClient) RequestReadMessages(rmtype string, ids []string, ackUID int64, syncDate string) error {
	if len(ids) == 0 {
		return nil
	}
	mid := ids[0]
	if rmtype == "A" && ackUID > 0 {
		mid += "|" + strconv.FormatInt(ackUID, 10)
	}
	dtAttr := ""
	if strings.TrimSpace(syncDate) != "" {
		dtAttr = fmt.Sprintf(` dt='%s'`, xmlEscape(strings.TrimSpace(syncDate)))
	}
	stanza := fmt.Sprintf(`<message id='%s' from='%s' type='custom' mt='5' cmd='74' mid='%s' amid='%s' rmtype='%s'%s/>`,
		xmlEscape(generateMessageID()), xmlEscape(c.myJID), xmlEscape(mid), xmlEscape(strings.Join(ids, ",")), xmlEscape(rmtype), dtAttr)
	logFileRxLine("READTX cmd=74 rmtype=%s ids=%d ackUID=%d", rmtype, len(ids), ackUID)
	return c.sendRaw(stanza)
}

func extractSuccessDetail(dec *xml.Decoder, se xml.StartElement) string {
	var succ struct {
		Detail string `xml:"Detail,attr"`
		Text   string `xml:",chardata"`
	}
	_ = dec.DecodeElement(&succ, &se)
	if d := strings.TrimSpace(succ.Detail); d != "" {
		return d
	}
	return strings.TrimSpace(succ.Text)
}

func unescapeDetailField(s string) string {
	s = strings.ReplaceAll(s, ">K>", "^")
	s = strings.ReplaceAll(s, ">P>", "|")
	return s
}

type SelfProfile struct {
	DisplayName     string
	GroupName       string
	Email           string
	Phone           string
	PersonalMessage string
	Title           string
	PhotoKey        string
}

func (c *XMPPClient) SelfDisplayName() string {
	c.roomsMu.Lock()
	defer c.roomsMu.Unlock()
	return c.selfDisplayName
}

func (c *XMPPClient) SelfProfile() SelfProfile {
	c.roomsMu.Lock()
	defer c.roomsMu.Unlock()
	return c.selfProfile
}

// applyLoginSettings parses the SASL success settings string (official
// frmMain.UserAuthenticated, '^'-separated fields).
func (c *XMPPClient) applyLoginSettings(details string) {
	if details == "" {
		return
	}
	f := strings.Split(details, "^")
	at := func(i int) string {
		if i < len(f) {
			return f[i]
		}
		return ""
	}
	prof := SelfProfile{
		DisplayName:     strings.TrimSpace(unescapeDetailField(at(4))),
		GroupName:       strings.TrimSpace(unescapeDetailField(at(5))),
		Email:           strings.TrimSpace(unescapeDetailField(at(7))),
		Phone:           strings.TrimSpace(unescapeDetailField(at(8))),
		PersonalMessage: strings.TrimSpace(unescapeDetailField(at(9))),
		Title:           strings.TrimSpace(unescapeDetailField(at(50))),
		PhotoKey:        strings.TrimSpace(unescapeDetailField(at(64))),
	}
	c.roomsMu.Lock()
	c.selfProfile = prof
	if prof.DisplayName != "" {
		c.selfDisplayName = prof.DisplayName
		if c.selfName == "" || strings.EqualFold(c.selfName, c.username) {
			c.selfName = prof.DisplayName
		}
	}
	c.roomsMu.Unlock()
	if prof.DisplayName != "" {
		upsertOMDBSetting(c.profileDir, "display_name", prof.DisplayName)
	}
	c.displayMobileOnline = at(22) == "1"
	if v := strings.TrimSpace(at(26)); v != "" {
		c.serverVersion = v
		upsertOMDBSetting(c.profileDir, "ServerVersion", v)
	}
	c.saveLogOnServer = at(31) == "1"
	c.ipRangeEnabled = at(36) == "1"
	if n, err := strconv.ParseInt(strings.TrimSpace(at(37)), 10, 64); err == nil {
		c.networkID = n
	}
	logFileRxLine("LOGINSETTINGS ver=%q display=%q group=%q saveLog=%v ipRange=%v displayMobile=%v nid=%d fields=%d", c.serverVersion, c.selfDisplayName, prof.GroupName, c.saveLogOnServer, c.ipRangeEnabled, c.displayMobileOnline, c.networkID, len(f))
}

// AboveVersion mirrors official IsLatestServer (strict >, empty current = false).
func (c *XMPPClient) AboveVersion(v string) bool {
	return compareDottedVersion(c.serverVersion, v) > 0
}

func compareDottedVersion(a, b string) int {
	pa := strings.Split(strings.TrimSpace(a), ".")
	pb := strings.Split(strings.TrimSpace(b), ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var na, nb int
		if i < len(pa) {
			na, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			nb, _ = strconv.Atoi(pb[i])
		}
		if na != nb {
			if na < nb {
				return -1
			}
			return 1
		}
	}
	return 0
}

// RequestActivityLog mirrors ActivityLogHelper.RequestActivityLog (cmd=89):
// mid = "{type}|{messageID}|{userID}|{groupChatKey}|{updatedDate}".
func (c *XMPPClient) RequestActivityLog(typ, msgID string, uid int64, groupKey, updatedDate, syncDate string) error {
	if strings.TrimSpace(msgID) == "" {
		return nil
	}
	uidStr := ""
	if uid > 0 {
		uidStr = strconv.FormatInt(uid, 10)
	}
	mid := fmt.Sprintf("%s|%s|%s|%s|%s", typ, msgID, uidStr, groupKey, updatedDate)
	dtAttr := ""
	if strings.TrimSpace(syncDate) != "" {
		dtAttr = fmt.Sprintf(` dt='%s'`, xmlEscape(strings.TrimSpace(syncDate)))
	}
	stanza := fmt.Sprintf(`<message id='%s' from='%s' type='custom' mt='5' cmd='89' mid='%s'%s/>`,
		xmlEscape(generateMessageID()), xmlEscape(c.myJID), xmlEscape(mid), dtAttr)
	logFileRxLine("READTX cmd=89 type=%s mid=%s", typ, mid)
	return c.sendRaw(stanza)
}

// RequestRoomConfig mirrors ChatRoom.RequestChatRoomConfigurationForm: a
// muc#owner GET for one room; the result IQ is applied by the roomconfig gate.
func (c *XMPPClient) RequestRoomConfig(roomBare string, rsid int64) error {
	bare := bareJID(strings.TrimSpace(roomBare))
	if bare == "" {
		return nil
	}
	rsidAttr := ""
	if rsid > 0 {
		rsidAttr = fmt.Sprintf(` rsid='%d'`, rsid)
	}
	stanza := fmt.Sprintf(`<iq id='OM_%s' from='%s' to='%s' type='get'%s><query xmlns='http://jabber.org/protocol/muc#owner'/></iq>`,
		generateHexID(6), xmlEscape(c.myJID), xmlEscape(bare), rsidAttr)
	logFileRxLine("ROOMCONFIGTX get room=%s rsid=%d", bare, rsid)
	return c.sendRaw(stanza)
}

// RequestGroupAckLog mirrors ChatRoom.RequestAcknowledgedGroupChatMessage (cmd=74, rmtype=GA).
func (c *XMPPClient) RequestGroupAckLog(mid string) error {
	if strings.TrimSpace(mid) == "" {
		return nil
	}
	stanza := fmt.Sprintf(`<message id='%s' from='%s' type='custom' mt='5' cmd='74' mid='%s' rmtype='GA'/>`,
		xmlEscape(generateMessageID()), xmlEscape(c.myJID), xmlEscape(mid))
	logFileRxLine("READTX cmd=74 rmtype=GA")
	return c.sendRaw(stanza)
}

// readStreamFeatures consumes one <stream:features> element and returns the
// local names of its direct children (starttls, register, mechanisms, bind, session).
func readStreamFeatures(dec *xml.Decoder) (map[string]bool, error) {
	features := make(map[string]bool)
	depth := 0
	seen := false
	for {
		tok, err := dec.Token()
		if err != nil {
			return features, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if !seen {
				if t.Name.Local != "features" {
					continue
				}
				seen = true
				depth = 1
				continue
			}
			if depth == 1 {
				features[t.Name.Local] = true
			}
			depth++
		case xml.EndElement:
			if seen {
				depth--
				if depth == 0 {
					return features, nil
				}
			}
		}
	}
}

func waitForIQResult(dec *xml.Decoder, id string) error {
	for {
		tok, err := dec.Token()
		if err != nil {
			return fmt.Errorf("session response failed: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if se.Name.Local != "iq" {
			_ = dec.Skip()
			continue
		}
		var iq rawIQ
		if err := dec.DecodeElement(&iq, &se); err != nil {
			return fmt.Errorf("session decode failed: %w", err)
		}
		if iq.ID != id {
			continue
		}
		if iq.Type == "error" {
			return errors.New("server rejected session establishment")
		}
		return nil
	}
}

func waitForElement(dec *xml.Decoder, localName string) error {
	for {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == localName {
			return dec.Skip()
		}
	}
}

func parseAuthFailure(dec *xml.Decoder, se xml.StartElement) string {
	detail := ""
	for _, a := range se.Attr {
		if strings.EqualFold(a.Name.Local, "Detail") && a.Value != "" {
			detail = a.Value
		}
	}
	var inner struct {
		InnerXML string `xml:",innerxml"`
	}
	_ = dec.DecodeElement(&inner, &se)
	if strings.Contains(inner.InnerXML, "Required Two Way Authentication") {
		return "Server requires Two-Way Authentication (not yet supported)"
	}
	if detail != "" {
		return "Authentication failed: " + detail
	}
	if strings.Contains(inner.InnerXML, "not-authorized") {
		return "Invalid username or password"
	}
	return "Authentication failed"
}

func (c *XMPPClient) keepaliveLoop() {
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			if err := c.sendRaw(" "); err != nil {
				c.handleDisconnect(err)
				return
			}
		}
	}
}

type rawIQ struct {
	Type                string     `xml:"type,attr"`
	ID                  string     `xml:"id,attr"`
	From                string     `xml:"from,attr"`
	To                  string     `xml:"to,attr"`
	Hash                string     `xml:"hash,attr"`
	MessageID           string     `xml:"messageid,attr"`
	ReplyMessageID      string     `xml:"replymessageid,attr"`
	RID                 string     `xml:"rid,attr"`
	DT                  string     `xml:"dt,attr"`
	Chatroom            string     `xml:"chatroom,attr"`
	ChatroomKey         string     `xml:"chatroomkey,attr"`
	FDescription        string     `xml:"fdescription,attr"`
	Ack                 string     `xml:"ack,attr"`
	Silent              string     `xml:"silent,attr"`
	SyncLog             string     `xml:"synclog,attr"`
	UploadProfile       string     `xml:"uploadprofile,attr"`
	UploadRoomProfile   string     `xml:"uploadroomprofile,attr"`
	DownloadProfile     string     `xml:"downloadprofile,attr"`
	DownloadRoomProfile string     `xml:"downloadroomprofile,attr"`
	Offline             string     `xml:"offline,attr"`
	Recorded            string     `xml:"recorded,attr"`
	SessionID           string     `xml:"sid,attr"`
	Enc                 string     `xml:"enc,attr"`
	EncKey              string     `xml:"enckey,attr"`
	EncFileSize         int64      `xml:"encfilesize,attr"`
	Attrs               []xml.Attr `xml:",any,attr"`
	Bind                *rawBind   `xml:"bind"`
	Query               *rawQuery  `xml:"query"`
	SI                  *rawSI     `xml:"si"`
	VCard               *rawVCard   `xml:"vCard"`
	Ping                *struct{}   `xml:"ping"`
	Error               *rawIQError `xml:"error"`
	InnerXML            string      `xml:",innerxml"`
}

type rawIQError struct {
	Type string `xml:"type,attr"`
	Code string `xml:"code,attr"`
	Text string `xml:"text"`
}

type rawVCard struct {
	Nickname    string         `xml:"NICKNAME"`
	GroupName   string         `xml:"GROUPNAME"`
	Title       string         `xml:"TITLE"`
	Email       string         `xml:"EMAIL"`
	EmailUserID string         `xml:"EMAIL>USERID"`
	MobilePhone string         `xml:"MOBILE_PHONE"`
	PhotoKey    string         `xml:"PHOTOKEY"`
	Photo       *rawVCardPhoto `xml:"PHOTO"`
}

type rawVCardPhoto struct {
	Type   string `xml:"TYPE"`
	BinVal string `xml:"BINVAL"`
}

type VCardInfo struct {
	Nickname     string
	GroupName    string
	Title        string
	Email        string
	Phone        string
	PhotoKey     string
	PhotoDataURL string
}

type rawSI struct {
	ID           string     `xml:"id,attr"`
	Profile      string     `xml:"profile,attr"`
	MessageID    string     `xml:"messageid,attr"`
	Chatroom     string     `xml:"chatroom,attr"`
	ChatroomKey  string     `xml:"chatroomkey,attr"`
	FDescription string     `xml:"fdescription,attr"`
	Ack          string     `xml:"ack,attr"`
	EncKey       string     `xml:"enckey,attr"`
	EncFileSize  int64      `xml:"encfilesize,attr"`
	File         *rawSIFile `xml:"file"`
}

type rawSIFile struct {
	Name        string `xml:"name,attr"`
	OrgName     string `xml:"orgname,attr"`
	Size        int64  `xml:"size,attr"`
	EncKey      string `xml:"enckey,attr"`
	EncFileSize int64  `xml:"encfilesize,attr"`
	Desc        string `xml:"desc"`
}

type rawBind struct {
	JID string `xml:"jid"`
}

type rawQuery struct {
	XMLName        xml.Name           `xml:"query"`
	XMLNS          string             `xml:"xmlns,attr"`
	SID            string             `xml:"sid,attr"`
	Action         string             `xml:"action,attr"`
	Status         string             `xml:"status,attr"`
	MsgID          string             `xml:"msg_id,attr"`
	Requester      string             `xml:"requester,attr"`
	IsRoom         string             `xml:"is_room,attr"`
	ChatroomKey    string             `xml:"chatroomkey,attr"`
	Items          []rawRosterItem    `xml:"item"`
	Features       []rawDiscoFeature  `xml:"feature"`
	StreamHosts    []rawStreamHost    `xml:"streamhost"`
	StreamHostUsed *rawStreamHostUsed `xml:"streamhost-used"`
	X              *rawDataForm       `xml:"x"`
}

type rawDataForm struct {
	Type   string     `xml:"type,attr"`
	Fields []rawField `xml:"field"`
}

type rawField struct {
	Var    string   `xml:"var,attr"`
	Values []string `xml:"value"`
}

type rawDiscoFeature struct {
	Var string `xml:"var,attr"`
}

type rawStreamHost struct {
	JID  string `xml:"jid,attr"`
	Host string `xml:"host,attr"`
	Port int    `xml:"port,attr"`
	SSL  string `xml:"ssl,attr"`
	SSL2 string `xml:"ssl2,attr"`
}

type rawStreamHostUsed struct {
	JID string `xml:"jid,attr"`
}

type rawRosterItem struct {
	JID             string   `xml:"jid,attr"`
	Name            string   `xml:"name,attr"`
	Email           string   `xml:"email,attr"`
	Status          string   `xml:"status,attr"`
	PersonalMessage string   `xml:"personalmessage,attr"`
	PMsg            string   `xml:"pmsg,attr"`
	PhotoKey        string   `xml:"pk,attr"`
	Subscription    string   `xml:"subscription,attr"`
	HD              string   `xml:"hd,attr"`
	Pinmsg          string   `xml:"pinmsg,attr"`
	Rank            string   `xml:"rank,attr"`
	Title           string   `xml:"title,attr"`
	Groups          []string `xml:"group"`
}

type rawMessage struct {
	ID             string             `xml:"id,attr"`
	MessageIDAttr  string             `xml:"messageid,attr"`
	From           string             `xml:"from,attr"`
	FU             string             `xml:"fu,attr"`
	RName          string             `xml:"rname,attr"`
	CRoomName      string             `xml:"croomname,attr"`
	FromName       string             `xml:"fromname,attr"`
	Sender         string             `xml:"sender,attr"`
	UserIDAttr     string             `xml:"userid,attr"`
	To             string             `xml:"to,attr"`
	Type           string             `xml:"type,attr"`
	Cmd            string             `xml:"cmd,attr"`
	MT             string             `xml:"mt,attr"`
	Chatroom       string             `xml:"chatroom,attr"`
	Buzz           string             `xml:"buzz,attr"`
	ReplyMessageID string             `xml:"reply_message_id,attr"`
	RID            string             `xml:"rid,attr"`
	DT             string             `xml:"dt,attr"`
	DT2            string             `xml:"dt2,attr"`
	MType          string             `xml:"mtype,attr"`
	IsHTML         string             `xml:"ishtml,attr"`
	FileAttr       string             `xml:"file,attr"`
	FiAttr         string             `xml:"fi,attr"`
	FName          string             `xml:"fname,attr"`
	Size           string             `xml:"size,attr"`
	Hash           string             `xml:"hash,attr"`
	FDescription   string             `xml:"fdescription,attr"`
	Offline        string             `xml:"offline,attr"`
	GCKey          string             `xml:"gckey,attr"`
	F              string             `xml:"f,attr"`
	MTable         string             `xml:"mtable,attr"`
	RM             string             `xml:"rm,attr"`
	Priority       string             `xml:"priority,attr"`
	SyncDate       string             `xml:"syncdate,attr"`
	Mode           string             `xml:"mode,attr"`
	SessionID      string             `xml:"sessionid,attr"`
	ReadUsersAttr  string             `xml:"readusers,attr"`
	VM             string             `xml:"vm,attr"`
	Ack            string             `xml:"ack,attr"`
	RMType         string             `xml:"rmtype,attr"`
	Matched        string             `xml:"matched,attr"`
	LastSyncID     string             `xml:"lastsyncid,attr"`
	LastMsgID      string             `xml:"lastmsgid,attr"`
	NextAfterID    string             `xml:"next_after_id,attr"`
	HasMore        string             `xml:"has_more,attr"`
	SyncLog        string             `xml:"synclog,attr"`
	Amid           string             `xml:"amid,attr"`
	RSID           string             `xml:"rsid,attr"`
	Body           string             `xml:"body"`
	Subject        string             `xml:"subject"`
	XList          []rawXEvent        `xml:"x"`
	Replace        *rawMessageReplace `xml:"replace"`
	Composing      *struct{}          `xml:"composing"`
	Paused         *struct{}          `xml:"paused"`
	Active         *struct{}          `xml:"active"`
	Inactive       *struct{}          `xml:"inactive"`
	Gone           *struct{}          `xml:"gone"`
}

type rawMessageReplace struct {
	ID string `xml:"id,attr"`
}

type rawXInvite struct {
	From   string `xml:"from,attr"`
	To     string `xml:"to,attr"`
	Reason string `xml:"reason"`
}

type rawXEvent struct {
	XMLNS           string      `xml:"xmlns,attr"`
	ID              string      `xml:"id"`
	Reacted         *struct{}   `xml:"reacted"`
	Voted           *struct{}   `xml:"voted"`
	Delivered       *struct{}   `xml:"delivered"`
	ServerDelivered *struct{}   `xml:"serverdelivered"`
	Displayed       *struct{}   `xml:"displayed"`
	Acknowledge     *struct{}   `xml:"acknowledge"`
	Acknowledged    *struct{}   `xml:"acknowledged"`
	Composing       *struct{}   `xml:"composing"`
	Paused          *struct{}   `xml:"paused"`
	Active          *struct{}   `xml:"active"`
	Inactive        *struct{}   `xml:"inactive"`
	Gone            *struct{}   `xml:"gone"`
	Invite          *rawXInvite `xml:"invite"`
}

type rawPresenceX struct {
	XMLNS string `xml:"xmlns,attr"`
	Photo string `xml:"photo"`
}

type rawPresence struct {
	From                string         `xml:"from,attr"`
	Type                string         `xml:"type,attr"`
	Chatroom            string         `xml:"chatroom,attr"`
	Bulk                string         `xml:"bulk,attr"`
	SyncPersonalMessage string         `xml:"syncpersonalmessage,attr"`
	Profile             string         `xml:"profile,attr"`
	TClient             string         `xml:"tclient,attr"`
	NID                 string         `xml:"nid,attr"`
	API                 string         `xml:"api,attr"`
	NSID                string         `xml:"nsid,attr"`
	Received            string         `xml:"received,attr"`
	Show                string         `xml:"show"`
	Status              string         `xml:"status"`
	XList               []rawPresenceX `xml:"x"`
}

func (c *XMPPClient) readLoop() {
	dec := xml.NewDecoder(c.reader)
	for {
		tok, err := dec.Token()
		if err != nil {
			c.handleDisconnect(err)
			return
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "iq":
			var iq rawIQ
			if err := dec.DecodeElement(&iq, &se); err == nil {
				c.handleIQ(iq)
			}
		case "message":
			logGroupWireAttrs("RX", se.Name.Local, se.Attr)
			var m rawMessage
			if err := dec.DecodeElement(&m, &se); err == nil {
				c.handleMessage(m)
			}
		case "presence":
			logGroupWireAttrs("RX", se.Name.Local, se.Attr)
			var p rawPresence
			if err := dec.DecodeElement(&p, &se); err == nil {
				c.handlePresence(p)
			}
		default:
			_ = dec.Skip()
		}
	}
}

// parseRoomConfigIQ extracts a roomconfig event from a muc#owner IQ,
// mirroring official ChatRoom.CreateChatRoom defaults: absent leaveroom
// means true, absent adminonlychat means false.
func parseRoomConfigIQ(iq rawIQ) (XMPPRoomConfigEvent, bool) {
	if iq.Query == nil || iq.Query.XMLNS != "http://jabber.org/protocol/muc#owner" {
		return XMPPRoomConfigEvent{}, false
	}
	ev := XMPPRoomConfigEvent{LeaveRoom: true}
	ev.RoomBare = bareJID(strings.TrimSpace(iq.From))
	if ev.RoomBare == "" {
		ev.RoomBare = bareJID(strings.TrimSpace(iq.To))
	}
	if ev.RoomBare == "" {
		return XMPPRoomConfigEvent{}, false
	}
	attrs := make(map[string]string, len(iq.Attrs))
	for _, at := range iq.Attrs {
		attrs[strings.ToLower(at.Name.Local)] = at.Value
	}
	if v, ok := attrs["leaveroom"]; ok {
		ev.LeaveRoom = v == "1"
	}
	if v, ok := attrs["adminonlychat"]; ok {
		ev.AdminOnly = v == "1"
	}
	if v, ok := attrs["pkey"]; ok {
		pk := strings.TrimSpace(v)
		ev.PhotoKey = &pk
	}
	if v, ok := attrs["pinmsg"]; ok {
		pm := strings.TrimSpace(v)
		ev.PinMessage = &pm
	}
	ev.DT = strings.TrimSpace(iq.DT)
	if v, ok := attrs["notify"]; ok {
		n := v == "1"
		ev.Notify = &n
	}
	ev.RemoteServer = attrs["remoteserver"] == "1"
	if v, ok := attrs["rsid"]; ok {
		ev.RemoteServerID, _ = strconv.ParseInt(strings.TrimSpace(v), 10, 64)
	}
	if iq.Query.X != nil {
		for _, f := range iq.Query.X.Fields {
			name := strings.ToLower(strings.TrimSpace(f.Var))
			vals := make([]string, 0, len(f.Values))
			displays := make(map[string]string)
			for _, v := range f.Values {
				v = strings.TrimSpace(v)
				display := ""
				if parts := strings.SplitN(v, "||", 3); len(parts) >= 2 {
					v = parts[0]
					display = strings.TrimSpace(parts[1])
				}
				if b := bareJID(v); b != "" {
					vals = append(vals, b)
					if display != "" {
						displays[b] = display
					}
				}
			}
			switch {
			case strings.HasSuffix(name, "roomowners"):
				ev.Owners = vals
				if len(displays) > 0 {
					ev.OwnersDisplay = displays
				}
			case strings.HasSuffix(name, "roomadmins"):
				ev.Admins = vals
				if len(displays) > 0 {
					ev.AdminsDisplay = displays
				}
			case strings.HasSuffix(name, "roommembers"):
				ev.Members = vals
				if len(displays) > 0 {
					ev.MembersDisplay = displays
				}
			case strings.HasSuffix(name, "roomname"):
				if len(f.Values) > 0 {
					ev.Name = strings.TrimSpace(f.Values[0])
				}
			}
		}
	}
	return ev, true
}

// replyIQGet answers IQ gets the way official does: disco#info and version
// get Swap-style results, a vCard get returns our own info under a fresh id
// with no to/from, and every other get (ping, disco#items, pubsub) is silent.
func (c *XMPPClient) replyIQGet(iq rawIQ) {
	swapReply := func(inner string) {
		_ = c.sendRaw(fmt.Sprintf(`<iq type='result' id='%s' to='%s' from='%s'>%s</iq>`, xmlEscape(iq.ID), xmlEscape(iq.From), xmlEscape(c.myJID), inner))
	}
	if iq.VCard != nil {
		host, _ := os.Hostname()
		osBit := "32"
		if runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64" {
			osBit = "64"
		}
		_ = c.sendRaw(fmt.Sprintf(
			`<iq type='result' id='%s'><vCard xmlns='vcard-temp'><NICKNAME>%s</NICKNAME><USERNAME>%s</USERNAME><HOSTNAME>%s</HOSTNAME><OS>%s/%s</OS><OSBIT>%s</OSBIT><ROLE></ROLE><VERSION>%s</VERSION></vCard></iq>`,
			xmlEscape("OM_"+generateHexID(6)), xmlEscape(c.getSelfName()), xmlEscape(jidLocalPart(bareJID(c.myJID))), xmlEscape(host), xmlEscape(runtime.GOOS), xmlEscape(runtime.GOARCH), xmlEscape(osBit), xmlEscape(AppVersion),
		))
		return
	}
	if iq.Query == nil {
		return
	}
	switch iq.Query.XMLNS {
	case "http://jabber.org/protocol/disco#info":
		swapReply(`<query xmlns='http://jabber.org/protocol/disco#info'><identity category='client' type='pc'/>` +
			`<feature var='http://jabber.org/protocol/bytestreams'/>` +
			`<feature var='http://jabber.org/protocol/si'/>` +
			`<feature var='http://jabber.org/protocol/si/profile/file-transfer'/>` +
			`<feature var='http://jabber.org/protocol/disco#info'/>` +
			`<feature var='http://jabber.org/protocol/rosterx'/>` +
			`<feature var='http://jabber.org/protocol/muc'/>` +
			`<feature var='http://jabber.org/protocol/chatstates'/>` +
			`<feature var='urn:xmpp:receipts'/>` +
			`<feature var='urn:xmpp:message-correct:0'/>` +
			`</query>`)
	case "jabber:iq:version":
		swapReply(fmt.Sprintf(`<query xmlns='jabber:iq:version'><name>OMClient</name><ver>0.5</ver><os>%s/%s</os></query>`, xmlEscape(runtime.GOOS), xmlEscape(runtime.GOARCH)))
	}
}

func (c *XMPPClient) handleIQ(iq rawIQ) {
	if iq.Type == "set" && (iq.SI != nil || (iq.Query != nil && strings.Contains(iq.Query.XMLNS, "bytestreams"))) {
		siID, fName, fSize := "", "", int64(0)
		if iq.SI != nil {
			siID = iq.SI.ID
			if iq.SI.File != nil {
				fName = iq.SI.File.Name
				fSize = iq.SI.File.Size
			}
		}
		bsSid, bsHosts := "", 0
		if iq.Query != nil {
			bsSid = iq.Query.SID
			bsHosts = len(iq.Query.StreamHosts)
		}
		logFileRxLine("IQIN id=%s from=%s to=%s si=%s file=%s size=%d hash=%s chatroom=%s offline=%s silent=%q synclog=%q uprof=%q enckeyLen=%d encsize=%d bsSid=%s bsHosts=%d", iq.ID, iq.From, iq.To, siID, fName, fSize, iq.Hash, iq.Chatroom, iq.Offline, iq.Silent, iq.SyncLog, iq.UploadProfile, len(iq.EncKey), iq.EncFileSize, bsSid, bsHosts)
	}
	// Roomconfig IQ relayed by the server (another client edited the room):
	// official routes any non-error muc#owner IQ to ChatRoom.CreateChatRoom,
	// including get results consumed by a waiter below.
	if iq.Type != "error" && iq.Query != nil && iq.Query.XMLNS == "http://jabber.org/protocol/muc#owner" {
		if ev, ok := parseRoomConfigIQ(iq); ok && c.cb.OnRoomConfig != nil {
			c.cb.OnRoomConfig(ev)
		}
	}
	if iq.ID != "" {
		c.iqMu.Lock()
		ch, ok := c.iqWaiters[iq.ID]
		if ok {
			delete(c.iqWaiters, iq.ID)
		}
		c.iqMu.Unlock()
		if ok {
			ch <- iq
			return
		}
	}
	if iq.Type == "error" {
		return
	}
	if iq.Type == "set" && iq.SI != nil && iq.SI.File != nil && iq.ID != "" {
		isDownloadProfile := iq.DownloadProfile == "1" || strings.EqualFold(iq.DownloadProfile, "true")
		isDownloadRoomProfile := iq.DownloadRoomProfile == "1" || strings.EqualFold(iq.DownloadRoomProfile, "true")
		// Ignore Output Messenger internal transfers (log sync, profile/room avatar uploads, silent mode)
		// except downloadprofile='1' (user photo ZIP, cmd='102') and
		// downloadroomprofile='1' (room photo ZIP, cmd='115').
		isInternalSI := iq.Silent == "1" || strings.EqualFold(iq.Silent, "true") ||
			iq.SyncLog == "1" || strings.EqualFold(iq.SyncLog, "true") ||
			iq.UploadProfile == "1" || strings.EqualFold(iq.UploadProfile, "true") ||
			iq.UploadRoomProfile == "1" || strings.EqualFold(iq.UploadRoomProfile, "true") ||
			iq.DownloadRoomProfile == "1" || strings.EqualFold(iq.DownloadRoomProfile, "true")
		if isInternalSI && !isDownloadProfile && !isDownloadRoomProfile {
			logFileRxLine("SI DROP internal id=%s from=%s silent=%q synclog=%q uprof=%q", iq.ID, iq.From, iq.Silent, iq.SyncLog, iq.UploadProfile)
			return
		}
		sid := strings.TrimSpace(iq.SI.ID)
		fname := strings.TrimSpace(iq.SI.File.OrgName)
		if fname == "" {
			fname = strings.TrimSpace(iq.SI.File.Name)
		}
		if fname == "" {
			fname = "attachment.bin"
		}
		fname = filepath.Base(fname)
		c.incomingMu.Lock()
		if c.incomingFiles == nil {
			c.incomingFiles = make(map[string]pendingIncomingFile)
		}
		cutoff := time.Now().Add(-10 * time.Minute)
		for k, v := range c.incomingFiles {
			if !v.CreatedAt.IsZero() && v.CreatedAt.Before(cutoff) {
				delete(c.incomingFiles, k)
			}
		}
		siHash := strings.TrimSpace(iq.Hash)
		if siHash == "" {
			targetForHash := strings.TrimSpace(iq.To)
			if targetForHash == "" {
				targetForHash = c.myJID
			}
			sum := sha1.Sum([]byte(sid + iq.From + targetForHash))
			siHash = hex.EncodeToString(sum[:])
		}
		fileDesc := cleanFileDescription(iq.FDescription)
		if fileDesc == "" {
			fileDesc = cleanFileDescription(iq.SI.FDescription)
		}
		if fileDesc == "" {
			fileDesc = cleanFileDescription(iq.SI.File.Desc)
		}
		siMsgID := strings.TrimSpace(iq.SI.MessageID)
		if siMsgID == "" {
			siMsgID = strings.TrimSpace(iq.MessageID)
		}
		siReplyID := strings.TrimSpace(iq.ReplyMessageID)
		if siReplyID == "" {
			siReplyID = strings.TrimSpace(iq.RID)
		}
		isRoom := iq.Chatroom == "1" || iq.SI.Chatroom == "1" || strings.Contains(iq.From, "@conference.")
		roomKey := strings.TrimSpace(iq.ChatroomKey)
		if roomKey == "" {
			roomKey = strings.TrimSpace(iq.SI.ChatroomKey)
		}
		isOffline := iq.Offline == "1" || strings.EqualFold(iq.Offline, "true")
		sessID := strings.TrimSpace(iq.SessionID)
		encKey := strings.TrimSpace(iq.EncKey)
		if encKey == "" {
			encKey = strings.TrimSpace(iq.SI.EncKey)
		}
		if encKey == "" && iq.SI.File != nil {
			encKey = strings.TrimSpace(iq.SI.File.EncKey)
		}
		encSize := iq.EncFileSize
		if encSize <= 0 {
			encSize = iq.SI.EncFileSize
		}
		if encSize <= 0 && iq.SI.File != nil {
			encSize = iq.SI.File.EncFileSize
		}
		// Enforce incoming file auto-accept size & pending-offer caps to prevent disk/RAM DoS.
		maxSize := maxAutoAcceptFileBytes
		if isDownloadProfile || isDownloadRoomProfile {
			maxSize = maxAutoAcceptProfileZipBytes
		}
		if iq.SI.File.Size < 0 || encSize < 0 || iq.SI.File.Size > maxSize || encSize > maxSize+aes.BlockSize || len(c.incomingFiles) >= maxPendingIncomingFiles {
			c.incomingMu.Unlock()
			logFileRxLine("SI REJECT limit id=%s from=%s size=%d encSize=%d pending=%d", iq.ID, iq.From, iq.SI.File.Size, encSize, len(c.incomingFiles))
			_ = c.sendRaw(fmt.Sprintf(
				`<iq type='error' id='%s' to='%s' from='%s'><error type='cancel'><not-acceptable xmlns='urn:ietf:params:xml:ns:xmpp-stanzas'/></error></iq>`,
				xmlEscape(iq.ID), xmlEscape(iq.From), xmlEscape(c.myJID),
			))
			return
		}
		// Self-echo suppression (official Actions.cs:3373-3377 DM / 3294-3298 room):
		// offers originating from our own account in another session (Outpost sending
		// while official Output is also open, or vice versa) must not be downloaded
		// again — the streamer has a single push, so racing the other session is what
		// made the loser hang/time out. The originating session already accepted.
		{
			isDownloadFile := false
			for _, a := range iq.Attrs {
				if a.Name.Local == "downloadfile" {
					isDownloadFile = a.Value == "1" || strings.EqualFold(a.Value, "true")
					break
				}
			}
			if !isDownloadFile && !isDownloadProfile && !isDownloadRoomProfile {
				ownBare := bareJID(c.myJID)
				selfEcho := false
				if isRoom {
					res := ""
					if idx := strings.IndexByte(iq.From, '/'); idx != -1 {
						res = iq.From[idx+1:]
					}
					if sn := c.getSelfName(); sn != "" && res == sn {
						selfEcho = true
					}
				} else if ownBare != "" && strings.EqualFold(bareJID(iq.From), ownBare) && !strings.EqualFold(bareJID(iq.To), ownBare) {
					selfEcho = true
				}
				if selfEcho {
					c.incomingMu.Unlock()
					logFileRxLine("SI SELF-ECHO skip id=%s from=%s to=%s room=%v sid=%s", iq.ID, iq.From, iq.To, isRoom, sid)
					return
				}
			}
		}
		c.incomingFiles[sid] = pendingIncomingFile{
			SID:                   sid,
			Hash:                  siHash,
			FromJID:               iq.From,
			FileName:              fname,
			FileDescription:       fileDesc,
			Size:                  iq.SI.File.Size,
			MessageID:             siMsgID,
			ReplyMessageID:        siReplyID,
			DT:                    strings.TrimSpace(iq.DT),
			IsRoom:                isRoom,
			ChatroomKey:           roomKey,
			NeedAck:               iq.Ack == "1" || iq.SI.Ack == "1",
			IsDownloadProfile:     isDownloadProfile,
			IsDownloadRoomProfile: isDownloadRoomProfile,
			IsOffline:             isOffline,
			SessionID:             sessID,
			EncKey:                encKey,
			EncFileSize:           encSize,
			CreatedAt:             time.Now(),
		}
		c.incomingMu.Unlock()
		logFileRxLine("SI sid=%s hash=%s from=%s room=%v offline=%v size=%d encKeyLen=%d encSize=%d internal=%v", sid, siHash, iq.From, isRoom, isOffline, iq.SI.File.Size, len(encKey), encSize, isInternalSI)

		// Accept XEP-0096 SI file transfer matching OM.File.dll Acceptfile verbatim:
		// server-relayed offline/downloadprofile offers require offline='true' and sid='<sessionId>';
		// chatroom transfers also echo chatroom='1'.
		roomAttr := ""
		if isRoom {
			roomAttr = ` chatroom='1'`
		}
		var accept string
		if isOffline || isDownloadProfile || isDownloadRoomProfile {
			sidAttr := ""
			if sessID != "" {
				sidAttr = fmt.Sprintf(` sid='%s'`, xmlEscape(sessID))
			}
			accept = fmt.Sprintf(
				`<iq id='%s' to='%s' type='result' offline='true'%s%s>`+
					`<si xmlns='http://jabber.org/protocol/si' id='%s'>`+
					`<feature xmlns='http://jabber.org/protocol/feature-neg'>`+
					`<x xmlns='jabber:x:data' type='submit'>`+
					`<field var='stream-method'><value>http://jabber.org/protocol/bytestreams</value></field>`+
					`</x></feature></si></iq>`,
				xmlEscape(iq.ID), xmlEscape(iq.From), roomAttr, sidAttr, xmlEscape(sid),
			)
		} else {
			sidAttr := ""
			if sessID != "" {
				sidAttr = fmt.Sprintf(` sid='%s'`, xmlEscape(sessID))
			}
			accept = fmt.Sprintf(
				`<iq type='result' id='%s' to='%s' from='%s' hash='%s'%s%s>`+
					`<si xmlns='http://jabber.org/protocol/si' id='%s'>`+
					`<feature xmlns='http://jabber.org/protocol/feature-neg'>`+
					`<x xmlns='jabber:x:data' type='submit'>`+
					`<field var='stream-method'><value>http://jabber.org/protocol/bytestreams</value></field>`+
					`</x></feature></si></iq>`,
				xmlEscape(iq.ID), xmlEscape(iq.From), xmlEscape(c.myJID), xmlEscape(siHash), roomAttr, sidAttr, xmlEscape(sid),
			)
		}
		_ = c.sendRaw(accept)
		return
	}
	if iq.Type == "set" && iq.Query != nil && iq.Query.XMLNS == "http://jabber.org/protocol/bytestreams" && iq.ID != "" {
		go c.receiveBytestreamFile(iq)
		return
	}
	if iq.Type == "set" && iq.Query != nil && iq.Query.XMLNS == "outpost:file-fetch" && strings.EqualFold(iq.Query.Action, "serve") {
		if iq.ID != "" {
			_ = c.sendRaw(fmt.Sprintf(`<iq type='result' id='%s' to='%s' from='%s'/>`, xmlEscape(iq.ID), xmlEscape(iq.From), xmlEscape(c.myJID)))
		}
		if c.cb.OnFileFetchServe != nil && strings.TrimSpace(iq.Query.MsgID) != "" && strings.TrimSpace(iq.Query.Requester) != "" {
			go c.cb.OnFileFetchServe(XMPPFileFetchServeEvent{
				MsgID:     strings.TrimSpace(iq.Query.MsgID),
				Requester: strings.TrimSpace(iq.Query.Requester),
				IsRoom:    iq.Query.IsRoom == "1" || strings.EqualFold(iq.Query.IsRoom, "true"),
				RoomKey:   strings.TrimSpace(iq.Query.ChatroomKey),
			})
		}
		return
	}
	if iq.Type == "get" && iq.ID != "" {
		c.replyIQGet(iq)
		return
	}
	if iq.VCard != nil && strings.TrimSpace(iq.VCard.PhotoKey) != "" && iq.From != "" {
		if uid, err := strconv.ParseInt(jidLocalPart(bareJID(iq.From)), 10, 64); err == nil && uid > 0 {
			go func(targetUID int64) {
				_ = c.RequestDownloadProfiles([]int64{targetUID})
			}(uid)
		}
	}
	if iq.Query != nil && (iq.Query.XMLNS == "" || iq.Query.XMLNS == "jabber:iq:roster") && len(iq.Query.Items) > 0 && c.cb.OnRoster != nil {
		contacts := make([]Contact, 0, len(iq.Query.Items))
		for _, it := range iq.Query.Items {
			jid := strings.TrimSpace(it.JID)
			if jid == "" {
				continue
			}
			srvID, _ := strconv.ParseInt(jidLocalPart(jid), 10, 64)
			name := strings.TrimSpace(it.Name)
			if name == "" {
				name = jidLocalPart(jid)
			}
			pmsg := strings.TrimSpace(it.PersonalMessage)
			if pmsg == "" {
				pmsg = strings.TrimSpace(it.PMsg)
			}
			grp := ""
			if len(it.Groups) > 0 {
				grp = strings.TrimSpace(it.Groups[0])
			}
			removed := strings.EqualFold(strings.TrimSpace(it.Subscription), "remove")
			hidden := removed || strings.TrimSpace(it.HD) != ""
			rank, _ := strconv.Atoi(strings.TrimSpace(it.Rank))
			contacts = append(contacts, Contact{
				UserID:          srvID,
				ServerUserID:    srvID,
				UserKey:         bareJID(jid),
				DisplayName:     name,
				GroupName:       grp,
				Email:           strings.TrimSpace(it.Email),
				PersonalMessage: pmsg,
				PinMessage:      strings.TrimSpace(it.Pinmsg),
				Title:           strings.TrimSpace(it.Title),
				Rank:            rank,
				Status:          strings.TrimSpace(it.Status),
				PhotoKey:        strings.TrimSpace(it.PhotoKey),
				IsHidden:        hidden,
				IsActive:        !removed,
			})
		}
		if len(contacts) > 0 {
			c.cb.OnRoster(contacts)
		}
	}
}

func (c *XMPPClient) getPeerFullJID(jid string) string {
	bare := strings.ToLower(bareJID(strings.TrimSpace(jid)))
	if bare == "" {
		return ""
	}
	c.peerResMu.RLock()
	full := c.peerResources[bare]
	c.peerResMu.RUnlock()
	return full
}

func (c *XMPPClient) handlePresence(p rawPresence) {
	if p.From == "" {
		return
	}
	// MUC room member presence: <presence from='room@conference.host/DisplayName' [type='unavailable']/>
	if strings.Contains(p.From, "@conference.") {
		roomBare := bareJID(strings.TrimSpace(p.From))
		nick := ""
		if idx := strings.IndexByte(p.From, '/'); idx != -1 && idx+1 < len(p.From) {
			nick = strings.TrimSpace(p.From[idx+1:])
		}
		if nick == "" {
			nick = jidLocalPart(c.myJID)
		}
		if roomBare != "" && nick != "" && c.cb.OnRoomPresence != nil {
			avail := !strings.EqualFold(strings.TrimSpace(p.Type), "unavailable")
			c.cb.OnRoomPresence(XMPPRoomPresenceEvent{
				RoomJID:   roomBare,
				Nick:      nick,
				Available: avail,
			})
		}
		return
	}
	status := "Online"
	switch strings.ToLower(strings.TrimSpace(p.Type)) {
	case "unavailable":
		if strings.EqualFold(strings.TrimSpace(p.Show), "mobile") {
			status = "Mobile"
		} else {
			status = "Offline"
		}
	case "invisible":
		status = "Invisible"
	default:
		switch strings.ToLower(strings.TrimSpace(p.Show)) {
		case "away":
			status = "Idle"
		case "xa":
			status = "Away"
		case "dnd":
			status = "Busy"
		case "lunch":
			status = "Lunch"
		case "meet":
			status = "Meeting"
		case "mobile":
			status = "Mobile"
		}
	}
	bare := strings.ToLower(bareJID(p.From))
	if bare != "" && strings.Contains(p.From, "/") {
		c.peerResMu.Lock()
		if status == "Offline" {
			if strings.EqualFold(c.peerResources[bare], strings.TrimSpace(p.From)) {
				delete(c.peerResources, bare)
			}
		} else {
			c.peerResources[bare] = strings.TrimSpace(p.From)
		}
		c.peerResMu.Unlock()
	}
	photoKey := ""
	for _, x := range p.XList {
		if x.XMLNS == "vcard-temp:x:update" || strings.TrimSpace(x.Photo) != "" {
			if pk := strings.TrimSpace(x.Photo); pk != "" {
				photoKey = pk
				break
			}
		}
	}
	if c.cb.OnPresence == nil {
		return
	}
	c.cb.OnPresence(XMPPPresenceEvent{
		FromJID:             bareJID(p.From),
		Status:              status,
		StatusText:          unescapePresenceText(strings.TrimSpace(p.Status)),
		PhotoKey:            photoKey,
		Chatroom:            p.Chatroom == "1",
		Bulk:                p.Bulk == "1",
		SyncPersonalMessage: p.SyncPersonalMessage == "1",
		Profile:             p.Profile == "1",
		TClient:             strings.TrimSpace(p.TClient),
		NID:                 strings.TrimSpace(p.NID),
	})
}

// unescapePresenceText reverses official's presence text escaping
// (PresenceReverseReplaceData): >K> stands for ^ and >P> for |.
func unescapePresenceText(s string) string {
	if !strings.Contains(s, ">") {
		return s
	}
	s = strings.ReplaceAll(s, ">K>", "^")
	s = strings.ReplaceAll(s, ">P>", "|")
	return s
}

func mapOMShowStatus(show string) string {
	switch strings.ToLower(strings.TrimSpace(show)) {
	case "false", "0", "offline", "unavailable":
		return "Offline"
	case "away", "idle":
		return "Idle"
	case "xa":
		return "Away"
	case "dnd", "busy":
		return "Busy"
	case "lunch":
		return "Lunch"
	case "meet", "meeting":
		return "Meeting"
	case "f", "mobile":
		return "Mobile"
	case "invisible":
		return "Invisible"
	default:
		return "Online"
	}
}

func (c *XMPPClient) handleMessage(rm rawMessage) {
	// cmd='61' ends an mt='15' history/star sync batch; its rows were already
	// delivered as normal message/star stanzas, so never turn the marker into
	// a message (even if a server sends it with a chat-ish type or body).
	if rm.Cmd == "61" {
		if c.cb.OnBacklogPage != nil {
			nextAfterID, _ := strconv.ParseInt(strings.TrimSpace(rm.NextAfterID), 10, 64)
			c.cb.OnBacklogPage(XMPPBacklogPageEvent{
				NextAfterID: nextAfterID,
				HasMore:     rm.HasMore == "1" || strings.EqualFold(strings.TrimSpace(rm.HasMore), "true"),
				LastMsgID:   strings.TrimSpace(rm.LastMsgID),
				SyncLog:     rm.SyncLog == "1" || strings.EqualFold(strings.TrimSpace(rm.SyncLog), "true"),
			})
		}
		return
	}
	// Read-state sync (official CAD dispatch is by cmd regardless of type):
	// cmd=74 replies and cmd=89 activity log.
	if rm.Cmd == "74" || rm.Cmd == "89" {
		body := strings.TrimSpace(rm.Body)
		logFileRxLine("READRX cmd=%s rmtype=%q matched=%q chatroom=%q from=%s bodyLen=%d", rm.Cmd, rm.RMType, rm.Matched, rm.Chatroom, rm.From, len(body))
		if c.cb.OnReadSync != nil {
			ev := XMPPReadSyncEvent{
				Cmd:        74,
				RMType:     strings.TrimSpace(rm.RMType),
				Matched:    rm.Matched == "1",
				Chatroom:   strings.TrimSpace(rm.Chatroom) != "",
				LastSyncID: strings.TrimSpace(rm.LastSyncID),
			}
			if rm.Cmd == "89" {
				ev.Cmd = 89
			}
			if body != "" {
				for _, ent := range strings.Split(body, ",") {
					ent = strings.TrimSpace(ent)
					if ent == "" {
						continue
					}
					ev.Entries = append(ev.Entries, XMPPReadEntry{Fields: strings.Split(ent, "|")})
				}
			}
			c.cb.OnReadSync(ev)
		}
		return
	}
	if strings.TrimSpace(rm.CRoomName) != "" {
		c.rememberRoomName(bareJID(rm.From), rm.CRoomName)
	}
	// Output Messenger login presence + PhotoKey batch: <message type='custom' mt='5' cmd='46'><body>jid^show^pmsg^photoKey^...|...</body></message>
	if rm.Type == "custom" && rm.Cmd == "46" {
		if strings.TrimSpace(rm.Body) != "" {
			var batch []XMPPPresenceEvent
			for _, rec := range strings.Split(rm.Body, "|") {
				parts := strings.Split(rec, "^")
				if len(parts) < 1 {
					continue
				}
				fullJID := strings.TrimSpace(parts[0])
				if fullJID == "" {
					continue
				}
				if !strings.Contains(fullJID, "@") {
					if dom := jidDomain(c.myJID); dom != "" {
						if slash := strings.IndexByte(fullJID, '/'); slash >= 0 {
							fullJID = fullJID[:slash] + "@" + dom + fullJID[slash:]
						} else {
							fullJID = fullJID + "@" + dom
						}
					}
				}
				bare := bareJID(fullJID)
				if bare == "" || !strings.Contains(bare, "@") {
					continue
				}
				if strings.Contains(fullJID, "/") {
					c.peerResMu.Lock()
					c.peerResources[strings.ToLower(bare)] = fullJID
					c.peerResMu.Unlock()
				}
				show := ""
				pmsg := ""
				pk := ""
				nid := ""
				tclient := ""
				if len(parts) > 1 {
					show = strings.TrimSpace(parts[1])
				}
				if len(parts) > 2 {
					pmsg = unescapePresenceText(strings.TrimSpace(parts[2]))
				}
				if len(parts) > 3 {
					pk = strings.TrimSpace(parts[3])
				}
				if len(parts) > 4 {
					nid = strings.TrimSpace(parts[4])
				}
				if len(parts) > 5 {
					tclient = strings.TrimSpace(parts[5])
				}
				batch = append(batch, XMPPPresenceEvent{
					FromJID:    bare,
					Status:     mapOMShowStatus(show),
					StatusText: pmsg,
					PhotoKey:   pk,
					Bulk:       true,
					NID:        nid,
					TClient:    tclient,
				})
			}
			if c.cb.OnPresenceSnapshot != nil {
				c.cb.OnPresenceSnapshot(batch)
			} else if c.cb.OnPresence != nil {
				for _, ev := range batch {
					c.cb.OnPresence(ev)
				}
			}
		}
		return
	}

	// Room photo changed broadcast (ChatRoomProfileHelper): custom mt='3' cmd='114',
	// body is the new photoKey, From is room/uploader.
	if rm.Type == "custom" && rm.Cmd == "114" {
		if c.cb.OnRoomPhotoKey != nil {
			if roomBare := bareJID(strings.TrimSpace(rm.From)); roomBare != "" {
				rsid64, _ := strconv.ParseInt(strings.TrimSpace(rm.RSID), 10, 64)
				c.cb.OnRoomPhotoKey(roomBare, strings.TrimSpace(rm.Body), rsid64)
			}
		}
		return
	}

	// Room list sync reply (cmd='44'): body is comma-separated
	// "roomKey|updatedDate|photoKey|lastMsgDate" entries (empty when user has no rooms).
	if rm.Type == "custom" && rm.Cmd == "44" {
		if c.cb.OnRoomListSync != nil {
			rsid64, _ := strconv.ParseInt(strings.TrimSpace(rm.RSID), 10, 64)
			c.cb.OnRoomListSync(rm.Body, rsid64)
		}
		return
	}

	// Pin handling mirrors Actions.UpdatePinMessageFromServer (DM cmd151) and
	// ProcessPinMessage (room cmd142). Official checks the live single-pin
	// relay (mode='Add') before the sync-list shape, so do the same: a live
	// relay carrying a syncdate attr must not be swallowed by the list branch.
	if rm.Cmd == "142" || rm.Cmd == "151" {
		body := strings.TrimSpace(rm.Body)
		logFileRxLine("PINRX cmd=%s type=%s from=%s to=%s mode=%q chatroom=%q syncdate=%q bodyLen=%d", rm.Cmd, rm.Type, rm.From, rm.To, rm.Mode, rm.Chatroom, rm.SyncDate, len(body))
		if rm.Type != "custom" {
			return
		}
		fromBare := bareJID(strings.TrimSpace(rm.From))
		toBare := bareJID(strings.TrimSpace(rm.To))
		myBare := bareJID(c.myJID)
		if rm.Cmd == "142" {
			// Room pin: official keys it by msg.From.Bare (the room). Fall back
			// to To when From is a user and To is the conference JID (own echo).
			roomBare := fromBare
			if !strings.Contains(roomBare, "@conference.") && strings.Contains(toBare, "@conference.") {
				roomBare = toBare
			}
			if roomBare != "" && c.cb.OnPinMessage != nil {
				c.cb.OnPinMessage(XMPPPinEvent{FromJID: roomBare, PinMessage: body, IsRoom: true})
			}
			return
		}
		// DM cmd151 sync-list reply (login GET response): JSON array of
		// {pin_id,user_id,pin_user_id,Message,modified_date} items.
		if strings.HasPrefix(body, "[") {
			if c.cb.OnPinMessage != nil {
				var items []struct {
					PinID     int64  `json:"pin_id"`
					UserID    int64  `json:"user_id"`
					PinUserID int64  `json:"pin_user_id"`
					Message   string `json:"Message"`
				}
				if err := json.Unmarshal([]byte(body), &items); err == nil {
					myUID, _ := strconv.ParseInt(jidLocalPart(myBare), 10, 64)
					domain := "a"
					if idx := strings.IndexByte(myBare, '@'); idx != -1 && idx+1 < len(myBare) {
						domain = myBare[idx+1:]
					}
					for _, it := range items {
						otherUID := it.UserID
						if it.UserID == myUID {
							otherUID = it.PinUserID
						}
						if otherUID <= 0 {
							continue
						}
						c.cb.OnPinMessage(XMPPPinEvent{
							FromJID:    fmt.Sprintf("%d@%s", otherUID, domain),
							PinMessage: strings.TrimSpace(it.Message),
							IsRoom:     false,
							SyncDate:   strings.TrimSpace(rm.SyncDate),
						})
					}
				}
			}
			return
		}
		if body == "" && rm.Mode == "GET" {
			return
		}
		// Live single DM pin. Sender's own echo: From is self, party is in To.
		evFrom := fromBare
		if strings.EqualFold(fromBare, myBare) && toBare != "" {
			evFrom = toBare
		}
		if evFrom != "" && c.cb.OnPinMessage != nil {
			c.cb.OnPinMessage(XMPPPinEvent{FromJID: evFrom, PinMessage: body, IsRoom: false})
		}
		return
	}

	// Output Messenger star broadcast: <message type='star' id='<msgID>' mtype='...' dt='...' fi='1'>body</message>
	// Empty body = unstar. Mirror StarredMessagesHelper.ParseMessage.
	if rm.Type == "star" {
		fromBare := bareJID(strings.TrimSpace(rm.From))
		if fromBare != "" && c.cb.OnStarMessage != nil {
			c.cb.OnStarMessage(XMPPStarEvent{
				FromJID:   fromBare,
				MessageID: strings.TrimSpace(rm.ID),
				Body:      rm.Body,
				MType:     rm.MType,
				DT:        rm.DT,
				IsFile:    rm.FileAttr == "1" || rm.FiAttr == "1",
				IsRoom:    rm.Chatroom == "1" || strings.Contains(fromBare, "@conference."),
			})
		}
		return
	}

	bareFrom := bareJID(strings.TrimSpace(rm.From))
	// Ignore server-internal sync/control stanzas (no user/room JID)
	if bareFrom == "" || !strings.Contains(bareFrom, "@") {
		return
	}

	// Incoming MUC groupchat invite: <message from='room@conference.a'><x xmlns='http://jabber.org/protocol/muc#user'><invite from='...'/></x></message>
	for _, x := range rm.XList {
		if x.Invite != nil && (x.XMLNS == "http://jabber.org/protocol/muc#user" || strings.Contains(bareFrom, "@conference.")) {
			go func(rJID string) {
				_ = c.EnsureJoinedRoom(rJID)
			}(bareFrom)
			if c.cb.OnRoomInvite != nil {
				c.cb.OnRoomInvite(XMPPRoomInviteEvent{
					RoomJID:    bareFrom,
					InviterJID: bareJID(strings.TrimSpace(x.Invite.From)),
					Reason:     strings.TrimSpace(x.Invite.Reason),
				})
			}
			return
		}
	}

	isRoom := rm.Type == "groupchat" || rm.Chatroom == "1" || strings.Contains(rm.From, "@conference.") || strings.TrimSpace(rm.GCKey) != ""
	if !isRoom && strings.Contains(rm.From, "/") {
		c.peerResMu.Lock()
		c.peerResources[strings.ToLower(bareFrom)] = strings.TrimSpace(rm.From)
		c.peerResMu.Unlock()
	}

	// Handle x:event stanzas (reactions, acks, receipts/seen, typing) BEFORE rm.Type filtering
	// and iterate all <x> children so a sibling <x xmlns='jabber:x:delay'> never hides <x xmlns='jabber:x:event'>.
	hasAckReq := false
	for _, xe := range rm.XList {
		if xe.Acknowledge != nil {
			hasAckReq = true
			if xe.ID != "" && c.cb.OnAckRequest != nil {
				c.cb.OnAckRequest(XMPPAckEvent{
					FromJID:   rm.From,
					ChatKey:   bareFrom,
					MessageID: xe.ID,
					IsRoom:    isRoom,
				})
			}
			if rm.Body == "" && xe.ID != "" {
				return
			}
		}
		if xe.Reacted != nil && xe.ID != "" {
			if c.cb.OnReaction != nil {
				reactorName := ""
				if isRoom {
					reactorName = roomActorLabel(rm.From, rm.FU)
				}
				c.cb.OnReaction(XMPPReactionEvent{
					FromJID:     rm.From,
					ChatKey:     bareFrom,
					MessageID:   xe.ID,
					Emoji:       rm.RM,
					IsRoom:      isRoom,
					ReactorName: reactorName,
					ActorID:     strings.TrimSpace(rm.FU),
				})
			}
			if rm.Body == "" {
				return
			}
		}
		if xe.Acknowledged != nil && xe.ID != "" {
			if c.cb.OnAck != nil {
				c.cb.OnAck(XMPPAckEvent{
					FromJID:   rm.From,
					ChatKey:   bareFrom,
					MessageID: xe.ID,
					IsRoom:    isRoom,
				})
			}
			if rm.Body == "" {
				return
			}
		}
		if (xe.Delivered != nil || xe.ServerDelivered != nil || xe.Displayed != nil) && xe.ID != "" {
			logFileRxLine("RECEIPT from=%s fu=%s room=%v deliv=%v srvdeliv=%v disp=%v id=%s", rm.From, rm.FU, isRoom, xe.Delivered != nil, xe.ServerDelivered != nil, xe.Displayed != nil, xe.ID)
			if c.cb.OnReceipt != nil {
				readerNick := ""
				if isRoom {
					readerNick = roomActorLabel(rm.From, rm.FU)
				}
				// Output Messenger's SendDisplayedReport batches multiple IDs comma-separated in <id>
				for _, rawID := range strings.Split(xe.ID, ",") {
					id := strings.TrimSpace(rawID)
					if id == "" {
						continue
					}
					c.cb.OnReceipt(XMPPReceiptEvent{
						MessageID:       id,
						FromJID:         bareFrom,
						ReaderName:      readerNick,
						Delivered:       xe.Delivered != nil,
						ServerDelivered: xe.ServerDelivered != nil,
						Displayed:       xe.Displayed != nil,
					})
				}
			}
			if rm.Body == "" {
				return
			}
		}
		if xe.Composing != nil && rm.Body == "" {
			if c.cb.OnTyping != nil {
				senderNick := roomSenderName(rm, isRoom)
				sn := strings.TrimSpace(c.getSelfName())
				if !(isRoom && senderNick != "" && sn != "" && strings.EqualFold(senderNick, sn)) {
					c.cb.OnTyping(XMPPTypingEvent{FromJID: bareFrom, SenderName: senderNick, IsRoom: isRoom, Typing: true})
				}
			}
			return
		}
		if (xe.Paused != nil || xe.Active != nil || xe.Inactive != nil || xe.Gone != nil) && rm.Body == "" {
			if c.cb.OnTyping != nil {
				senderNick := roomSenderName(rm, isRoom)
				sn := strings.TrimSpace(c.getSelfName())
				isSelf := isRoom && senderNick != "" && sn != "" && strings.EqualFold(senderNick, sn)
				if !isSelf {
					c.cb.OnTyping(XMPPTypingEvent{FromJID: bareFrom, SenderName: senderNick, IsRoom: isRoom, Typing: false})
				}
			}
			return
		}
	}

	if rm.Composing != nil && rm.Body == "" {
		if c.cb.OnTyping != nil {
			senderNick := roomSenderName(rm, isRoom)
			sn := strings.TrimSpace(c.getSelfName())
			if !(isRoom && senderNick != "" && sn != "" && strings.EqualFold(senderNick, sn)) {
				c.cb.OnTyping(XMPPTypingEvent{FromJID: bareFrom, SenderName: senderNick, IsRoom: isRoom, Typing: true})
			}
		}
		return
	}
	if (rm.Paused != nil || rm.Active != nil || rm.Inactive != nil || rm.Gone != nil) && rm.Body == "" {
		if c.cb.OnTyping != nil {
			senderNick := roomSenderName(rm, isRoom)
			c.cb.OnTyping(XMPPTypingEvent{FromJID: bareFrom, SenderName: senderNick, IsRoom: isRoom, Typing: false})
		}
		return
	}

	if rm.Type != "" && rm.Type != "chat" && rm.Type != "groupchat" && rm.Type != "normal" {
		return
	}

	// XEP-0308 Message Correction / Unsend (Output Messenger sends empty body for delete)
	if rm.Replace != nil && strings.TrimSpace(rm.Replace.ID) != "" {
		if c.cb.OnReplace != nil {
			c.cb.OnReplace(XMPPReplaceEvent{
				FromJID:   rm.From,
				ChatKey:   bareFrom,
				MessageID: strings.TrimSpace(rm.Replace.ID),
				NewBody:   rm.Body,
				Table:     strings.TrimSpace(rm.MTable),
				IsRoom:    isRoom,
				IsDelete:  strings.TrimSpace(rm.Body) == "",
			})
		}
		return
	}

	if rm.Type == "normal" {
		return
	}

	body := rm.Body
	if body == "" && rm.Buzz != "1" {
		// Output Messenger SendChatNotification sends a bare empty <message type='chat|groupchat'/>
		// Output Messenger sends an empty <message type='chat|groupchat'/> as its typing indicator.
		// For groupchats, the server stamps mt='5' and echoes our own typing stanza back within ~15-150ms without 'fu'.
		if (rm.Type == "chat" || rm.Type == "groupchat") &&
			rm.Subject == "" && len(rm.XList) == 0 && rm.Replace == nil &&
			(rm.MT == "" || (isRoom && rm.MT == "5")) && rm.Cmd == "" && rm.FileAttr == "" &&
			bareFrom != "" && !strings.EqualFold(bareFrom, bareJID(c.myJID)) {
			if c.cb.OnTyping != nil {
				senderNick := roomSenderName(rm, isRoom)
				isSelfEcho := false
				if isRoom {
					myUID := jidLocalPart(c.myJID)
					sn := strings.TrimSpace(c.getSelfName())
					if senderNick != "" && ((sn != "" && strings.EqualFold(senderNick, sn)) || (myUID != "" && strings.EqualFold(senderNick, myUID))) {
						isSelfEcho = true
					} else if senderNick == "" {
						c.roomsMu.Lock()
						lastSent := c.lastRoomTypingSent[strings.ToLower(bareFrom)]
						c.roomsMu.Unlock()
						if !lastSent.IsZero() && time.Since(lastSent) < 500*time.Millisecond {
							isSelfEcho = true
						}
					}
				}
				if !isSelfEcho {
					c.cb.OnTyping(XMPPTypingEvent{FromJID: bareFrom, SenderName: senderNick, IsRoom: isRoom, Typing: true})
				}
			}
		}
		return
	}
	if rm.Buzz == "1" && body == "" {
		body = "BUZZ!"
	}

	msgTime := time.Now()
	offlineRow := strings.EqualFold(strings.TrimSpace(rm.Offline), "true") || strings.TrimSpace(rm.Offline) == "1"
	isBacklog := offlineRow
	if dtStr := strings.TrimSpace(rm.DT); dtStr != "" {
		for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05"} {
			if parsed, err := time.ParseInLocation(layout, dtStr, time.UTC); err == nil {
				msgTime = parsed.Local()
				if time.Since(msgTime) > 90*time.Second {
					isBacklog = true
				}
				break
			}
		}
	}

	msgID := strings.TrimSpace(rm.MessageIDAttr)
	if msgID == "" {
		msgID = strings.TrimSpace(rm.ID)
	}
	if msgID == "" {
		msgID = generateMessageID()
	}
	if isMisparsedStarLogMessage(msgID, body) {
		logFileRxLine("STARLOG-SKIP id=%s from=%s", msgID, rm.From)
		return
	}

	replyID := strings.TrimSpace(rm.ReplyMessageID)
	if replyID == "" {
		replyID = strings.TrimSpace(rm.RID)
	}

	bareTo := bareJID(strings.TrimSpace(rm.To))
	isOutgoing := strings.EqualFold(bareFrom, bareJID(c.myJID))

	// For MUC groupchat, Output Messenger's server sends from='<roomBare>' and puts the sender's
	// ServerUserID in attribute fu='<uid>' (or occasionally '/<nick>' on MUC resource).
	selfName := c.getSelfName()
	senderName := jidLocalPart(rm.From)
	if isRoom {
		if idx := strings.IndexByte(rm.From, '/'); idx != -1 && idx+1 < len(rm.From) {
			senderName = strings.TrimSpace(rm.From[idx+1:])
		} else if fu := strings.TrimSpace(rm.FU); fu != "" {
			senderName = fu
		} else if fn := strings.TrimSpace(rm.FromName); fn != "" {
			senderName = fn
		} else if sn := strings.TrimSpace(rm.Sender); sn != "" {
			senderName = sn
		} else if uid := strings.TrimSpace(rm.UserIDAttr); uid != "" {
			senderName = uid
		}
		myUID := jidLocalPart(c.myJID)
		if !isOutgoing && ((myUID != "" && strings.EqualFold(strings.TrimSpace(senderName), myUID)) ||
			(selfName != "" && strings.EqualFold(strings.TrimSpace(senderName), strings.TrimSpace(selfName)))) {
			isOutgoing = true
		}
	}
	if isOutgoing {
		senderName = selfName
	}

	// Vote tally stanza: <message ... vm='<vote>'> with an empty body updates
	// voted_users on the target message instead of adding a blank bubble.
	if vote := strings.TrimSpace(rm.VM); vote != "" && strings.TrimSpace(body) == "" && !isOutgoing {
		voteID := ""
		for _, xe := range rm.XList {
			if xe.Voted != nil && strings.TrimSpace(xe.ID) != "" {
				voteID = strings.TrimSpace(xe.ID)
				break
			}
		}
		if voteID != "" {
			go updateOMLogVote(c.profileDir, c.username, "M"+msgTime.Format("200601"), voteID, vote)
		}
		logFileRxLine("VOTERX from=%s id=%s vm=%s", rm.From, voteID, vote)
		return
	}

	peerJID := bareFrom
	if isOutgoing && !isRoom && bareTo != "" {
		peerJID = bareTo
	}
	srvID, _ := strconv.ParseInt(jidLocalPart(peerJID), 10, 64)
	rsidVal, _ := strconv.ParseInt(strings.TrimSpace(rm.RSID), 10, 64)

	msg := Message{
		Table:             "M" + msgTime.Format("200601"),
		LogID:             nextLiveLogID(),
		Date:              msgTime.Format("2006-01-02"),
		Time:              msgTime.Format("15:04:05"),
		UserID:            srvID,
		Type:              "R",
		From:              senderName,
		To:                selfName,
		ChatKey:           peerJID,
		GroupChatKey:      "",
		IsChatroom:        isRoom,
		IsOutgoing:        isOutgoing,
		IsHTML:            rm.IsHTML == "1",
		IsFile:            rm.FileAttr == "1" || rm.FiAttr == "1",
		FileName:          strings.TrimSpace(rm.FName),
		FileSize:          formatBytesLabel(strings.TrimSpace(rm.Size)),
		FileDescription:   cleanFileDescription(rm.FDescription),
		MessageID:         msgID,
		ReplyMessageID:    replyID,
		Message:           body,
		Subject:           rm.Subject,
		Priority:          rm.Priority,
		IsBuzz:            rm.Buzz == "1" || strings.EqualFold(strings.TrimSpace(body), "BUZZ!"),
		IsAcknowledgement: hasAckReq || rm.Ack != "",
		IsServerDelivered: isOutgoing,
		RemoteServerID:    rsidVal,
		VotedUsers:        strings.TrimSpace(rm.VM),
		ReadUsers:         strings.TrimSpace(rm.ReadUsersAttr),
		IsUnread:          !isOutgoing && !isRoom && !isBacklog,
	}
	if isOutgoing {
		msg.Type = "S"
	}
	if isRoom {
		roomKey := bareJID(strings.TrimSpace(rm.GCKey))
		if roomKey == "" {
			roomKey = bareFrom
			if !strings.Contains(roomKey, "@conference.") && strings.Contains(bareTo, "@conference.") {
				roomKey = bareTo
			}
			if !strings.Contains(roomKey, "@conference.") {
				if f := bareJID(strings.TrimSpace(rm.F)); strings.Contains(f, "@") {
					roomKey = f
				}
			}
		}
		msg.ChatKey = roomKey
		msg.GroupChatKey = roomKey
		msg.ConvoKey = "room:" + roomKey
		if rn := strings.TrimSpace(rm.RName); rn != "" {
			msg.Room = rn
		}
	}

	// Send delivery receipt back for live incoming DMs (skip for historical backlog)
	if !msg.IsOutgoing && !isRoom && !isBacklog && msgID != "" {
		_ = c.sendRaw(fmt.Sprintf(
			`<message to='%s' from='%s' type='chat'><x xmlns='jabber:x:event'><delivered/><id>%s</id></x></message>`,
			xmlEscape(bareFrom), xmlEscape(c.myJID), xmlEscape(msgID),
		))
	}

	if c.cb.OnMessage != nil {
		c.cb.OnMessage(msg)
	}
}

func (c *XMPPClient) SetSelfName(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	c.roomsMu.Lock()
	prev := c.selfName
	c.selfName = name
	var rejoin []string
	if !strings.EqualFold(prev, name) {
		for rk, joinedNick := range c.joinedRooms {
			if !strings.EqualFold(joinedNick, name) {
				rejoin = append(rejoin, rk)
			}
		}
	}
	c.roomsMu.Unlock()
	for _, rk := range rejoin {
		go func(room string) {
			_ = c.EnsureJoinedRoom(room)
		}(rk)
	}
}

// EnsureJoinedRoom sends Output Messenger's MUC room join <presence> (ExtendsGroupChat.EnterRoom)
// once per session per room (or again if selfName updated after roster load).
func (c *XMPPClient) rememberRoomName(roomJID, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	key := strings.ToLower(bareJID(roomJID))
	if key == "" {
		return
	}
	c.roomsMu.Lock()
	if c.roomNames == nil {
		c.roomNames = make(map[string]string)
	}
	c.roomNames[key] = name
	c.roomsMu.Unlock()
}

func (c *XMPPClient) roomNameFor(roomJID string) string {
	key := strings.ToLower(bareJID(roomJID))
	c.roomsMu.Lock()
	defer c.roomsMu.Unlock()
	return c.roomNames[key]
}

func (c *XMPPClient) EnsureJoinedRoom(roomJID string) error {
	bare := bareJID(strings.TrimSpace(roomJID))
	if bare == "" {
		return nil
	}
	key := strings.ToLower(bare)
	c.roomsMu.Lock()
	nick := strings.TrimSpace(c.selfName)
	if nick == "" {
		nick = jidLocalPart(c.myJID)
	}
	if nick == "" {
		nick = "User"
	}
	if c.joinedRooms != nil && strings.EqualFold(c.joinedRooms[key], nick) {
		c.roomsMu.Unlock()
		return nil
	}
	if c.joinedRooms == nil {
		c.joinedRooms = make(map[string]string)
	}
	c.joinedRooms[key] = nick
	c.roomsMu.Unlock()

	extra := ""
	if name := c.roomNameFor(bare); name != "" {
		extra = fmt.Sprintf(` chatroom='1' chatroomname='%s'`, xmlEscape(name))
	}
	stanza := fmt.Sprintf(
		`<presence to='%s/%s'%s minify='1'><x xmlns='http://jabber.org/protocol/muc'/></presence>`,
		xmlEscape(bare), xmlEscape(nick), extra,
	)
	if err := c.sendRaw(stanza); err != nil {
		c.roomsMu.Lock()
		delete(c.joinedRooms, key)
		c.roomsMu.Unlock()
		return err
	}
	// Give the server a brief moment to register room membership before sending the first stanza
	time.Sleep(120 * time.Millisecond)
	return nil
}

type GroupInviteTarget struct {
	JID         string
	DisplayName string
}

// SendChatRoomForm mirrors Output Messenger's ChatRoom.SendChatRoomForm (XEP-0045 muc#owner roomconfig IQ).
// Used for both creating a named group/chatroom and renaming/updating membership on the server.
func (c *XMPPClient) SendChatRoomForm(roomJID, roomName string, owners, admins, members []string, adminOnly, allowLeave bool) error {
	return c.SubmitRoomSettingsForm(roomJID, roomName, owners, admins, members, adminOnly, allowLeave, false, true)
}

// SubmitRoomSettingsForm mirrors the Edit Chat Room save (frmCustomGroups.SubmitChatRoomForm):
// same muc#owner IQ plus notify/adminonlychat/leaveroom attrs and optional pkey=” photo removal.
func (c *XMPPClient) SubmitRoomSettingsForm(roomJID, roomName string, owners, admins, members []string, adminOnly, allowLeave, clearPhoto, withEditAttrs bool) error {
	bare := bareJID(strings.TrimSpace(roomJID))
	if bare == "" {
		return errors.New("missing room JID")
	}
	id := "rc_" + generateHexID(6)
	dt := time.Now().UTC().Format("2006-01-02 15:04:05")
	buildField := func(varName string, vals []string) string {
		var b strings.Builder
		fmt.Fprintf(&b, "<field var='%s'>", xmlEscape(varName))
		for _, v := range vals {
			v = strings.TrimSpace(v)
			if v != "" {
				fmt.Fprintf(&b, "<value>%s</value>", xmlEscape(v))
			}
		}
		b.WriteString("</field>")
		return b.String()
	}
	cbit := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	editAttrs := ""
	if withEditAttrs {
		editAttrs = fmt.Sprintf(" notify='1' adminonlychat='%s' leaveroom='%s'", cbit(adminOnly), cbit(allowLeave))
		if clearPhoto {
			editAttrs += " pkey=''"
		}
	}
	stanza := fmt.Sprintf(
		`<iq id='%s' from='%s' to='%s' type='set' dt='%s'%s>`+
			`<query xmlns='http://jabber.org/protocol/muc#owner'>`+
			`<x xmlns='jabber:x:data' type='submit'>`+
			`<field var='FORM_TYPE'><value>http://jabber.org/protocol/muc#roomconfig</value></field>`+
			`<field var='muc#roomconfig_roomname'><value>%s</value></field>`+
			`%s%s%s`+
			`</x></query></iq>`,
		xmlEscape(id), xmlEscape(c.myJID), xmlEscape(bare), xmlEscape(dt), editAttrs,
		xmlEscape(strings.TrimSpace(roomName)),
		buildField("muc#roomconfig_roomowners", owners),
		buildField("muc#roomconfig_roomadmins", admins),
		buildField("muc#roomconfig_roommembers", members),
	)
	return c.sendRaw(stanza)
}

// CreateGroupChat mirrors Output Messenger's CreateRoomKey + EnterRoom + SendChatRoomForm + SendGroupChatUsersToServer (cmd='80') + InviteUser.
func (c *XMPPClient) CreateGroupChat(roomJID, roomName, ownerID string, memberUserIDs []string, targets []GroupInviteTarget) error {
	bare := bareJID(strings.TrimSpace(roomJID))
	if bare == "" {
		return errors.New("missing room JID")
	}
	nick := strings.TrimSpace(c.getSelfName())
	if nick == "" {
		nick = jidLocalPart(c.myJID)
	}
	if nick == "" {
		nick = "User"
	}
	// 1. Enter room as owner (matching Output Messenger's ExtendsGroupChat.EnterRoom — no from attr)
	joinStanza := fmt.Sprintf(
		`<presence to='%s/%s' owner='1' chatroom='1' chatroomname='%s' minify='1'><x xmlns='http://jabber.org/protocol/muc'/></presence>`,
		xmlEscape(bare), xmlEscape(nick), xmlEscape(strings.TrimSpace(roomName)),
	)
	c.rememberRoomName(bare, roomName)
	if err := c.sendRaw(joinStanza); err != nil {
		return err
	}
	c.roomsMu.Lock()
	if c.joinedRooms == nil {
		c.joinedRooms = make(map[string]string)
	}
	c.joinedRooms[strings.ToLower(bare)] = nick
	c.roomsMu.Unlock()
	time.Sleep(150 * time.Millisecond)

	// 2. Submit XEP-0045 muc#owner roomconfig form so Output Messenger Server registers the room name & members
	memberJIDs := make([]string, 0, len(targets))
	for _, t := range targets {
		if j := bareJID(strings.TrimSpace(t.JID)); j != "" && !strings.EqualFold(j, bareJID(c.myJID)) {
			memberJIDs = append(memberJIDs, j)
		}
	}
	_ = c.SendChatRoomForm(bare, roomName, []string{bareJID(c.myJID)}, nil, memberJIDs, false, true)

	// 3. Send XEP-0045 MUC <invite> to each member
	for _, t := range targets {
		toBare := bareJID(strings.TrimSpace(t.JID))
		if toBare == "" || strings.EqualFold(toBare, bareJID(c.myJID)) {
			continue
		}
		invStanza := fmt.Sprintf(
			`<message to='%s'><x xmlns='http://jabber.org/protocol/muc#user'><invite to='%s' from='%s' dname='%s'><reason/></invite></x></message>`,
			xmlEscape(bare), xmlEscape(toBare), xmlEscape(c.myJID), xmlEscape(strings.TrimSpace(t.DisplayName)),
		)
		_ = c.sendRaw(invStanza)
	}
	return nil
}

// RemoveGroupChatMember mirrors Output Messenger's Actions.RemoveUserChat (XEP-0045 muc#admin role='none' kick).
func (c *XMPPClient) RemoveGroupChatMember(roomJID, memberNick string) error {
	bare := bareJID(strings.TrimSpace(roomJID))
	if bare == "" {
		return errors.New("missing room JID")
	}
	nick := strings.TrimSpace(c.getSelfName())
	if nick == "" {
		nick = jidLocalPart(c.myJID)
	}
	id := "rm_" + generateHexID(6)
	stanza := fmt.Sprintf(
		`<iq id='%s' type='set' from='%s/%s' to='%s'><query xmlns='http://jabber.org/protocol/muc#admin'><item nick='%s' role='none'><reason>Removed</reason></item></query></iq>`,
		xmlEscape(id), xmlEscape(bare), xmlEscape(nick), xmlEscape(bare), xmlEscape(strings.TrimSpace(memberNick)),
	)
	return c.sendRaw(stanza)
}

// InviteGroupChatMembers mirrors Output Messenger's SendInviteGroupChatUsersToServer (cmd='113') + ExtendsGroupChat.InviteUser.
func (c *XMPPClient) InviteGroupChatMembers(roomJID string, memberUserIDs []string, targets []GroupInviteTarget) error {
	bare := bareJID(strings.TrimSpace(roomJID))
	if bare == "" {
		return errors.New("missing room JID")
	}
	if err := c.EnsureJoinedRoom(bare); err != nil {
		return err
	}
	if len(targets) > 0 {
		parts := make([]string, 0, len(targets))
		for _, t := range targets {
			j := bareJID(strings.TrimSpace(t.JID))
			if j == "" {
				continue
			}
			parts = append(parts, strings.TrimSpace(t.DisplayName)+"||"+j)
		}
		if len(parts) > 0 {
			cmdStanza := fmt.Sprintf(
				`<message type='custom' to='%s' mt='5' cmd='113'><body>%s</body></message>`,
				xmlEscape(bare), xmlEscape(strings.Join(parts, ";")),
			)
			if err := c.sendRaw(cmdStanza); err != nil {
				return err
			}
		}
	}
	for _, t := range targets {
		toBare := bareJID(strings.TrimSpace(t.JID))
		if toBare == "" || strings.EqualFold(toBare, bareJID(c.myJID)) {
			continue
		}
		invStanza := fmt.Sprintf(
			`<message to='%s'><x xmlns='http://jabber.org/protocol/muc#user'><invite to='%s' from='%s' dname='%s'><reason/></invite></x></message>`,
			xmlEscape(bare), xmlEscape(toBare), xmlEscape(c.myJID), xmlEscape(strings.TrimSpace(t.DisplayName)),
		)
		_ = c.sendRaw(invStanza)
	}
	return nil
}

// LeaveGroupChat mirrors Output Messenger's ExtendsGroupChat.ExitGroupChat (<presence to='<roomBare>' type='unavailable'/>).
func (c *XMPPClient) LeaveGroupChat(roomJID string) error {
	bare := bareJID(strings.TrimSpace(roomJID))
	if bare == "" {
		return errors.New("missing room JID")
	}
	target := bare
	if !strings.Contains(target, "/") {
		target += "/" + c.roomOccupantNick()
	}
	stanza := fmt.Sprintf(
		`<presence to='%s' type='unavailable'/>`,
		xmlEscape(target),
	)
	c.roomsMu.Lock()
	delete(c.joinedRooms, strings.ToLower(bare))
	c.roomsMu.Unlock()
	return c.sendRaw(stanza)
}

// DeleteGroupChat mirrors Output Messenger's ChatRoom.RequestDeleteChatRoom
// (<presence to='<room>' type='unavailable' chatroom='1'/> only).
func (c *XMPPClient) DeleteGroupChat(roomJID string, rsid int64) error {
	bare := bareJID(strings.TrimSpace(roomJID))
	if bare == "" {
		return errors.New("missing room JID")
	}
	rsidAttr := ""
	if rsid > 0 {
		rsidAttr = fmt.Sprintf(` rsid='%d'`, rsid)
	}
	presStanza := fmt.Sprintf(
		`<presence to='%s' type='unavailable' chatroom='1'%s/>`,
		xmlEscape(bare), rsidAttr,
	)
	c.roomsMu.Lock()
	delete(c.joinedRooms, strings.ToLower(bare))
	c.roomsMu.Unlock()
	return c.sendRaw(presStanza)
}

func (c *XMPPClient) SendChat(toJID, body, replyMsgID string, isRoom, needAck bool, rsid int64) (string, error) {
	return c.SendChatWithMeta(generateMessageID(), toJID, body, replyMsgID, isRoom, needAck, "", "", rsid)
}

func (c *XMPPClient) SendChatWithID(msgID, toJID, body, replyMsgID string, isRoom, needAck bool, rsid int64) (string, error) {
	return c.SendChatWithMeta(msgID, toJID, body, replyMsgID, isRoom, needAck, "", "", rsid)
}

func (c *XMPPClient) SendChatWithMeta(msgID, toJID, body, replyMsgID string, isRoom, needAck bool, roomName, atNotifyIDs string, rsid int64) (string, error) {
	if strings.TrimSpace(msgID) == "" {
		msgID = generateMessageID()
	}
	msgType := "chat"
	to := toJID
	extra := ""
	if isRoom {
		_ = c.EnsureJoinedRoom(toJID)
		msgType = "groupchat"
		bare := bareJID(toJID)
		// Official addresses room stanzas to room/Displayname (sender resource).
		to = bare
		if nick := c.roomOccupantNick(); nick != "" && !strings.Contains(bare, "/") {
			to = bare + "/" + nick
		}
		if strings.Contains(bare, "@conference.") {
			extra += ` chatroom='1'`
		}
		if rsid > 0 {
			extra += fmt.Sprintf(` remoteserver='1' rsid='%d'`, rsid)
		}
		// Official sets croomname only together with atnotification, when the
		// @mention token scan matched at least one user.
		if strings.TrimSpace(atNotifyIDs) != "" {
			extra += fmt.Sprintf(` croomname='%s'`, xmlEscape(roomName))
			extra += fmt.Sprintf(` atnotification='%s'`, xmlEscape(strings.TrimSpace(atNotifyIDs)))
		}
	}
	if replyMsgID != "" {
		extra += fmt.Sprintf(` rid='%s'`, xmlEscape(replyMsgID))
	}
	if needAck {
		extra += ` ack='1'`
	}
	// Official ChatMaster.Send: id/to/type/attrs only. No from/dt/messageid,
	// no <x> event child on outgoing chat.
	stanza := fmt.Sprintf(
		`<message id='%s' to='%s' type='%s'%s><body>%s</body></message>`,
		xmlEscape(msgID), xmlEscape(to), msgType, extra, xmlEscape(escapeOMEnvelopeText(strings.TrimSpace(body))),
	)
	return msgID, c.sendRaw(stanza)
}

func (c *XMPPClient) SendBuzz(toJID string, isRoom bool, rsid int64) (string, error) {
	msgID := generateMessageID()
	msgType := "chat"
	to := toJID
	extra := ""
	if isRoom {
		_ = c.EnsureJoinedRoom(toJID)
		msgType = "groupchat"
		bare := bareJID(toJID)
		to = bare
		if nick := c.roomOccupantNick(); nick != "" && !strings.Contains(bare, "/") {
			to = bare + "/" + nick
		}
		if strings.Contains(bare, "@conference.") {
			extra = ` chatroom='1'`
		}
		if rsid > 0 {
			extra += fmt.Sprintf(` remoteserver='1' rsid='%d'`, rsid)
		}
	}
	stanza := fmt.Sprintf(
		`<message id='%s' to='%s' type='%s' buzz='1'%s><body>BUZZ!</body></message>`,
		xmlEscape(msgID), xmlEscape(to), msgType, extra,
	)
	return msgID, c.sendRaw(stanza)
}

// SendPinMessage mirrors Output Messenger's pin paths: room pins are cmd='142' with no
// from attr (Actions.SendPinMessage), DM pins are cmd='151' chatroom='0' with from set
// (Actions.SetPinMessage). Pass payloadJSON="" to unpin.
func (c *XMPPClient) SendPinMessage(toJID string, isRoom bool, payloadJSON string, rsid int64) error {
	id := generateMessageID()
	cmd := "151"
	roomAttr := ` chatroom='0'`
	fromAttr := fmt.Sprintf(` from='%s'`, xmlEscape(bareJID(c.myJID)))
	target := toJID
	if !isRoom {
		target = bareJID(toJID)
	}
	if isRoom {
		_ = c.EnsureJoinedRoom(toJID)
		cmd = "142"
		roomAttr = ` chatroom='1'`
		fromAttr = ""
		if !strings.Contains(target, "/") {
			target += "/" + c.roomOccupantNick()
		}
	}
	remoteExtra := ""
	if rsid > 0 {
		remoteExtra = fmt.Sprintf(` remoteserver='1' rsid='%d'`, rsid)
	}
	stanza := fmt.Sprintf(
		`<message id='%s' to='%s'%s type='custom' mt='5' cmd='%s'%s%s><body>%s</body></message>`,
		xmlEscape(id), xmlEscape(target), fromAttr, cmd, roomAttr, remoteExtra, xmlTextEscape(payloadJSON),
	)
	logFileRxLine("PINTX cmd=%s to=%s bodyLen=%d", cmd, target, len(payloadJSON))
	return c.sendRaw(stanza)
}

func (c *XMPPClient) SendDeleteMessage(toJID, origMsgID, tableName string, isRoom, isFile, isAdmin bool, rsid int64) error {
	msgType := "chat"
	extra := ""
	target := toJID
	if isRoom {
		msgType = "groupchat"
		extra += ` chatroom='1'`
		if !strings.Contains(target, "/") {
			target += "/" + c.roomOccupantNick()
		}
	}
	if isRoom && rsid > 0 {
		extra += fmt.Sprintf(` remoteserver='1' rsid='%d'`, rsid)
	}
	if isFile {
		extra += ` file='1'`
	}
	if isAdmin {
		extra += ` admin='1'`
	}
	if tableName != "" {
		extra += fmt.Sprintf(` mtable='%s'`, xmlEscape(tableName))
	}
	stanza := fmt.Sprintf(
		`<message to='%s' type='%s'%s><body></body><replace xmlns='urn:xmpp:message-correct:0' id='%s'/></message>`,
		xmlEscape(target), msgType, extra, xmlEscape(origMsgID),
	)
	return c.sendRaw(stanza)
}

func (c *XMPPClient) SendEditMessage(toJID, origMsgID, newBody, tableName string, isRoom bool, rsid int64) error {
	msgType := "chat"
	extra := ""
	target := toJID
	if isRoom {
		msgType = "groupchat"
		extra += ` chatroom='1'`
		if !strings.Contains(target, "/") {
			target += "/" + c.roomOccupantNick()
		}
	}
	if isRoom && rsid > 0 {
		extra += fmt.Sprintf(` remoteserver='1' rsid='%d'`, rsid)
	}
	if tableName != "" {
		extra += fmt.Sprintf(` mtable='%s'`, xmlEscape(tableName))
	}
	stanza := fmt.Sprintf(
		`<message to='%s' type='%s'%s><body>%s</body><replace xmlns='urn:xmpp:message-correct:0' id='%s'/></message>`,
		xmlEscape(target), msgType, extra, xmlEscape(escapeOMEnvelopeText(newBody)), xmlEscape(origMsgID),
	)
	return c.sendRaw(stanza)
}

func (c *XMPPClient) SendReaction(toJID, origMsgID, emoji, tableName string, isRoom bool, rsid int64) error {
	msgType := "chat"
	extra := ""
	target := toJID
	if isRoom {
		msgType = "groupchat"
		extra = ` chatroom='1'`
		if sn := c.getSelfName(); !strings.Contains(target, "/") && sn != "" {
			target = target + "/" + sn
		}
	}
	if isRoom && rsid > 0 {
		extra += fmt.Sprintf(` remoteserver='1' rsid='%d'`, rsid)
	}
	if tableName != "" {
		extra += fmt.Sprintf(` mtable='%s'`, xmlEscape(tableName))
	}
	stanza := fmt.Sprintf(
		`<message to='%s' from='%s' type='%s'%s rm='%s'><x xmlns='jabber:x:event'><reacted/><id>%s</id></x></message>`,
		xmlEscape(target), xmlEscape(c.myJID), msgType, extra,
		xmlEscape(emoji), xmlEscape(origMsgID),
	)
	return c.sendRaw(stanza)
}

func (c *XMPPClient) SendAck(toJID, origMsgID, tableName string, isRoom bool, rsid int64) error {
	msgType := "chat"
	extra := ""
	if isRoom {
		msgType = "groupchat"
		extra = ` chatroom='1'`
	}
	if isRoom && rsid > 0 {
		extra += fmt.Sprintf(` remoteserver='1' rsid='%d'`, rsid)
	}
	if tableName != "" {
		extra += fmt.Sprintf(` mtable='%s'`, xmlEscape(tableName))
	}
	stanza := fmt.Sprintf(
		`<message to='%s' from='%s' type='%s'%s><x xmlns='jabber:x:event'><acknowledged/><id>%s</id></x></message>`,
		xmlEscape(toJID), xmlEscape(c.myJID), msgType, extra, xmlEscape(origMsgID),
	)
	return c.sendRaw(stanza)
}

func (c *XMPPClient) SendAckRequest(toJID, origMsgID, tableName string, isRoom bool, rsid int64) error {
	msgType := "chat"
	extra := ""
	target := toJID
	if isRoom {
		msgType = "groupchat"
		extra = ` chatroom='1'`
		if !strings.Contains(target, "/") && strings.Contains(target, "@conference.") {
			target += "/" + c.roomOccupantNick()
		}
	}
	if isRoom && rsid > 0 {
		extra += fmt.Sprintf(` remoteserver='1' rsid='%d'`, rsid)
	}
	if tableName != "" {
		extra += fmt.Sprintf(` mtable='%s'`, xmlEscape(tableName))
	}
	stanza := fmt.Sprintf(
		`<message to='%s' from='%s' type='%s'%s><x xmlns='jabber:x:event'><acknowledge/><id>%s</id></x></message>`,
		xmlEscape(target), xmlEscape(c.myJID), msgType, extra, xmlEscape(origMsgID),
	)
	return c.sendRaw(stanza)
}

func (c *XMPPClient) SendReadReceipt(toJID, origMsgID, tableName string, isRoom bool) error {
	if toJID == "" || origMsgID == "" {
		return nil
	}
	msgType := "chat"
	extra := ""
	if isRoom {
		_ = c.EnsureJoinedRoom(toJID)
		msgType = "groupchat"
		extra = ` chatroom='1'`
	}
	// Official SendDisplayedReport: mtable is the message's own table, no dt attr.
	if tableName != "" {
		extra += fmt.Sprintf(` mtable='%s'`, xmlEscape(tableName))
	}
	stanza := fmt.Sprintf(
		`<message to='%s' from='%s' type='%s'%s><x xmlns='jabber:x:event'><displayed/><id>%s</id></x></message>`,
		xmlEscape(toJID), xmlEscape(c.myJID), msgType, extra, xmlEscape(origMsgID),
	)
	return c.sendRaw(stanza)
}

func (c *XMPPClient) SendTyping(toJID string, isRoom, typing bool, rsid int64) error {
	// Output Messenger's ChatMaster.SendChatNotification sends an empty <message type='chat|groupchat'/>
	// with no <x> or <composing/> child (an <x> child routes ProcessNewMessage into the event branch and
	// skips ShowChatStatus). It also has no stop-typing stanza; receivers auto-clear via timer.
	if toJID == "" || !typing {
		return nil
	}
	msgType := "chat"
	extra := ""
	if isRoom {
		_ = c.EnsureJoinedRoom(toJID)
		c.roomsMu.Lock()
		if c.lastRoomTypingSent == nil {
			c.lastRoomTypingSent = make(map[string]time.Time)
		}
		c.lastRoomTypingSent[strings.ToLower(bareJID(toJID))] = time.Now()
		c.roomsMu.Unlock()
		return c.sendRaw(c.roomTypingStanza(toJID, rsid))
	}
	stanza := fmt.Sprintf(
		`<message to='%s' type='%s'%s/>`,
		xmlEscape(toJID), msgType, extra,
	)
	return c.sendRaw(stanza)
}

// roomTypingStanza mirrors Output Messenger's room typing: an empty groupchat
// message to room/Displayname with chatroom='1'. The server stamps the sender
// into the relayed From resource, which receivers read as the typist name.
func (c *XMPPClient) roomTypingStanza(roomJID string, rsid int64) string {
	to := bareJID(roomJID)
	if nick := c.roomOccupantNick(); nick != "" && !strings.Contains(to, "/") {
		to = to + "/" + nick
	}
	remoteExtra := ""
	if rsid > 0 {
		remoteExtra = fmt.Sprintf(` remoteserver='1' rsid='%d'`, rsid)
	}
	return fmt.Sprintf(
		`<message to='%s' type='groupchat' chatroom='1'%s/>`,
		xmlEscape(to), remoteExtra,
	)
}

// roomOccupantNick is the name this session joined the room under, which is also
// what the room puts in the resource of relayed stanzas.
func (c *XMPPClient) roomOccupantNick() string {
	if n := strings.TrimSpace(c.getSelfName()); n != "" {
		return strings.NewReplacer("/", " ", "\n", " ", "\r", " ").Replace(n)
	}
	return jidLocalPart(c.myJID)
}

// SendStarMessage mirrors StarredMessagesHelper.SendStarredMessage / SendDeleteStarredMessage.
// Star: type='star' with id=messageID, mtype, dt, optional fi and body. Unstar: body="" and starred=false sends no body/mtype.
func (c *XMPPClient) SendStarMessage(toJID, messageID, msgType, body, dt string, isFile, isRoom, starred bool) error {
	if toJID == "" || strings.TrimSpace(messageID) == "" {
		return nil
	}
	target := bareJID(toJID)
	res := ""
	if i := strings.Index(toJID, "/"); i >= 0 {
		res = strings.TrimSpace(toJID[i+1:])
	}
	extra := ""
	if isRoom && starred {
		extra = ` chatroom='1'`
		if res != "" {
			target = target + "/" + res
		} else if sn := c.getSelfName(); sn != "" {
			target = target + "/" + sn
		}
	}
	attrs := fmt.Sprintf(`id='%s' to='%s' from='%s' type='star'%s`, xmlEscape(messageID), xmlEscape(target), xmlEscape(c.myJID), extra)
	if starred {
		if msgType != "" {
			attrs += fmt.Sprintf(` mtype='%s'`, xmlEscape(msgType))
		}
		if dt != "" {
			attrs += fmt.Sprintf(` dt='%s'`, xmlEscape(dt))
		}
		if isFile {
			attrs += ` fi='1'`
		}
		return c.sendRaw(fmt.Sprintf(`<message %s><body>%s</body></message>`, attrs, xmlEscape(body)))
	}
	if dt != "" {
		attrs += fmt.Sprintf(` dt='%s'`, xmlEscape(dt))
	}
	return c.sendRaw(fmt.Sprintf(`<message %s/>`, attrs))
}

func (c *XMPPClient) RequestStarredSync(lastMsgID, lastUTC string) error {
	attrs := fmt.Sprintf(`type='custom' from='%s' mt='15' mtype='star'`, xmlEscape(c.myJID))
	if strings.TrimSpace(lastMsgID) != "" {
		attrs += fmt.Sprintf(` mid='%s'`, xmlEscape(strings.TrimSpace(lastMsgID)))
	}
	if strings.TrimSpace(lastUTC) != "" {
		attrs += fmt.Sprintf(` tdt='%s'`, xmlEscape(strings.TrimSpace(lastUTC)))
	}
	return c.sendRaw(fmt.Sprintf(`<message %s/>`, attrs))
}

func (c *XMPPClient) RequestBacklogSync(lastMsgID, lastUTC string, days int) error {
	if days <= 0 {
		days = 3
	}
	attrs := fmt.Sprintf(`type='custom' from='%s' mt='15' synclog='1'`, xmlEscape(c.myJID))
	if c.saveLogOnServer {
		// Match Output Messenger's server-log sync request: never include mcnt
		// because the official server treats its presence as count-only.
		if strings.TrimSpace(lastMsgID) != "" {
			attrs += fmt.Sprintf(` mid='%s'`, xmlEscape(strings.TrimSpace(lastMsgID)))
			if strings.TrimSpace(lastUTC) != "" {
				attrs += fmt.Sprintf(` tdt='%s'`, xmlEscape(strings.TrimSpace(lastUTC)))
			} else {
				attrs += fmt.Sprintf(` mday='%d'`, days)
			}
		} else {
			attrs += fmt.Sprintf(` mday='%d'`, days)
		}
		attrs += ` os='win'`
	} else {
		// Server-side chat log storage is off: fetch the offline queue only.
		attrs += ` offline='1'`
	}
	return c.sendRaw(fmt.Sprintf(`<message %s/>`, attrs))
}

// RequestBacklogPage requests a paginated non-destructive history/edit slice
// from Outpost Server using monotonic after_id + tdt/mday + sync_edits='1'.
func (c *XMPPClient) RequestBacklogPage(afterID int64, sinceUTC string, days int, syncEdits bool) error {
	if days <= 0 {
		days = 3
	}
	attrs := fmt.Sprintf(`type='custom' from='%s' mt='15' synclog='1'`, xmlEscape(c.myJID))
	if c.saveLogOnServer {
		if afterID > 0 {
			attrs += fmt.Sprintf(` after_id='%d'`, afterID)
		}
		if s := strings.TrimSpace(sinceUTC); s != "" {
			attrs += fmt.Sprintf(` tdt='%s'`, xmlEscape(s))
		} else {
			attrs += fmt.Sprintf(` mday='%d'`, days)
		}
		if syncEdits {
			attrs += ` sync_edits='1'`
		}
		attrs += ` os='win'`
	} else {
		attrs += ` offline='1'`
	}
	return c.sendRaw(fmt.Sprintf(`<message %s/>`, attrs))
}

func generateHexID(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func generateGUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// buildFileHash hashes sid+from+to. OM.Client.Func.BuildHash hashes the sid alone for
// conference/groupfile targets, but this server silently drops SI offers whose hash uses
// that shortcut (observed live: SI answered with sid+from+to, timed out with sid-only).
// Server expectation wins over the client library shortcut here.
func buildFileHash(sid, from, to string) string {
	sum := sha1.Sum([]byte(sid + from + to))
	return hex.EncodeToString(sum[:])
}

func jidDomain(jid string) string {
	b := bareJID(jid)
	if idx := strings.IndexByte(b, '@'); idx != -1 && idx+1 < len(b) {
		return b[idx+1:]
	}
	return ""
}

func (c *XMPPClient) sendIQAndWait(id, stanza string, timeout time.Duration) (rawIQ, error) {
	ch := make(chan rawIQ, 1)
	c.iqMu.Lock()
	if c.iqWaiters == nil {
		c.iqWaiters = make(map[string]chan rawIQ)
	}
	c.iqWaiters[id] = ch
	c.iqMu.Unlock()

	cleanup := func() {
		c.iqMu.Lock()
		delete(c.iqWaiters, id)
		c.iqMu.Unlock()
	}

	if err := c.sendRaw(stanza); err != nil {
		cleanup()
		return rawIQ{}, err
	}
	select {
	case iq := <-ch:
		return iq, nil
	case <-time.After(timeout):
		cleanup()
		return rawIQ{}, fmt.Errorf("XMPP IQ timeout (%s)", id)
	case <-c.stopCh:
		cleanup()
		return rawIQ{}, errors.New("connection closed")
	}
}

func (c *XMPPClient) discoverStreamHost() {
	domain := jidDomain(c.myJID)
	targets := []string{}
	if domain != "" {
		targets = append(targets, domain)
	}
	if c.host != "" && c.host != domain {
		targets = append(targets, c.host)
	}

	for _, dom := range targets {
		itemsID := "di_" + generateHexID(4)
		resp, err := c.sendIQAndWait(itemsID, fmt.Sprintf(
			`<iq type='get' id='%s' to='%s'><query xmlns='http://jabber.org/protocol/disco#items'/></iq>`,
			xmlEscape(itemsID), xmlEscape(dom),
		), 6*time.Second)
		if err != nil || resp.Query == nil {
			continue
		}
		for _, item := range resp.Query.Items {
			jid := strings.TrimSpace(item.JID)
			if jid == "" {
				continue
			}
			infoID := "df_" + generateHexID(4)
			infoResp, err := c.sendIQAndWait(infoID, fmt.Sprintf(
				`<iq type='get' id='%s' to='%s'><query xmlns='http://jabber.org/protocol/disco#info'/></iq>`,
				xmlEscape(infoID), xmlEscape(jid),
			), 5*time.Second)
			if err != nil || infoResp.Query == nil {
				continue
			}
			hasBS := false
			for _, f := range infoResp.Query.Features {
				if f.Var == "http://jabber.org/protocol/bytestreams" {
					hasBS = true
					break
				}
			}
			if !hasBS {
				continue
			}

			bsID := "bsq_" + generateHexID(4)
			bsResp, err := c.sendIQAndWait(bsID, fmt.Sprintf(
				`<iq type='get' id='%s' to='%s'><query xmlns='http://jabber.org/protocol/bytestreams'/></iq>`,
				xmlEscape(bsID), xmlEscape(jid),
			), 5*time.Second)
			if err != nil || bsResp.Query == nil || len(bsResp.Query.StreamHosts) == 0 {
				continue
			}
			// Prefer the TLS relay (15122, ssl=1) so file payloads do not cross
			// the LAN in cleartext; fall back to the plain SOCKS5 relay 15135.
			sh := bsResp.Query.StreamHosts[0]
			foundTLS := false
			for _, cand := range bsResp.Query.StreamHosts {
				if cand.Port > 0 && (cand.SSL != "" || cand.SSL2 != "" || cand.Port == 15122) {
					sh = cand
					foundTLS = true
					break
				}
			}
			if !foundTLS {
				for _, cand := range bsResp.Query.StreamHosts {
					if cand.Port > 0 && cand.SSL == "" && cand.SSL2 == "" {
						sh = cand
						break
					}
				}
			}
			host := strings.TrimSpace(sh.Host)
			if host == "" || host == "0.0.0.0" || host == "127.0.0.1" {
				host = c.host
			}
			ssl := sh.SSL != "" || sh.SSL2 != ""
			c.streamMu.Lock()
			c.streamerJID = jid
			c.streamHost = host
			c.streamPort = sh.Port
			c.streamSSL = ssl
			c.streamMu.Unlock()
			return
		}
	}
}

func (c *XMPPClient) SendFile(toJID, filePath, caption string, isRoom, needAck bool) (string, error) {
	return c.sendFileInternal(toJID, filePath, caption, isRoom, needAck, "", "", false)
}

// SendFileForward mirrors OM.File.FileTransfer forward sends: SI iq carries rid='1', fileid, phash, dt.
func (c *XMPPClient) SendFileForward(toJID, filePath, caption string, isRoom, needAck bool, fileID, parentHash string) (string, error) {
	return c.sendFileInternal(toJID, filePath, caption, isRoom, needAck, fileID, parentHash, true)
}

func (c *XMPPClient) sendFileInternal(toJID, filePath, caption string, isRoom, needAck bool, fwdFileID, fwdParentHash string, isForward bool) (string, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", errors.New("cannot send a folder")
	}

	c.streamMu.RLock()
	streamerJID, streamHost, streamPort, streamSSL := c.streamerJID, c.streamHost, c.streamPort, c.streamSSL
	c.streamMu.RUnlock()
	if streamerJID == "" || streamPort == 0 {
		c.discoverStreamHost()
		c.streamMu.RLock()
		streamerJID, streamHost, streamPort, streamSSL = c.streamerJID, c.streamHost, c.streamPort, c.streamSSL
		c.streamMu.RUnlock()
	}
	if streamerJID == "" || streamPort == 0 {
		return "", errors.New("server did not advertise a SOCKS5 file streamhost")
	}

	fileName := filepath.Base(filePath)
	fileSize := info.Size()
	msgID := generateMessageID()
	dt := time.Now().UTC().Format("2006-01-02 15:04:05")

	// Output Messenger routes SI <iq> offers to full JIDs; build fallback targets so a stale cached
	// resource doesn't block uploads until the next <presence> packet arrives.
	bareTo := bareJID(toJID)
	var targetCandidates []string
	if isRoom || strings.Contains(toJID, "/") {
		targetCandidates = []string{toJID}
	} else {
		if full := c.getPeerFullJID(bareTo); full != "" {
			targetCandidates = append(targetCandidates, full)
		}
		omFallback := bareTo + "/om"
		if len(targetCandidates) == 0 || !strings.EqualFold(targetCandidates[0], omFallback) {
			targetCandidates = append(targetCandidates, omFallback)
		}
		targetCandidates = append(targetCandidates, bareTo)
	}

	extraIQ := ` defer_offline='1'`
	extraSI := ` defer_offline='1'`
	if isRoom {
		_ = c.EnsureJoinedRoom(toJID)
		extraIQ += fmt.Sprintf(` chatroom='1' chatroomkey='%s'`, xmlEscape(toJID))
		extraSI += fmt.Sprintf(` chatroom='1' chatroomkey='%s' indx='1'`, xmlEscape(toJID))
	}
	caption = strings.TrimSpace(caption)
	descTag := ""
	if caption != "" {
		escCap := xmlEscape(escapeOMEnvelopeText(caption))
		extraIQ += fmt.Sprintf(` fdescription='%s'`, escCap)
		extraSI += fmt.Sprintf(` fdescription='%s'`, escCap)
		descTag = fmt.Sprintf(`<desc>%s</desc>`, escCap)
	}
	if needAck {
		extraIQ += ` ack='1'`
		extraSI += ` ack='1'`
	}
	if isForward {
		extraIQ += fmt.Sprintf(` rid='1' fileid='%s' phash='%s'`, xmlEscape(fwdFileID), xmlEscape(fwdParentHash))
	}

	// 1. XEP-0096 SI File Transfer offer (OM reads hash/messageid/dt/indx/fdescription on <iq> itself)
	var sid, initHash, acceptedTo string
	var siResp rawIQ
	var lastSIOfferErr error
	for idx, cand := range targetCandidates {
		// Bisect: capture-era SI that this server answered used ft_<hex> sids; GUID sids
		// (OM.File default) pass DM but room SI times out. Keep ft_ until isolated.
		sid = "ft_" + generateHexID(8)
		initHash = buildFileHash(sid, c.myJID, cand)
		siID := "si_" + generateHexID(4)
		// This server build answers SI offers only with dt present (observed live);
		// official OM.File omits it for plain sends, kept for server compatibility.
		dtIQ := fmt.Sprintf(` dt='%s'`, xmlEscape(dt))
		dtSI := dtIQ
		siStanza := fmt.Sprintf(
			`<iq id='%s' type='set' to='%s' from='%s' hash='%s' messageid='%s' indx='1'%s%s>`+
				`<si xmlns='http://jabber.org/protocol/si' id='%s' profile='http://jabber.org/protocol/si/profile/file-transfer' messageid='%s'%s%s>`+
				`<file xmlns='http://jabber.org/protocol/si/profile/file-transfer' name='%s' orgname='%s' size='%d'>%s<range/></file>`+
				`<feature xmlns='http://jabber.org/protocol/feature-neg'><x xmlns='jabber:x:data' type='form'>`+
				`<field var='stream-method' type='list-single'><option><value>http://jabber.org/protocol/bytestreams</value></option></field>`+
				`</x></feature></si></iq>`,
			xmlEscape(siID), xmlEscape(cand), xmlEscape(c.myJID),
			xmlEscape(initHash), xmlEscape(msgID), dtIQ, extraIQ,
			xmlEscape(sid), xmlEscape(msgID), dtSI, extraSI,
			xmlEscape(fileName), xmlEscape(fileName), fileSize, descTag,
		)
		waitDur := 15 * time.Second
		if idx == 0 && len(targetCandidates) > 1 {
			waitDur = 12 * time.Second
		}
		resp, err := c.sendIQAndWait(siID, siStanza, waitDur)
		if err == nil && resp.Type != "error" {
			siResp = resp
			acceptedTo = cand
			lastSIOfferErr = nil
			break
		}
		if err != nil {
			lastSIOfferErr = fmt.Errorf("file offer failed: %w", err)
		} else {
			lastSIOfferErr = errors.New("recipient or server rejected file offer")
		}
		// Evict stale cached resource if the first candidate failed so subsequent uploads don't stall on it
		if !isRoom && idx == 0 && strings.Contains(cand, "/") {
			c.peerResMu.Lock()
			if strings.EqualFold(c.peerResources[strings.ToLower(bareTo)], cand) {
				delete(c.peerResources, strings.ToLower(bareTo))
			}
			c.peerResMu.Unlock()
		}
	}
	if lastSIOfferErr != nil {
		logFileRxLine("SEND SI failed room=%v to=%s hash=%s sid=%s err=%v", isRoom, toJID, initHash, sid, lastSIOfferErr)
		return "", lastSIOfferErr
	}

	// Outpost Server recorded the file metadata in chat history without disk spooling
	// because recipient(s) are currently offline; skip uploading bytes to the relay.
	if siResp.Recorded == "1" {
		logFileRxLine("SEND SI recorded-deferred room=%v to=%s hash=%s sid=%s", isRoom, toJID, initHash, sid)
		return initHash, nil
	}

	targetJID := acceptedTo
	if strings.TrimSpace(siResp.From) != "" {
		targetJID = strings.TrimSpace(siResp.From)
	}
	logFileRxLine("SEND SI accepted room=%v target=%s respFrom=%s respType=%s respOffline=%q hash=%s sid=%s", isRoom, targetJID, siResp.From, siResp.Type, siResp.Offline, initHash, sid)
	// Match OM.File.FileTransfer.SendStreamHosts: offline, chatroom, and enc live on <iq> itself
	iqExtra := ` enc='0'`
	if isRoom {
		iqExtra += ` chatroom='1'`
	}
	if siResp.Offline == "1" || strings.EqualFold(siResp.Offline, "true") || strings.Contains(siResp.InnerXML, `offline="1"`) || strings.Contains(siResp.InnerXML, `offline='1'`) || strings.Contains(strings.ToLower(siResp.InnerXML), `offline="true"`) || strings.Contains(strings.ToLower(siResp.InnerXML), `offline='true'`) {
		iqExtra += ` offline='true'`
	}

	// 2. XEP-0065 StreamHosts offer (enc='0' = unencrypted raw bytes)
	bsID := "bs_" + generateHexID(4)
	bsStanza := fmt.Sprintf(
		`<iq id='%s' type='set' to='%s' from='%s'%s>`+
			`<query xmlns='http://jabber.org/protocol/bytestreams' sid='%s'>`+
			`<streamhost jid='%s' host='%s' port='%d'/>`+
			`</query></iq>`,
		xmlEscape(bsID), xmlEscape(targetJID), xmlEscape(c.myJID), iqExtra,
		xmlEscape(sid),
		xmlEscape(streamerJID), xmlEscape(streamHost), streamPort,
	)
	bsResp, err := c.sendIQAndWait(bsID, bsStanza, 20*time.Second)
	if err != nil {
		return "", fmt.Errorf("streamhost negotiation failed: %w", err)
	}
	if bsResp.Type == "error" {
		return "", errors.New("recipient or server rejected bytestream")
	}

	// 3. Connect to SOCKS5 proxy streamhost
	dialHost := streamHost
	addr := net.JoinHostPort(dialHost, strconv.Itoa(streamPort))
	var sock net.Conn
	if streamSSL {
		sock, err = dialServerTLS(c.profileDir, dialHost, addr, 10*time.Second)
	} else {
		sock, err = net.DialTimeout("tcp", addr, 10*time.Second)
	}
	if err != nil && dialHost != c.host && c.host != "" {
		addr2 := net.JoinHostPort(c.host, strconv.Itoa(streamPort))
		if streamSSL {
			sock, err = dialServerTLS(c.profileDir, c.host, addr2, 10*time.Second)
		} else {
			sock, err = net.DialTimeout("tcp", addr2, 10*time.Second)
		}
	}
	if err != nil {
		return "", fmt.Errorf("could not connect to file streamhost %s: %w", addr, err)
	}
	if !c.trackTransferConn(sock) {
		return "", errors.New("client disconnected during file transfer")
	}
	defer func() {
		c.untrackTransferConn(sock)
		_ = sock.Close()
	}()
	_ = sock.SetDeadline(time.Now().Add(60 * time.Second))

	// SOCKS5 greeting: version 5, 1 method, no-auth (0x00)
	if _, err := sock.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		return "", fmt.Errorf("SOCKS5 greeting write failed: %w", err)
	}
	greetResp := make([]byte, 2)
	if _, err := io.ReadFull(sock, greetResp); err != nil || greetResp[0] != 0x05 || greetResp[1] != 0x00 {
		return "", fmt.Errorf("SOCKS5 auth failed (%v)", err)
	}

	// SOCKS5 CONNECT with DST.ADDR = initHash (the exact FileTransfer._hash sent in the SI offer,
	// which Output Messenger uses on both sender & receiver SOCKS5 proxy connections)
	dstHash := initHash
	req := make([]byte, 0, 7+len(dstHash))
	req = append(req, 0x05, 0x01, 0x00, 0x03, byte(len(dstHash)))
	req = append(req, []byte(dstHash)...)
	req = append(req, 0x00, 0x00)
	if _, err := sock.Write(req); err != nil {
		return "", fmt.Errorf("SOCKS5 connect write failed: %w", err)
	}
	hdr := make([]byte, 4)
	if _, err := io.ReadFull(sock, hdr); err != nil || hdr[0] != 0x05 || hdr[1] != 0x00 {
		return "", fmt.Errorf("SOCKS5 proxy rejected stream (code=%d, err=%v)", hdr[1], err)
	}
	// Drain bound address + port from SOCKS5 reply
	switch hdr[3] {
	case 0x01:
		_, _ = io.ReadFull(sock, make([]byte, 6))
	case 0x03:
		lb := make([]byte, 1)
		if _, err := io.ReadFull(sock, lb); err == nil {
			_, _ = io.ReadFull(sock, make([]byte, int(lb[0])+2))
		}
	case 0x04:
		_, _ = io.ReadFull(sock, make([]byte, 18))
	}

	// 4. Stream file bytes immediately after SOCKS5 connect (verified in OM.File.dll:
	// FileTransfer.ActivateBytestream starts FileTransfer.SendFile directly without an <activate> IQ)
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	_ = sock.SetDeadline(time.Now().Add(5 * time.Minute))
	if _, err := io.Copy(sock, f); err != nil {
		return "", fmt.Errorf("file upload interrupted: %w", err)
	}
	// Keep the socket open until the receiver reads all bytes and closes its side of the relay
	// (calling CloseWrite/FIN immediately causes OM's Switching Server relay to tear down the
	// paired connection before small files finish flushing to the receiver).
	_ = sock.SetReadDeadline(time.Now().Add(15 * time.Second))
	_, _ = io.Copy(io.Discard, sock)

	// Return initHash (the exact hash= attribute sent in the SI offer), which Output Messenger
	// stores as message_id in OMLog.db3 and uses for <delivered/> / <displayed/> file receipts.
	if initHash != "" {
		return initHash, nil
	}
	if dstHash != "" {
		return dstHash, nil
	}
	return msgID, nil
}

// omFileAESKey is the constant 16-byte AES-128 key derived by OM.Common.Packet("raga", enckey).
// Output Messenger encrypts transferred files with AES-128-CBC + PKCS7 using this key and IV = []byte(enckey).
var omFileAESKey = []byte{0xAA, 0xAE, 0xA1, 0x49, 0x9B, 0x25, 0xFA, 0x13, 0x6D, 0xB6, 0xD7, 0x53, 0x6D, 0xF6, 0xFE, 0x53}

func decryptOMEncryptedFile(srcPath, dstPath, encKey string) (int64, error) {
	iv := []byte(encKey)
	if len(iv) != aes.BlockSize {
		return 0, fmt.Errorf("invalid enckey length: %d", len(iv))
	}
	block, err := aes.NewCipher(omFileAESKey)
	if err != nil {
		return 0, err
	}
	src, err := os.Open(srcPath)
	if err != nil {
		return 0, err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return 0, err
	}
	total := info.Size()
	if total <= 0 || total%aes.BlockSize != 0 {
		return 0, fmt.Errorf("invalid ciphertext length: %d", total)
	}
	dst, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, err
	}
	cleanup := true
	defer func() {
		_ = dst.Close()
		if cleanup {
			_ = os.Remove(dstPath)
		}
	}()

	const chunkSize = 64 * 1024 // multiple of aes.BlockSize (16)
	buf := make([]byte, chunkSize)
	mode := cipher.NewCBCDecrypter(block, iv)
	var written int64
	remaining := total
	for remaining > 0 {
		toRead := int64(len(buf))
		if remaining < toRead {
			toRead = remaining
		}
		if _, err := io.ReadFull(src, buf[:toRead]); err != nil {
			return 0, err
		}
		remaining -= toRead
		mode.CryptBlocks(buf[:toRead], buf[:toRead])
		out := buf[:toRead]
		if remaining == 0 {
			pad := int(out[len(out)-1])
			if pad < 1 || pad > aes.BlockSize || pad > len(out) {
				return 0, fmt.Errorf("invalid PKCS7 padding: %d", pad)
			}
			for i := len(out) - pad; i < len(out); i++ {
				if out[i] != byte(pad) {
					return 0, fmt.Errorf("corrupt PKCS7 padding")
				}
			}
			out = out[:len(out)-pad]
		}
		if len(out) > 0 {
			n, err := dst.Write(out)
			if err != nil {
				return 0, err
			}
			written += int64(n)
		}
	}
	if err := dst.Close(); err != nil {
		return 0, err
	}
	cleanup = false
	return written, nil
}

// omSSLRelayConnect implements Output Messenger's OM.File.SSLFileRouter handshake on the TLS relay port (15122 for outpost-server):
// 1. Plain TCP connect -> 2. Send raw UTF-8 hash/routing token -> 3. Read server banner -> 4. StartTLS upgrade.
func (c *XMPPClient) omSSLRelayConnect(conn net.Conn, dst string) (net.Conn, error) {
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	if _, err := conn.Write([]byte(dst)); err != nil {
		return nil, err
	}
	banner := make([]byte, 256)
	n, err := conn.Read(banner)
	if err != nil || n == 0 {
		return nil, fmt.Errorf("SSLFileRouter banner read failed: %v", err)
	}
	tlsConn := tls.Client(conn, newServerTLSConfig(c.profileDir, c.host))
	if err := tlsConn.Handshake(); err != nil {
		return nil, fmt.Errorf("SSLFileRouter StartTLS failed: %w", err)
	}
	return tlsConn, nil
}

func (c *XMPPClient) receiveBytestreamFile(iq rawIQ) {
	sid := strings.TrimSpace(iq.Query.SID)
	{
		var hs []string
		for _, sh := range iq.Query.StreamHosts {
			hs = append(hs, fmt.Sprintf("jid=%s host=%s port=%d ssl=%q ssl2=%q", sh.JID, sh.Host, sh.Port, sh.SSL, sh.SSL2))
		}
		logFileRxLine("BS iq id=%s from=%s to=%s sid=%s enc=%s hosts=%d [%s]", iq.ID, iq.From, iq.To, sid, iq.Enc, len(hs), strings.Join(hs, "; "))
	}
	c.incomingMu.Lock()
	pending, ok := c.incomingFiles[sid]
	delete(c.incomingFiles, sid)
	c.incomingMu.Unlock()
	// Ignore unsolicited/internal bytestreams (no accepted SI offer)
	if !ok {
		logFileRxLine("BS MISS sid=%s (no pending SI)", sid)
		return
	}
	releaseSlot, slotOK := c.acquireIncomingSlot()
	if !slotOK {
		_ = c.sendRaw(fmt.Sprintf(
			`<iq type='error' id='%s' to='%s' from='%s'><error type='wait'><resource-constraint xmlns='urn:ietf:params:xml:ns:xmpp-stanzas'/></error></iq>`,
			xmlEscape(iq.ID), xmlEscape(iq.From), xmlEscape(c.myJID),
		))
		return
	}
	defer releaseSlot()
	logFileRxLine("BS HIT sid=%s hash=%s room=%v offline=%v size=%d", sid, pending.Hash, pending.IsRoom, pending.IsOffline, pending.Size)

	// Order streamhosts:
	// 1. Server relay (non-SSL 15135 first, then OM SSLFileRouter 15122) — avoids 20s stalls on unreachable peer LAN IPs
	// 2. Peer direct streamhosts (fast 2s timeout, no c.host fallback on peer P2P ports)
	c.streamMu.RLock()
	knownStreamer := c.streamerJID
	discJID, discHost, discPort, discSSL := c.streamerJID, c.streamHost, c.streamPort, c.streamSSL
	c.streamMu.RUnlock()
	// Official HandleStreamHost always queues the discovered streamer relay, even
	// when the sender offered only its direct host (or none, in group fanout).
	if discHost != "" && discPort > 0 {
		found := false
		for _, sh := range iq.Query.StreamHosts {
			if sh.Port == discPort && (strings.EqualFold(strings.TrimSpace(sh.Host), discHost) || strings.EqualFold(strings.TrimSpace(sh.JID), discJID)) {
				found = true
				break
			}
		}
		if !found {
			synth := rawStreamHost{JID: discJID, Host: discHost, Port: discPort}
			if discSSL {
				synth.SSL = "1"
			}
			iq.Query.StreamHosts = append(iq.Query.StreamHosts, synth)
			logFileRxLine("BS SYNTH relay jid=%s host=%s port=%d ssl=%v", discJID, discHost, discPort, discSSL)
		}
	}
	isRelayHost := func(sh rawStreamHost) bool {
		j := strings.ToLower(strings.TrimSpace(sh.JID))
		h := strings.TrimSpace(sh.Host)
		return h == "" || h == "0.0.0.0" || h == "127.0.0.1" ||
			(knownStreamer != "" && strings.EqualFold(sh.JID, knownStreamer)) ||
			strings.Contains(j, "streamer") || strings.Contains(j, "proxy")
	}
	isOMSSLHost := func(sh rawStreamHost) bool {
		return sh.SSL != "" || sh.SSL2 != "" || sh.Port == 15122
	}
	var tier1Plain, tier1SSL, tier2 []rawStreamHost
	for _, sh := range iq.Query.StreamHosts {
		if isRelayHost(sh) {
			if isOMSSLHost(sh) {
				tier1SSL = append(tier1SSL, sh)
			} else {
				tier1Plain = append(tier1Plain, sh)
			}
		} else {
			tier2 = append(tier2, sh)
		}
	}
	orderedHosts := make([]rawStreamHost, 0, len(iq.Query.StreamHosts))
	orderedHosts = append(orderedHosts, tier1SSL...)
	orderedHosts = append(orderedHosts, tier1Plain...)
	orderedHosts = append(orderedHosts, tier2...)

	// Compute routing hash / token once
	dstHash := strings.TrimSpace(pending.Hash)
	if dstHash == "" {
		targetForHash := strings.TrimSpace(iq.To)
		if targetForHash == "" {
			targetForHash = c.myJID
		}
		sum := sha1.Sum([]byte(sid + iq.From + targetForHash))
		dstHash = hex.EncodeToString(sum[:])
	}
	newHashTok := ""
	socksDst := dstHash
	if pending.IsOffline {
		if myBare := bareJID(c.myJID); myBare != "" {
			socksDst = dstHash + "||" + myBare
		}
	} else {
		// Official receiver token (FileTransfer.NextSocksConnection): sender registers
		// _hash alone; receiver presents hash||to||displayname||from||text||orgname||
		// newHash||chatroomBit||encKey||messageID and the streamer pairs on field 1.
		newHashTok = buildFileHash(generateHexID(16), iq.From, c.myJID)
		text := bareJID(iq.From)
		if pending.IsRoom {
			if idx := strings.IndexByte(iq.From, '/'); idx != -1 && idx+1 < len(iq.From) {
				text = iq.From[idx+1:]
			}
		}
		encField := ""
		if len(strings.TrimSpace(pending.EncKey)) == aes.BlockSize && iq.Enc != "0" {
			encField = strings.TrimSpace(pending.EncKey)
		}
		cbit := "0"
		if pending.IsRoom {
			cbit = "1"
		}
		socksDst = strings.Join([]string{dstHash, bareJID(c.myJID), c.getSelfName(), iq.From, text, pending.FileName, newHashTok, cbit, encField, pending.MessageID}, "||")
	}

	var sock net.Conn
	var usedJID string
	for _, sh := range orderedHosts {
		if sock != nil {
			break
		}
		relay := isRelayHost(sh)
		useOMSSL := isOMSSLHost(sh)
		host := strings.TrimSpace(sh.Host)
		if host == "" || host == "0.0.0.0" || host == "127.0.0.1" {
			host = c.host
		}
		port := sh.Port
		if port <= 0 {
			continue
		}
		timeout := 6 * time.Second
		if !relay {
			timeout = 2 * time.Second
		}
		dialPlain := func(h string) (net.Conn, error) {
			return net.DialTimeout("tcp", net.JoinHostPort(h, strconv.Itoa(port)), timeout)
		}
		conn, err := dialPlain(host)
		if err != nil && relay && host != c.host && c.host != "" {
			conn, err = dialPlain(c.host)
		}
		if err != nil {
			logFileRxLine("BS DIALFAIL jid=%s host=%s port=%d relay=%v err=%v", sh.JID, host, port, relay, err)
			continue
		}
		if !useOMSSL && len(socksDst) > 255 {
			// SOCKS5 domain length is one byte; official NonSSL receivers send the
			// token raw instead. The streamer pairs on field 1 either way.
			if _, err := conn.Write([]byte(socksDst)); err != nil {
				conn.Close()
				continue
			}
			sock = conn
			usedJID = sh.JID
			break
		}
		if useOMSSL {
			tlsConn, sslErr := c.omSSLRelayConnect(conn, socksDst)
			if sslErr != nil {
				conn.Close()
				continue
			}
			sock = tlsConn
			usedJID = sh.JID
			break
		}
		_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
		// Standard SOCKS5 greeting (port 15135)
		if _, err := conn.Write([]byte{0x05, 0x01, 0x00}); err != nil {
			conn.Close()
			continue
		}
		gr := make([]byte, 2)
		if _, err := io.ReadFull(conn, gr); err != nil || gr[0] != 0x05 || gr[1] != 0x00 {
			logFileRxLine("BS GREETFAIL jid=%s host=%s port=%d err=%v gr=%v", sh.JID, host, port, err, gr)
			conn.Close()
			continue
		}
		req := make([]byte, 0, 7+len(socksDst))
		req = append(req, 0x05, 0x01, 0x00, 0x03, byte(len(socksDst)))
		req = append(req, []byte(socksDst)...)
		req = append(req, 0x00, 0x00)
		if _, err := conn.Write(req); err != nil {
			conn.Close()
			continue
		}
		hdr := make([]byte, 4)
		if _, err := io.ReadFull(conn, hdr); err != nil || hdr[0] != 0x05 || hdr[1] != 0x00 {
			conn.Close()
			continue
		}
		switch hdr[3] {
		case 0x01:
			_, _ = io.ReadFull(conn, make([]byte, 6))
		case 0x03:
			lb := make([]byte, 1)
			if _, err := io.ReadFull(conn, lb); err == nil {
				_, _ = io.ReadFull(conn, make([]byte, int(lb[0])+2))
			}
		case 0x04:
			_, _ = io.ReadFull(conn, make([]byte, 18))
		}
		sock = conn
		usedJID = sh.JID
		break
	}

	if sock == nil {
		logFileRxLine("BS FAIL all hosts unreachable hash=%s hostsTried=%d", dstHash, len(orderedHosts))
		_ = c.sendRaw(fmt.Sprintf(
			`<iq type='error' id='%s' to='%s' from='%s'><error type='cancel'><item-not-found xmlns='urn:ietf:params:xml:ns:xmpp-stanzas'/></error></iq>`,
			xmlEscape(iq.ID), xmlEscape(iq.From), xmlEscape(c.myJID),
		))
		return
	}
	if !c.trackTransferConn(sock) {
		return
	}
	defer func() {
		c.untrackTransferConn(sock)
		_ = sock.Close()
	}()
	logFileRxLine("BS CONNECTED usedJID=%s hash=%s", usedJID, dstHash)

	// Notify initiator that we connected to the streamhost (include hash, offline='true', chatroom='1' matching OM.File.dll SendStreamHostUsedResponse)
	extraAttrs := ""
	if pending.Hash != "" {
		extraAttrs += fmt.Sprintf(` hash='%s'`, xmlEscape(pending.Hash))
	}
	if pending.IsOffline {
		extraAttrs += ` offline='true'`
	}
	if pending.IsRoom {
		extraAttrs += ` chatroom='1'`
		if newHashTok != "" {
			extraAttrs += fmt.Sprintf(` newhash='%s'`, xmlEscape(newHashTok))
		}
	}
	_ = c.sendRaw(fmt.Sprintf(
		`<iq type='result' id='%s' to='%s' from='%s'%s><query xmlns='http://jabber.org/protocol/bytestreams'><streamhost-used jid='%s'/></query></iq>`,
		xmlEscape(iq.ID), xmlEscape(iq.From), xmlEscape(c.myJID), extraAttrs, xmlEscape(usedJID),
	))

	// Handle server-pushed profile photo ZIP (cmd='102' / downloadprofile='1') without creating a chat message
	if pending.IsDownloadProfile {
		tmpZip := filepath.Join(os.TempDir(), fmt.Sprintf("om_profiles_%d_%s", time.Now().UnixNano(), pending.FileName))
		f, err := os.Create(tmpZip)
		if err != nil {
			return
		}
		_ = sock.SetDeadline(time.Now().Add(2 * time.Minute))
		maxZipRead := maxAutoAcceptProfileZipBytes
		if pending.Size > 0 && pending.Size < maxZipRead {
			maxZipRead = pending.Size
		}
		written, copyErr := io.Copy(f, io.LimitReader(sock, maxZipRead+1))
		_ = f.Close()
		if copyErr != nil || written == 0 || written > maxAutoAcceptProfileZipBytes || (pending.Size > 0 && written != pending.Size) {
			_ = os.Remove(tmpZip)
			return
		}
		if c.cb.OnProfileZip != nil {
			c.cb.OnProfileZip(tmpZip)
		}
		_ = os.Remove(tmpZip)
		return
	}

	// Handle server-pushed room profile photo ZIP (cmd='115' / downloadroomprofile='1')
	if pending.IsDownloadRoomProfile {
		tmpZip := filepath.Join(os.TempDir(), fmt.Sprintf("om_roomprofiles_%d_%s", time.Now().UnixNano(), pending.FileName))
		f, err := os.Create(tmpZip)
		if err != nil {
			return
		}
		_ = sock.SetDeadline(time.Now().Add(2 * time.Minute))
		maxZipRead := maxAutoAcceptProfileZipBytes
		if pending.Size > 0 && pending.Size < maxZipRead {
			maxZipRead = pending.Size
		}
		written, copyErr := io.Copy(f, io.LimitReader(sock, maxZipRead+1))
		_ = f.Close()
		if copyErr != nil || written == 0 || written > maxAutoAcceptProfileZipBytes || (pending.Size > 0 && written != pending.Size) {
			logFileRxLine("ROOMPHOTO zip copyfail written=%d size=%d err=%v", written, pending.Size, copyErr)
			_ = os.Remove(tmpZip)
			return
		}
		if c.cb.OnRoomProfileZip != nil {
			c.cb.OnRoomProfileZip(tmpZip)
		}
		_ = os.Remove(tmpZip)
		return
	}

	// Save incoming file into Phoenix's Received Files\YYYYMM folder
	dlRoot := resolveSharedFilesDir(c.profileDir, "Received Files", "Outpost Phoenix")
	dlDir := filepath.Join(dlRoot, time.Now().Format("200601"))
	if err := os.MkdirAll(dlDir, 0o755); err != nil {
		dlDir = dlRoot
	}

	encKey := strings.TrimSpace(pending.EncKey)
	if encKey == "" {
		encKey = strings.TrimSpace(iq.EncKey)
	}
	encFileSize := pending.EncFileSize
	if encFileSize <= 0 {
		encFileSize = iq.EncFileSize
	}
	isEncrypted := len(encKey) == aes.BlockSize && strings.TrimSpace(iq.Enc) != "0"
	expectedBytes := pending.Size
	if isEncrypted {
		if encFileSize > 0 {
			expectedBytes = encFileSize
		} else if pending.Size > 0 {
			expectedBytes = ((pending.Size / aes.BlockSize) + 1) * aes.BlockSize
		}
	}

	// Write to an isolated temp file first so a parallel Output Messenger instance
	// writing to the same Received Files\YYYYMM folder can never collide mid-transfer.
	tmpPath := filepath.Join(dlDir, fmt.Sprintf(".outpost-dl-%d-%s.tmp", time.Now().UnixNano(), generateHexID(4)))
	f, err := os.Create(tmpPath)
	if err != nil {
		return
	}
	_ = sock.SetDeadline(time.Now().Add(5 * time.Minute))
	maxRead := maxAutoAcceptFileBytes + aes.BlockSize
	if expectedBytes > 0 && expectedBytes <= maxRead {
		maxRead = expectedBytes
	}
	var reader io.Reader = io.LimitReader(sock, maxRead+1)
	if expectedBytes > 0 && expectedBytes <= maxAutoAcceptFileBytes+aes.BlockSize {
		reader = io.LimitReader(sock, expectedBytes)
	}
	written, copyErr := io.Copy(f, reader)
	_ = f.Close()
	if copyErr != nil || written == 0 || written > maxAutoAcceptFileBytes+aes.BlockSize || (expectedBytes > 0 && written < expectedBytes) {
		logFileRxLine("BS COPYFAIL written=%d expected=%d enc=%v copyErr=%v", written, expectedBytes, isEncrypted, copyErr)
		_ = os.Remove(tmpPath)
		return
	}

	readyTmp := tmpPath
	if isEncrypted {
		decTmp := filepath.Join(dlDir, fmt.Sprintf(".outpost-dec-%d-%s.tmp", time.Now().UnixNano(), generateHexID(4)))
		decSize, decErr := decryptOMEncryptedFile(tmpPath, decTmp, encKey)
		_ = os.Remove(tmpPath)
		if decErr != nil || decSize == 0 {
			_ = os.Remove(decTmp)
			return
		}
		written = decSize
		readyTmp = decTmp
	}

	// Pick final non-colliding path only after download & decryption have finished
	outPath := filepath.Join(dlDir, pending.FileName)
	if _, err := os.Stat(outPath); err == nil {
		ext := filepath.Ext(pending.FileName)
		stem := strings.TrimSuffix(pending.FileName, ext)
		outPath = filepath.Join(dlDir, fmt.Sprintf("%s_%d_%s%s", stem, time.Now().Unix(), generateHexID(2), ext))
	}
	if err := os.Rename(readyTmp, outPath); err != nil {
		ext := filepath.Ext(pending.FileName)
		stem := strings.TrimSuffix(pending.FileName, ext)
		outPath = filepath.Join(dlDir, fmt.Sprintf("%s_%d_%s%s", stem, time.Now().Unix(), generateHexID(3), ext))
		if err2 := os.Rename(readyTmp, outPath); err2 != nil {
			_ = os.Remove(readyTmp)
			return
		}
	}
	stampMarkOfTheWeb(outPath)

	logFileRxLine("BS DONE out=%s written=%d enc=%v", outPath, written, isEncrypted)
	now := time.Now()
	if pending.DT != "" {
		for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02T15:04:05"} {
			if parsed, err := time.ParseInLocation(layout, pending.DT, time.UTC); err == nil {
				now = parsed.Local()
				break
			}
		}
	}
	bareFrom := bareJID(pending.FromJID)
	isOutgoing := strings.EqualFold(bareFrom, bareJID(c.myJID))
	peerJID := bareFrom
	if isOutgoing && !pending.IsRoom {
		if toBare := bareJID(strings.TrimSpace(iq.To)); toBare != "" && !strings.EqualFold(toBare, bareJID(c.myJID)) {
			peerJID = toBare
		}
	}
	srvID, _ := strconv.ParseInt(jidLocalPart(peerJID), 10, 64)
	// Use pending.Hash (the 40-char SI transfer hash) so MessageID matches sender & OMLog.db3 read receipts
	msgID := strings.TrimSpace(pending.Hash)
	if msgID == "" {
		msgID = strings.TrimSpace(pending.MessageID)
	}
	if msgID == "" {
		msgID = generateMessageID()
	}
	// Send XEP-0022 <delivered/> ack now that file bytes are saved locally
	if !pending.IsRoom && !isOutgoing && bareFrom != "" {
		_ = c.sendRaw(fmt.Sprintf(
			`<message to='%s' from='%s'><x xmlns='jabber:x:event'><delivered/><id>%s</id></x></message>`,
			xmlEscape(bareFrom), xmlEscape(c.myJID), xmlEscape(msgID),
		))
	}
	msgType := "R"
	fileMode := "file received"
	fromName := jidLocalPart(bareFrom)
	if pending.IsRoom {
		if idx := strings.IndexByte(pending.FromJID, '/'); idx != -1 && idx+1 < len(pending.FromJID) {
			fromName = strings.TrimSpace(pending.FromJID[idx+1:])
		}
	}
	selfName := c.getSelfName()
	toName := selfName
	if isOutgoing {
		msgType = "S"
		fileMode = "file sent"
		fromName = selfName
		toName = jidLocalPart(peerJID)
	}
	baseName := filepath.Base(outPath)
	imgW, imgH := decodeImageDims(outPath)
	msg := Message{
		Table:             "M" + now.Format("200601"),
		LogID:             nextLiveLogID(),
		Date:              now.Format("2006-01-02"),
		Time:              now.Format("15:04:05"),
		UserID:            srvID,
		Type:              msgType,
		From:              fromName,
		To:                toName,
		ChatKey:           peerJID,
		IsChatroom:        pending.IsRoom,
		IsOutgoing:        isOutgoing,
		IsUnread:          !isOutgoing,
		IsFile:            true,
		Message:           baseName,
		FileName:          baseName,
		FilePath:          outPath,
		FileSize:          formatByteSize(written),
		FileMode:          fileMode,
		FileDescription:   pending.FileDescription,
		IsAcknowledgement: pending.NeedAck,
		MessageID:         msgID,
		ImgWidth:          imgW,
		ImgHeight:         imgH,
		ReplyMessageID:    pending.ReplyMessageID,
	}
	if pending.IsRoom {
		rk := pending.ChatroomKey
		if rk == "" {
			rk = bareFrom
		}
		msg.ChatKey = rk
		msg.GroupChatKey = rk
		msg.ConvoKey = "room:" + rk
		// Room JID localpart is not a user id; leave UserID 0 here and let
		// app-side identity resolution fill the sender's server id.
		msg.UserID = 0
	}
	if c.cb.OnMessage != nil {
		c.cb.OnMessage(msg)
	}
}

func (c *XMPPClient) SendPresence(presenceType, show, statusText string) error {
	var b strings.Builder
	if presenceType != "" {
		fmt.Fprintf(&b, "<presence type='%s'>", xmlEscape(presenceType))
	} else {
		b.WriteString("<presence>")
	}
	if show != "" {
		fmt.Fprintf(&b, "<show>%s</show>", xmlEscape(show))
	}
	fmt.Fprintf(&b, "<status>%s</status>", xmlEscape(statusText))
	b.WriteString("<priority>5</priority></presence>")
	return c.sendRaw(b.String())
}

func (c *XMPPClient) BroadcastPhotoKey(presenceType, show, statusText, photoKey string) error {
	var b strings.Builder
	if presenceType != "" {
		fmt.Fprintf(&b, "<presence type='%s'>", xmlEscape(presenceType))
	} else {
		b.WriteString("<presence>")
	}
	if show != "" {
		fmt.Fprintf(&b, "<show>%s</show>", xmlEscape(show))
	}
	fmt.Fprintf(&b, "<status>%s</status>", xmlEscape(statusText))
	b.WriteString("<priority>5</priority>")
	pk := strings.TrimSpace(photoKey)
	if pk != "" {
		fmt.Fprintf(&b, "<x xmlns='vcard-temp:x:update'><photo>%s</photo></x>", xmlEscape(pk))
	} else {
		b.WriteString("<x xmlns='vcard-temp:x:update'><photo/></x>")
	}
	b.WriteString("</presence>")
	return c.sendRaw(b.String())
}

func (c *XMPPClient) FetchVCard(targetJID string) (VCardInfo, error) {
	to := bareJID(strings.TrimSpace(targetJID))
	if to == "" {
		to = bareJID(c.myJID)
	}
	if to != "" && !strings.Contains(to, "@") {
		to += "@a"
	}
	id := "vc_get_" + generateHexID(4)
	stanza := fmt.Sprintf(
		`<iq id='%s' type='get' to='%s'><vCard xmlns='vcard-temp'/></iq>`,
		xmlEscape(id), xmlEscape(to),
	)
	resp, err := c.sendIQAndWait(id, stanza, 10*time.Second)
	if err != nil {
		return VCardInfo{}, err
	}
	if resp.Type == "error" || resp.VCard == nil {
		return VCardInfo{}, errors.New("server returned no vCard")
	}
	email := strings.TrimSpace(resp.VCard.Email)
	if email == "" {
		email = strings.TrimSpace(resp.VCard.EmailUserID)
	}
	out := VCardInfo{
		Nickname:  strings.TrimSpace(resp.VCard.Nickname),
		GroupName: strings.TrimSpace(resp.VCard.GroupName),
		Title:     strings.TrimSpace(resp.VCard.Title),
		Email:     email,
		Phone:     strings.TrimSpace(resp.VCard.MobilePhone),
		PhotoKey:  strings.TrimSpace(resp.VCard.PhotoKey),
	}
	if resp.VCard.Photo != nil {
		bv := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(resp.VCard.Photo.BinVal), "\r", ""), "\n", "")
		if bv != "" {
			mime := strings.TrimSpace(resp.VCard.Photo.Type)
			if mime == "" {
				mime = "image/jpeg"
			}
			out.PhotoDataURL = "data:" + mime + ";base64," + bv
		}
	}
	return out, nil
}

func (c *XMPPClient) FetchMyVCard() (VCardInfo, error) {
	return c.FetchVCard(c.myJID)
}

func (c *XMPPClient) UpdateMyVCard(title, email, phone string, photoJPEG []byte, removePhoto bool) error {
	id := "vc_set_" + generateHexID(4)
	var b strings.Builder
	// Output Messenger's frmSettings.PublishUserProfile sends <iq id='...' type='set'><vCard ...>
	// without a 'from' attribute and does not block waiting for an IQ result (server does not reply).
	fmt.Fprintf(&b, `<iq id='%s' type='set'><vCard xmlns='vcard-temp'>`, xmlEscape(id))
	fmt.Fprintf(&b, `<MOBILE_PHONE>%s</MOBILE_PHONE>`, xmlEscape(phone))
	fmt.Fprintf(&b, `<EMAIL>%s</EMAIL>`, xmlEscape(email))
	fmt.Fprintf(&b, `<TITLE>%s</TITLE>`, xmlEscape(title))
	if removePhoto {
		b.WriteString(`<PHOTO/>`)
	} else if len(photoJPEG) > 0 {
		fmt.Fprintf(&b, `<PHOTO><TYPE>image/jpeg</TYPE><BINVAL>%s</BINVAL></PHOTO>`, base64.StdEncoding.EncodeToString(photoJPEG))
	}
	b.WriteString(`</vCard></iq>`)
	return c.sendRaw(b.String())
}

func socks5Connect(sock net.Conn, dstHash string) error {
	_ = sock.SetDeadline(time.Now().Add(30 * time.Second))
	if _, err := sock.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		return err
	}
	greetResp := make([]byte, 2)
	if _, err := io.ReadFull(sock, greetResp); err != nil || greetResp[0] != 0x05 || greetResp[1] != 0x00 {
		return fmt.Errorf("SOCKS5 auth failed (%v)", err)
	}
	req := make([]byte, 0, 7+len(dstHash))
	req = append(req, 0x05, 0x01, 0x00, 0x03, byte(len(dstHash)))
	req = append(req, []byte(dstHash)...)
	req = append(req, 0x00, 0x00)
	if _, err := sock.Write(req); err != nil {
		return err
	}
	hdr := make([]byte, 4)
	if _, err := io.ReadFull(sock, hdr); err != nil || hdr[0] != 0x05 || hdr[1] != 0x00 {
		return fmt.Errorf("SOCKS5 rejected stream (code=%d, err=%v)", hdr[1], err)
	}
	switch hdr[3] {
	case 0x01:
		_, _ = io.ReadFull(sock, make([]byte, 6))
	case 0x03:
		lb := make([]byte, 1)
		if _, err := io.ReadFull(sock, lb); err == nil {
			_, _ = io.ReadFull(sock, make([]byte, int(lb[0])+2))
		}
	case 0x04:
		_, _ = io.ReadFull(sock, make([]byte, 18))
	}
	return nil
}

// RequestDownloadProfiles mirrors Output Messenger's DownloadProfileHelper.RequestDownloadUserProfile.
// Passing nil or an empty slice sends body "-1" to fetch all users' profile photos in a single ZIP.
func (c *XMPPClient) RequestDownloadProfiles(userIDs []int64) error {
	body := "-1"
	if len(userIDs) > 0 {
		parts := make([]string, 0, len(userIDs))
		for _, id := range userIDs {
			if id > 0 {
				parts = append(parts, strconv.FormatInt(id, 10))
			}
		}
		if len(parts) > 0 {
			body = strings.Join(parts, ",")
		}
	}
	stanza := fmt.Sprintf(
		`<message type='custom' from='%s' mt='5' cmd='102'><body>%s</body></message>`,
		xmlEscape(c.myJID), xmlEscape(body),
	)
	return c.sendRaw(stanza)
}

// RequestDownloadRoomProfiles mirrors RoomProfileHelper.RequestDownloadRoomProfile (cmd='115').
// RoomPhotoDownload is one room photo fetch target for cmd115, grouped by
// remote server id like RoomProfileHelper buckets.
type RoomPhotoDownload struct {
	RoomBare string
	RSID     int64
}

func (c *XMPPClient) RequestDownloadRoomProfiles(reqs []RoomPhotoDownload) error {
	order := []int64{}
	groups := make(map[int64][]string)
	for _, r := range reqs {
		k := strings.TrimSpace(r.RoomBare)
		if k == "" {
			continue
		}
		if _, ok := groups[r.RSID]; !ok {
			order = append(order, r.RSID)
		}
		groups[r.RSID] = append(groups[r.RSID], k)
	}
	for _, rsid := range order {
		rsidAttr := ""
		if rsid > 0 {
			rsidAttr = fmt.Sprintf(` rsid='%d'`, rsid)
		}
		stanza := fmt.Sprintf(
			`<message type='custom' from='%s' mt='5' cmd='115'%s><body>%s</body></message>`,
			xmlEscape(c.myJID), rsidAttr, xmlEscape(strings.Join(groups[rsid], ",")),
		)
		if err := c.sendRaw(stanza); err != nil {
			return err
		}
	}
	return nil
}

// UploadProfilePhoto mirrors Output Messenger's SendProfileAsFile SI transfer (uploadprofile='1' silent='true').
func (c *XMPPClient) UploadProfilePhoto(filePath string) error {
	return c.uploadProfilePhotoTo(c.myJID, filePath, false)
}

// UploadRoomProfilePhoto mirrors RoomProfileHelper.SendProfileAsFile (uploadroomprofile='1' silent='true' to the room bare JID).
func (c *XMPPClient) UploadRoomProfilePhoto(roomBare, filePath string) error {
	return c.uploadProfilePhotoTo(bareJID(roomBare), filePath, true)
}

func (c *XMPPClient) uploadProfilePhotoTo(toJID, filePath string, isRoom bool) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}
	c.streamMu.RLock()
	streamerJID, streamHost, streamPort, streamSSL := c.streamerJID, c.streamHost, c.streamPort, c.streamSSL
	c.streamMu.RUnlock()
	if streamerJID == "" || streamPort == 0 {
		c.discoverStreamHost()
		c.streamMu.RLock()
		streamerJID, streamHost, streamPort, streamSSL = c.streamerJID, c.streamHost, c.streamPort, c.streamSSL
		c.streamMu.RUnlock()
	}
	if streamerJID == "" || streamPort == 0 {
		return errors.New("no streamhost available for profile photo upload")
	}
	uploadAttr := `uploadprofile='1'`
	sidPrefix := "pf_"
	if isRoom {
		uploadAttr = `uploadroomprofile='1'`
		sidPrefix = "rp_"
	}
	fileName := filepath.Base(filePath)
	sid := sidPrefix + generateHexID(8)
	dt := time.Now().UTC().Format("2006-01-02 15:04:05")
	// Func.BuildHash: conference/groupfile JIDs hash the sid alone.
	hashInput := sid + c.myJID + toJID
	if isRoom || strings.Contains(toJID, "conference.") || strings.Contains(toJID, "groupfile.") {
		hashInput = sid
	}
	initHashSum := sha1.Sum([]byte(hashInput))
	initHash := hex.EncodeToString(initHashSum[:])

	siID := "si_" + generateHexID(4)
	siStanza := fmt.Sprintf(
		`<iq id='%s' type='set' to='%s' from='%s' hash='%s' dt='%s' silent='true' %s>`+
			`<si xmlns='http://jabber.org/protocol/si' id='%s' profile='http://jabber.org/protocol/si/profile/file-transfer'>`+
			`<file xmlns='http://jabber.org/protocol/si/profile/file-transfer' name='%s' orgname='%s' size='%d'><range/></file>`+
			`<feature xmlns='http://jabber.org/protocol/feature-neg'><x xmlns='jabber:x:data' type='form'>`+
			`<field var='stream-method' type='list-single'><option><value>http://jabber.org/protocol/bytestreams</value></option></field>`+
			`</x></feature></si></iq>`,
		xmlEscape(siID), xmlEscape(toJID), xmlEscape(c.myJID), xmlEscape(initHash), xmlEscape(dt), uploadAttr,
		xmlEscape(sid), xmlEscape(fileName), xmlEscape(fileName), info.Size(),
	)
	logFileRxLine("ROOMUPLOAD SI sent room=%v to=%s sid=%s file=%s size=%d", isRoom, toJID, sid, fileName, info.Size())
	siResp, err := c.sendIQAndWait(siID, siStanza, 15*time.Second)
	if err != nil {
		logFileRxLine("ROOMUPLOAD SI wait failed room=%v err=%v", isRoom, err)
		return fmt.Errorf("profile photo offer failed: %w", err)
	}
	logFileRxLine("ROOMUPLOAD SI result room=%v type=%s from=%s", isRoom, siResp.Type, siResp.From)
	if siResp.Type == "error" {
		return errors.New("profile photo offer rejected by server")
	}

	targetJID := toJID
	if !isRoom && strings.TrimSpace(siResp.From) != "" {
		targetJID = strings.TrimSpace(siResp.From)
	}
	// Match OM.File.FileTransfer.SendStreamHosts: offline='true' and enc='0' must be on <iq> itself
	// so the server intercepts the self-addressed uploadprofile bytestream offer instead of timing out.
	iqExtra := ` enc='0' offline='true'`
	if siResp.Offline != "" && siResp.Offline != "1" && !strings.EqualFold(siResp.Offline, "true") {
		iqExtra = ` enc='0'`
	}

	bsID := "bs_" + generateHexID(4)
	bsStanza := fmt.Sprintf(
		`<iq id='%s' type='set' to='%s' from='%s'%s>`+
			`<query xmlns='http://jabber.org/protocol/bytestreams' sid='%s'>`+
			`<streamhost jid='%s' host='%s' port='%d'/>`+
			`</query></iq>`,
		xmlEscape(bsID), xmlEscape(targetJID), xmlEscape(c.myJID), iqExtra,
		xmlEscape(sid),
		xmlEscape(streamerJID), xmlEscape(streamHost), streamPort,
	)
	bsResp, err := c.sendIQAndWait(bsID, bsStanza, 15*time.Second)
	if err != nil {
		logFileRxLine("ROOMUPLOAD BS wait failed room=%v to=%s err=%v", isRoom, targetJID, err)
		return fmt.Errorf("profile photo bytestream failed: %w", err)
	}
	logFileRxLine("ROOMUPLOAD BS result room=%v type=%s from=%s", isRoom, bsResp.Type, bsResp.From)
	if bsResp.Type == "error" {
		return errors.New("profile photo bytestream rejected by server")
	}

	dialHost := streamHost
	if dialHost == "" || dialHost == "0.0.0.0" || dialHost == "127.0.0.1" {
		dialHost = c.host
	}
	addr := net.JoinHostPort(dialHost, strconv.Itoa(streamPort))
	var sock net.Conn
	if streamSSL {
		sock, err = dialServerTLS(c.profileDir, dialHost, addr, 10*time.Second)
	} else {
		sock, err = net.DialTimeout("tcp", addr, 10*time.Second)
	}
	if err != nil && dialHost != c.host && c.host != "" {
		addr2 := net.JoinHostPort(c.host, strconv.Itoa(streamPort))
		if streamSSL {
			sock, err = dialServerTLS(c.profileDir, c.host, addr2, 10*time.Second)
		} else {
			sock, err = net.DialTimeout("tcp", addr2, 10*time.Second)
		}
	}
	if err != nil {
		return fmt.Errorf("could not connect to streamhost %s: %w", addr, err)
	}
	if !c.trackTransferConn(sock) {
		return errors.New("client disconnected during profile upload")
	}
	defer func() {
		c.untrackTransferConn(sock)
		_ = sock.Close()
	}()
	if err := socks5Connect(sock, initHash); err != nil {
		logFileRxLine("ROOMUPLOAD socks failed room=%v err=%v", isRoom, err)
		return err
	}
	logFileRxLine("ROOMUPLOAD socks ok room=%v addr=%s", isRoom, addr)
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	_ = sock.SetDeadline(time.Now().Add(60 * time.Second))
	written, err := io.Copy(sock, f)
	if err != nil {
		logFileRxLine("ROOMUPLOAD copy failed room=%v written=%d err=%v", isRoom, written, err)
		return fmt.Errorf("profile photo upload interrupted: %w", err)
	}
	logFileRxLine("ROOMUPLOAD copied room=%v written=%d", isRoom, written)
	// Keep socket open until server finishes reading the uploaded profile photo and closes the relay
	_ = sock.SetReadDeadline(time.Now().Add(8 * time.Second))
	_, _ = io.Copy(io.Discard, sock)
	return nil
}

func (c *XMPPClient) handleDisconnect(err error) {
	c.closeMu.Lock()
	if c.closed {
		c.closeMu.Unlock()
		return
	}
	c.closed = true
	close(c.stopCh)
	c.closeMu.Unlock()

	c.closeActiveTransfers()

	c.writeMu.Lock()
	if c.conn != nil {
		_ = c.conn.Close()
	}
	c.writeMu.Unlock()

	if c.cb.OnDisconnected != nil {
		c.cb.OnDisconnected(c, err)
	}
}

func (c *XMPPClient) Close() {
	c.closeMu.Lock()
	if c.closed {
		c.closeMu.Unlock()
		return
	}
	c.closed = true
	close(c.stopCh)
	c.closeMu.Unlock()

	c.closeActiveTransfers()
	_ = c.sendRaw("</stream:stream>")
	c.writeMu.Lock()
	if c.conn != nil {
		_ = c.conn.Close()
	}
	c.writeMu.Unlock()
}

type ServerSearchRequest struct {
	Query   string `json:"query"`
	From    string `json:"from"`
	Convo   string `json:"convo"`
	HasFile bool   `json:"hasFile"`
	HasLink bool   `json:"hasLink"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Limit   int    `json:"limit"`
}

type ServerSearchItem struct {
	MessageID string `json:"messageId"`
	DateTime  string `json:"dateTime"`
	Date      string `json:"date"`
	Time      string `json:"time"`
	From      string `json:"from"`
	To        string `json:"to"`
	Room      string `json:"room"`
	Body      string `json:"body"`
	IsFile    bool   `json:"isFile"`
	FileName  string `json:"fileName"`
}

type LinkPreview struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
	Site        string `json:"site"`
}

type ActiveSession struct {
	ID          string `json:"id"`
	Resource    string `json:"resource"`
	Remote      string `json:"remote"`
	ConnectedAt string `json:"connectedAt"`
	Current     bool   `json:"current"`
}

func iqErrorMessage(iq rawIQ, fallback string) error {
	if iq.Error != nil {
		if t := strings.TrimSpace(iq.Error.Text); t != "" {
			return errors.New(t)
		}
		if iq.Error.Code != "" {
			return fmt.Errorf("%s (code %s)", fallback, iq.Error.Code)
		}
		if iq.Error.Type != "" {
			return fmt.Errorf("%s (%s)", fallback, iq.Error.Type)
		}
	}
	return errors.New(fallback)
}

func splitServerSearchDT(dt string) (string, string) {
	s := strings.TrimSpace(dt)
	if s == "" {
		return "", ""
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			local := t.In(time.Local)
			return local.Format("2006-01-02"), local.Format("15:04:05")
		}
	}
	if idx := strings.IndexAny(s, " T"); idx > 0 {
		return s[:idx], strings.TrimSpace(s[idx+1:])
	}
	return s, ""
}

func (c *XMPPClient) SearchMessages(req ServerSearchRequest) ([]ServerSearchItem, error) {
	id := "srch_" + generateHexID(4)
	var attrs strings.Builder
	if q := strings.TrimSpace(req.Query); q != "" {
		attrs.WriteString(fmt.Sprintf(` q='%s'`, xmlEscape(q)))
	}
	if from := strings.TrimSpace(req.From); from != "" {
		attrs.WriteString(fmt.Sprintf(` from='%s'`, xmlEscape(from)))
	}
	if convo := strings.TrimSpace(req.Convo); convo != "" {
		attrs.WriteString(fmt.Sprintf(` convo='%s'`, xmlEscape(convo)))
	}
	if req.HasFile {
		attrs.WriteString(` has_file='1'`)
	}
	if req.HasLink {
		attrs.WriteString(` has_link='1'`)
	}
	if before := strings.TrimSpace(req.Before); before != "" {
		attrs.WriteString(fmt.Sprintf(` before='%s'`, xmlEscape(before)))
	}
	if after := strings.TrimSpace(req.After); after != "" {
		attrs.WriteString(fmt.Sprintf(` after='%s'`, xmlEscape(after)))
	}
	if req.Limit > 0 {
		attrs.WriteString(fmt.Sprintf(` limit='%d'`, req.Limit))
	}
	stanza := fmt.Sprintf(`<iq type='get' id='%s'><query xmlns='outpost:search'%s/></iq>`, xmlEscape(id), attrs.String())
	resp, err := c.sendIQAndWait(id, stanza, 6*time.Second)
	if err != nil {
		return nil, err
	}
	if resp.Type == "error" {
		return nil, iqErrorMessage(resp, "server search failed")
	}
	var parsed struct {
		Query struct {
			Items []struct {
				MID      string `xml:"mid,attr"`
				DT       string `xml:"dt,attr"`
				From     string `xml:"from,attr"`
				To       string `xml:"to,attr"`
				Room     string `xml:"room,attr"`
				Body     string `xml:"body,attr"`
				IsFile   string `xml:"is_file,attr"`
				FileName string `xml:"file_name,attr"`
			} `xml:"item"`
		} `xml:"query"`
	}
	if err := xml.Unmarshal([]byte("<iq>"+resp.InnerXML+"</iq>"), &parsed); err != nil {
		return nil, fmt.Errorf("parse search response: %w", err)
	}
	out := make([]ServerSearchItem, 0, len(parsed.Query.Items))
	for _, it := range parsed.Query.Items {
		dateStr, timeStr := splitServerSearchDT(it.DT)
		out = append(out, ServerSearchItem{
			MessageID: it.MID,
			DateTime:  it.DT,
			Date:      dateStr,
			Time:      timeStr,
			From:      it.From,
			To:        it.To,
			Room:      it.Room,
			Body:      it.Body,
			IsFile:    it.IsFile == "1" || strings.EqualFold(it.IsFile, "true"),
			FileName:  it.FileName,
		})
	}
	return out, nil
}

func formatBytesLabel(raw string) string {
	n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || n <= 0 {
		return raw
	}
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (c *XMPPClient) RequestFileFetch(msgID string) (string, error) {
	msgID = strings.TrimSpace(msgID)
	if msgID == "" {
		return "", errors.New("missing message ID")
	}
	id := "ff_" + generateHexID(4)
	stanza := fmt.Sprintf(`<iq type='set' id='%s'><query xmlns='outpost:file-fetch' msg_id='%s'/></iq>`, xmlEscape(id), xmlEscape(msgID))
	resp, err := c.sendIQAndWait(id, stanza, 6*time.Second)
	if err != nil {
		return "", err
	}
	if resp.Type == "error" {
		return "", iqErrorMessage(resp, "file fetch request failed")
	}
	if resp.Query != nil && strings.TrimSpace(resp.Query.Status) != "" {
		return strings.TrimSpace(resp.Query.Status), nil
	}
	return "requested", nil
}

// ServeFileForFetch streams an already-sent local file directly to a requesting
// recipient over the existing SOCKS5 relay, preserving origMsgID as the SI hash
// so the recipient merges FilePath into the existing history row in-place.
func (c *XMPPClient) ServeFileForFetch(requesterFullJID, filePath, origMsgID string, isRoom bool, roomKey string) error {
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		return errors.New("local file unavailable")
	}
	c.streamMu.RLock()
	streamerJID, streamHost, streamPort, streamSSL := c.streamerJID, c.streamHost, c.streamPort, c.streamSSL
	c.streamMu.RUnlock()
	if streamerJID == "" || streamPort == 0 {
		c.discoverStreamHost()
		c.streamMu.RLock()
		streamerJID, streamHost, streamPort, streamSSL = c.streamerJID, c.streamHost, c.streamPort, c.streamSSL
		c.streamMu.RUnlock()
	}
	if streamerJID == "" || streamPort == 0 {
		return errors.New("server did not advertise a SOCKS5 file streamhost")
	}

	sid := "ft_" + generateHexID(8)
	siID := "si_" + generateHexID(4)
	fileName := filepath.Base(filePath)
	fileSize := info.Size()
	dt := time.Now().UTC().Format("2006-01-02 15:04:05")

	extraIQ := ` fetch_serve='1'`
	extraSI := ` fetch_serve='1'`
	if isRoom && strings.TrimSpace(roomKey) != "" {
		extraIQ += fmt.Sprintf(` chatroom='1' chatroomkey='%s'`, xmlEscape(roomKey))
		extraSI += fmt.Sprintf(` chatroom='1' chatroomkey='%s' indx='1'`, xmlEscape(roomKey))
	}

	siStanza := fmt.Sprintf(
		`<iq id='%s' type='set' to='%s' from='%s' hash='%s' messageid='%s' dt='%s' indx='1'%s>`+
			`<si xmlns='http://jabber.org/protocol/si' id='%s' profile='http://jabber.org/protocol/si/profile/file-transfer' messageid='%s' dt='%s'%s>`+
			`<file xmlns='http://jabber.org/protocol/si/profile/file-transfer' name='%s' orgname='%s' size='%d'><range/></file>`+
			`<feature xmlns='http://jabber.org/protocol/feature-neg'><x xmlns='jabber:x:data' type='form'>`+
			`<field var='stream-method' type='list-single'><option><value>http://jabber.org/protocol/bytestreams</value></option></field>`+
			`</x></feature></si></iq>`,
		xmlEscape(siID), xmlEscape(requesterFullJID), xmlEscape(c.myJID),
		xmlEscape(origMsgID), xmlEscape(origMsgID), xmlEscape(dt), extraIQ,
		xmlEscape(sid), xmlEscape(origMsgID), xmlEscape(dt), extraSI,
		xmlEscape(fileName), xmlEscape(fileName), fileSize,
	)
	siResp, err := c.sendIQAndWait(siID, siStanza, 15*time.Second)
	if err != nil || siResp.Type == "error" {
		return fmt.Errorf("fetch serve SI rejected: %v", err)
	}
	targetJID := requesterFullJID
	if strings.TrimSpace(siResp.From) != "" {
		targetJID = strings.TrimSpace(siResp.From)
	}

	bsID := "bs_" + generateHexID(4)
	bsStanza := fmt.Sprintf(
		`<iq id='%s' type='set' to='%s' from='%s' enc='0'>`+
			`<query xmlns='http://jabber.org/protocol/bytestreams' sid='%s'>`+
			`<streamhost jid='%s' host='%s' port='%d'/>`+
			`</query></iq>`,
		xmlEscape(bsID), xmlEscape(targetJID), xmlEscape(c.myJID),
		xmlEscape(sid), xmlEscape(streamerJID), xmlEscape(streamHost), streamPort,
	)
	bsResp, err := c.sendIQAndWait(bsID, bsStanza, 20*time.Second)
	if err != nil || bsResp.Type == "error" {
		return fmt.Errorf("fetch serve bytestream rejected: %v", err)
	}

	addr := net.JoinHostPort(streamHost, strconv.Itoa(streamPort))
	var sock net.Conn
	if streamSSL {
		sock, err = dialServerTLS(c.profileDir, streamHost, addr, 10*time.Second)
	} else {
		sock, err = net.DialTimeout("tcp", addr, 10*time.Second)
	}
	if err != nil && streamHost != c.host && c.host != "" {
		addr2 := net.JoinHostPort(c.host, strconv.Itoa(streamPort))
		if streamSSL {
			sock, err = dialServerTLS(c.profileDir, c.host, addr2, 10*time.Second)
		} else {
			sock, err = net.DialTimeout("tcp", addr2, 10*time.Second)
		}
	}
	if err != nil {
		return err
	}
	defer sock.Close()
	_ = sock.SetDeadline(time.Now().Add(5 * time.Minute))
	if err := socks5Connect(sock, origMsgID); err != nil {
		return err
	}
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(sock, f)
	return err
}

func (c *XMPPClient) UnfurlURL(rawURL string) (LinkPreview, error) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return LinkPreview{}, errors.New("empty URL")
	}
	id := "unfurl_" + generateHexID(4)
	stanza := fmt.Sprintf(`<iq type='get' id='%s'><query xmlns='outpost:unfurl' url='%s'/></iq>`, xmlEscape(id), xmlEscape(u))
	resp, err := c.sendIQAndWait(id, stanza, 6*time.Second)
	if err != nil {
		return LinkPreview{}, err
	}
	if resp.Type == "error" {
		return LinkPreview{}, iqErrorMessage(resp, "link preview failed")
	}
	var parsed struct {
		Query struct {
			URL         string `xml:"url,attr"`
			Title       string `xml:"title,attr"`
			Description string `xml:"description,attr"`
			Image       string `xml:"image,attr"`
			Site        string `xml:"site,attr"`
		} `xml:"query"`
	}
	if err := xml.Unmarshal([]byte("<iq>"+resp.InnerXML+"</iq>"), &parsed); err != nil {
		return LinkPreview{}, fmt.Errorf("parse unfurl response: %w", err)
	}
	preview := LinkPreview{
		URL:         parsed.Query.URL,
		Title:       parsed.Query.Title,
		Description: parsed.Query.Description,
		Image:       parsed.Query.Image,
		Site:        parsed.Query.Site,
	}
	if preview.URL == "" {
		preview.URL = u
	}
	return preview, nil
}

func (c *XMPPClient) ChangePassword(currentPassword, newPassword string) error {
	if currentPassword == "" || newPassword == "" {
		return errors.New("current and new passwords are required")
	}
	id := "pwd_" + generateHexID(4)
	stanza := fmt.Sprintf(
		`<iq type='set' id='%s'><query xmlns='outpost:password' current='%s' next='%s'/></iq>`,
		xmlEscape(id), xmlEscape(currentPassword), xmlEscape(newPassword),
	)
	resp, err := c.sendIQAndWait(id, stanza, 6*time.Second)
	if err != nil {
		return err
	}
	if resp.Type == "error" {
		return iqErrorMessage(resp, "password change failed")
	}
	var parsed struct {
		Query struct {
			OK string `xml:"ok,attr"`
		} `xml:"query"`
	}
	if err := xml.Unmarshal([]byte("<iq>"+resp.InnerXML+"</iq>"), &parsed); err != nil {
		return fmt.Errorf("parse password response: %w", err)
	}
	if parsed.Query.OK != "1" && !strings.EqualFold(parsed.Query.OK, "true") {
		return errors.New("server did not confirm password change")
	}
	return nil
}

func (c *XMPPClient) ListSessions() ([]ActiveSession, error) {
	id := "sess_" + generateHexID(4)
	stanza := fmt.Sprintf(`<iq type='get' id='%s'><query xmlns='outpost:sessions'/></iq>`, xmlEscape(id))
	resp, err := c.sendIQAndWait(id, stanza, 6*time.Second)
	if err != nil {
		return nil, err
	}
	if resp.Type == "error" {
		return nil, iqErrorMessage(resp, "failed to list sessions")
	}
	var parsed struct {
		Query struct {
			Sessions []struct {
				ID          string `xml:"id,attr"`
				Resource    string `xml:"resource,attr"`
				Remote      string `xml:"remote,attr"`
				ConnectedAt string `xml:"connected_at,attr"`
				Current     string `xml:"current,attr"`
			} `xml:"session"`
		} `xml:"query"`
	}
	if err := xml.Unmarshal([]byte("<iq>"+resp.InnerXML+"</iq>"), &parsed); err != nil {
		return nil, fmt.Errorf("parse sessions response: %w", err)
	}
	out := make([]ActiveSession, 0, len(parsed.Query.Sessions))
	for _, s := range parsed.Query.Sessions {
		out = append(out, ActiveSession{
			ID:          s.ID,
			Resource:    s.Resource,
			Remote:      s.Remote,
			ConnectedAt: s.ConnectedAt,
			Current:     s.Current == "1" || strings.EqualFold(s.Current, "true"),
		})
	}
	return out, nil
}

func (c *XMPPClient) RevokeSession(sessionID string) error {
	sid := strings.TrimSpace(sessionID)
	if sid == "" {
		return errors.New("missing session ID")
	}
	id := "srev_" + generateHexID(4)
	stanza := fmt.Sprintf(
		`<iq type='set' id='%s'><query xmlns='outpost:sessions' action='revoke' session_id='%s'/></iq>`,
		xmlEscape(id), xmlEscape(sid),
	)
	resp, err := c.sendIQAndWait(id, stanza, 6*time.Second)
	if err != nil {
		return err
	}
	if resp.Type == "error" {
		return iqErrorMessage(resp, "failed to revoke session")
	}
	var parsed struct {
		Query struct {
			Revoked string `xml:"revoked,attr"`
		} `xml:"query"`
	}
	if err := xml.Unmarshal([]byte("<iq>"+resp.InnerXML+"</iq>"), &parsed); err != nil {
		return fmt.Errorf("parse revoke session response: %w", err)
	}
	if parsed.Query.Revoked != "1" && !strings.EqualFold(parsed.Query.Revoked, "true") {
		return errors.New("server did not confirm session revocation")
	}
	return nil
}
