package service

import (
	"context"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

// GetCustomerReliability computes a symmetric trust score for customers:
// how reliably they run pilots, decide on results and engage the platform.
func (s *TrustService) GetCustomerReliability(ctx context.Context, userID string) (*model.TrustScore, error) {
	if _, err := s.users.GetByID(ctx, userID); err != nil {
		return nil, err
	}
	evidence, err := s.evidence.GetCustomerEvidence(ctx, userID)
	if err != nil {
		return nil, err
	}
	return calculateCustomerReliability(evidence, s.scoring.FinalPilotCount), nil
}

func calculateCustomerReliability(evidence *repository.CustomerReliabilityEvidence, finalPilotCount int) *model.TrustScore {
	accepted, decided, decidedWithTiming := 0, 0, 0
	totalDecisionHours := 0.0
	for _, pilot := range evidence.Pilots {
		switch model.PilotStatus(pilot.Status) {
		case model.PilotStatusAccepted:
			accepted++
			decided++
		case model.PilotStatusRevisionRequested, model.PilotStatusCancelled:
			decided++
		}
		if pilot.SubmittedAt != nil && pilot.DecidedAt != nil && pilot.DecidedAt.After(*pilot.SubmittedAt) {
			decidedWithTiming++
			totalDecisionHours += pilot.DecidedAt.Sub(*pilot.SubmittedAt).Hours()
		}
	}

	criteria := make([]model.TrustScoreCriterion, 0, 4)

	// Confirmed experience: accepted pilots, same 20 points per pilot scale as executors.
	experienceScore := 0.0
	if accepted > 0 {
		experienceScore = float64(accepted) * 20
		if experienceScore > 100 {
			experienceScore = 100
		}
	}
	criteria = append(criteria, model.TrustScoreCriterion{
		Name: "confirmed_experience", Weight: 30,
		Score: scorePointer(experienceScore), SampleSize: accepted, Status: "available",
	})

	// Decision speed: average hours between results submission and customer decision.
	// <=24h scores 100, linearly down to 0 at 168h (a week).
	if decidedWithTiming >= 2 {
		avgHours := totalDecisionHours / float64(decidedWithTiming)
		speedScore := 100 - (avgHours-24)/144*100
		if speedScore < 0 {
			speedScore = 0
		}
		if speedScore > 100 {
			speedScore = 100
		}
		criteria = append(criteria, model.TrustScoreCriterion{
			Name: "decision_speed", Weight: 25,
			Score: scorePointer(round2(speedScore)), SampleSize: decidedWithTiming, Status: "available",
		})
	} else {
		criteria = append(criteria, unavailableTrustCriterion("decision_speed", 25, decidedWithTiming))
	}

	// Fairness: share of accepted results among decided pilots.
	if decided >= 2 {
		criteria = append(criteria, model.TrustScoreCriterion{
			Name: "fair_decisions", Weight: 20,
			Score:      scorePointer(round2(float64(accepted) / float64(decided) * 100)),
			SampleSize: decided, Status: "available",
		})
	} else {
		criteria = append(criteria, unavailableTrustCriterion("fair_decisions", 20, decided))
	}

	// Engagement: published tasks scaled like experience.
	engagementScore := 0.0
	if evidence.PublishedTasks > 0 {
		engagementScore = float64(evidence.PublishedTasks) * 20
		if engagementScore > 100 {
			engagementScore = 100
		}
	}
	criteria = append(criteria, model.TrustScoreCriterion{
		Name: "platform_engagement", Weight: 25,
		Score: scorePointer(engagementScore), SampleSize: evidence.PublishedTasks, Status: "available",
	})

	availableCount := 0
	coverage, weightedScore := 0.0, 0.0
	for _, criterion := range criteria {
		if criterion.Score == nil {
			continue
		}
		availableCount++
		coverage += criterion.Weight
		weightedScore += criterion.Weight * *criterion.Score
	}

	result := &model.TrustScore{
		Status:                 trustStatusInsufficient,
		DataCoverage:           round2(coverage),
		AvailableCriteriaCount: availableCount,
		ConfirmedPilotCount:    accepted,
		Criteria:               criteria,
	}
	if availableCount < 2 || coverage < 40 {
		return result
	}
	score := round2(weightedScore / coverage)
	result.Score = &score
	result.Status = trustStatusFinal
	if accepted < finalPilotCount || coverage < 100 {
		result.Status = trustStatusPreliminary
	}
	return result
}
