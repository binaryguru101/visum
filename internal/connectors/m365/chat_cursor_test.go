package m365

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestChatCursorWireForms(t *testing.T) {
	for _, wire := range []string{
		`[null,null]`,
		`["at","id",{"depuis":"a","avant":"b"}]`,
		`["at","id",null,{"next":"page","after":"start","replies":{"a":{"next":"reply"}}}]`,
	} {
		var c chatCursor
		if err := json.Unmarshal([]byte(wire), &c); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(c)
		if err != nil || string(data) != wire {
			t.Errorf("%s became %s (%v)", wire, data, err)
		}
	}
	original := chatCursor{id: "unchanged"}
	for _, bad := range []string{`[]`, `["at",2]`, `["at","id",false]`, `["at","id",null,7]`} {
		c := original
		if json.Unmarshal([]byte(bad), &c) == nil || c != original {
			t.Errorf("accepted or partially applied %s", bad)
		}
	}
}

func TestTeamRemainderIsolationAndBounds(t *testing.T) {
	r := &teamRemainder{After: "stale"}
	if !r.empty() || r.clone() != nil || r.normalized() != nil {
		t.Fatal("after alone should be empty")
	}
	r.setReply("b", replyRemainder{Next: "b", After: "2025-01-01T00:00:00Z"})
	r.setReply("a", replyRemainder{Next: "a", After: "2025-01-01T00:00:00Z"})
	r.setReply("z", replyRemainder{Next: "z", After: "2024-01-01T00:00:00Z"})
	copyOf := r.clone()
	boundReplyRemainders(copyOf.Replies, 1)
	if len(copyOf.Replies) != 1 || copyOf.Replies["b"].Next != "b" || len(r.Replies) != 3 {
		t.Fatalf("unexpected eviction: %#v", copyOf)
	}
	normalized := r.normalized()
	if normalized.After != "" || !reflect.DeepEqual(normalized.Replies, r.Replies) {
		t.Fatal("normalization lost replies or kept stale offset")
	}
	normalized.setReply("b", replyRemainder{})
	if len(normalized.Replies) != 2 || len(r.Replies) != 3 {
		t.Fatal("deletion changed original")
	}
}

func TestChatCursorTimeWindow(t *testing.T) {
	const at = "2025-01-01T00:00:00.000Z"
	const earlier = "2024-12-31T23:59:59.999Z"
	if shiftMilliseconds(at, -1) != earlier || shiftMilliseconds(earlier, 1) != at {
		t.Fatal("millisecond boundary")
	}
	if olderBound(at, earlier) != earlier || olderBound(earlier, at) != earlier || olderBound("", at) != "" || olderBound(at, "") != "" {
		t.Fatal("unexpected lower bound")
	}
	known := &orderedMap[chatCursor]{values: map[string]chatCursor{"first": {at: earlier}, "second": {at: at}}}
	if got := startOfUnknownChat(known, "", at); !instant(got).Equal(instant("2024-12-31T23:00:00Z")) {
		t.Errorf("start = %s", got)
	}
}
