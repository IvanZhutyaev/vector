package knowledge

import (
	"strings"
	"testing"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
)

func TestDecisionRisks(t *testing.T) {
	zero, five, rate, percent, investment, hours := 0., 5., 500., 80., 50000., 8.
	step := aiclient.Operation{Proposal: "Проверка", Owner: "Аудитор", Minutes: &five, Target: &zero}
	volume := 96
	p := aiclient.Process{Steps: []aiclient.Operation{step, {Minutes: &five, Target: &five, Depends: []int{1}, Owner: "Оператор", Proposal: "Согласование"}, {Minutes: &five, Target: &five, Depends: []int{1, 2}}}, Volume: &volume, Hourly: &rate, Conversion: &percent, Monthly: &zero, Upfront: &investment}
	check := func(expected ...string) {
		t.Helper()
		text := ""
		for _, risk := range assess(p, &hours) {
			if risk.Control == "" {
				t.Fatal("missing risk control")
			}
			text += risk.Reason
		}
		for _, part := range expected {
			if !strings.Contains(text, part) {
				t.Errorf("risk %q missing in %q", part, text)
			}
		}
	}
	check("ответственные", "половины", "нескольких", "полное устранение", "не окупятся")
	p.Monthly = &investment
	check("поглощает")
	p.Steps[1].Minutes = nil
	p.Volume = nil
	p.Upfront = nil
	hours = -1
	check("Не хватает замеров", "Не задан объём", "неполный", "не сокращает")
}
