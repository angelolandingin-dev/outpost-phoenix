package main

import (
	"strings"
	"testing"
)

// Regression: a room reaction echo of my own stanza must not duplicate the
// entry ReactToMessage already wrote locally. Official client resolves the
// room actor from the resource and writes the same Displayname in both paths.
func TestHandleXMPPReactionRoomSelfEchoDedup(t *testing.T) {
	meta := &MetadataCache{
		UsersByName:     map[string]Contact{},
		UsersByServerID: map[int64]Contact{},
	}
	self := Contact{ServerUserID: 42, UserKey: "42@a", DisplayName: "Alice"}
	meta.Contacts = []Contact{self}
	meta.UsersByName[strings.ToLower(self.DisplayName)] = self
	meta.UsersByServerID[self.ServerUserID] = self

	a := &App{
		meta: meta,
		auth: AuthState{Username: "alice01", DisplayName: "Alice"},
		status: StatusInfo{
			SelfName: "Alice",
		},
		messages: []Message{{
			MessageID:    "m1",
			Table:        "M202612",
			ReactedUsers: "Alice||👍||2026-12-10 10:00:00",
		}},
	}

	// Adding a second distinct emoji from Alice appends under "Alice" (not "room1")
	// under multi-reaction semantics.
	a.handleXMPPReaction(XMPPReactionEvent{
		FromJID:   "room1@conference.a/Alice",
		ChatKey:   "room1@conference.a",
		MessageID: "m1",
		Emoji:     "❤️",
		IsRoom:    true,
	})

	if got := a.messages[0].ReactedUsers; strings.Count(got, ";") != 1 || !strings.Contains(got, "Alice||👍||") || !strings.Contains(got, "Alice||❤️||") {
		t.Fatalf("expected Alice to have both 👍 and ❤️ without room-name duplication, got %q", got)
	}

	// Toggling Alice's 👍 removes only Alice||👍||..., leaving Alice||❤️||....
	a.handleXMPPReaction(XMPPReactionEvent{
		FromJID:   "room1@conference.a/Alice",
		ChatKey:   "room1@conference.a",
		MessageID: "m1",
		Emoji:     "👍",
		IsRoom:    true,
	})
	if got := a.messages[0].ReactedUsers; strings.Count(got, ";") != 0 || !strings.HasPrefix(got, "Alice||❤️||") {
		t.Fatalf("expected only Alice||❤️||... after toggling 👍 off, got %q", got)
	}

	// A different room member's reaction still appends exactly once.
	a.handleXMPPReaction(XMPPReactionEvent{
		FromJID:     "room1@conference.a/Bob",
		ChatKey:     "room1@conference.a",
		MessageID:   "m1",
		Emoji:       "👍",
		IsRoom:      true,
		ReactorName: "7",
	})
	got := a.messages[0].ReactedUsers
	if strings.Count(got, ";") != 1 || !strings.Contains(got, "Bob||👍||") {
		t.Fatalf("expected Bob entry appended once, got %q", got)
	}
}
