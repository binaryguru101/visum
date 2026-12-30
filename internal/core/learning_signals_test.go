package core

import (
	"strings"
	"testing"
	"time"
)

func TestLearningKeyAndDayBoundaries(t *testing.T) {
	key, family, ok := ValidateLearningSignalKey(" rule:correction:7 ")
	if !ok || family != "rule" || key != "rule:correction:7" || LearningSignalKind(key) != "rule:correction" {
		t.Fatal(key, family, ok)
	}
	for _, bad := range []string{"", "rule", "unknown:7"} {
		if _, _, ok := ValidateLearningSignalKey(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
	if ValidateLearningPostponeDays(0) || !ValidateLearningPostponeDays(1) || ValidateLearningCooldownDays(-1) || !ValidateLearningCooldownDays(0) {
		t.Error("wrong boundary for postpone or cooldown")
	}
	channel, topic := int64(4), int64(8)
	if got := LearningMandateKey(&channel, nil, &topic); got != "mandat:4:0:8" {
		t.Errorf("key = %s", got)
	}
}

func TestLearningWindowExpiry(t *testing.T) {
	const now = "2025-01-03T00:00:00Z"
	until, err := LearningUntil(now, 1)
	if err != nil {
		t.Fatal(err)
	}
	prev, err := learningBefore(now, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{LearningStateIssued, LearningStatePostponed} {
		tracking := &LearningSignalTracking{State: state, Until: &until}
		if !LearningSignalMasked(tracking, now) || LearningSignalMasked(tracking, until) || LearningSignalMasked(tracking, "bad") {
			t.Errorf("wrong expiry for %s", state)
		}
		tracking.Until = learningStringPtr("invalid")
		if LearningSignalMasked(tracking, now) {
			t.Error("invalid date masked a signal")
		}
	}
	if !LearningMaintenanceDue(prev, now, 1) || LearningMaintenanceDue(prev, now, 2) || LearningMaintenanceDue("bad", now, 1) {
		t.Error("maintenance interval boundary")
	}
}

func TestLearningSelectionAndPresentation(t *testing.T) {
	const now = "2025-01-03T00:00:00Z"
	signals := []LearningSignal{{Key: "style:1", Family: "style", Score: 20}, {Key: "style:2", Family: "style", Score: 30}, {Key: "fiche:1", Family: "fiche", Score: 1}, {Key: "style:3", Family: "style", Score: 40}}
	tracking := map[string]LearningSignalTracking{"style:3": {State: LearningStateIgnored}}
	got := SelectLearningSignals(signals, tracking, now, 2, "", false)
	if len(got.Active) != 3 || len(got.Masked) != 1 || got.ByFamily["style"] != 2 || len(got.Selection) != 2 || got.Selection[0].Key != "fiche:1" || got.Selection[1].Key != "style:2" {
		t.Fatalf("selection: %+v", got)
	}
	filtered := SelectLearningSignals(signals, tracking, now, 0, "style", true)
	if len(filtered.Selection) != 3 || filtered.Selection[2].Key != "style:3" {
		t.Fatal("expected ignored signal last")
	}
	due := LearningProactiveBlockFor(got, "", nil, now, 3, nil)
	recent := LearningProactiveBlockFor(got, now, nil, now, 3, nil)
	if !due.Due || len(due.Signals) != 2 || recent.Due || len(recent.Signals) != 0 {
		t.Error("unexpected maintenance presentation")
	}
	summary := learningActivitySummary(LearningPerson{Messages: 7, Preflights: 4}, 30, translatorOrEnglish(nil))
	for _, count := range []string{"7", "4", "30"} {
		if !strings.Contains(summary, count) {
			t.Errorf("missing %s in %q", count, summary)
		}
	}
}
