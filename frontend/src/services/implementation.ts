import type { ApiKPI, ApiKPIResult, ApiOffer, ApiPilotEvent } from './api'

export function localInput(value?: string) {
  if (!value) return ''
  const date = new Date(value)
  return new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16)
}

export function when(value: string) {
  return new Date(value).toLocaleString('ru-RU', { dateStyle: 'medium', timeStyle: 'short' })
}

export function timing(due: string, finished?: string, now = Date.now()) {
  const ms = Date.parse(due) - (finished ? Date.parse(finished) : now)
  if (finished) return ms < 0 ? 'Сдано с опозданием' : 'Сдано в срок'
  if (ms < 0) return 'Просрочено'
  if (ms < 86400000) return 'Осталось меньше суток'
  return 'Осталось ' + Math.floor(ms / 86400000) + ' дн.'
}

export function progress(events: ApiPilotEvent[]) {
  const offer = events.find(e => e.event_type === 'PILOT_CREATED')?.details.offer as ApiOffer | undefined
  return (offer?.milestones ?? []).map((point, index) => {
    const report = events.find(e => e.event_type === 'MILESTONE_REPORTED' && e.details.position === index + 1)
    return { ...point, position: index + 1, report }
  })
}

export function assess(kpis: ApiKPI[], results: ApiKPIResult[] = []) {
  const key = (name: string) => String(name ?? '').trim().toLowerCase()
  return kpis.map(kpi => {
    const result = results.find(item => key(item.name) === key(kpi.name))
    const actual = result?.actual_value
    const direction = kpi.direction?.trim().toLowerCase()
    const delta = actual != null && kpi.baseline != null ? actual - kpi.baseline : null
    const met = kpi.target == null || actual == null ? null
      : direction === 'increase' ? actual >= kpi.target
      : direction === 'decrease' ? actual <= kpi.target : null
    const sign = direction === 'increase' ? '≥' : direction === 'decrease' ? '≤' : ''
    return { ...kpi, met, sign, delta, actual, notes: result?.notes }
  })
}

export function orderOffers<T extends { offer?: ApiOffer }>(items: T[], sort: string) {
  const rank = (p: T) => !p.offer ? Infinity : sort === 'price' ? p.offer.amount : Date.parse(p.offer.deadline)
  return sort === 'match' ? items : [...items].sort((a,b) => rank(a) - rank(b))
}
