import test from 'node:test'
import assert from 'node:assert/strict'
import { assess, localInput, orderOffers, progress, timing } from '../src/services/implementation.ts'

test('KPI comparison follows direction, including zero and missing measurements', () => {
  const criteria = [
    {name:'Время', baseline:12, target:6, direction:'decrease'},
    {name:'Ошибки', baseline:8, target:2, direction:'decrease'},
    {name:'Продажи', baseline:10, target:12, direction:'increase'},
    {name:'Оценка', target:5},
    {name:'Без замера', target:5, direction:'decrease'},
  ]
  const results = [{name:'ошибки ', actual_value:0}, {name:'Продажи', actual_value:11},
    {name:'Время', actual_value:6}, {name:'Оценка', actual_value:5}]
  const rows = assess(criteria,results)
  assert.deepEqual(rows.map(k=>k.met),[true,true,false,null,null])
  assert.deepEqual(rows.map(k=>k.delta),[-6,-8,1,null,null])
  assert.equal(assess(criteria,[{name:'Ошибки',actual_value:4}])[1].met,false)
})

test('price and delivery order differ and empty proposals remain last', () => {
  const cheap = {offer:{amount:180000,deadline:'2027-01-21T11:00:00Z'}}
  const early = {offer:{amount:210000,deadline:'2027-01-21T12:00:00+03:00'}}
  const rows = [{},cheap,early]
  assert.deepEqual(orderOffers(rows,'date'),[early,cheap,{}])
  assert.deepEqual(orderOffers(rows,'price'),[cheap,early,{}])
  assert.deepEqual(orderOffers(rows,'match'),[{},cheap,early])
})

test('deadlines use actual delivery time, including timezone offsets', () => {
  const due='2027-01-21T11:00:00Z'
  assert.equal(timing(due,'2027-01-21T14:00:00+03:00'),'Сдано в срок')
  assert.equal(timing(due,'2027-01-21T11:00:01Z'),'Сдано с опозданием')
  assert.equal(timing(due,null,Date.parse(due)+1),'Просрочено')
  assert.equal(timing(due,null,Date.parse(due)-60000),'Осталось меньше суток')
})

test('progress is derived from the agreed plan and the correct event type', () => {
  const initial={event_type:'PILOT_CREATED',details:{offer:{milestones:[{title:'Проверка'},{title:'Пуск'}]}}}
  const first={event_type:'MILESTONE_REPORTED',details:{position:1,note:'Принято'}}
  const rows=progress([first,initial,{event_type:'REVISION_REQUESTED',details:{position:2}}])
  assert.equal(rows[0].report,first)
  assert.equal(rows[1].report,undefined)
  assert.deepEqual(progress([{event_type:'PILOT_CREATED',details:{offer:null}}]),[])
})

test('deadline inputs use local wall time and count complete remaining days', () => {
  const due = new Date(2027, 0, 21, 14, 30)
  assert.equal(localInput(), '')
  assert.equal(localInput(due.toISOString()), '2027-01-21T14:30')
  assert.equal(timing(due.toISOString(), null, +due - 86400000), 'Осталось 1 дн.')
  assert.equal(timing(due.toISOString(), null, +due - 86399999), 'Осталось меньше суток')
})
