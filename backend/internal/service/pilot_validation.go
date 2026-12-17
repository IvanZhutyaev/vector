package service

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
)

func normalizeDecision(input model.PilotDecisionInput) (model.PilotDecisionInput, error) {
	input.Decision = strings.ToLower(strings.TrimSpace(input.Decision))
	input.Note = strings.TrimSpace(input.Note)
	input.DeadlineExceptionReason = strings.ToUpper(strings.TrimSpace(input.DeadlineExceptionReason))
	switch input.Decision {
	case "accept":
		if input.DeadlineExceptionReason == "" {
			input.DeadlineExceptionReason = "NONE"
		}
		if input.DeadlineExceptionReason != "NONE" &&
			input.DeadlineExceptionReason != "CUSTOMER_DELAY" &&
			input.DeadlineExceptionReason != "SCOPE_CHANGE" {
			return input, invalidPilot("deadline_exception_reason must be NONE, CUSTOMER_DELAY or SCOPE_CHANGE")
		}
		if input.DeadlineExceptionReason != "NONE" && input.Note == "" {
			return input, invalidPilot("note is required when recording a deadline exception")
		}
	case "revise", "cancel":
		if input.DeadlineExceptionReason != "" {
			return input, invalidPilot("deadline_exception_reason is only accepted with accept")
		}
		if input.Note == "" {
			return input, invalidPilot("note is required for revise or cancel")
		}
	default:
		return input, invalidPilot("decision must be accept, revise or cancel")
	}
	if len(input.Note) > 2000 {
		return input, invalidPilot("note must be at most 2000 characters")
	}
	return input, nil
}

const maxSimulatedPilotAmount = 9999999999.99

func validateAgreedPilotAmount(amount float64, task *model.Task) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) || amount > maxSimulatedPilotAmount {
		return invalidPilot("agreed_amount must be a positive finite number within the supported range")
	}
	if math.Abs(amount-math.Round(amount*100)/100) > 1e-8 {
		return invalidPilot("agreed_amount may have at most two decimal places")
	}
	if task.BudgetMin != nil && amount < *task.BudgetMin {
		return invalidPilot("agreed_amount is below task budget_min")
	}
	if task.BudgetMax != nil && amount > *task.BudgetMax {
		return invalidPilot("agreed_amount exceeds task budget_max")
	}
	return nil
}

func validatePilotKPIs(raw json.RawMessage) ([]model.KPI, error) {
	var kpis []model.KPI
	if err := json.Unmarshal(raw, &kpis); err != nil || len(kpis) == 0 || len(kpis) > 50 {
		return nil, invalidPilot("the task must define between 1 and 50 structured KPIs")
	}
	seen := make(map[string]struct{}, len(kpis))
	for i := range kpis {
		kpis[i].Name = strings.TrimSpace(kpis[i].Name)
		kpis[i].Unit = strings.TrimSpace(kpis[i].Unit)
		kpis[i].Direction = strings.ToLower(strings.TrimSpace(kpis[i].Direction))
		kpis[i].MeasurementMethod = strings.TrimSpace(kpis[i].MeasurementMethod)
		if kpis[i].Name == "" || len(kpis[i].Name) > 200 || kpis[i].Target == nil || kpis[i].Unit == "" {
			return nil, invalidPilot("each KPI requires a name, unit and target before the pilot")
		}
		hasScoringFields := kpis[i].Baseline != nil && kpis[i].Direction != "" && kpis[i].MeasurementMethod != ""
		if hasScoringFields {
			if len(kpis[i].MeasurementMethod) > 500 {
				return nil, invalidPilot("KPI measurement_method must be at most 500 characters")
			}
			switch kpis[i].Direction {
			case "increase":
				if *kpis[i].Target <= *kpis[i].Baseline {
					return nil, invalidPilot("increase KPI target must be greater than baseline")
				}
			case "decrease":
				if *kpis[i].Target >= *kpis[i].Baseline {
					return nil, invalidPilot("decrease KPI target must be less than baseline")
				}
			default:
				return nil, invalidPilot("KPI direction must be increase or decrease")
			}
		}
		key := strings.ToLower(kpis[i].Name)
		if _, exists := seen[key]; exists {
			return nil, invalidPilot("task KPI names must be unique")
		}
		seen[key] = struct{}{}
	}
	return kpis, nil
}

func validateKPIResults(results []model.KPIResult, kpis []model.KPI) ([]model.KPIResult, error) {
	if len(kpis) == 0 || len(results) != len(kpis) {
		return nil, invalidPilot("results must include exactly one value for every task KPI")
	}
	expected := make(map[string]model.KPI, len(kpis))
	for _, kpi := range kpis {
		expected[strings.ToLower(strings.TrimSpace(kpi.Name))] = kpi
	}
	seen := make(map[string]struct{}, len(results))
	for i := range results {
		results[i].Name = strings.TrimSpace(results[i].Name)
		results[i].Notes = strings.TrimSpace(results[i].Notes)
		if results[i].Name == "" || len(results[i].Name) > 200 {
			return nil, invalidPilot("each KPI result requires a name of at most 200 characters")
		}
		key := strings.ToLower(results[i].Name)
		if _, exists := seen[key]; exists {
			return nil, invalidPilot("KPI result names must be unique")
		}
		seen[key] = struct{}{}
		if _, ok := expected[key]; !ok {
			return nil, invalidPilot("KPI result names must match the task KPI names")
		}
		if results[i].ActualValue == nil || math.IsNaN(*results[i].ActualValue) || math.IsInf(*results[i].ActualValue, 0) {
			return nil, invalidPilot("each KPI result requires a finite numeric actual_value")
		}
		kpi := expected[key]
		unit := strings.ToLower(strings.TrimSpace(kpi.Unit))
		v := *results[i].ActualValue
		switch unit {
		case "%", "процент", "проценты", "percent":
			if v < 0 || v > 100 {
				return nil, invalidPilot("Доля должна быть от 0 до 100%.")
			}
		case "мин", "мин.", "минут", "minutes", "час", "ч", "сек", "сек.", "seconds", "hours":
			if v < 0 {
				return nil, invalidPilot("Время не может быть отрицательным.")
			}
		}
		results[i].Name = kpi.Name
		if len(results[i].Notes) > 1000 {
			return nil, invalidPilot("KPI result notes must be at most 1000 characters")
		}
	}
	return results, nil
}

func invalidPilot(message string) error {
	return fmt.Errorf("%w: %s", ErrPilotInvalid, message)
}
