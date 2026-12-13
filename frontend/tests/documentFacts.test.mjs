import test from 'node:test'
import assert from 'node:assert/strict'
import { pageFacts, sheetFacts } from '../src/services/documentFacts.ts'

const catalog = [{ id:'inventory', label:'Склад', keywords:['склад*'], safeguard:'Проверьте единицы' }]
test('workbook rows are ordered by workload and do not forward additional columns', () => {
  const cases = sheetFacts([
    ['Процесс','Операций в месяц','Время, мин','Цель, мин','Контакт'],
    ['Неизвестный', 100, '2,5', 4, 'personal@example.org'],
    ['Склад', '1 200', 8, 3, 'personal@example.org'],
    ['Итого', 1300, 25], ['Склад', -1, 200], ['Склад', 250, '=A4'],
  ],catalog)
  assert.equal(cases.length, 2)
  assert.equal(cases[0].source, 'Строка 3')
  assert.equal(cases[0].facts.hours,160)
  assert.equal(cases[0].facts.saved_hours,100)
  assert.equal(cases[1].facts.target,undefined)
  assert.ok(!JSON.stringify(cases).includes('personal'))
  assert.throws(() => sheetFacts([['Процесс','Время, сек']],catalog), /headings/)
})
test('PDF extracts explicit monthly measurements, never embeds free text', () => {
  const result = pageFacts('Склад. 1 200 операций в месяц. Снизить время с 8 до 3 минут. private text', 2, catalog)
  assert.equal(result.facts.hours,160)
  assert.equal(result.facts.saved_hours,100)
  assert.equal(result.facts.category,'inventory')
  assert.ok(!JSON.stringify(result).includes('private'))
  assert.equal(pageFacts('200 заявок в месяц по 2,5 минуты',1,[]).facts.minutes,2.5)
  for (const text of ['200 заявок за день по 4 минуты','200 заявок в месяц до 4 минут',
    '200 заявок за месяц по 3 минуты или 5 минут','100 операций в месяц, 200 заявок в месяц, 4 минуты']) {
    assert.equal(pageFacts(text,1,catalog),undefined)
  }
})
