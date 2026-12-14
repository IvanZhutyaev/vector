import { format, impact, type Scenario } from './demo.ts'
import { rub } from './economics.ts'
import type { Step } from './processTemplates.ts'

export const sides = ['before', 'after'] as const
export const maxSteps = 10
export const round = (n: number) => Math.round(n * 1e6) / 1e6

export function totals(steps: Step[]) {
  const minutes = round(steps.reduce((n, s) => n + s.before.minutes, 0))
  const target = round(steps.reduce((n, s) => n + s.after.minutes, 0))
  return { minutes, target, reduction: minutes ? (minutes - target) * 100 / minutes : 0 }
}

export function validate(steps: Step[], maxMinutes = 60) {
  if (!steps.length || steps.length > maxSteps) return 'В схеме должно быть от 1 до 10 этапов.'
  for (const step of steps) {
    for (const key of sides) {
      const { title, role, minutes } = step[key]
      if (!title.trim() || !role.trim() || title.length > 80 || role.length > 50) return 'Укажите действие и исполнителя для обеих схем.'
      if (!Number.isFinite(minutes) || minutes < 0 || minutes > maxMinutes) return `Укажите время от 0 до ${maxMinutes} минут.`
    }
  }
  const { minutes, target } = totals(steps)
  if (maxMinutes === 60 && minutes < 1) return 'Общее исходное время должно быть не меньше минуты.'
  if (minutes <= 0 || minutes > maxMinutes) return `Укажите исходное время больше нуля и не более ${maxMinutes} минут.`
  if (target > minutes) return 'Суммарное время после внедрения превышает исходное. Измените цель для расчёта экономии.'
  return ''
}

export function copyStep(s: Step): Step {
  return { source: s.source, before: { ...s.before }, after: { ...s.after } }
}

// Sliders set totals. Allocate changes in proportion to existing human effort,
// retaining the last positive step for any rounding remainder.
export function fitSteps(steps: Step[], scenario: Pick<Scenario, 'volume' | 'minutes' | 'reduction'>) {
  const result = steps.map(copyStep)
  const { minutes, target } = totals(steps)
  for (const key of sides) {
    const total = key === 'before' ? minutes : target
    const desired = round(key === 'before' ? scenario.minutes : impact(scenario).target)
    if (desired === total) continue
    let cumulative = 0, assigned = 0
    for (const row of result) {
      cumulative += total ? row[key].minutes : row.before.minutes
      const next = round(desired * cumulative / (total || scenario.minutes))
      row[key].minutes = round(next - assigned)
      assigned = next
    }
  }
  return result
}

export function analyze(steps: Step[], volume: number, hourly: number | '') {
  const cost = (hours: number) => hourly === '' || !Number.isFinite(hourly) || hourly < 0 || hourly > 1e6
    ? null : hours * hourly
  const rows = steps.map(step => {
    const before = step.before.minutes * volume / 60
    const after = step.after.minutes * volume / 60
    const saved = before - after
    return { before, after, saved, costs: { before: cost(before), after: cost(after) }, value: cost(saved) }
  })
  const { minutes, target } = totals(steps)
  const saved = (minutes - target) * volume / 60
  const longest = Math.max(...rows.map(row => row.before))
  const best = Math.max(...rows.map(row => row.saved))
  return { rows, saved, value: cost(saved), minutes, target, longest, best }
}

export function modelText(steps: Step[], volume: number, hourly: number | '') {
  const report = analyze(steps, volume, hourly)
  const clean = (s: string) => s.replace(/[\\`*_[\]<>#|]/g, '\\$&').replace(/[\r\n]/g, ' ')
  const lines = steps.map((step, i) => {
    const row = report.rows[i]!
    const sequence = sides.map(k => `${clean(step[k].title)} (${clean(step[k].role)}, ${format(step[k].minutes)} мин)`).join(' → ')
    return `${i + 1}. ${sequence}. Резерв ${format(row.saved)} ч/мес.${row.value === null ? '' : ' Стоимость времени ' + rub(row.value) + '.'}`
  })
  return ['## Модель процесса до и после внедрения', '', ...lines, '',
    `Объём — ${format(volume)} операций в месяц. Время сотрудников — с ${format(report.minutes)} до ${format(report.target)} мин. Резерв — ${format(report.saved)} ч/мес.`,
    'Цели пилота требуют проверки. Стоимость высвобожденного времени не гарантирует снижения расходов.'].join('\n')
}
