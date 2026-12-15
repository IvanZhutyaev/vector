import type { Decision } from './decision.ts'
import type { Claim } from './knowledge'
import { forecast, type Costs } from './economics.ts'

export const scopes = {
  all: 'Все источники', management: 'Аналитика', documents: 'Документы', diagnostics: 'Диагностики',
}
export type Scope = keyof typeof scopes
export const sourceNames = {
  management: 'Аналитика', diagnostic: 'Диагностика', audit: 'Аудит', process: 'Модель процесса', document: 'Документ', task: 'Проект',
}
export const providers = {
  local: 'Ответ LLM', gigachat: 'GigaChat', calculation: 'Расчёт по данным',
  extract: 'Без LLM', fallback: 'LLM недоступна', none: 'Нет подтверждения',
}
export type Source = {
  kind: keyof typeof sourceNames
  id: string
  title: string
  detail: string
  text: string
  position?: number
  decision?: Decision
  hours?: number
}
export type Reply = {
  conflict?: boolean
  model?: string
  latency_ms?: number

  topic: 'priority'|'risk'|'finance'|'overview'|'sources'|'blocked'
  search: 'none'|'lexical'|'hybrid'|'overview'
  provider: keyof typeof providers
  months: number
  limited: boolean
  claims: Claim[]
  steps: Claim[]
  sources: Source[]
}
export type Turn = {
  question: string
  scope: Scope
  source: string
  previous: string[]
  reply: Reply
}

export function linkTo(s: Source, months: number) {
  switch (s.kind) {
    case 'management': return '/management?months=' + months
    case 'diagnostic': return '/diagnostics?report=' + encodeURIComponent(s.id)
    case 'process': return '/knowledge?document=' + encodeURIComponent(s.id) + '&process=1' + (s.position ? '&position=' + s.position : '')
    case 'task': return '/request/' + encodeURIComponent(s.id)
    default: return '/knowledge?document=' + encodeURIComponent(s.id)
  }
}
export function questionBody(question: string, scope: Scope, months: number, source: string, previous?: Turn) {
  const match = previous?.scope === scope && previous.source === source && previous.reply.months === months && previous.reply.topic !== 'blocked'
  return {
    question: question.trim(), scope, months,
    document_id: scope === 'documents' && source ? source : undefined,
    diagnostic_id: scope === 'diagnostics' && source ? source : undefined,
    previous: match ? [...previous.previous, previous.question].slice(-2) : [],
  }
}
export function transcript(turns: Turn[]) {
  return turns.map(({ question, scope, reply }) => [
    question, scopes[scope] + ' · ' + providers[reply.provider] + ' · ' + reply.months + ' мес.',
    ...reply.claims.map(c => c.text + ' [' + c.source + ']'),
    ...(reply.claims.length ? [] : ['Подтверждённого ответа нет.']),
    ...(reply.steps.length ? ['Возможные действия', ...reply.steps.map(c => c.text + ' [' + c.source + ']')] : []),
    ...reply.sources.map((s, i) => '[' + (i+1) + '] ' + sourceNames[s.kind] + ' · ' + s.title + ' · ' + s.detail),
  ].join('\n')).join('\n\n')
}
export function compareCosts(hours: number | '', costs: Costs, alternative: number | '') {
  const baseline = forecast(hours, costs)
  const changed = forecast(hours, {...costs, upfront: alternative})
  if (!baseline || !changed) return null
  return { baseline, changed, delta: changed.annual - baseline.annual }
}
