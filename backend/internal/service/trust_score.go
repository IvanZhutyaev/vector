package service

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

const (
	trustStatusInsufficient = "INSUFFICIENT_DATA"
	trustStatusPreliminary  = "PRELIMINARY"
	trustStatusFinal        = "FINAL"

	trustMinimumKPIpilots       = 3
	trustMinimumDeadlinePilots  = 3
	trustMinimumRepeatCustomers = 3
	trustMinimumInvitations     = 5
	trustFinalPilotCount        = 5
	trustInvitationResponseTime = 48 * time.Hour
)

func calculateTrustScore(evidence repository.TrustEvidence, now time.Time) model.TrustScore {
	pilotCount := len(evidence.Pilots)
	experienceScore := 0.0
	if pilotCount > 0 {
		experienceScore = float64(pilotCount) * 20
		if experienceScore > 100 {
			experienceScore = 100
		}
	}

	criteria := []model.TrustScoreCriterion{{
		Name: "confirmed_experience", Weight: 30, Score: scorePointer(experienceScore),
		SampleSize: pilotCount, Status: "available",
	}}

	kpiPilots, kpiSuccesses, kpiCount := 0, 0, 0
	for _, pilot := range evidence.Pilots {
		successes, count, valid := acceptedKPIResults(pilot)
		if valid {
			kpiPilots++
			kpiSuccesses += successes
			kpiCount += count
		}
	}
	if kpiPilots >= trustMinimumKPIpilots && kpiCount > 0 {
		criteria = append(criteria, model.TrustScoreCriterion{
			Name: "kpi_achievement", Weight: 25,
			Score:      scorePointer(float64(kpiSuccesses) / float64(kpiCount) * 100),
			SampleSize: kpiPilots, Status: "available",
		})
	} else {
		criteria = append(criteria, unavailableTrustCriterion("kpi_achievement", 25, kpiPilots))
	}

	deadlineCount, onTimeCount := 0, 0
	for _, pilot := range evidence.Pilots {
		if pilot.Deadline == nil || pilot.FirstSubmittedAt == nil {
			continue
		}
		if pilot.FirstSubmittedAt.After(*pilot.Deadline) {
			switch pilot.DeadlineExceptionReason {
			case "CUSTOMER_DELAY", "SCOPE_CHANGE", "UNRECORDED":
				continue
			}
		}
		deadlineCount++
		if !pilot.FirstSubmittedAt.After(*pilot.Deadline) {
			onTimeCount++
		}
	}
	if deadlineCount >= trustMinimumDeadlinePilots {
		criteria = append(criteria, model.TrustScoreCriterion{
			Name: "on_time_delivery", Weight: 20,
			Score:      scorePointer(float64(onTimeCount) / float64(deadlineCount) * 100),
			SampleSize: deadlineCount, Status: "available",
		})
	} else {
		criteria = append(criteria, unavailableTrustCriterion("on_time_delivery", 20, deadlineCount))
	}

	repeatOpportunities := eligibleRepeatCustomers(evidence)
	repeatCount := 0
	for customerID, opportunityAt := range repeatOpportunities {
		for _, pilot := range evidence.Pilots {
			if pilot.CustomerID == customerID && pilot.AcceptedAt.After(opportunityAt) {
				repeatCount++
				break
			}
		}
	}
	if len(repeatOpportunities) >= trustMinimumRepeatCustomers {
		criteria = append(criteria, model.TrustScoreCriterion{
			Name: "repeat_customers", Weight: 15,
			Score:      scorePointer(float64(repeatCount) / float64(len(repeatOpportunities)) * 100),
			SampleSize: len(repeatOpportunities), Status: "available",
		})
	} else {
		criteria = append(criteria, unavailableTrustCriterion("repeat_customers", 15, len(repeatOpportunities)))
	}

	responseCount, timelyResponseCount := countTimelyResponses(evidence.Invitations, now)
	if responseCount >= trustMinimumInvitations {
		criteria = append(criteria, model.TrustScoreCriterion{
			Name: "timely_invitation_response", Weight: 10,
			Score:      scorePointer(float64(timelyResponseCount) / float64(responseCount) * 100),
			SampleSize: responseCount, Status: "available",
		})
	} else {
		criteria = append(criteria, unavailableTrustCriterion("timely_invitation_response", 10, responseCount))
	}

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

	result := model.TrustScore{
		Status:                 trustStatusInsufficient,
		DataCoverage:           round2(coverage),
		AvailableCriteriaCount: availableCount,
		ConfirmedPilotCount:    pilotCount,
		Criteria:               criteria,
	}
	if availableCount < 2 || coverage < 40 {
		return result
	}

	score := round2(weightedScore / coverage)
	result.Score = &score
	result.Status = trustStatusFinal
	if pilotCount < trustFinalPilotCount || coverage < 100 {
		result.Status = trustStatusPreliminary
	}
	return result
}

