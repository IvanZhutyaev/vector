import test from 'node:test'
import assert from 'node:assert/strict'
import { matchProcess, readInputs } from '../src/services/description.ts'

const scenarios = [
  { id: 'documents', keywords: ['документ*', 'счетов'] },
  { id: 'inventory', keywords: ['склад*', 'остатк*'] },
]

test('a guest can map a description to a process and import explicit monthly data', () => {
  const text = 'Вручную вводим 1 800 счетов в месяц. По 15 минут на каждый. Хотим сократить время на 40%.'
  assert.equal(matchProcess(text, scenarios).id, 'documents')
  assert.deepEqual(readInputs(text), { volume: 1800, minutes: 15, reduction: 40 })
  assert.equal(matchProcess('Остатки на складе, 100 документов', scenarios).id, 'inventory')
})

test('unknown or tied topics need clarification', () => {
  for (const text of ['Склад и документы', 'Расход счётчика', '']) {
    assert.equal(matchProcess(text, scenarios), null)
  }
  assert.equal(matchProcess('склад', [{ id: 'legacy' }]), null)
})

test('do not silently round, import ambiguous amounts or reinterpret targets as baselines', () => {
  for (const text of [
    '1,5 мин', 'До 5 минут', '200 документов в день', '9000 счетов в месяц',
    '253 счета за месяц', 'Ошибка в 15%', '10 мин и 20 минут', '60-90 минут',
    '20 счетов за месяц и 30 счетов в месяц', 'Снизить время на 120%',
  ]) assert.deepEqual(readInputs(text), {}, text)
})
