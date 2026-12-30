package wire

import (
	"github.com/human-in-command/visum/internal/core"
	"testing"
)

func TestMailHeaderUnfoldingAndPriority(t *testing.T) {
	headers := []Header{
		{" LIST-ID ", "Group\r\n\t<GROUP.Example.test>"},
		{"List-ID", "<second.example.test>"},
		{"List-Unsubscribe", "<https://example.test/leave>"},
		{"List-Unsubscribe-Post", "List-Unsubscribe = One-Click"},
		{"X-Priority", "1"}, {"Importance", "low"}, {"Precedence", "BULK"},
		{"In-Reply-To", "<https://example.test/> <ref@example.test>"},
		{"Reply-To", `"Example, One" <one@example.test>, two@example.test`},
	}
	h := readMailHeaders(headers)
	if h.first("list-id") != "Group <GROUP.Example.test>" || len(h["list-id"]) != 2 {
		t.Fatalf("unfolding: %v", h)
	}
	got := ParseMailFacts(headers, MailFactsOptions{})
	if got.ListID != "group.example.test" || got.Unsubscribe != core.MailUnsubscribeOneClick || got.Importance != core.MailImportanceLow || got.Precedence != core.MailPrecedenceBulk || got.InReplyTo != "<ref@example.test>" || len(got.Addresses) != 2 {
		t.Fatalf("facts: %+v", got)
	}
}

func TestMailClassificationOrder(t *testing.T) {
	for _, tc := range []struct {
		media      string
		invitation bool
		want       string
	}{
		{"multipart/report; report-type=delivery-status", true, core.MailKindDeliveryReport},
		{"multipart/report; report-type=disposition-notification", false, core.MailKindReadReport},
		{"text/calendar", false, core.MailKindInvitation},
		{"text/plain", true, core.MailKindInvitation},
		{"invalid;", false, core.MailKindAutoReply},
	} {
		facts := ParseMailFacts([]Header{{"Content-Type", tc.media}, {"Auto-Submitted", "Auto-Replied"}}, MailFactsOptions{Invitation: tc.invitation})
		if facts.Kind != tc.want || facts.AutoSubmitted != core.MailAutoReplied {
			t.Errorf("%v: %+v", tc, facts)
		}
	}
}

func TestMailHeaderFallbacks(t *testing.T) {
	h := readMailHeaders([]Header{{"List-Unsubscribe", "<mailto:leave@example.test>"}, {"List-Unsubscribe-Post", "List-Unsubscribe=One-Click"}})
	if unsubscribe(h) != core.MailUnsubscribeLink {
		t.Error("one click requires HTTPS")
	}
	if listID("group <broken") != "" || inReplyTo("https://example.test/a@b") != "" {
		t.Error("accepted a malformed identifier")
	}
	if inReplyTo("one@example.test") != "one@example.test" {
		t.Error("lost bare id")
	}
	if n := len(parseHeaderAddresses(`"Example, One" <one@example.test>, invalid, two@example.test`)); n != 2 {
		t.Errorf("recovered %d addresses", n)
	}
}
