package service

import (
	"encoding/json"
	"errors"
	"testing"
)

func validReport() json.RawMessage {
	return json.RawMessage(`{"company_summary":"A","identified_problem":"B","current_process":"C","proposed_solution":"D","ai_fit":"E","complexity":"medium","root_causes":["a"],"expected_results":["b"],"preliminary_kpis":[{"name":"KPI"}],"required_data":["d"],"risks":["e"],"next_actions":["f"],"task_draft":{"title":"Title","problem_description":"Problem","goal":"Goal"},"demo":true}`)
}

func TestValidateDiagnosticResultAcceptsValidFallback(t *testing.T) {
	result, err := validateDiagnosticResult(validReport())
	if err != nil {
		t.Fatalf("valid diagnostic result rejected: %v", err)
	}
	if result.TaskDraft.Title == "" {
		t.Fatal("task draft title must not be empty")
	}
	if !result.Demo {
		t.Fatal("fallback result must be explicitly marked as demo")
	}
}

func TestValidateDiagnosticResultRejectsMissingRequiredFields(t *testing.T) {
	raw := json.RawMessage(`{"company_summary":"","identified_problem":"","current_process":"","proposed_solution":"","ai_fit":"","complexity":"","expected_results":[],"risks":[],"next_actions":[],"task_draft":{"title":""}}`)
	if _, err := validateDiagnosticResult(raw); err == nil {
		t.Fatal("incomplete diagnostic result was accepted")
	}
}

func TestValidateDiagnosticResultRejectsInvalidJSON(t *testing.T) {
	if _, err := validateDiagnosticResult(json.RawMessage(`not-json`)); err == nil {
		t.Fatal("invalid JSON was accepted")
	}
}

func TestValidateDiagnosticResultRejectsUnknownComplexity(t *testing.T) {
	raw := validReport()
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	value["complexity"] = "extreme"
	invalid, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validateDiagnosticResult(invalid); err == nil {
		t.Fatal("unknown complexity was accepted")
	}
}

func TestDiagnosticReportRejectsIncompleteDraftAndEmptyEvidence(t *testing.T) {
	for _, field := range []string{"title", "problem_description", "goal", "root_causes", "expected_results", "preliminary_kpis", "required_data", "risks", "next_actions"} {
		t.Run(field, func(t *testing.T) {
			var report map[string]any
			if err := json.Unmarshal(validReport(), &report); err != nil {
				t.Fatal(err)
			}
			draft := report["task_draft"].(map[string]any)
			if _, ok := draft[field]; ok {
				draft[field] = "   "
			} else {
				report[field] = []any{}
			}
			raw, err := json.Marshal(report)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := validateDiagnosticResult(raw); !errors.Is(err, ErrDiagnosticIncomplete) {
				t.Fatalf("missing %s: %v", field, err)
			}
		})
	}
}
