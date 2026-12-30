package core

import (
	"testing"
	"time"
)

func TestConversationGroupingAndVisibility(t *testing.T) {
	if urgencyRank("immediate") >= urgencyRank("point") || urgencyRank("point") >= urgencyRank("unknown") {
		t.Error("urgency order")
	}
	if _, ok := conversationStateRank("unknown"); ok {
		t.Fatal("ranked unknown state")
	}
	first := ConversationFirstContactCause
	if ConversationSectionOf(StateToHandle, []string{first}) != ConversationSectionFirstContacts || ConversationSectionOf(StateToHandle, []string{first, "other"}) != ConversationSectionToHandle {
		t.Error("first contact classification")
	}
	one, two := int64(1), int64(2)
	pairs := []ConversationPair{
		{Message: ConversationMessage{ID: 1, ChannelID: &one, Urgency: "point"}, State: StateToHandle, Cause: first},
		{Message: ConversationMessage{ID: 2, ChannelID: &one, Urgency: "immediate"}, State: StateToHandle, Cause: "other"},
		{Message: ConversationMessage{ID: 3, ChannelID: &two, Urgency: "point"}, State: StateInformational},
		{Message: ConversationMessage{ID: 4, ChannelID: &two}, State: StateClosed},
	}
	entries := GroupConversations(pairs, nil)
	if len(entries) != 2 {
		t.Fatalf("groups: %+v", entries)
	}
	entries[0], entries[1] = entries[1], entries[0]
	SortConversations(entries)
	if entries[0].Messages != 2 || entries[1].Messages != 1 {
		t.Fatalf("sorted: %+v", entries)
	}
	if _, ok := ConversationsBySection(entries, false)[ConversationSectionInformational]; ok {
		t.Error("informational section visible by default")
	}
	all := ConversationsBySection(entries, true)
	counts := ConversationSectionCounts(entries)
	if len(all[ConversationSectionInformational]) != 1 || counts[ConversationSectionToHandle] != 1 || counts[ConversationSectionHandled] != 0 {
		t.Errorf("counts: %v", counts)
	}
}

func TestConversationWaitingAndElapsed(t *testing.T) {
	const now = "2025-01-03T12:00:00Z"
	for _, tc := range []struct {
		at, unit string
		value    int
	}{
		{"2025-01-03T12:01:00Z", "min", 0}, {"2025-01-03T11:01:00Z", "min", 59}, {"2025-01-03T11:00:00Z", "h", 1}, {"2025-01-02T12:00:00Z", "d", 1},
	} {
		u, n, err := ElapsedParts(tc.at, now)
		if err != nil || u != tc.unit || n != tc.value {
			t.Errorf("%v: %s %d %v", tc, u, n, err)
		}
	}
	if _, _, err := ElapsedParts("bad", now); err == nil {
		t.Error("accepted invalid date")
	}
	loc := time.FixedZone("test", 3600)
	rows := WaitingCases([]CaseRow{{ID: 1, State: "wait"}, {ID: 2, State: "closed"}, {ID: 3, State: "wait", Deadline: "2025-01-06"}}, "wait", now, loc)
	if len(rows) != 2 || rows[0].CaseID != 3 || rows[1].Deadline != nil {
		t.Fatalf("waiting: %+v", rows)
	}
	sender, at := "assistant", "2025-01-02T12:00:00Z"
	inputs := []LastWordInput{{Sender: &sender, ChannelID: 1, ReceivedAt: &at}, {Sender: &sender, MeetingResponse: true, ReceivedAt: &at}, {Sender: &sender, ChannelType: "notes", ReceivedAt: &at}}
	words := LastWordEntries(inputs, at, now, loc, nil)
	if len(words) != 1 || words[0].LastWord != "assistant" || words[0].SinceDays == nil || len(LastWordEntries(inputs, now, now, loc, nil)) != 0 {
		t.Fatalf("last words: %+v", words)
	}
}
