import type { Scenario } from './demo'

export type Inputs = Partial<Pick<Scenario, 'volume' | 'minutes' | 'reduction'>>

export function matchProcess(text: string, catalog: Scenario[]) {
  const words = text.toLowerCase().replaceAll('ё', 'е').match(/[\p{L}\p{N}_]+/gu) ?? []
  const matches = catalog.map(scenario => {
    const terms = (scenario.keywords ?? []).filter(term => words.some(word =>
      term.endsWith('*') ? word.startsWith(term.slice(0, -1)) : word === term))
    return { scenario, score: terms.length }
  }).sort((a, b) => b.score - a.score)
  if (!matches[0]?.score || matches[0].score === matches[1]?.score) return null
  return matches[0].scenario
}

// Only accept unambiguous amounts in units supported by the demo sliders.
export function readInputs(text: string) {
  const input: Inputs = {}
  const source = text.toLowerCase().replaceAll('ё', 'е').replace(/(?<=\d)[ \u00a0\u202f](?=\d{3}(?!\d))/g, '')
  function single(pattern: RegExp) {
    const found = [...source.matchAll(pattern)]
    return found.length === 1 ? Number(found[0]?.[1]) : NaN
  }
  const volume = single(/(?<![\d.,+–—-])(\d+)\s+(?:заяв\p{L}*|обращ\p{L}*|сообщ\p{L}*|счет\p{L}*|позиц\p{L}*|документ\p{L}*|заказ\p{L}*|операц\p{L}*|лидов|шт\.?|накладных)\s+(?:за|в)\s+месяц(?!\p{L})/gu)
  const minutes = single(/(?<![\d.,+–—-])(?<!до\s)(\d+)\s*мин(?:ут[ыуа]?)?(?!\p{L})/gu)
  const reduction = single(/(?:сократ\p{L}*|сниз\p{L}*|уменьш\p{L}*)\s+(?:время\s+)?на\s+(\d+)\s*%/gu)
  if (volume >= 10 && volume <= 5000 && volume % 10 === 0) input.volume = volume
  if (minutes >= 1 && minutes <= 60) input.minutes = minutes
  if (reduction >= 0 && reduction <= 100) input.reduction = reduction
  return input
}
