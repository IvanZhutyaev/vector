package repository

import (
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"testing"
)

func TestAcceptance(t *testing.T) {
	zero, one, ten := 0., 1., 10.
	kpis := []model.KPI{{Name: "Ошибки", Direction: "decrease", Target: &zero}, {Name: "Объём", Direction: "increase", Target: &ten}}
	results := []model.KPIResult{{Name: "объём", ActualValue: &ten}, {Name: "Ошибки", ActualValue: &zero}}
	if err := checkAcceptance(kpis, results, ""); err != nil {
		t.Fatal(err)
	}
	results[1].ActualValue = &one
	if checkAcceptance(kpis, results, "Принять") == nil {
		t.Fatal("missed target accepted")
	}
	results[1].ActualValue = &zero
	results[0].ActualValue = &one
	if checkAcceptance(kpis, results, "") == nil {
		t.Fatal("growth target ignored")
	}
	kpis[1].Direction = ""
	if checkAcceptance(kpis, results, "") == nil || checkAcceptance(kpis, results, "Проверено заказчиком") != nil {
		t.Fatal("manual review requires note")
	}
	if checkAcceptance(kpis, results[:1], "Проверено") == nil {
		t.Fatal("missing result accepted")
	}
}
