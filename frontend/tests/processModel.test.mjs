import test from 'node:test'
import assert from 'node:assert/strict'
import { documents, measurements, withMeasurements } from '../src/services/sever.ts'
import { templates, evidenceText } from '../src/services/processTemplates.ts'
import { analyze, fitSteps, modelText, totals, validate } from '../src/services/processModel.ts'
import { evaluate } from '../src/services/business.ts'
import { impact } from '../src/services/demo.ts'
import { demoCosts, forecast } from '../src/services/economics.ts'

const warehouse = templates.inventory.steps

test('each before/after model reconciles with the workload and source measurements', () => {
  for (const { id, volume, minutes, target } of measurements) {
    const { document, steps } = templates[id]
    const source = documents.find(doc => doc.title === document)
    assert.equal(validate(steps), '')
    assert.equal(totals(steps).minutes, minutes)
    assert.equal(totals(steps).target, target)
    assert.equal(analyze(steps, volume, 900).saved, impact(withMeasurements({ id })).saved)
    for (const row of steps) assert.equal(source.parts[row.source].text, evidenceText(row))
  }
})

test('bottleneck and saving are different measures and money uses the conversion rate only once', () => {
  const { rows, saved, longest, best, value } = analyze(warehouse, 1200, 900)
  assert.deepEqual(rows.map(row => row.before), [20, 80, 40, 20])
  assert.deepEqual(rows.map(row => row.after), [0, 20, 20, 20])
  assert.equal(rows[1].costs.before, 72000)
  assert.equal(rows[1].value, 54000)
  assert.equal(longest, 80)
  assert.equal(best, 60)
  assert.equal(saved, 100)
  assert.equal(value, 90000)
  assert.equal(forecast(saved, demoCosts()).net, 31000)
  assert.equal(analyze(warehouse, 1200, '').value, null)
  assert.equal(analyze(warehouse, 1200, 0).value, 0)
})

test('an edit affects the scenario, the export and the forecast without altering source data', () => {
  const steps = fitSteps(warehouse, withMeasurements({ id: 'inventory' }))
  steps[1].after.minutes = 2
  steps[1].after.role = 'Контролёр'
  assert.equal(warehouse[1].after.minutes, 1)
  const { minutes, reduction } = totals(steps)
  const result = impact({ minutes, reduction, volume:1200 })
  assert.equal(result.saved, 80)
  assert.equal(forecast(result.saved, demoCosts()).net, 22000)
  assert.match(modelText(steps,1200,900), /Контролёр, 2 мин/)
  assert.match(modelText(steps,1200,900), /80 ч\/мес/)
})

test('rescaling preserves order and aggregate targets even after complete automation', () => {
  for (const minutes of [1, 3.15, 60]) {
    const zero = fitSteps(warehouse, { minutes, reduction:100, volume:1200 })
    assert.equal(totals(zero).target, 0)
    for (const reduction of [0, 12.34, 50, 99.99]) {
      const plan = fitSteps(zero, { minutes, reduction, volume:1200 })
      const total = totals(plan)
      assert.equal(total.minutes, minutes)
      assert.ok(Math.abs(total.target - minutes * (1 - reduction / 100)) < 1e-6)
      assert.equal(validate(plan), '')
      assert.deepEqual(plan.map(s => s.source), [1,2,3,4])
    }
  }
})

test('invalid edits cannot publish inconsistent totals or empty roles', () => {
  for (const minutes of ['', -1, Infinity, NaN, 70]) {
    const steps = structuredClone(warehouse)
    steps[0].before.minutes = minutes
    assert.ok(validate(steps))
  }
  assert.ok(validate([]))
  assert.ok(validate([...warehouse, ...warehouse, ...warehouse]))
  const steps = structuredClone(warehouse)
  steps[0].after.minutes = 6
  assert.ok(validate(steps))
  steps[0].after.minutes = 2
  assert.equal(validate(steps), '')
  assert.equal(analyze(steps, 1200, 900).rows[0].saved, -20)
  steps[1].before.role = ' '
  assert.ok(validate(steps))
})

test('the pilot accepts exact targets after conversion to a fractional percentage', () => {
  const scenario = { volume: 600, minutes: 6, reduction: 400 / 6 }
  assert.equal(evaluate(scenario, 2, 0).passed, true)
  assert.equal(evaluate(scenario, 2.01, 0).passed, false)
})
