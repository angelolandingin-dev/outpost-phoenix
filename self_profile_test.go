package main

import (
	"strings"
	"testing"
)

func TestApplyLoginSettingsParsesSelfProfileFields(t *testing.T) {
	fields := make([]string, 65)
	fields[3] = "angelo_landingin"
	fields[4] = "Mark Angelo Landingin"
	fields[5] = "Development"
	fields[7] = "mark@example.com"
	fields[8] = "555-0100"
	fields[9] = "shipping>P>fast"
	fields[26] = "3.0.16.0"
	fields[31] = "1"
	fields[50] = "Lead Engineer"
	fields[64] = "pk-mark"

	c := &XMPPClient{username: "angelo_landingin"}
	c.applyLoginSettings(strings.Join(fields, "^"))

	prof := c.SelfProfile()
	if prof.DisplayName != "Mark Angelo Landingin" {
		t.Fatalf("DisplayName = %q, want Mark Angelo Landingin", prof.DisplayName)
	}
	if prof.GroupName != "Development" {
		t.Fatalf("GroupName = %q, want Development", prof.GroupName)
	}
	if prof.Email != "mark@example.com" || prof.Phone != "555-0100" || prof.Title != "Lead Engineer" || prof.PhotoKey != "pk-mark" {
		t.Fatalf("unexpected profile fields: %+v", prof)
	}
	if prof.PersonalMessage != "shipping|fast" {
		t.Fatalf("PersonalMessage = %q, want shipping|fast", prof.PersonalMessage)
	}
}

func TestHandleXMPPRosterAssignsSelfDepartmentFromLoginDetail(t *testing.T) {
	fields := make([]string, 65)
	fields[3] = "angelo_landingin"
	fields[4] = "Mark Angelo Landingin"
	fields[5] = "Development"
	fields[50] = "Engineer"

	client := &XMPPClient{username: "angelo_landingin", myJID: "2@a/om"}
	client.applyLoginSettings(strings.Join(fields, "^"))

	a := NewApp()
	a.xmpp = client
	a.auth = AuthState{
		Authenticated: true,
		Username:      "angelo_landingin",
		DisplayName:   "Mark Angelo Landingin",
		MyJID:         "2@a/om",
	}
	a.status.SelfName = "Mark Angelo Landingin"
	a.status.MyStatus = "Online"

	// Server roster omits self (matching XMPP & Outpost Server behavior)
	a.handleXMPPRoster([]Contact{
		{ServerUserID: 3, UserKey: "3@a", DisplayName: "Marianne Cali", GroupName: "Development", IsActive: true},
		{ServerUserID: 4, UserKey: "4@a", DisplayName: "Alex Soriano", GroupName: "TestDept", IsActive: true},
	})

	self, ok := a.meta.UsersByServerID[2]
	if !ok {
		t.Fatalf("expected synthesized self contact in UsersByServerID")
	}
	if self.GroupName != "Development" {
		t.Fatalf("self GroupName = %q, want Development", self.GroupName)
	}
	if self.Title != "Engineer" {
		t.Fatalf("self Title = %q, want Engineer", self.Title)
	}

	// Also verify existing stale/empty self GroupName gets overwritten by authoritative Detail
	a.meta.Contacts = []Contact{
		{ServerUserID: 2, UserKey: "2@a", DisplayName: "Mark Angelo Landingin", GroupName: "", IsActive: true},
	}
	a.handleXMPPRoster([]Contact{
		{ServerUserID: 3, UserKey: "3@a", DisplayName: "Marianne Cali", GroupName: "Development", IsActive: true},
	})
	if got := a.meta.UsersByServerID[2].GroupName; got != "Development" {
		t.Fatalf("existing self GroupName = %q, want Development", got)
	}
}
