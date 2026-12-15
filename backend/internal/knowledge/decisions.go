package knowledge

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
)

// Ordinals belong to a particular document revision. Never match plans by title.
type planKey struct {
	document string
	position int
}
type decisionIndex map[planKey]*aiclient.Decision

var riskQuestion = regexp.MustCompile("(?i)риск|опас|проверить|черновик|задач|внедрени|пилот|отч[её]т")

func assess(p aiclient.Process, hours *float64) []aiclient.ProcessRisk {
	risks := []aiclient.ProcessRisk{}
	add := func(reason, control string) {
		risks = append(risks, aiclient.ProcessRisk{Reason: reason, Control: control})
	}
	var missing, unassigned, zero, joins, unclear []string
	var biggest int
	var saving, total float64
	if p.Volume == nil {
		add("Не задан объём операций за месяц.", "Сверьте число операций за полный месяц с журналом учёта.")
	}
	for i, s := range p.Steps {
		id := fmt.Sprint(i + 1)
		if s.Minutes == nil || s.Target == nil {
			missing = append(missing, id)
		} else {
			delta := *s.Minutes - *s.Target
			if delta > saving {
				biggest = i + 1
				saving = delta
			}
			total += delta
			if *s.Target == 0 && *s.Minutes > 0 {
				zero = append(zero, id)
			}
		}
		if strings.TrimSpace(s.Owner) == "" {
			unassigned = append(unassigned, id)
		}
		if len(s.Depends) > 1 {
			joins = append(joins, id)
		}
		if strings.TrimSpace(s.Proposal) == "" {
			unclear = append(unclear, id)
		}
	}
	flag := func(ids []string, reason, control string) {
		if len(ids) > 0 {
			add(reason+" Номера этапов — "+strings.Join(ids, ", ")+".", control)
		}
	}
	flag(missing, "Не хватает замеров или целей.", "Замерьте текущие трудозатраты и согласуйте целевые минуты на операцию.")
	flag(unassigned, "Не назначены ответственные после внедрения.", "Назначьте владельца исключений и согласуйте порядок ручной проверки.")
	flag(unclear, "Не описаны изменения.", "Опишите действие системы и критерий приёмки для каждого пропуска.")
	flag(zero, "План предполагает полное устранение ручной работы.", "Проверьте на выборке, сколько исключений всё ещё требует участия сотрудника.")
	flag(joins, "Результат зависит от нескольких предыдущих этапов.", "Проверьте сценарий задержки одного из входов и порядок повторного запуска.")
	if hours != nil {
		if *hours <= 0 {
			add("План не сокращает суммарные трудозатраты.", "Пересмотрите целевые минуты или выберите другой критерий успеха пилота.")
		} else if len(p.Steps) > 1 && saving >= total/2 {
			add(fmt.Sprintf("Не менее половины резерва зависит от этапа %d.", biggest), "Измерьте этот этап на реальных операциях до расширения пилота.")
		}
	}
	if p.Hourly == nil || p.Monthly == nil || p.Upfront == nil || p.Conversion == nil {
		add("Финансовый прогноз неполный.", "Уточните ставку, долю экономии, внедрение и ежемесячные расходы.")
	} else if hours != nil && *hours > 0 {
		net := (*hours)*(*p.Hourly)*(*p.Conversion)/100 - *p.Monthly
		if net <= 0 {
			add("Стоимость поддержки поглощает экономию.", "Снизьте регулярные расходы или проверьте фактическую долю экономии.")
		} else if net*12 < *p.Upfront {
			add("Вложения не окупятся за первый год при заданных параметрах.", "Сравните меньший объём внедрения и поэтапный запуск.")
		}
	}
	if len(risks) == 0 {
		add("Расчёт основан на целевом времени без результатов пилота.", "Сравните трудозатраты и частоту ошибок до и после на сопоставимых операциях.")
	}
	return risks
}
