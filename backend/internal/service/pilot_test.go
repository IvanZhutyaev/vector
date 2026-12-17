package service

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
)

func TestValidateKPIResultsNormalizesInput(t *testing.T) {
	kpis := []model.KPI{{Name: "conversion rate", Unit: "%", Target: floatPointer(10)}}
	value := 12.5
	result, err := validateKPIResults([]model.KPIResult{{
		Name: "  conversion rate  ", ActualValue: &value, Notes: "  measured after pilot  ",
	}}, kpis)
	if err != nil {
		t.Fatalf("valid KPI result rejected: %v", err)
	}
	if len(result) != 1 || result[0].Name != "conversion rate" || result[0].Notes != "measured after pilot" {
		t.Fatalf("unexpected normalized result: %+v", result)
	}
}

func TestValidateKPIResultsRejectsInvalidOrDuplicateResults(t *testing.T) {
	kpis := []model.KPI{{Name: "Revenue", Unit: "USD", Target: floatPointer(100)}}
	value := 1.0
	tests := []struct {
		name    string
		results []model.KPIResult
	}{
		{name: "empty", results: nil},
		{name: "missing name", results: []model.KPIResult{{ActualValue: &value}}},
		{name: "null value", results: []model.KPIResult{{Name: "Revenue"}}},
		{name: "duplicate names", results: []model.KPIResult{
			{Name: "Revenue", ActualValue: &value},
			{Name: " revenue ", ActualValue: &value},
		}},
		{name: "oversized note", results: []model.KPIResult{{
			Name: "Revenue", ActualValue: &value, Notes: strings.Repeat("x", 1001),
		}}},
		{name: "unknown KPI", results: []model.KPIResult{{Name: "Profit", ActualValue: &value}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := validateKPIResults(test.results, kpis); err == nil {
				t.Fatal("invalid KPI results were accepted")
			}
		})
	}
	if _, err := validateKPIResults(nil, kpis); err == nil {
		t.Fatal("missing KPI result was accepted")
	}
}

func TestValidatePilotKPIsRequiresMeasurableUniqueKPIs(t *testing.T) {
	valid := json.RawMessage(`[{"name":"Revenue","unit":"USD","baseline":50,"target":100,"direction":"increase","measurement_method":"monthly billing report"}]`)
	if _, err := validatePilotKPIs(valid); err != nil {
		t.Fatalf("valid task KPIs rejected: %v", err)
	}
	if _, err := validatePilotKPIs(json.RawMessage(`[{"name":"Revenue","unit":"USD","target":100}]`)); err != nil {
		t.Fatalf("legacy KPI without Trust Score metadata rejected: %v", err)
	}
	if _, err := validatePilotKPIs(json.RawMessage(`[{"name":"Revenue","unit":"USD","baseline":50,"target":100}]`)); err != nil {
		t.Fatalf("legacy KPI with optional baseline rejected: %v", err)
	}
	for _, raw := range []json.RawMessage{
		json.RawMessage(`[]`),
		json.RawMessage(`[{"name":"Revenue","unit":"USD"}]`),
		json.RawMessage(`[{"name":"Revenue","unit":"USD","baseline":100,"target":100,"direction":"increase","measurement_method":"report"}]`),
		json.RawMessage(`[{"name":"Revenue","unit":"USD","baseline":50,"target":100,"direction":"sideways","measurement_method":"report"}]`),
		json.RawMessage(`[{"name":"Revenue","unit":"USD","baseline":50,"target":100,"direction":"increase","measurement_method":"report"},{"name":" revenue ","unit":"USD","baseline":50,"target":120,"direction":"increase","measurement_method":"report"}]`),
	} {
		if _, err := validatePilotKPIs(raw); err == nil {
			t.Errorf("invalid task KPI data accepted: %s", raw)
		}
	}
	tooMany := strings.TrimSuffix(strings.Repeat(`{"name":"Revenue","unit":"USD","baseline":50,"target":100,"direction":"increase","measurement_method":"report"},`, 51), ",")
	if _, err := validatePilotKPIs(json.RawMessage("[" + tooMany + "]")); err == nil {
		t.Fatal("more than 50 task KPIs were accepted")
	}
}

func TestValidateAgreedPilotAmount(t *testing.T) {
	min, max := 100.0, 200.0
	task := &model.Task{BudgetMin: &min, BudgetMax: &max}
	if err := validateAgreedPilotAmount(125.50, task); err != nil {
		t.Fatalf("valid amount rejected: %v", err)
	}
	for _, amount := range []float64{0, 99.99, 200.01, 125.555, math.NaN(), math.Inf(1), maxSimulatedPilotAmount + 1} {
		if err := validateAgreedPilotAmount(amount, task); err == nil {
			t.Errorf("invalid amount %v was accepted", amount)
		}
	}
	if err := validateAgreedPilotAmount(maxSimulatedPilotAmount, &model.Task{}); err != nil {
		t.Fatalf("maximum supported amount rejected: %v", err)
	}
}

func floatPointer(value float64) *float64 {
	return &value
}

func TestNormalizeDecision(t *testing.T) {
	for _, test := range []struct {
		decision, reason, note, wantReason string
		valid                              bool
	}{
		{" Accept ", "", "", "NONE", true},
		{"accept", " scope_change ", " extra step ", "SCOPE_CHANGE", true},
		{"accept", "customer_delay", "", "", false},
		{"revise", "none", "details", "", false},
		{"cancel", "", "  ", "", false},
		{"revise", "", " new data ", "", true},
		{"unknown", "", "", "", false},
	} {
		got, err := normalizeDecision(model.PilotDecisionInput{Decision: test.decision, DeadlineExceptionReason: test.reason, Note: test.note})
		if (err == nil) != test.valid {
			t.Errorf("%+v: %v", test, err)
		}
		if test.valid && (got.DeadlineExceptionReason != test.wantReason || got.Note != strings.TrimSpace(test.note) || got.Decision != strings.ToLower(strings.TrimSpace(test.decision))) {
			t.Errorf("wrong normalization: %+v", got)
		}
	}
}
