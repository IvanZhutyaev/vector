import assert from 'node:assert/strict'
import test from 'node:test'
import { assumptions, draftFields, reviewText, simulate } from '../src/services/decision.ts'
import { newPlan } from '../src/services/discovery.ts'

const plan = Object.assign(newPlan(), { name:'Сверка', volume:1200, hourly:900, conversion:50, upfront:180000, monthly:14000 })
Object.assign(plan.steps[0], { action:'Сверка остатков', minutes:8, target:3, proposal:'Проверить расхождения', quote:'секретный фрагмент' })
const source = { title:'Регламент', decision:{ revision:3, version:1, plan, risks:[{reason:'Не назначен сотрудник.',control:'Назначить владельца.'}] } }

test('a later launch defers both monthly benefits and support but not the initial payment', () => {
  const inputs = assumptions(plan)
  assert.equal(inputs.hours,100)
  const a = simulate(inputs)
  const b = simulate({...inputs,delay:2})
  assert.equal(a.annual,192000)
  assert.equal(b.annual,130000)
  assert.deepEqual(b.balances.slice(0,4),[-180000,-180000,-180000,-149000])
  assert.equal(b.balances[12],b.annual)
  assert.equal(b.payback,a.payback+2)
  assert.equal(b.roi,130000*100/320000)
  assert.equal(simulate({...inputs,delay:12}).annual,-180000)
  assert.equal(simulate({...inputs,conversion:0}).payback,null)
  assert.equal(simulate({...inputs,conversion:0}).annual,-348000)
})

test('incomplete and invalid projections cannot look profitable', () => {
  for (const patch of [{delay:-1},{delay:13},{delay:0.1},{delay:''},{hours:-3},{conversion:101},{hourly:NaN}]) {
    assert.equal(simulate({...assumptions(plan),...patch}),null)
  }
  assert.equal(simulate(assumptions(newPlan())),null)
})

test('report includes assumptions, while the draft excludes private quotes and scenario budgets', () => {
  const a = assumptions(plan)
  const report = reviewText(source,[a,{...a,delay:2}])
  assert.match(report,/задержка 2 мес/)
  assert.match(report,/Назначить владельца/)
  assert.doesNotMatch(report,/секретный/)
  const draft = draftFields(source)
  assert.match(draft.description,/с 8 до 3 мин/)
  assert.doesNotMatch(draft.description,/секретный|180000|₽/)
  assert.equal(plan.upfront,180000)
})
