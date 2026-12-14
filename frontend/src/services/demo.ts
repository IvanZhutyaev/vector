export type Scenario = {
  id: string
  keywords?: string[]
  label: string
  operation: string
  problem: string
  title: string
  solution: string
  risk: string
  safeguard: string
  metric: string
  skills: string[]
  steps: string[]
  volume: number
  minutes: number
  reduction: number
}

export function impact({ volume, minutes, reduction }: Pick<Scenario, 'volume' | 'minutes' | 'reduction'>) {
  const before = volume * minutes / 60
  const saved = before * reduction / 100
  // A step total of 2 min out of 6 otherwise round-trips via 66⅔% to just under 2.
  const target = Math.round(minutes * (100 - reduction) * 1e4) / 1e6
  return { before, saved, after: before - saved, target }
}

export const format = (n: number) => n.toLocaleString('ru-RU', { maximumFractionDigits: 2 })

export function brief(s: Scenario) {
  const { before, saved, after, target } = impact(s)
  return [
    '# ' + s.title,
    'Демонстрационное ТЗ · Вектор',
    '## Задача', s.problem,
    '## Решение', s.solution,
    '## Этапы пилота', s.steps.map((step, index) => (index + 1) + '. ' + step).join('\n'),
    '## Критерии приёмки',
    s.metric + ' — с ' + format(s.minutes) + ' до ' + format(target) + ' мин.',
    'Сравнить среднее время на сопоставимых выборках. Доля ошибок не должна вырасти.',
    '## Расчёт за месяц',
    [format(s.volume), 'операций ×', format(s.minutes), 'мин / 60 =', format(before), 'ч.'].join(' '),
    ['При снижении на', format(s.reduction) + '% останется', format(after), 'ч. Освободится', format(saved), 'ч.'].join(' '),
    'Расчётное допущение. Фактический результат нужно проверить в пилоте.',
    '## Риск', s.risk + ' ' + s.safeguard,
    '## Навыки', s.skills.join(', '),
  ].join('\n\n') + '\n'
}
