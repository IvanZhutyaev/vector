package service

import (
	"testing"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

func customerDecision(status model.PilotStatus, hours int) repository.CustomerPilotEvidence {
	submitted := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	decided := submitted.Add(time.Duration(hours) * time.Hour)
	return repository.CustomerPilotEvidence{Status: string(status), SubmittedAt: &submitted, DecidedAt: &decided}
}

func TestCustomerScoreExcludesUnavailableCriteria(t *testing.T) {
	evidence := &repository.CustomerReliabilityEvidence{PublishedTasks: 2, Pilots: []repository.CustomerPilotEvidence{
		customerDecision(model.PilotStatusAccepted, -1), {Status: "ACTIVE"},
	}}
	got := calculateCustomerReliability(evidence, 1)
	// Only experience (20 points) and engagement (40 points) have enough evidence.
	if got.Status != trustStatusPreliminary || got.Score == nil || *got.Score != 29.09 || got.DataCoverage != 55 || got.AvailableCriteriaCount != 2 {
		t.Fatalf("unexpected sparse score: %+v", got)
	}
	for _, c := range got.Criteria {
		if c.Name == "decision_speed" && (c.Score != nil || c.SampleSize != 0) {
			t.Fatalf("invalid timestamp used: %+v", c)
		}
		if c.Name == "fair_decisions" && (c.Score != nil || c.SampleSize != 1) {
			t.Fatalf("pending work counted as a decision: %+v", c)
		}
	}
}

func TestCustomerScoreDecisionWindows(t *testing.T) {
	for _, tc := range []struct {
		hours int
		want  float64
	}{{1, 100}, {24, 100}, {96, 50}, {168, 0}, {240, 0}} {
		evidence := &repository.CustomerReliabilityEvidence{PublishedTasks: 9, Pilots: []repository.CustomerPilotEvidence{
			customerDecision(model.PilotStatusAccepted, tc.hours),
			customerDecision(model.PilotStatusRevisionRequested, tc.hours),
			customerDecision(model.PilotStatusCancelled, tc.hours),
		}}
		got := calculateCustomerReliability(evidence, 1)
		if got.Status != trustStatusFinal || got.DataCoverage != 100 || got.ConfirmedPilotCount != 1 {
			t.Fatalf("unexpected decision summary %+v", got)
		}
		want := map[string]float64{"confirmed_experience": 20, "platform_engagement": 100, "decision_speed": tc.want, "fair_decisions": 33.33}
		for _, c := range got.Criteria {
			expected, ok := want[c.Name]
			if !ok || c.Score == nil || *c.Score != expected {
				t.Fatalf("after %d hours, %s: got %+v, want %.2f", tc.hours, c.Name, c, expected)
			}
			delete(want, c.Name)
		}
		if len(want) != 0 {
			t.Fatalf("missing criteria: %v", want)
		}
	}
}

func TestCustomerScoreCapsAndFinalPilotThreshold(t *testing.T) {
	evidence := &repository.CustomerReliabilityEvidence{PublishedTasks: 8}
	for i := 0; i < 6; i++ {
		evidence.Pilots = append(evidence.Pilots, customerDecision(model.PilotStatusAccepted, 12))
	}
	got := calculateCustomerReliability(evidence, 6)
	if got.Status != trustStatusFinal || got.Score == nil || *got.Score != 100 {
		t.Fatalf("score must be capped at 100: %+v", got)
	}
	if calculateCustomerReliability(evidence, 7).Status != trustStatusPreliminary {
		t.Fatal("final score before threshold")
	}
}
