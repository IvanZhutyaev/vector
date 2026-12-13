import assert from 'node:assert/strict'
import test from 'node:test'
import { impact, brief } from '../src/services/demo.ts'

const example = { volume: 1200, minutes: 10, reduction: 60 }

test('monthly hours and time per operation use the same target', () => {
  assert.deepEqual(impact(example), { before: 200, after: 80, saved: 120, target: 4 })
  for (const reduction of [0, 1, 33, 99, 100]) {
    const { before, after, saved, target } = impact({ ...example, reduction })
    assert.equal(after + saved, before)
    assert.ok(Math.abs(after - target * example.volume / 60) < 1e-8)
  }
})

test('export reflects slider values and includes the pilot safeguards', () => {
  const text = brief({ ...example, title: 'Сверка', steps: ['Сравнить'], skills: ['Python'],
    problem: 'Задержки', solution: 'Сервис', metric: 'Время', risk: 'Ошибка', safeguard: 'Контроль' })
  for (const part of ['Сверка', '1. Сравнить', 'Ошибка Контроль', 'до 4 мин', '120 ч', 'Python']) {
    assert.ok(text.includes(part), part)
  }
})
