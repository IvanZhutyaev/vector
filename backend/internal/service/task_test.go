package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
)

func TestCanTransitionTask(t *testing.T) {
	tests := []struct {
		name string
		from model.TaskStatus
		to   model.TaskStatus
		want bool
	}{
		{name: "publish draft", from: model.TaskStatusDraft, to: model.TaskStatusPublished, want: true},
		{name: "cancel draft", from: model.TaskStatusDraft, to: model.TaskStatusCancelled, want: true},
		{name: "published to matching", from: model.TaskStatusPublished, to: model.TaskStatusMatching, want: true},
		{name: "skip matching", from: model.TaskStatusPublished, to: model.TaskStatusAssigned, want: false},
		{name: "cancel before pilot", from: model.TaskStatusAssigned, to: model.TaskStatusCancelled, want: true},
		{name: "cannot bypass pilot decision", from: model.TaskStatusPilotActive, to: model.TaskStatusCancelled, want: false},
		{name: "completed is terminal", from: model.TaskStatusCompleted, to: model.TaskStatusCancelled, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := CanTransitionTask(test.from, test.to); got != test.want {
				t.Fatalf("CanTransitionTask(%q, %q) = %t, want %t", test.from, test.to, got, test.want)
			}
		})
	}
}

func TestValidateTaskForPublishRequiresPublishableData(t *testing.T) {
	now := time.Now()
	task := &model.Task{
		Title:          "Automate support requests",
		Description:    "Create a supervised draft response flow.",
		RequiredSkills: []string{"Python"},
		Currency:       "RUB",
		KPIData:        json.RawMessage(`[]`),
	}
	if err := validateTaskForPublish(task, now); err != nil {
		t.Fatalf("valid task was rejected: %v", err)
	}

	task.RequiredSkills = nil
	if err := validateTaskForPublish(task, now); err == nil {
		t.Fatal("task without required skills was publishable")
	}
}

func TestValidateTaskDraftRejectsInvalidBudgetAndKPI(t *testing.T) {
	minBudget, maxBudget := 200.0, 100.0
	task := &model.Task{
		Title:     "Task",
		BudgetMin: &minBudget,
		BudgetMax: &maxBudget,
		Currency:  "RUB",
		KPIData:   json.RawMessage(`[]`),
	}
	if err := validateTaskDraft(task); err == nil {
		t.Fatal("budget range with minimum above maximum was accepted")
	}

	maxBudget = 300
	task.KPIData = json.RawMessage(`{}`)
	if err := validateTaskDraft(task); err == nil {
		t.Fatal("KPI object instead of array was accepted")
	}
	task.KPIData = json.RawMessage(`null`)
	if err := validateTaskDraft(task); err == nil {
		t.Fatal("null KPI data was accepted")
	}
	task.KPIData = json.RawMessage(`[1]`)
	if err := validateTaskDraft(task); err == nil {
		t.Fatal("non-object KPI item was accepted")
	}
}

func TestApplyTaskPatchNormalizesFieldsAndPreservesUnchangedValues(t *testing.T) {
	task := &model.Task{
		Title:          "Original",
		Description:    "Keep this",
		RequiredSkills: []string{"Go"},
		Currency:       "RUB",
		KPIData:        json.RawMessage(`[]`),
	}
	title := " Updated "
	currency := " usd "
	skills := []string{" Python ", "python", ""}
	applyTaskPatch(task, model.TaskPatch{
		Title:          &title,
		Currency:       &currency,
		RequiredSkills: &skills,
	})
	if task.Title != "Updated" || task.Description != "Keep this" || task.Currency != "USD" {
		t.Fatalf("unexpected patched task: %+v", task)
	}
	if len(task.RequiredSkills) != 1 || task.RequiredSkills[0] != "Python" {
		t.Fatalf("skills were not normalized: %#v", task.RequiredSkills)
	}
}
