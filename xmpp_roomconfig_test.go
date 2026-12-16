package main

import (
	"encoding/xml"
	"testing"
)

func mustParseIQ(t *testing.T, s string) rawIQ {
	t.Helper()
	var iq rawIQ
	if err := xml.Unmarshal([]byte(s), &iq); err != nil {
		t.Fatal(err)
	}
	return iq
}

func TestParseRoomConfigIQ(t *testing.T) {
	s := `<iq id='a1' from='room1@conference.100.110.197.61' to='87@100.110.197.61' type='set' leaveroom='0' adminonlychat='1' pkey='roomkey.jpg' pinmsg='42'>` +
		`<query xmlns='http://jabber.org/protocol/muc#owner'><x xmlns='jabber:x:data' type='submit'>` +
		`<field var='muc#roomconfig_roomname'><value>Team Room</value></field>` +
		`<field var='muc#roomconfig_roomowners'><value>87@100.110.197.61</value></field>` +
		`<field var='muc#roomconfig_roomadmins'><value>88@100.110.197.61</value></field>` +
		`<field var='muc#roomconfig_roommembers'><value>89@100.110.197.61</value><value>90@100.110.197.61</value></field>` +
		`</x></query></iq>`
	ev, ok := parseRoomConfigIQ(mustParseIQ(t, s))
	if !ok {
		t.Fatal("parse returned ok=false")
	}
	if ev.RoomBare != "room1@conference.100.110.197.61" {
		t.Fatalf("RoomBare = %q", ev.RoomBare)
	}
	if ev.LeaveRoom {
		t.Fatal("LeaveRoom = true, want false")
	}
	if !ev.AdminOnly {
		t.Fatal("AdminOnly = false, want true")
	}
	if ev.PhotoKey == nil || *ev.PhotoKey != "roomkey.jpg" {
		t.Fatalf("PhotoKey = %v", ev.PhotoKey)
	}
	if ev.PinMessage == nil || *ev.PinMessage != "42" {
		t.Fatalf("PinMessage = %v", ev.PinMessage)
	}
	if ev.Name != "Team Room" {
		t.Fatalf("Name = %q", ev.Name)
	}
	if len(ev.Owners) != 1 || ev.Owners[0] != "87@100.110.197.61" {
		t.Fatalf("Owners = %v", ev.Owners)
	}
	if len(ev.Admins) != 1 || len(ev.Members) != 2 {
		t.Fatalf("Admins=%v Members=%v", ev.Admins, ev.Members)
	}
}

func TestParseRoomConfigIQDefaults(t *testing.T) {
	s := `<iq id='a2' from='r2@conference.x' type='set'><query xmlns='http://jabber.org/protocol/muc#owner'><x xmlns='jabber:x:data' type='submit'>` +
		`<field var='muc#roomconfig_roomname'><value>R2</value></field></x></query></iq>`
	ev, ok := parseRoomConfigIQ(mustParseIQ(t, s))
	if !ok {
		t.Fatal("parse returned ok=false")
	}
	if !ev.LeaveRoom {
		t.Fatal("absent leaveroom: got false, want official default true")
	}
	if ev.AdminOnly {
		t.Fatal("absent adminonlychat: got true, want official default false")
	}
	if ev.PhotoKey != nil || ev.PinMessage != nil {
		t.Fatalf("absent pkey/pinmsg must stay nil, got %v / %v", ev.PhotoKey, ev.PinMessage)
	}

	other := `<iq id='a3' from='r2@conference.x' type='set'><query xmlns='jabber:iq:roster'/></iq>`
	if _, ok := parseRoomConfigIQ(mustParseIQ(t, other)); ok {
		t.Fatal("non-muc#owner IQ parsed as roomconfig")
	}
}