func acceptedKPIResults(pilot repository.AcceptedPilotEvidence) (int, int, bool) {
	var kpis []model.KPI
	var results []model.KPIResult
	if json.Unmarshal(pilot.KPISnapshot, &kpis) != nil ||
		json.Unmarshal(pilot.Results, &results) != nil ||
		len(kpis) == 0 || len(kpis) != len(results) {
		return 0, 0, false
	}

	actuals := make(map[string]float64, len(results))
	for _, result := range results {
		if result.ActualValue == nil {
			return 0, 0, false
		}
		actuals[strings.ToLower(strings.TrimSpace(result.Name))] = *result.ActualValue
	}
	successes := 0
	for _, kpi := range kpis {
		name := strings.ToLower(strings.TrimSpace(kpi.Name))
		actual, ok := actuals[name]
		if !ok || kpi.Baseline == nil || kpi.Target == nil ||
			strings.TrimSpace(kpi.MeasurementMethod) == "" || len(kpi.MeasurementMethod) > 500 {
			return 0, 0, false
		}
		switch strings.ToLower(strings.TrimSpace(kpi.Direction)) {
		case "increase":
			if *kpi.Target <= *kpi.Baseline {
				return 0, 0, false
			}
			if actual >= *kpi.Target {
				successes++
			}
		case "decrease":
			if *kpi.Target >= *kpi.Baseline {
				return 0, 0, false
			}
			if actual <= *kpi.Target {
				successes++
			}
		default:
			return 0, 0, false
		}
	}
	return successes, len(kpis), true
}

func eligibleRepeatCustomers(evidence repository.TrustEvidence) map[string]time.Time {
	firstAccepted := make(map[string]time.Time)
	for _, pilot := range evidence.Pilots {
		if current, ok := firstAccepted[pilot.CustomerID]; !ok || pilot.AcceptedAt.Before(current) {
			firstAccepted[pilot.CustomerID] = pilot.AcceptedAt
		}
	}
	opportunities := make(map[string]time.Time)
	for _, invitation := range evidence.Invitations {
		acceptedAt, ok := firstAccepted[invitation.CustomerID]
		if !ok || !invitation.CreatedAt.After(acceptedAt) {
			continue
		}
		if current, ok := opportunities[invitation.CustomerID]; !ok || invitation.CreatedAt.Before(current) {
			opportunities[invitation.CustomerID] = invitation.CreatedAt
		}
	}
	return opportunities
}

func countTimelyResponses(invitations []repository.TrustInvitationEvidence, now time.Time) (int, int) {
	eligible, timely := 0, 0
	for _, invitation := range invitations {
		responseDueAt := invitation.CreatedAt.Add(trustInvitationResponseTime)
		if invitation.RespondedAt != nil {
			eligible++
			if !invitation.RespondedAt.Before(invitation.CreatedAt) &&
				!invitation.RespondedAt.After(responseDueAt) {
				timely++
			}
			continue
		}
		if invitation.ClosedAt != nil && invitation.ClosedAt.Before(responseDueAt) {
			continue
		}
		if now.Before(responseDueAt) {
			continue
		}
		eligible++
	}
	return eligible, timely
}

func unavailableTrustCriterion(name string, weight float64, sampleSize int) model.TrustScoreCriterion {
	return model.TrustScoreCriterion{
		Name: name, Weight: weight, SampleSize: sampleSize, Status: "insufficient_data",
	}
}

func scorePointer(value float64) *float64 {
	value = round2(value)
	return &value
}
