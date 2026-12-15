import test from 'node:test'
import assert from 'node:assert/strict'
import { newPlan, newStep, projection, removeStep, serialize } from '../src/services/discovery.ts'

test('missing measurements and explicit zero lead to different forecasts', () => {
  const plan = Object.assign(newPlan(), { volume: 240, hourly: 1000, monthly: 3000, conversion: 50, upfront: 60000 })
  const step = plan.steps[0]
  step.minutes = 8
  step.target = ''
  assert.equal(serialize([plan])[0].steps[0].target, null)
  assert.equal(projection(plan).hours, null)
  step.target = 0
  assert.equal(serialize([plan])[0].steps[0].target, 0)
  assert.equal(projection(plan).hours, 32)
  assert.equal(projection(plan).net, 13000)
  assert.equal(projection(plan).full.annual, 96000)
  plan.hourly = ''
  assert.equal(projection(plan).net, null)
  assert.equal(projection(plan).full, null)
  step.target = 10
  assert.equal(projection(plan).hours, -8)
})

test('removing a branch updates only the references affected by deletion', () => {
  const plan = newPlan()
  plan.steps.push(newStep(1), newStep(1), newStep(3))
  plan.steps[3].depends = [1, 2, 3]
  removeStep(plan, 1)
  assert.deepEqual(plan.steps.map(s => s.depends), [[], [1], [1, 2]])
  removeStep(plan, 0)
  assert.deepEqual(plan.steps.map(s => s.depends), [[], [1]])
  removeStep(plan, 0)
  removeStep(plan, 0)
  assert.equal(plan.steps.length, 1)
})
