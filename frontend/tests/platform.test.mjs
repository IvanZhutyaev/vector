import assert from 'node:assert/strict'
import { after, before, test } from 'node:test'
import { createPinia, setActivePinia } from 'pinia'
import { createServer } from 'vite'

// Use the same TypeScript module graph as the app, without mounting the browser router.
let server, platformApi, usePlatformStore, useWorkspaceStore, ApiError
before(async () => {
  server = await createServer({
    configFile: false, envDir: false,
    server: { middlewareMode: true, hmr: false, watch: null, ws: false },
    optimizeDeps: { noDiscovery: true },
    plugins: [{
      name: 'memory-navigation', enforce: 'pre',
      resolveId: id => /^(\.\.\/)+router$/.test(id) ? '\0test-router' : null,
      load: id => id === '\0test-router' ? 'export const router = { push() {} }' : null,
    }],
  })
  ;({ platformApi, ApiError } = await server.ssrLoadModule('/src/services/api.ts'))
  ;({ useWorkspaceStore } = await server.ssrLoadModule('/src/stores/workspace.ts'))
  ;({ usePlatformStore } = await server.ssrLoadModule('/src/stores/platform.ts'))
  Object.defineProperty(globalThis, 'sessionStorage', {
    configurable: true, value: { getItem: () => null, setItem() {} },
  })
})
after(async () => {
  delete globalThis.sessionStorage
  await server?.close()
})

function stores(t, api = {}) {
  setActivePinia(createPinia())
  for (const [name, method] of Object.entries(api)) t.mock.method(platformApi, name, method)
  const workspace = useWorkspaceStore()
  t.mock.method(workspace, 'notify', () => {})
  return { workspace, platform: usePlatformStore() }
}

test('customer workspace keeps drafts, scopes tasks and tolerates missing proposals', async t => {
  const task = { company_id: 'our', created_at: '2026-01-01', status: 'MATCHING' }
  const { workspace, platform } = stores(t, {
    getMe: async () => ({ role: 'customer', first_name: 'Saved' }),
    getMyCompany: async () => ({ id: 'our', name: 'Sever', business_context: { goals: ['A', 'B'] } }),
    listTasks: async () => ({ items: [
      { ...task, id: 'first' }, { ...task, id: 'second' }, { ...task, company_id: 'other', id: 'foreign' },
    ] }),
    listExecutors: async () => [],
    getMatches: async id => {
      if (id === 'second') throw new Error('partial failure')
      return [{ id: 'offer', task_id: id, status: 'ACCEPTED', executor: { profile_id: 'dev' },
        match_score: 83, score_coverage: 45, matching_details: '{"explanation":["Go"]}' }]
    },
  })
  workspace.profile.name = 'Unsaved'
  await platform.loadWorkspace()
  assert.equal(platform.error, '')
  assert.equal(platform.isLoading, false)
  assert.equal(workspace.profile.name, 'Unsaved')
  assert.equal(workspace.profile.goal, 'A; B')
  assert.deepEqual(workspace.requests.map(item => item.id), ['first', 'second'])
  assert.match(platform.proposalWarning, /Не все предложения/)
  assert.equal(workspace.proposals[0].status, 'accepted')
  assert.equal(workspace.proposals[0].approach, 'Go')
  assert.equal(workspace.catalog.developers[0].id, 'dev')
})

test('an earlier chat response cannot replace the active conversation', async t => {
  const pending = Promise.withResolvers()
  const { platform } = stores(t, {
    listMatchMessages: async id => id === 'old' ? pending.promise : [{ id: 'active' }],
  })
  const old = platform.openMatchChat('old')
  await platform.openMatchChat('new')
  pending.resolve([{ id: 'stale' }])
  await old
  assert.deepEqual(platform.matchMessages, [{ id: 'active' }])
  assert.equal(platform.matchChatLoading, false)
  await platform.closeMatchChat()
  assert.equal(platform.matchChatMatchId, '')
  assert.deepEqual(platform.matchMessages, [])
})

test('pilot refresh keeps unsaved KPI values and distinguishes missing pilot from network failure', async t => {
  const { platform } = stores(t, {
    getTaskPilot: async id => {
      if (id === 'absent') throw new ApiError('missing', 404)
      if (id === 'failed') throw new Error('offline')
      return { id: 'pilot', task_id: id }
    },
    getPilotEvents: async () => [{ id: 'event' }],
    getPilotNDA: async () => null,
  })
  await platform.loadPilot('task')
  platform.kpiInputs.pilot.minutes = '3'
  await platform.loadPilot('task')
  assert.equal(platform.kpiInputs.pilot.minutes, '3')
  assert.equal(platform.pilotException.pilot, 'NONE')
  assert.equal(platform.pilotEvents.pilot[0].id, 'event')
  await platform.loadPilot('absent')
  assert.equal(platform.pilots.absent, null)
  assert.equal(platform.error, '')
  await platform.loadPilot('failed')
  assert.equal(platform.error, 'offline')
  assert.equal(platform.pilots.failed, undefined)
})

test('state and administrator permissions are isolated between Pinia instances', async t => {
  const { workspace, platform } = stores(t, { adminStats: async () => assert.fail('customer accessed admin API') })
  platform.draft.title = 'Only here'
  await platform.loadAdmin()
  assert.equal(platformApi.adminStats.mock.callCount(), 0)
  workspace.backendRole = 'admin'
  assert.equal(platform.isAdmin, true)
  setActivePinia(createPinia())
  const other = usePlatformStore()
  assert.equal(other.isAdmin, false)
  assert.equal(other.draft.title, '')
})

test('draft picks catalog IDs, keeps the diagnosed process and avoids duplicate skills', t => {
  const { workspace, platform } = stores(t)
  workspace.chatAnswers = ['first', 'unrelated answer']
  platform.diagResult = { current_process: 'Сверка вручную' }
  platform.availableSkills = [{ skill_id: 'p', name: 'Python' }, { skill_id: 'db', name: 'PostgreSQL' }]
  platform.syncDraftFromChat({
    title: 'Сверка', problem_description: 'Дубли', goal: 'Обработка за минуту',
    technology_approach: ['Python', 'python', 'Postgres'],
  })
  assert.equal(platform.draft.process, 'Сверка вручную')
  assert.equal(platform.draft.outcome, 'Обработка за минуту')
  assert.deepEqual(platform.requiredSkills, ['p', 'db'])
})

test('assignment sends the reviewed offer revision and surfaces a concurrent edit', async t => {
  const { workspace, platform } = stores(t, {
    assignExecutor: async () => { throw new ApiError('revision changed', 409) },
  })
  workspace.requests = [{ id: 'task', currency: 'RUB' }]
  t.mock.method(workspace, 'developerFor', () => ({ name: 'Developer' }))
  const proposal = { matchId: 'match', status: 'pending', offer: { amount: 100, deadline: '2026-01-02', revision: 3 } }
  await platform.selectProposal(proposal, 'task')
  assert.equal(platformApi.assignExecutor.mock.callCount(), 0)
  globalThis.confirm = () => true
  try {
    await platform.selectProposal({ ...proposal, status: 'accepted' }, 'task')
  } finally {
    delete globalThis.confirm
  }
  assert.deepEqual(platformApi.assignExecutor.mock.calls[0].arguments, ['task', 'match', 3])
  assert.equal(platform.error, 'revision changed')
})
