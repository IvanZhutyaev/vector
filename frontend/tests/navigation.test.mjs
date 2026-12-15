import test from 'node:test'
import assert from 'node:assert/strict'
import { available, destinations, priorities, sections } from '../src/services/navigation.ts'

const project = { id:'1', title:'Учёт остатков', category:'Логистика', company:'Тайга', status:'review', state:'IN_REVIEW' }
const invitation = { requestId:'1', status:'pending' }
const response = { ...invitation, status:'accepted' }

test('Quick navigation respects role and account privileges', () => {
  const links = (developer, admin = false) => destinations(sections(developer, admin), [project], developer, '').map(d=>d.to)
  assert.ok(links(false).includes('/request/1'))
  assert.ok(links(true).includes('/opportunity/1'))
  assert.ok(links(false,true).includes('/admin'))
  assert.ok(!links(false).includes('/admin'))
  assert.ok(!links(false).includes('/opportunities'))
  assert.ok(!links(true).some(path=>['/new-request','/knowledge?audit=1','/management','/finance'].includes(path)))
})

test('Search combines keywords, project metadata and Russian alternate spellings', () => {
  const find = query => destinations(sections(false,false), [project], false, query).map(d=>d.to)
  assert.deepEqual(find('  ТАЙГА   учет логи '), ['/request/1'])
  assert.deepEqual(find('npv'), ['/finance'])
  assert.deepEqual(find('невозможный запрос'), [])
})

test('Only responses to the current request count towards comparison', () => {
  const queue = replies => priorities([project], replies, false)
  assert.deepEqual(queue([invitation, { ...response, requestId:'2' }]), [])
  assert.equal(queue([response, invitation])[0].to, '/request/1')
  assert.equal(queue([response, response])[0].to, '/compare/1')
})

test('Active pilots precede assigned work, responses and drafts. Earlier deadlines come first', () => {
  const active = { ...project, id:'2', status:'selected', state:'PILOT_ACTIVE' }
  const tasks = [
    { ...project, id:'3', status:'draft', state:'DRAFT' }, project,
    { ...active, id:'4', state:'ASSIGNED' }, active,
    { ...active, id:'5', deadline:'2027-01-03' }, { ...active, id:'6', deadline:'2027-01-02' },
    { ...active, id:'7', state:'COMPLETED' }, { ...project, id:'8', status:'cancelled', state:'CANCELLED' },
  ]
  assert.deepEqual(priorities(tasks,[response],false).map(row=>row.task.id), ['6','5','2','4','1','3'])
  assert.deepEqual(tasks.filter(available), [project])
})

test('Executors see invitations and unfinished offers, and only their own active pilot', () => {
  const queue = (proposal,task=project) => priorities([task], [proposal], true)
  assert.equal(queue(invitation)[0].to, '/opportunity/1')
  assert.equal(queue(response)[0].action, 'Предложить условия')
  assert.deepEqual(queue({...response, offer:{}}), [])
  const pilot = { ...project, status:'selected', state:'PILOT_ACTIVE' }
  assert.deepEqual(queue({ ...response, status:'declined' }, pilot), [])
  assert.equal(queue({ ...response, status:'selected' }, pilot)[0].to, '/opportunity/1')
})
