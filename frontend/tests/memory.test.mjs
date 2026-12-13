import test from 'node:test'
import assert from 'node:assert/strict'
import { companyHistory, contextText, latestProcesses } from '../src/services/memory.ts'

const record = (id, company_id, category, hours, status = 'COMPLETED') => ({
  id, company_id, status,
  result_data: { process_facts: { hours, category, label: category, tools: ['Excel'] } },
})

test('personal map excludes drafts and other companies and uses only latest report per topic', () => {
  const list = [
    record(1,'other','sales',1000), record(2,'mine','sales',200,'IN_PROGRESS'),
    record(3,'mine','sales',5), record(4,'mine','sales',80), record(5,'mine','inventory',15),
  ]
  assert.deepEqual(companyHistory(list,'').map(i => i.id), [])
  assert.deepEqual(latestProcesses(companyHistory(list,'mine')).map(i => i.id), [5,3])
})

test('memory inserts only reviewable process inputs', () => {
  const summary = contextText({label:'Склад',tools:['Excel'],volume:1200,minutes:8,target:3,notes:'confidential'})
  assert.equal(summary,'Склад. Инструменты — Excel. 1200 операций в месяц. Цель — сократить время с 8 до 3 минут.')
})
