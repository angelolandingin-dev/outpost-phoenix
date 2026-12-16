package main

import (
	"strings"
	"testing"
)

// Official room typing is an empty groupchat message to room/Displayname with
// chatroom='1' and no from/fu/fromname: the server relays the typist in the
// From resource (ChatMaster.cs:20127).
func TestRoomTypingStanzaCarriesSender(t *testing.T) {
	c := &XMPPClient{myJID: "87@a/om", selfName: "Mark Angelo Landingin"}

	s := c.roomTypingStanza("room@conference.host", 0)

	for _, want := range []string{
		"to='room@conference.host/Mark Angelo Landingin'",
		"type='groupchat'",
		"chatroom='1'",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("typing stanza missing %s:\n%s", want, s)
		}
	}
	for _, unwanted := range []string{"fu='", "fromname='", " from='", "rsid=", "remoteserver="} {
		if strings.Contains(s, unwanted) {
			t.Fatalf("typing stanza has non-official %s:\n%s", unwanted, s)
		}
	}
}

// A slash in the display name would corrupt the JID resource split, so the
// occupant nick sanitises it to spaces (server accepts either).
func TestRoomTypingStanzaSanitisesNick(t *testing.T) {
	c := &XMPPClient{myJID: "87@a/om", selfName: "Mark / Angelo"}

	s := c.roomTypingStanza("room@conference.host", 0)

	if !strings.Contains(s, "to='room@conference.host/Mark   Angelo'") {
		t.Fatalf("nick not sanitised:\n%s", s)
	}
}

// A remote-server room threads remoteserver/rsid onto the typing stanza so the
// server routes it to the right federated room (ChatMaster.cs:20127-20139).
func TestRoomTypingStanzaRemoteRSID(t *testing.T) {
	c := &XMPPClient{myJID: "87@a/om", selfName: "Tester"}

	s := c.roomTypingStanza("room@conference.host", 42)

	for _, want := range []string{"remoteserver='1'", "rsid='42'"} {
		if !strings.Contains(s, want) {
			t.Fatalf("remote typing stanza missing %s:\n%s", want, s)
		}
	}
}
