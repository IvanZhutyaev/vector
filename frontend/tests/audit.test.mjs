import test from 'node:test'
import assert from 'node:assert/strict'
import { auditDraft, estimate } from '../src/services/audit.ts'

const item = {
  label: 'Склад', signal: 'Ручная операция', quote: 'Почта user@example.org', location: 'Регламент / склад',
  volume: 1200, minutes: 8, target: 3, action: 'Сопоставить строки.', check: 'Сверить единицы.',
}
test('only explicit measurements and hourly rate determine the value', () => {
  assert.deepEqual(estimate(item, 900), { hours: 160, saved: 100, cost: 144000, potential: 90000 })
  assert.equal(estimate({ ...item, volume: null }, 900), null)
  for (const rate of ['', -9, Infinity, 1e7]) assert.equal(estimate(item, rate).potential, null)
  for (const target of [null, 0, 9]) assert.equal(estimate({ ...item, target }, 900).saved, null)
})
test('task draft excludes the quote, document location and financial assumptions', () => {
  const draft = auditDraft(item)
  assert.match(draft, /1200 операций в месяц/)
  assert.match(draft, /с 8 до 3 минут/)
  assert.doesNotMatch(draft, /@|Регламент|₽/)
  assert.doesNotMatch(auditDraft({ ...item, minutes: null }), /null|до 3 минут/)
})
