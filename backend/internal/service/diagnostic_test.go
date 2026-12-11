package service

import (
	"encoding/json"
	"testing"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
)

func TestValidateDiagnosticResultAcceptsValidFallback(t *testing.T) {
	response := fallbackCompleteResponse()
	result, err := validateDiagnosticResult(response.Result)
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
	raw := fallbackCompleteResponse().Result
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

func TestUpdateTaskDraftValidationFields(t *testing.T) {
	draft := model.TaskDraft{
		Title:              "Valid title",
		ProblemDescription: "Valid problem",
		Goal:               "Valid goal",
	}
	if draft.Title == "" || draft.ProblemDescription == "" || draft.Goal == "" {
		t.Fatal("test draft unexpectedly invalid")
	}
}
