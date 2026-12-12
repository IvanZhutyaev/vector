package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

func TestTrustExperienceComponentUsesConfirmedPilotBands(t *testing.T) {
	tests := []struct {
		pilots int
		want   float64
	}{
		{pilots: 0, want: 0},
		{pilots: 1, want: 20},
		{pilots: 2, want: 40},
		{pilots: 3, want: 60},
		{pilots: 4, want: 80},
		{pilots: 5, want: 100},
		{pilots: 8, want: 100},
	}
	for _, test := range tests {
		evidence := repository.TrustEvidence{Pilots: make([]repository.AcceptedPilotEvidence, test.pilots)}
		score := calculateTrustScore(evidence, time.Now())
		if got := *score.Criteria[0].Score; got != test.want {
			t.Errorf("%d confirmed pilots: experience score %.2f, want %.2f", test.pilots, got, test.want)
		}
		if score.Status != trustStatusInsufficient {
			t.Errorf("%d confirmed pilots with one available criterion: status %q", test.pilots, score.Status)
		}
	}
}

func TestTrustScoreIncludesOnlyAvailableWeightsAndAcceptsFortyPercentCoverage(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	evidence := repository.TrustEvidence{}
	for i := 0; i < trustMinimumInvitations; i++ {
		createdAt := now.Add(-trustInvitationResponseTime)
		responseAt := createdAt.Add(trustInvitationResponseTime)
		evidence.Invitations = append(evidence.Invitations, repository.TrustInvitationEvidence{
			CreatedAt: createdAt, RespondedAt: &responseAt,
		})
	}
	score := calculateTrustScore(evidence, now)
	if score.Status != trustStatusPreliminary || score.DataCoverage != 40 || score.AvailableCriteriaCount != 2 {
		t.Fatalf("40%% coverage should produce a preliminary score: %+v", score)
	}
	if score.Score == nil || *score.Score != 25 {
		t.Fatalf("normalized score = %v, want 25", score.Score)
	}
}

func TestTrustScoreMovesToUnderReviewWhenDisputeIsOpen(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	evidence := repository.TrustEvidence{OpenDisputes: 1}
	for i := 0; i < trustMinimumInvitations; i++ {
		createdAt := now.Add(-trustInvitationResponseTime)
		responseAt := createdAt.Add(trustInvitationResponseTime)
		evidence.Invitations = append(evidence.Invitations, repository.TrustInvitationEvidence{
			CreatedAt: createdAt, RespondedAt: &responseAt,
		})
	}
	score := calculateTrustScore(evidence, now)
	if score.Status != trustStatusUnderReview {
		t.Fatalf("open dispute should force UNDER_REVIEW, got %q", score.Status)
	}
	if score.OpenDisputes != 1 || score.Score == nil {
		t.Fatalf("dispute metadata missing from score: %+v", score)
	}
}

func TestTrustScoreExcludesInvitationsClosedBeforeResponseWindow(t *testing.T) {
	now := time.Now().UTC()
	evidence := repository.TrustEvidence{}
	for i := 0; i < trustMinimumInvitations-1; i++ {
		createdAt := now.Add(-trustInvitationResponseTime)
		responseAt := createdAt.Add(time.Hour)
		evidence.Invitations = append(evidence.Invitations, repository.TrustInvitationEvidence{
			CreatedAt: createdAt, RespondedAt: &responseAt,
		})
	}
	createdAt := now.Add(-time.Hour)
	closedAt := now
	evidence.Invitations = append(evidence.Invitations, repository.TrustInvitationEvidence{
		CreatedAt: createdAt, ClosedAt: &closedAt,
	})
	score := calculateTrustScore(evidence, now)
	if score.Criteria[4].Status != "insufficient_data" || score.Criteria[4].SampleSize != trustMinimumInvitations-1 {
		t.Fatalf("early-closed invitation affected response sample: %+v", score.Criteria[4])
	}
}

func TestTrustKPIComponentUsesDirectionAndAcceptedResults(t *testing.T) {
	evidence := repository.TrustEvidence{}
	for i, actual := range []float64{100, 105, 99} {
		snapshot, err := json.Marshal([]model.KPI{{
			Name: "Revenue", Unit: "USD", Baseline: floatPointer(50), Target: floatPointer(100),
			Direction: "increase", MeasurementMethod: "monthly report",
		}})
		if err != nil {
			t.Fatal(err)
		}
		results, err := json.Marshal([]model.KPIResult{{Name: "Revenue", ActualValue: floatPointer(actual)}})
		if err != nil {
			t.Fatal(err)
		}
		evidence.Pilots = append(evidence.Pilots, repository.AcceptedPilotEvidence{
			CustomerID: string(rune('a' + i)), KPISnapshot: snapshot, Results: results,
		})
	}
	score := calculateTrustScore(evidence, time.Now())
	kpi := score.Criteria[1]
	if kpi.Status != "available" || kpi.SampleSize != 3 || kpi.Score == nil || *kpi.Score != 66.67 {
		t.Fatalf("unexpected KPI score: %+v", kpi)
	}
}

func TestTrustDeadlineComponentExcludesCustomerAndScopeExceptions(t *testing.T) {
	deadline := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	late := deadline.Add(time.Hour)
	onTime := deadline.Add(-time.Hour)
	evidence := repository.TrustEvidence{Pilots: []repository.AcceptedPilotEvidence{
		{Deadline: &deadline, FirstSubmittedAt: &onTime, DeadlineExceptionReason: "NONE"},
		{Deadline: &deadline, FirstSubmittedAt: &late, DeadlineExceptionReason: "CUSTOMER_DELAY"},
		{Deadline: &deadline, FirstSubmittedAt: &late, DeadlineExceptionReason: "SCOPE_CHANGE"},
		{Deadline: &deadline, FirstSubmittedAt: &late, DeadlineExceptionReason: "NONE"},
		{Deadline: &deadline, FirstSubmittedAt: &late, DeadlineExceptionReason: "NONE"},
	}}
	score := calculateTrustScore(evidence, time.Now())
	deadlineScore := score.Criteria[2]
	if deadlineScore.Status != "available" || deadlineScore.SampleSize != 3 ||
		deadlineScore.Score == nil || *deadlineScore.Score != 33.33 {
		t.Fatalf("unexpected deadline score: %+v", deadlineScore)
	}
}

func TestTrustRepeatCustomerRequiresInvitationAfterConfirmedPilot(t *testing.T) {
	firstAccepted := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	invitationAt := firstAccepted.Add(24 * time.Hour)
	repeatAcceptedAt := invitationAt.Add(24 * time.Hour)
	evidence := repository.TrustEvidence{
		Pilots: []repository.AcceptedPilotEvidence{
			{CustomerID: "one", AcceptedAt: firstAccepted},
			{CustomerID: "two", AcceptedAt: firstAccepted},
			{CustomerID: "three", AcceptedAt: firstAccepted},
			{CustomerID: "one", AcceptedAt: repeatAcceptedAt},
		},
		Invitations: []repository.TrustInvitationEvidence{
			{CustomerID: "one", CreatedAt: invitationAt},
			{CustomerID: "two", CreatedAt: invitationAt},
			{CustomerID: "three", CreatedAt: invitationAt},
		},
	}
	score := calculateTrustScore(evidence, time.Now())
	repeatScore := score.Criteria[3]
	if repeatScore.Status != "available" || repeatScore.SampleSize != 3 ||
		repeatScore.Score == nil || *repeatScore.Score != 33.33 {
		t.Fatalf("unexpected repeat-customer score: %+v", repeatScore)
	}
}
