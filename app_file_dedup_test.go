package main

import "testing"

func TestFileDedupEchoBeforeLocal(t *testing.T) {
	msgs := []Message{
		{
			ConvoKey:   "dm:alice",
			Date:       "2026-12-14",
			Type:       "S",
			IsOutgoing: true,
			IsFile:     true,
			FileName:   "1797231276937617400_ea85_image.png",
			MessageID:  "",
		},
	}
	local := Message{
		ConvoKey:          "dm:alice",
		Date:              "2026-12-14",
		Type:              "S",
		IsOutgoing:        true,
		IsFile:            true,
		FileName:          "1797231276937617400_ea85_image.png",
		FilePath:          `C:\Files\1797231276937617400_ea85_image.png`,
		FileSize:          "83.4 KB",
		FileMode:          "file sent",
		MessageID:         "ABC123",
		ImgWidth:          800,
		ImgHeight:         600,
		IsServerDelivered: true,
	}

	idx := findMatchingMessageLocked(msgs, local)
	if idx != 0 {
		t.Fatalf("expected echo to match at index 0, got %d", idx)
	}
	if !mergeMessageMetadata(&msgs[idx], local) {
		t.Fatalf("expected merge to report updated=true")
	}
	if msgs[0].FilePath != local.FilePath || msgs[0].FileSize != "83.4 KB" || msgs[0].MessageID != "ABC123" {
		t.Fatalf("merged message missing local fields: %+v", msgs[0])
	}
}

func TestFileDedupLocalBeforeEchoWithDifferentID(t *testing.T) {
	msgs := []Message{
		{
			ConvoKey:   "room:100@conference.server",
			Date:       "2026-12-14",
			Type:       "S",
			IsOutgoing: true,
			IsFile:     true,
			FileName:   "1797231276937617400_ea85_image.png",
			FilePath:   `C:\Files\1797231276937617400_ea85_image.png`,
			FileSize:   "83.4 KB",
			FileMode:   "file sent",
			MessageID:  "LOCAL1",
		},
	}
	echo := Message{
		ConvoKey:   "room:100@conference.server",
		Date:       "2026-12-14",
		Type:       "S",
		IsOutgoing: true,
		IsFile:     true,
		FileName:   "1797231276937617400_ea85_image.png",
		MessageID:  "SERVER2",
	}

	idx := findMatchingMessageLocked(msgs, echo)
	if idx != 0 {
		t.Fatalf("expected echo without FilePath to match existing local send, got %d", idx)
	}
	if mergeMessageMetadata(&msgs[idx], echo) {
		t.Fatalf("expected empty echo not to overwrite existing local metadata")
	}
	if msgs[0].FilePath == "" || msgs[0].FileSize != "83.4 KB" {
		t.Fatalf("local metadata clobbered: %+v", msgs[0])
	}
}

func TestFileDedupAllowsTwoDistinctFullSends(t *testing.T) {
	msgs := []Message{
		{
			ConvoKey:   "dm:alice",
			Date:       "2026-12-14",
			Type:       "S",
			IsOutgoing: true,
			IsFile:     true,
			FileName:   "report.pdf",
			FilePath:   `C:\Files\report.pdf`,
			FileSize:   "120.0 KB",
			FileMode:   "file sent",
			MessageID:  "SEND1",
		},
	}
	second := Message{
		ConvoKey:   "dm:alice",
		Date:       "2026-12-14",
		Type:       "S",
		IsOutgoing: true,
		IsFile:     true,
		FileName:   "report.pdf",
		FilePath:   `C:\Files\report.pdf`,
		FileSize:   "120.0 KB",
		FileMode:   "file sent",
		MessageID:  "SEND2",
	}

	if idx := findMatchingMessageLocked(msgs, second); idx != -1 {
		t.Fatalf("expected distinct full sends with different IDs not to merge, got idx=%d", idx)
	}
}
