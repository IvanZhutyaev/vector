package knowledge

import (
	"strings"
	"testing"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
)

func TestProcessReferences(t *testing.T) {
	items := []passage{{Location: "Лист", Text: "Получить груз. Сверить вес."}}
	steps := []aiclient.Operation{
		{Action: "Получить", Source: 1, Quote: "Получить груз.", Location: "Ложный адрес", Depends: []int{}},
		{Action: "Сверить", Source: 1, Quote: "Сверить вес.", Depends: []int{1}},
		{Action: "Подписать", Location: "Ложный адрес", Depends: []int{1, 2}},
	}
	plans := []aiclient.Process{{Name: "Разгрузка", Steps: steps}}
	if checkProcesses(plans, items, false) {
		t.Fatal("ungrounded AI step accepted")
	}
	if !checkProcesses(plans, items, true) || steps[0].Location != "Лист" || steps[2].Location != "" {
		t.Fatal("locations must come from the server")
	}
	for _, deps := range [][]int{nil, {1, 1}, {0}, {-1}, {3}, {4}} {
		steps[2].Depends = deps
		if checkProcesses(plans, items, true) {
			t.Errorf("accepted invalid dependency: %v", deps)
		}
	}
	steps[2].Depends = []int{}
	steps[0].Quote = "Потерять груз"
	if checkProcesses(plans, items, true) {
		t.Fatal("invented quote accepted")
	}
	steps[0].Quote = "Получить"
	bad := 101.0
	plans[0].Conversion = &bad
	if checkProcesses(plans, items, true) {
		t.Fatal("invalid conversion")
	}
	plans[0].Steps = nil
	plans[0].Conversion = nil
	if checkProcesses(plans, items, true) {
		t.Fatal("empty model accepted")
	}
}

func TestProcessProjection(t *testing.T) {
	volume, minutes, target, rate, percent, monthly, upfront := 240, 8., 0., 1000., 50., 3000., 60000.
	p := aiclient.Process{Name: "Фасовка", Volume: &volume, Hourly: &rate, Conversion: &percent, Monthly: &monthly, Upfront: &upfront,
		Steps: []aiclient.Operation{{Action: "Упаковка", Minutes: &minutes}}}
	text, hours := processSummary(p)
	if hours != nil || strings.Contains(text, "₽") {
		t.Fatal("missing target treated as zero")
	}
	p.Steps[0].Target = &target
	text, hours = processSummary(p)
	if hours == nil || *hours != 32 || !strings.Contains(text, "13000.00 ₽/мес.") || !strings.Contains(text, "96000.00 ₽") {
		t.Fatal(text)
	}
	target = 10
	text, hours = processSummary(p)
	if hours == nil || *hours != -8 || strings.Contains(text, "₽") {
		t.Fatal(text)
	}
}
