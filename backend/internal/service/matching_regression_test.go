package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
)

func TestMatchingScoreAndCoverage(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Go", "Python"}}
	trust := 96.0
	for _, tc := range []struct {
		name                       string
		rating                     *model.TrustScore
		repeat                     bool
		wantScore, wantReliability float64
	}{
		{"neutral", nil, false, 50, 50},
		{"repeat", nil, true, 54.5, 65},
		{"known", &model.TrustScore{Score: &trust}, false, 63.8, 96},
		{"capped", &model.TrustScore{Score: &trust}, true, 65, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := model.MatchCandidate{Skills: []model.ExecutorSkillEvidence{
				{Name: "Go", Verified: true}, {Name: "go"},
			}, TrustRating: tc.rating}
			score, coverage, details := scoreCandidate(task, candidate, tc.repeat)
			if score != tc.wantScore || coverage != 30 || details.TaskFit == nil || *details.TaskFit != 50 ||
				details.Reliability == nil || *details.Reliability != tc.wantReliability ||
				details.VerifiedRequiredSkills != 1 || strings.Join(details.MissingSkills, ",") != "Python" {
				t.Fatalf("score=%v coverage=%v details=%+v", score, coverage, details)
			}
		})
	}
}

func TestOfferBoundaries(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	deadline := now.Add(24 * time.Hour)
	min, max := 100.0, 1000.0
	task := &model.Task{BudgetMin: &min, BudgetMax: &max, Deadline: &deadline}
	newOffer := func() model.Offer {
		return model.Offer{Amount: min, Deadline: deadline, Scope: "  Сверка  ", Milestones: []model.Milestone{
			{Title: "  Замер  ", Due: now.Add(time.Hour)}, {Title: "Тест", Due: now.Add(2 * time.Hour)},
		}}
	}
	for _, amount := range []float64{min, 199.99, max} {
		offer := newOffer()
		offer.Amount = amount
		if err := validateOffer(&offer, task, now); err != nil || offer.Scope != "Сверка" || offer.Milestones[0].Title != "Замер" {
			t.Fatalf("unexpected normalized offer %+v, error %v", offer, err)
		}
	}
	for name, change := range map[string]func(*model.Offer){
		"under budget":       func(o *model.Offer) { o.Amount = min - 0.01 },
		"over budget":        func(o *model.Offer) { o.Amount = max + 0.01 },
		"fractional cent":    func(o *model.Offer) { o.Amount = 300.001 },
		"overdue":            func(o *model.Offer) { o.Deadline = deadline.Add(time.Second) },
		"no steps":           func(o *model.Offer) { o.Milestones = nil },
		"empty title":        func(o *model.Offer) { o.Milestones[0].Title = " " },
		"simultaneous steps": func(o *model.Offer) { o.Milestones[1].Due = o.Milestones[0].Due },
		"step at deadline":   func(o *model.Offer) { o.Milestones[1].Due = o.Deadline },
		"step in past":       func(o *model.Offer) { o.Milestones[0].Due = now },
		"revision overflow":  func(o *model.Offer) { o.Revision = 2147483647 },
		"oversized scope":    func(o *model.Offer) { o.Scope = strings.Repeat("я", 1501) },
	} {
		t.Run(name, func(t *testing.T) {
			offer := newOffer()
			change(&offer)
			if err := validateOffer(&offer, task, now); !errors.Is(err, ErrMatchingInvalid) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}
