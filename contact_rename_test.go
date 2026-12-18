package main

import "testing"

func TestHandleXMPPRosterReplacesRenamedContact(t *testing.T) {
	oldAlex := Contact{ServerUserID: 4, UserKey: "4@a", DisplayName: "Alex", GroupName: "TestDept", Status: "Online"}
	a := &App{
		meta: &MetadataCache{
			Contacts:        []Contact{oldAlex},
			UsersByServerID: map[int64]Contact{4: oldAlex},
			UsersByName:     map[string]Contact{"alex": oldAlex},
			RoomsByKey:      map[string]Chatroom{},
		},
		auth:   AuthState{MyJID: "2@a/om", Username: "angelo_landingin", DisplayName: "Mark Angelo Landingin"},
		status: StatusInfo{SelfName: "Mark Angelo Landingin"},
	}
	a.handleXMPPRoster([]Contact{
		{ServerUserID: 4, UserKey: "4@a", DisplayName: "Alex Soriano", GroupName: "TestDept"},
		{ServerUserID: 2, UserKey: "2@a", DisplayName: "Mark Angelo Landingin", GroupName: "Development"},
	})

	var alexNames []string
	for _, c := range a.meta.Contacts {
		if c.ServerUserID == 4 {
			alexNames = append(alexNames, c.DisplayName)
		}
	}
	if len(alexNames) != 1 || alexNames[0] != "Alex Soriano" {
		t.Fatalf("renamed contact entries = %v, want single Alex Soriano", alexNames)
	}
	if got := a.meta.UsersByServerID[4].DisplayName; got != "Alex Soriano" {
		t.Fatalf("UsersByServerID[4] = %q, want Alex Soriano", got)
	}
	if _, stale := a.meta.UsersByName["alex"]; stale {
		t.Fatal("stale UsersByName alias still points to old renamed contact")
	}
	if got := a.meta.UsersByName["alex soriano"].DisplayName; got != "Alex Soriano" {
		t.Fatalf("UsersByName[alex soriano] = %q, want Alex Soriano", got)
	}
}
