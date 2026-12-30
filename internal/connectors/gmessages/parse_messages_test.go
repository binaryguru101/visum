package gmessages

import "testing"

func TestMessageAttachmentDefaults(t *testing.T) {
	raw := map[string]any{"attachments": []any{
		map[string]any{"filename": "missing.png"},
		map[string]any{"id": "a", "size": float64(-1)},
		map[string]any{"id": "b", "filename": "image.PNG", "size": float64(42)},
	}}
	files := attachmentFiles(raw, "chat", "msg")
	if len(files) != 2 || files[0].ID != "chat::msg::a" || files[0].Name != "attachment-a" || files[0].Size != 0 || files[0].Type != "application/octet-stream" || files[1].Type != "image/png" || files[1].Size != 42 {
		t.Fatalf("attachments: %+v", files)
	}
	if attachmentType("image/jpeg", "file.png") != "image/jpeg" {
		t.Error("extension overrode declared MIME type")
	}
}

func TestMessageReadStatePrecedence(t *testing.T) {
	unknown := map[string]any{"unread": "true"}
	if _, ok := chatUnread(unknown); ok {
		t.Error("accepted a non-boolean flag")
	}
	if messageReadState(nil, "", false, unknown) != nil {
		t.Error("unknown status should stay unset")
	}
	for _, tc := range []struct {
		status string
		owner  bool
		chat   map[string]any
		want   bool
	}{
		{"INCOMING_RECEIVED", false, nil, false},
		{"incoming_displayed", false, nil, true},
		{"INCOMING_RECEIVED", true, map[string]any{"unread": true}, true},
		{"INCOMING_RECEIVED", false, map[string]any{"unread": false}, true},
		{"INCOMING_DISPLAYED", false, map[string]any{"unread": true, "last_message_id": "m", "marked_unread_timestamp": "2025-01-03T00:00:00Z"}, false},
	} {
		got := messageReadState(map[string]any{"status": tc.status, "id": "m"}, "2025-01-01T00:00:00Z", tc.owner, tc.chat)
		if got == nil || *got != tc.want {
			t.Errorf("read state for %+v should be %t", tc, tc.want)
		}
	}
}

func TestNormalizeMessagesDropsDeletedAndSorts(t *testing.T) {
	raw := []map[string]any{nil, {"id": "dead", "is_deleted": true}, {"id": "system", "direction": "system"}, {"id": "gone", "is_tombstone": true},
		{"id": "z", "timestamp": "2025-01-02T00:00:00Z"}, {"id": "b", "timestamp": "2025-01-01T00:00:00Z"}, {"id": "a", "timestamp": "2025-01-01T00:00:00Z", "direction": "outgoing"}}
	got := (phoneReader{}).normalizeMessages(raw, nil, "chat")
	if len(got) != 3 || got[0].Ref != RefPrefix+":a" || !got[0].FromOwner || got[1].Ref != RefPrefix+":b" || got[2].Ref != RefPrefix+":z" {
		t.Fatalf("normalized: %+v", got)
	}
}
