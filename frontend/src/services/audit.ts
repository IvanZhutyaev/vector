export interface AuditItem {
  label: string
  signal: string
  quote: string
  location: string
  source: number
  volume: number | null
  minutes: number | null
  target: number | null
  action: string
  check: string
  provider: 'local' | 'gigachat' | 'rules'
}

export type Audit = {
  model?: string
  latency_ms?: number
  items: AuditItem[]
  total: number
  found: number
  blocked: number
}

export { workload as auditExample } from './sever.ts'

export function estimate(item: AuditItem, rate: number | '') {
  const { volume, minutes, target } = item
  if (!volume || !Number.isInteger(volume) || volume < 1 || volume > 1e6 ||
      !minutes || minutes <= 0 || minutes > 1440) return null
  const hours = volume * minutes / 60
  const saved = target && target > 0 && target < minutes ? volume * (minutes - target) / 60 : null
  const valid = rate !== '' && rate > 0 && rate <= 1e6 && Number.isFinite(rate)
  return { hours, saved, cost: valid ? hours * rate : null, potential: saved && valid ? saved * rate : null }
}

// Do not pass financial assumptions, file names or raw evidence into diagnostics.
export function auditDraft(item: AuditItem) {
  const metrics = estimate(item, '')
  return [
    item.label + '. ' + item.signal + '.',
    metrics ? item.volume + ' операций в месяц по ' + item.minutes + ' минут.' : 'Замерить месячный объём и время на операцию.',
    'Проверить на пилоте следующую гипотезу. ' + item.action,
    metrics?.saved ? 'Снизить время с ' + item.minutes + ' до ' + item.target + ' минут.' : 'Определить цель после замера.',
    'Сравнить время и долю ошибок на сопоставимых операциях до и после пилота. ' + item.check,
  ].join('\n')
}
