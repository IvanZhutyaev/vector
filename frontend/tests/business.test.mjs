import test from 'node:test'
import assert from 'node:assert/strict'
import { portfolio, matchTeam, evaluate } from '../src/services/business.ts'
import { demoCosts } from '../src/services/economics.ts'

const support = { id: 'support', volume: 1200, minutes: 10, reduction: 60 }
const warehouse = { id: 'inventory', volume: 2400, minutes: 4, reduction: 65 }

test('ranking uses saved time, reranks after edits and keeps incomplete costs out of totals', () => {
  const processes = [support, warehouse].map(s => ({ scenario: { ...s }, costs: demoCosts() }))
  const initial = portfolio(processes)
  assert.equal(initial.total, 224)
  assert.equal(initial.net, 72800)
  assert.equal(initial.ranked[0].scenario.id, 'support')
  processes[0].scenario.reduction = 0
  processes[0].costs.monthly = ''
  const updated = portfolio(processes)
  assert.equal(updated.net, null)
  assert.equal(updated.total, 104)
  assert.equal(updated.ranked[0].scenario.id, 'inventory')
  assert.equal(processes[0].scenario.id, 'support')
})

test('all required skills outrank shorter proposals, missing skills are explicit', () => {
  const [first, second] = matchTeam(['LLM', 'Python'])
  assert.deepEqual(first.missing, [])
  assert.deepEqual(second.missing, ['LLM'])
  assert.ok(first.days > second.days)
})

test('pilot must meet the time target without increasing errors', () => {
  assert.deepEqual(evaluate(support, 4, 3), { saved: 120, timely: true, accurate: true, passed: true })
  assert.equal(evaluate(support, 2, 4).passed, false)
  assert.equal(evaluate(support, 10.1, 0).passed, false)
  assert.equal(evaluate(support, 11, 0).saved, -20)
  for (const [time, errors] of [['', 0], [1, ''], [0, -1], [1, 0.1], [Infinity, 2], [1, 101]]) {
    assert.equal(evaluate(support, time, errors), null)
  }
})
