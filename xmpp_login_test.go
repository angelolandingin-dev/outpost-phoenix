package main

import (
	"encoding/xml"
	"strings"
	"testing"
)

func decodeSuccessTag(t *testing.T, raw string) string {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(raw))
	for {
		tok, err := dec.Token()
		if err != nil {
			t.Fatalf("token error on %q: %v", raw, err)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "success" {
			return extractSuccessDetail(dec, se)
		}
	}
}

func TestExtractSuccessDetail(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "Detail attribute",
			raw:  `<success xmlns='urn:ietf:params:xml:ns:xmpp-sasl' Detail='0^1^2^alice^Alice &gt;K&gt; Ops &gt;P&gt; Core'/>`,
			want: "0^1^2^alice^Alice >K> Ops >P> Core",
		},
		{
			name: "chardata fallback",
			raw:  `<success xmlns='urn:ietf:params:xml:ns:xmpp-sasl'>0^1^2^bob^Bob</success>`,
			want: "0^1^2^bob^Bob",
		},
		{
			name: "Detail attribute takes precedence over chardata",
			raw:  `<success xmlns='urn:ietf:params:xml:ns:xmpp-sasl' Detail='from-attr'>from-text</success>`,
			want: "from-attr",
		},
	}
	for _, tc := range cases {
		if got := decodeSuccessTag(t, tc.raw); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestApplyLoginSettingsParsesDisplayNameAndUnescapes(t *testing.T) {
	prof := ensureOMProfileDir(t.TempDir(), "alice")
	fields := make([]string, 40)
	fields[3] = "alice"
	fields[4] = "Alice >K> Dev >P> Team"
	fields[22] = "1"
	fields[26] = "3.0.16.0"
	fields[31] = "1"
	fields[36] = "1"
	fields[37] = "9"

	c := &XMPPClient{
		username:   "alice",
		selfName:   "alice",
		profileDir: prof,
	}
	c.applyLoginSettings(strings.Join(fields, "^"))

	wantDisplay := "Alice ^ Dev | Team"
	if got := c.SelfDisplayName(); got != wantDisplay {
		t.Fatalf("SelfDisplayName() = %q, want %q", got, wantDisplay)
	}
	if c.selfName != wantDisplay {
		t.Fatalf("selfName = %q, want %q", c.selfName, wantDisplay)
	}
	if c.serverVersion != "3.0.16.0" {
		t.Fatalf("serverVersion = %q, want 3.0.16.0", c.serverVersion)
	}
	if !c.displayMobileOnline || !c.saveLogOnServer || !c.ipRangeEnabled || c.networkID != 9 {
		t.Fatalf("unexpected flags: mobile=%v saveLog=%v ipRange=%v nid=%d",
			c.displayMobileOnline, c.saveLogOnServer, c.ipRangeEnabled, c.networkID)
	}
	if got := getOMDBSetting(prof, "display_name"); got != wantDisplay {
		t.Fatalf("om_settings display_name = %q, want %q", got, wantDisplay)
	}
	if got := getOMDBSetting(prof, "ServerVersion"); got != "3.0.16.0" {
		t.Fatalf("om_settings ServerVersion = %q, want 3.0.16.0", got)
	}
}

func TestHandleXMPPRosterUsesLoginDisplayNameForSelf(t *testing.T) {
	c := &XMPPClient{
		username: "alice01",
		selfName: "alice01",
		myJID:    "42@a/om",
	}
	c.applyLoginSettings("0^1^2^alice01^Alice Cooper")

	a := &App{
		xmpp: c,
		meta: newMetadataCache(),
		auth: AuthState{
			Authenticated: true,
			Username:      "alice01",
			MyJID:         "42@a/om",
		},
		status: StatusInfo{MyStatus: "Online"},
	}

	a.handleXMPPRoster([]Contact{
		{ServerUserID: 99, UserKey: "99@a", DisplayName: "Bob", IsActive: true},
	})

	if a.status.SelfName != "Alice Cooper" {
		t.Fatalf("status.SelfName = %q, want Alice Cooper", a.status.SelfName)
	}
	if a.auth.DisplayName != "Alice Cooper" {
		t.Fatalf("auth.DisplayName = %q, want Alice Cooper", a.auth.DisplayName)
	}
	selfC, ok := a.meta.UsersByServerID[42]
	if !ok {
		t.Fatal("self contact missing from UsersByServerID")
	}
	if selfC.DisplayName != "Alice Cooper" {
		t.Fatalf("self contact DisplayName = %q, want Alice Cooper", selfC.DisplayName)
	}
}
