import type { ApiDiagnostic } from './api'

export type ProcessFacts = {
  category: string
  label: string
  tools: string[]
  volume?: number
  minutes?: number
  target?: number
  hours?: number
  saved_hours?: number
  advice: string
}

export function companyHistory(items: ApiDiagnostic[], company: string) {
  if (!company) return []
  return items.flatMap(item => {
    const facts = item.result_data?.process_facts as ProcessFacts | undefined
    if (item.company_id !== company || item.status !== 'COMPLETED' || !facts?.label) return []
    return [{ id: item.id, date: item.created_at, title: item.task_draft?.title || facts.label, facts }]
  })
}

// The API returns recent diagnoses first. Never sum multiple snapshots of one process.
export function latestProcesses(items: ReturnType<typeof companyHistory>) {
  const seen = new Set<string>()
  return items.filter(({ facts }) => {
    if (facts.category === 'process' || seen.has(facts.category)) return false
    seen.add(facts.category)
    return true
  }).sort((a, b) => (b.facts.hours ?? -1) - (a.facts.hours ?? -1))
}

export function contextText(f: ProcessFacts) {
  const lines = [f.label + '.']
  if (f.tools.length) lines.push('Инструменты — ' + f.tools.join(', ') + '.')
  if (f.volume) lines.push(f.volume + ' операций в месяц.')
  if (f.minutes && f.target) lines.push('Цель — сократить время с ' + f.minutes + ' до ' + f.target + ' минут.')
  else if (f.minutes) lines.push(f.minutes + ' мин на операцию.')
  return lines.join(' ')
}
