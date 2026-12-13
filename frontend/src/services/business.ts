import { impact, type Scenario } from './demo.ts'
import { forecast, type Costs } from './economics.ts'

export type Process = { scenario: Scenario; costs: Costs }

export function portfolio(processes: Process[]) {
  const ranked = processes.map(({ scenario, costs }) => {
    const time = impact(scenario)
    return { scenario, time, money: forecast(time.saved, costs) }
  }).sort((a, b) => b.time.saved - a.time.saved)
  const total = ranked.reduce((sum, item) => sum + item.time.saved, 0)
  const net = ranked.every(item => item.money)
    ? ranked.reduce((sum, item) => sum + (item.money?.net ?? 0), 0)
    : null
  return { ranked, total, net }
}

const specialists = [
  { name: 'Анна Орлова', role: 'Разработчик ИИ', skills: ['Python', 'LLM', 'RAG'], days: 14 },
  { name: 'Михаил Волков', role: 'Инженер интеграций', skills: ['REST API', 'Python', 'OCR'], days: 10 },
  { name: 'Софья Лебедева', role: 'Инженер данных', skills: ['PostgreSQL', 'Python', 'ETL'], days: 12 },
]

export function matchTeam(skills: string[]) {
  return specialists.map(person => ({
    ...person, missing: skills.filter(skill => !person.skills.includes(skill)),
  })).sort((a, b) => a.missing.length - b.missing.length || a.days - b.days)
}

// Compare equally sized samples. Treat a faster but less accurate pilot as a failure.
export function evaluate(scenario: Scenario, minutes: number | '', errors: number | '') {
  if (minutes === '' || !Number.isFinite(minutes) || minutes < 0 || minutes > 1440 ||
      errors === '' || !Number.isInteger(errors) || errors < 0 || errors > 100) return null
  const target = impact(scenario).target
  const saved = (scenario.minutes - minutes) * scenario.volume / 60
  const timely = minutes <= target
  const accurate = errors <= baselineErrors
  return { saved, timely, accurate, passed: timely && accurate }
}

export const baselineErrors = 3
