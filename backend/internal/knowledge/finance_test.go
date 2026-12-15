package knowledge

import "testing"

func TestFinancialPlanGuards(t *testing.T) {
	zero, amount, budget, small := 0., 12.34, 24.68, 24.67
	p := investment{Name: "Платёж", Hourly: &zero, Hours: &zero, Monthly: &zero, Upfront: &amount, Conversion: &zero}
	b := baseline{Title: "План", Start: "2026-12", Budget: &budget, Rate: &zero, Spread: &zero, Projects: []investment{p, p}}
	b.Projects[1].Name = " ПЛАТЕЖ "
	if b.valid() {
		t.Fatal("duplicate alternative")
	}
	b.Projects[1].Name = "Поддержка"
	if !b.valid() {
		t.Fatal("exact budget rejected")
	}
	b.Budget = &small
	if b.valid() {
		t.Fatal("overspent by a kopeck")
	}
	b.Budget = &budget
	b.Projects[0].Monthly = nil
	if b.valid() {
		t.Fatal("missing cost treated as zero")
	}
}

func TestActualsGuards(t *testing.T) {
	zero, one := 0, 1
	amount, nothing := 1., 0.
	a := actual{Month: &one, Cost: &amount, Benefit: &nothing}
	if !validActuals([]actual{a}) || !validActuals([]actual{}) {
		t.Fatal("explicit zero or empty ledger rejected")
	}
	for _, bad := range [][]actual{nil, {a, a}, {{Cost: &amount, Benefit: &nothing}}, {{Month: &one, Cost: &nothing}}, {{Month: &zero, Cost: &amount, Benefit: &amount}}} {
		if validActuals(bad) {
			t.Fatal("malformed entry accepted")
		}
	}
}
