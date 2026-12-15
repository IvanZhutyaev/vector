import { forecast, paybackText, rub, type Costs } from './economics.ts'
import { projection, type Plan } from './discovery.ts'
import type { Source } from './copilot.ts'

export interface Decision {
  version: number
  revision: number
  plan: Plan
  risks: { reason: string; control: string }[]
}
export type ProcessSource = Source & { position: number; decision: Decision }
export function isProcess(s: Source): s is ProcessSource {
  return s.kind === 'process' && !!s.position && !!s.decision
}

export type ScenarioInputs = Costs & { hours: number | ''; delay: number | '' }
export function assumptions(plan: Plan): ScenarioInputs {
  const { hours } = projection(plan)
  return { hours: hours ?? '', delay: 0, hourly: plan.hourly ?? '', conversion: plan.conversion ?? '',
    monthly: plan.monthly ?? '', upfront: plan.upfront ?? '' }
}

// Upfront is paid at month zero. Support and savings begin together after the delay.
export function simulate(input: ScenarioInputs) {
  const { hours, delay, upfront, monthly } = input
  if (delay === '' || !Number.isInteger(delay) || delay < 0 || delay > 12 || upfront === '' || monthly === '') return null
  const result = forecast(hours, input)
  if (!result) return null
  const balances = result.balances.map((_, month) => result.net * Math.max(0, month - delay) - upfront)
  const annual = balances[12]!
  const cost = upfront + (12 - delay) * monthly
  return { ...result, balances, annual, roi: cost ? annual * 100 / cost : null,
    payback: result.payback === null ? null : result.payback + delay }
}

export function reviewText(source: ProcessSource, variants: ScenarioInputs[]) {
  const { decision, title } = source
  const { plan, risks, revision, version } = decision
  return [
    plan.name, 'Источник — ' + title + ' · документ ' + version + ' · модель ' + revision,
    'Объём операций в месяц — ' + (plan.volume ?? 'уточнить'),
    ...plan.steps.map((s, i) => (i + 1) + '. ' + s.action + ' → ' + (s.proposal || 'уточнить') +
      ' · ' + (s.minutes ?? '—') + ' → ' + (s.target ?? '—') + ' мин · ' + (s.owner || 'ответственный не назначен')),
    '', 'Риски исходной модели и проверки', ...risks.map(r => '• ' + r.reason + ' ' + r.control),
    '', 'Прогноз на 12 месяцев. Ставка и расходы заданы пользователем. Внедрение оплачивается сразу, сопровождение начинается с запуска.',
    ...variants.map((v, i) => {
      const result = simulate(v)
      const name = i ? 'Сценарий Б' : 'Сценарий А'
      return !result ? name + ' · нет полного прогноза' : [
        name + ' · ' + v.hours + ' ч/мес. · ' + v.hourly + ' ₽/ч · доля экономии ' + v.conversion + '%',
        'Внедрение ' + v.upfront + ' ₽ · сопровождение ' + v.monthly + ' ₽/мес. · задержка ' + v.delay + ' мес.',
        'Эффект за год ' + rub(result.annual) + ' · окупаемость ' + paybackText(result.payback),
        'Накопленный эффект, месяцы 0–12 — ' + result.balances.map(rub).join(' / '),
      ].join('\n')
    }),
  ].join('\n')
}

export function draftFields(source: ProcessSource) {
  const { plan } = source.decision
  const stats = projection(plan)
  const problem = plan.steps.map((s, i) => (i + 1) + '. ' + s.action).join('\n')
  const actions = plan.steps.map((s, i) => (i + 1) + '. ' + (s.proposal || 'Согласовать изменение') +
    (s.owner ? ' · ' + s.owner : '')).join('\n')
  const target = stats.before !== null && stats.after !== null
    ? 'Проверить изменение трудозатрат с ' + stats.before + ' до ' + stats.after + ' мин на операцию.'
    : 'Согласовать исходное и целевое время на операцию до начала пилота.'
  return {
    title: 'Пилот автоматизации · ' + plan.name,
    description: ['Проверить на ограниченной выборке процесс «' + plan.name + '».',
      'Текущие этапы', problem, 'Изменения для проверки', actions,
      'Критерии приёмки', target, 'Сравнить долю ошибок до и после на сопоставимых операциях.',
      ...source.decision.risks.map(r => r.control)].join('\n'),
    skills: 'Бизнес-анализ, Автоматизация процессов',
  }
}
