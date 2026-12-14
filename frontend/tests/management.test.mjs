import test from 'node:test'
import assert from 'node:assert/strict'
import { groupProcesses, measure, reportCSV, totals } from '../src/services/management.ts'
import { managementDemo } from '../src/services/managementDemo.ts'
import { demoCosts } from '../src/services/economics.ts'

const report = managementDemo(new Date('2026-01-03T00:00:00Z'))
const stock = report.opportunities[0]
test('portfolio periods include partial current month and handle year boundary', () => {
  assert.deepEqual(report.history.slice(-3).map(row => row.month), ['2025-11', '2025-12', '2026-01'])
  const total = totals(report.history.slice(-3))
  assert.equal(total.amount, 1215000)
  assert.equal(total.accepted, 10)
  assert.equal(total.measured, 20)
  assert.equal(total.achieved, 19)
  assert.equal(totals(report.history).requests, report.portfolio.selection + report.portfolio.assigned
    + report.portfolio.running + report.portfolio.completed)
})
test('newest assessment wins within normalized label across both sources', () => {
  const snapshot = { ...stock, origin:'diagnostic', id:'alternate', measured_at:'2026-01-03',
    data:{ label:'  СКЛАД ', volume: 240, minutes: 8, target: 3 } }
  const groups = groupProcesses([stock,snapshot,...report.opportunities.slice(1)])
  assert.equal(groups.size, 5)
  assert.equal(groups.get('склад')[0].saved,20)
  assert.equal(groups.get('склад')[1].saved,100)
  assert.equal(groups.get('логистика')[0].saved,null)
})
test('missing or inconsistent inputs are excluded from savings', () => {
  for (const bad of [{ minutes: -5 },{ target: 100 },{ volume: 0 },{ volume: 10.1 },{ minutes:'30' },{target:null}]) {
    const row = measure({ ...stock, data:{...stock.data,...bad} })
    assert.equal(row.saved,null)
  }
})
test('CSV respects period and checked processes, escapes formula cells and avoids quote export', () => {
  const priorities = report.opportunities.map(measure)
  priorities[0].title = ' =CMD("hello");123'
  const csv = reportCSV(report, report.history.slice(-3), priorities, [priorities[0].key], demoCosts(), true)
  assert.match(csv,/Демонстрационные/)
  assert.match(csv,/' =CMD\(""hello""\);123/)
  assert.ok(!csv.includes('2025-09'))
  assert.ok(csv.includes('192000'))
  assert.ok(!csv.includes(stock.data.action))
  assert.ok(!reportCSV(report, [], priorities, [], demoCosts(),false).includes('ROI'))
})
