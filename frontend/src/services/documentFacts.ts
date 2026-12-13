import { matchProcess } from './description.ts'
import type { Scenario } from './demo'
import type { ProcessFacts } from './memory'

export type Finding = { source: string; facts: ProcessFacts }

function finding(source: string, process: string, catalog: Scenario[], volume: number, minutes: number, target?: number): Finding {
  const match = matchProcess(process, catalog)
  const facts: ProcessFacts = {
    label: match?.label ?? 'Процесс', category: match?.id ?? 'process', tools: [],
    volume, minutes, hours: volume * minutes / 60,
    advice: 'Задайте целевое время для оценки экономии.',
  }
  if (target != null && target > 0 && target < minutes) {
    facts.target = target
    facts.saved_hours = volume * (minutes - target) / 60
    facts.advice = match?.safeguard ?? 'Сравните число ошибок до и после пилота.'
  }
  return { source, facts }
}

function number(value: unknown) {
  if (typeof value === 'number') return value
  const raw = String(value).trim().replace(/(?<=\d)[\u00a0\u202f ](?=\d{3}\b)/g, '')
  return /^\d+(?:[.,]\d{1,2})?$/.test(raw) ? Number(raw.replace(',', '.')) : NaN
}
function valid(volume: number, minutes: number) {
  return Number.isInteger(volume) && volume > 0 && volume <= 1e6 && minutes > 0 && minutes <= 1440
}

export function sheetFacts(rows: unknown[][], catalog: Scenario[]) {
  const headings = (rows[0] ?? []).map(value => String(value).toLowerCase().replaceAll('ё', 'е').replace(/[,()]/g, ' ').replace(/\s+/g,' ').trim())
  const column = (...names: string[]) => headings.findIndex(name => names.includes(name))
  const process = column('процесс','операция','направление','process')
  const count = column('операций в месяц','объем в месяц','операций/мес','объем','volume')
  const duration = column('минут на операцию','время мин','минут','мин/операция','minutes')
  const goal = column('цель мин','целевое время мин','target')
  if (process < 0 || count < 0 || duration < 0) throw new Error('headings')
  const results: Finding[] = []
  rows.slice(1).forEach((row, i) => {
    const volume = number(row[count])
    const minutes = number(row[duration])
    const label = String(row[process] ?? '').trim()
    if (label && !/^(?:всего|итого|total)$/i.test(label) && valid(volume, minutes)) {
      results.push(finding('Строка ' + (i + 2), label, catalog, volume, minutes, number(row[goal])))
    }
  })
  return results.sort((a,b) => b.facts.hours! - a.facts.hours!)
}

// Do not import arbitrary text, contact details or instructions from a PDF.
export function pageFacts(text: string, page: number, catalog: Scenario[]): Finding | undefined {
  const raw = text.toLowerCase().replaceAll('ё', 'е').replace(/\s+/g, ' ').replace(/(?<=\d) (?=\d{3}\b)/g, '')
  const counts = [...raw.matchAll(/(?<![\d.,+–—-])(\d+) (?:операц|обращен|заяв|счет|документ|позиц|заказ|сообщен)\p{L}* (?:в|за) месяц(?!\p{L})/gu)]
  if (counts.length !== 1) return
  const volume = number(counts[0]?.[1])
  const goals = [...raw.matchAll(/(?:^| )с (\d+(?:[,.]\d+)?) (?:мин(?:ут[ыуа]?)?\.? )?до (\d+(?:[,.]\d+)?) мин(?:ут[ыуа]?)?(?!\p{L})/gu)]
  const durations = [...raw.matchAll(/(?<![\d.,+–—-])(?<!до )(\d+(?:[,.]\d+)?) мин(?:ут[ыуа]?)?(?!\p{L})/gu)]
  const values = new Set(durations.map(m => number(m[1])))
  if (goals.length === 1) values.add(number(goals[0]?.[1]))
  const minutes = [...values][0]
  if (goals.length > 1 || values.size !== 1 || minutes == null || !valid(volume, minutes)) return
  return finding('Страница ' + page, raw, catalog, volume, minutes, number(goals[0]?.[2]))
}
