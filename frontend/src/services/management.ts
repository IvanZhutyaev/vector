import { forecast, type Costs } from './economics.ts'

export type Month = {
  month: string
  requests: number
  pilots: number
  accepted: number
  amount: number
  other_currency: number
  measured: number
  achieved: number
}
export type Opportunity = {
  id: string
  origin: 'diagnostic' | 'audit'
  position: number
  title: string | null
  measured_at: string
  data: {
    label: string
    signal: string
    location?: string
    volume?: number | null
    minutes?: number | null
    target?: number | null
    action?: string | null
    provider?: string
  }
}
export type CompanyReport = {
  company: string
  as_of: string
  portfolio: {
    selection: number; assigned: number; running: number; completed: number
    pending: number; overdue: number; unpriced: number
    budget: number | null; committed: number | null
  }
  history: Month[]
  attention: { id: string; title: string; status: string; pilot: string | null; deadline: string | null }[]
  opportunities: Opportunity[]
}
export function totals(history: Month[]) {
  return history.reduce((a, m) => ({
    requests: a.requests + m.requests, pilots: a.pilots + m.pilots, accepted: a.accepted + m.accepted,
    measured: a.measured + m.measured, achieved: a.achieved + m.achieved,
    amount: a.amount + m.amount, other_currency: a.other_currency + m.other_currency,
  }), { requests: 0, pilots: 0, accepted: 0, amount: 0, measured: 0, achieved: 0, other_currency: 0 })
}
export function measure(item: Opportunity) {
  const { minutes, volume, target } = item.data
  const hours = volume && Number.isInteger(volume) && volume > 0 && volume <= 1e6 &&
    typeof minutes === 'number' && minutes > 0 && minutes <= 1440 ? volume * minutes / 60 : null
  const saved = hours && volume && minutes && typeof target === 'number' && target > 0 && target < minutes
    ? volume * (minutes - target) / 60 : null
  return { ...item, hours, saved, key: item.origin + '/' + item.id + '/' + item.position }
}
export type Priority = ReturnType<typeof measure>

// Repeated audits, diagnostics and reimports of a named process are alternative estimates.
export function groupProcesses(opportunities: Opportunity[]) {
  const groups = new Map<string, Priority[]>()
  for (const item of opportunities) {
    const key = item.data.label?.trim().toLocaleLowerCase('ru').replace(/ё/g, 'е').replace(/\s+/g,' ')
    if (!key) continue
    const list = groups.get(key) ?? []
    list.push(measure(item))
    groups.set(key, list)
  }
  for (const list of groups.values()) list.sort((a,b) => Date.parse(b.measured_at) - Date.parse(a.measured_at))
  return groups
}
export const fmt = (n: number) => n.toLocaleString('ru-RU', { maximumFractionDigits: 2 })
export const asHours = (n: number) => n > 0 && n < 0.01 ? '< 0,01 ч' : fmt(n) + ' ч'
export function amount(n: number) {
  return (Math.abs(n) >= 1e9 ? fmt(n/1e9) + ' млрд' : Math.abs(n) >= 1e6 ? fmt(n/1e6) + ' млн' : fmt(n)) + ' ₽'
}
export const shortMonth = (month: string) => new Date(month + '-01T00:00:00Z')
  .toLocaleDateString('ru-RU', { month: 'short', timeZone: 'UTC' }).replace('.', '')
export const displayDate = (iso: string) => new Date(iso).toLocaleDateString('ru-RU', {timeZone:'UTC'})

export function csvCell(value: string | number | null | undefined) {
  if (value == null) return ''
  if (typeof value === 'number') return String(Math.round(value * 100) / 100).replace('.', ',')
  const s = value.replace(/[\u0000-\u001f]/g, ' ')
  const safe = /^[\s\uFEFF]*[=+@-]/.test(s) ? "'" + s : s
  return '"' + safe.replace(/"/g, '""') + '"'
}
export function reportCSV(report: CompanyReport, history: Month[], priorities: Priority[],
                          included: string[], costs: Costs, demo: boolean) {
  const p = report.portfolio
  const rows: (string | number | null | undefined)[][] = [
    [demo ? 'Демонстрационные данные' : 'Компания', report.company, 'Сформировано', report.as_of],
    ['Открытый бюджет до, ₽', p.budget], ['Согласовано по активным пилотам, ₽', p.committed],
    ['Открытые запросы без оценки в ₽', p.unpriced],
    ['Подбор', p.selection], ['Назначены', p.assigned], ['В пилоте', p.running], ['Завершены', p.completed],
    ['Просрочено', p.overdue], ['Ждут приёмки', p.pending], [],
    ['Месяц UTC', 'Запросы', 'Запусков', 'Принято', 'Стоимость принятых, ₽', 'В другой валюте, шт.', 'KPI достигнуто', 'KPI измерено'],
    ...history.map(m => [m.month, m.requests, m.pilots, m.accepted, m.amount, m.other_currency, m.achieved, m.measured]),
    [], ['Приоритет', 'Направление', 'Нагрузка, ч/мес.', 'Резерв, ч/мес.', 'В прогнозе', 'Источник', 'Дата'],
    ...priorities.map((r,i) => [i+1, r.data.label, r.hours, r.saved, included.includes(r.key) ? 'Да' : 'Нет',
      r.title, displayDate(r.measured_at)]),
  ]
  const hours = priorities.reduce((sum, r) => included.includes(r.key) ? sum + (r.saved || 0) : sum, 0)
  const result = hours ? forecast(hours, costs) : null
  if (result) rows.push([], ['Прогноз на 12 месяцев'], ['Ставка, ₽/ч', costs.hourly],
    ['Доля экономии, %', costs.conversion], ['Внедрение, ₽', costs.upfront], ['Поддержка, ₽/мес.', costs.monthly],
    ['Эффект за месяц, ₽', result.net], ['Эффект за год, ₽', result.annual], ['ROI, %', result.roi],
    ['Окупаемость, мес.', result.payback ?? 'Не окупается'])
  return '\uFEFF' + rows.map(row => row.map(csvCell).join(';')).join('\r\n')
}

export function taskStatus(task: CompanyReport['attention'][number]) {
  if (task.pilot === 'SUBMITTED') return 'Проверить результаты'
  if (task.pilot === 'REVISION_REQUESTED') return 'На доработке'
  if (task.pilot === 'ACTIVE') return 'В пилоте'
  if (task.status === 'ASSIGNED') return 'Запустить пилот'
  return task.status === 'IN_REVIEW' ? 'Сравнить предложения' : 'Подбор исполнителя'
}
