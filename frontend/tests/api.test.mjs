import assert from 'node:assert/strict'
import { after, before, beforeEach, test } from 'node:test'
import { createServer } from 'vite'

let server, api
const storage = new Map()
const tokens = name => ({ access_token: name, refresh_token: name + '-refresh' })
const success = data => Response.json({ success: true, data })
const failure = status => Response.json({ success: false }, { status })
const stored = () => JSON.parse(storage.get('vector-auth-tokens'))

before(async () => {
  server = await createServer({
    configFile: false, envDir: false,
    server: { middlewareMode: true, hmr: false, watch: null, ws: false },
    optimizeDeps: { noDiscovery: true },
  })
  api = await server.ssrLoadModule('/src/services/api.ts')
  Object.defineProperty(globalThis, 'sessionStorage', {
    configurable: true,
    value: {
      getItem: key => storage.get(key) ?? null,
      setItem: (key, value) => storage.set(key, value),
      removeItem: key => storage.delete(key),
    },
  })
})
beforeEach(() => api.saveAuthTokens(tokens('first')))
after(() => server.close())

test('concurrent and late 401 responses share one token rotation', async t => {
  const late = Promise.withResolvers()
  let rotations = 0
  t.mock.method(globalThis, 'fetch', async (path, { headers, body }) => {
    if (path.endsWith('/auth/refresh')) {
      rotations++
      assert.deepEqual(JSON.parse(body), { refresh_token: 'first-refresh' })
      return success(tokens('second'))
    }
    const token = headers.get('Authorization')
    if (token === 'Bearer first') return path.endsWith('/slow') ? late.promise : failure(401)
    return success(token)
  })
  const slow = api.apiRequest('/slow')
  assert.deepEqual(await Promise.all([api.apiRequest('/a'), api.apiRequest('/b')]),
    ['Bearer second', 'Bearer second'])
  late.resolve(failure(401))
  assert.equal(await slow, 'Bearer second')
  assert.equal(rotations, 1)
})

for (const outcome of ['success', 'failure']) {
  test('old refresh ' + outcome + ' cannot overwrite a new login or replay its request', async t => {
    const started = Promise.withResolvers()
    const refresh = Promise.withResolvers()
    const calls = t.mock.method(globalThis, 'fetch', async path => {
      if (!path.endsWith('/auth/refresh')) return failure(401)
      started.resolve()
      return refresh.promise
    })
    const pending = api.apiRequest('/a', { method: 'POST' })
    await started.promise
    api.saveAuthTokens(tokens('other'))
    refresh.resolve(outcome === 'success' ? success(tokens('rotated')) : failure(401))
    await assert.rejects(pending, { code: 'SESSION_CHANGED' })
    assert.deepEqual(stored(), tokens('other'))
    assert.equal(calls.mock.callCount(), 2)
  })
}

test('invalid refresh credentials end the session', async t => {
  t.mock.method(globalThis, 'fetch', async () => failure(401))
  await assert.rejects(api.apiRequest('/a'), { status: 401 })
  assert.equal(api.hasAuthTokens(), false)
})

test('temporary failure during refresh keeps credentials and never retries a write', async t => {
  const calls = t.mock.method(globalThis, 'fetch', async path =>
    failure(path.endsWith('/auth/refresh') ? 503 : 401))
  await assert.rejects(api.apiRequest('/a', { method: 'POST' }), { status: 503 })
  assert.equal(calls.mock.callCount(), 2)
  assert.deepEqual(stored(), tokens('first'))
})

test('a delayed GET retry cannot switch accounts', async t => {
  const calls = t.mock.method(globalThis, 'fetch', async () => failure(503))
  const pending = api.apiRequest('/a')
  await new Promise(resolve => setImmediate(resolve))
  api.saveAuthTokens(tokens('other'))
  await assert.rejects(pending, { code: 'SESSION_CHANGED' })
  assert.equal(calls.mock.callCount(), 1)
})

test('finishing logout cannot erase a newer login', async t => {
  const response = Promise.withResolvers()
  t.mock.method(globalThis, 'fetch', () => response.promise)
  const pending = api.platformApi.logout()
  api.saveAuthTokens(tokens('other'))
  response.resolve(success(null))
  await pending
  assert.deepEqual(stored(), tokens('other'))
})

test('GET retries a gateway error once with the same credentials', async t => {
  const responses = [failure(502), success('ok')]
  const calls = t.mock.method(globalThis, 'fetch', async (_, { headers }) => {
    assert.equal(headers.get('Authorization'), 'Bearer first')
    return responses.shift()
  })
  assert.equal(await api.apiRequest('/a'), 'ok')
  assert.equal(calls.mock.callCount(), 2)
})

test('the client never replays a write on service failure', async t => {
  const calls = t.mock.method(globalThis, 'fetch', async () => failure(503))
  await assert.rejects(api.apiRequest('/a', { method: 'PATCH' }), { status: 503 })
  assert.equal(calls.mock.callCount(), 1)
})
