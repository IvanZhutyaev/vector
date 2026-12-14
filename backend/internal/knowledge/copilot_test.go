package knowledge

import (
	"strings"
	"testing"
)

func TestCopilotInputScopeAndSize(t *testing.T) {
	in := copilotInput{Question: "  Что автоматизировать? "}
	if !in.valid() || in.Question != "Что автоматизировать?" || in.Months != 6 || in.Scope != "all" {
		t.Fatal(in)
	}
	for _, bad := range []copilotInput{
		{Question: " "}, {Question: strings.Repeat("я", 601)}, {Question: "?", Months: 2},
		{Question: "?", Previous: []string{"a", "b", "c"}}, {Question: "?", Previous: []string{" "}},
		{Question: "?", Scope: "not-allowed"}, {Question: "?", DocumentID: strings.Repeat("a", 36)},
		{Question: "?", Scope: "diagnostics", DocumentID: strings.Repeat("a", 36)},
		{Question: "?", Scope: "documents", DiagnosticID: strings.Repeat("a", 36)},
	} {
		if bad.valid() {
			t.Errorf("accepted malformed or ambiguous input: %+v", bad)
		}
	}
}
