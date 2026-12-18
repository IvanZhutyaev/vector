import test from 'node:test'
import assert from 'node:assert/strict'
import { company, departments, documents, employees, measurements, withMeasurements } from '../src/services/sever.ts'
import { impact } from '../src/services/demo.ts'
import { managementDemo } from '../src/services/managementDemo.ts'
import { measure } from '../src/services/management.ts'
import { demoCosts, forecast } from '../src/services/economics.ts'
import { auditExample } from '../src/services/audit.ts'

test('Sever demo uses the same workload in the library, map and management report', () => {
  assert.equal(employees, 85)
  assert.equal(departments.length, 6)
  assert.equal(new Set(documents.map(doc => doc.title)).size, 12)
  assert.equal(documents[0].parts.map(p => p.text).join('\n\n'), auditExample.text)
  const report = managementDemo()
  assert.equal(report.company, company)
  const savings = measurements.map(({ id }, index) => {
    const scenario = withMeasurements({ id })
    const { saved, target } = impact(scenario)
    assert.equal(measure(report.opportunities[index]).saved, saved)
    const evidence = documents[0].parts[index].text
    for (const n of [scenario.volume, scenario.minutes, target]) assert.ok(evidence.includes(String(n)))
    return saved
  })
  assert.deepEqual(savings, [100, 30, 40, 10])
  const monthly = savings.map(hours => forecast(hours, demoCosts()).net)
  assert.deepEqual(monthly, [31000, -500, 4000, -9500])
  assert.equal(monthly.reduce((total, net) => total + net, 0), 25000)
})
