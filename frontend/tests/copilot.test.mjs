import test from 'node:test'
import assert from 'node:assert/strict'
import { compareCosts, linkTo, questionBody, transcript } from '../src/services/copilot.ts'
import { demoCosts } from '../src/services/economics.ts'

const turn = {
  question:'Каков срок?', scope:'documents', source:'a', previous:['Первый', 'Второй'],
  reply:{
    topic:'sources', months:6, provider:'local', claims:[{text:'48 часов',source:1}], steps:[],
    sources:[{kind:'document', title:'Регламент', id:'a', detail:'Стр. 3', text:'Закрытые детали'}],
  },
}
test('follow-up sends at most two questions and no model output or passages', () => {
  const request = questionBody('  А почему? ', 'documents', 6, 'a', turn)
  assert.deepEqual(JSON.parse(JSON.stringify(request)), {
    question:'А почему?', scope:'documents', months:6, document_id:'a', previous:['Второй','Каков срок?'],
  })
})
test('unrelated, cross-period and blocked questions do not supply context', () => {
  const blocked = {...turn,reply:{...turn.reply,topic:'blocked'}}
  for (const [scope, months, source, prev] of [
    ['documents',6,'b',turn], ['documents',12,'a',turn], ['diagnostics',6,'a',turn],
    ['documents',6,'a',blocked], ['documents',6,'a',undefined],
  ]) assert.deepEqual(questionBody('Дальше?',scope,months,source,prev).previous,[])
  const item = questionBody('Риски?', 'diagnostics', 3, 'id')
  assert.equal(item.document_id, undefined)
  assert.equal(item.diagnostic_id, 'id')
})
test('citations link to internal routes and export omits raw passages', () => {
  assert.equal(linkTo({kind:'audit', id:'a&b'},6), '/knowledge?document=a%26b')
  assert.equal(linkTo({kind:'task', id:'https://test.dev'},6), '/request/https%3A%2F%2Ftest.dev')
  assert.equal(linkTo({kind:'management'},12), '/management?months=12')
  assert.equal(linkTo({kind:'diagnostic', id:'a'},6), '/diagnostics?report=a')
  const result = transcript([turn])
  assert.match(result, /48 часов \[1\]/)
  assert.match(result, /Регламент · Стр. 3/)
  assert.doesNotMatch(result, /Закрытые детали/)
})
test('budget comparison reuses the dashboard economics for both scenarios', () => {
  const costs = demoCosts()
  const result = compareCosts(100,costs,240000)
  assert.equal(result.baseline.annual,192000)
  assert.equal(result.changed.annual,132000)
  assert.equal(result.delta,-60000)
  assert.equal(costs.upfront,180000)
  assert.equal(compareCosts(100,costs,''),null)
  assert.equal(compareCosts(100,costs,-1),null)
  assert.equal(compareCosts(100,{...costs,conversion:101},0),null)
})
