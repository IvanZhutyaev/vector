import type { AuthTokens } from './types'
import {
  ApiError, DEFAULT_TIMEOUT_MS, RETRY_DELAY_MS, decodeEnvelope, isRetryable, json, request,
} from './transport'

const tokenStorageKey = 'vector-auth-tokens'

// Each explicit login or logout replaces the session. Token rotation keeps its identity.
type Session = { refresh?: Promise<AuthTokens> }
let active: Session = {}

function ensureActive(session: Session) {
  if (session !== active) throw new ApiError('Сеанс изменился.', 0, 'SESSION_CHANGED')
}

export function saveAuthTokens(tokens: AuthTokens) {
  sessionStorage.setItem(tokenStorageKey, json(tokens))
  active = {}
}

export function clearAuthTokens() {
  sessionStorage.removeItem(tokenStorageKey)
  active = {}
}

export function hasAuthTokens() {
  return readAuthTokens() !== null
}

function readAuthTokens(): AuthTokens | null {
  const raw = sessionStorage.getItem(tokenStorageKey)
  if (!raw) return null
  try {
    const value: unknown = JSON.parse(raw)
    if (
      typeof value === 'object' &&
      value !== null &&
      'access_token' in value &&
      'refresh_token' in value &&
      typeof value.access_token === 'string' &&
      typeof value.refresh_token === 'string'
    ) {
      return { access_token: value.access_token, refresh_token: value.refresh_token }
    }
  } catch {
    clearAuthTokens()
  }
  return null
}

async function rotate(session: Session, tokens: AuthTokens): Promise<AuthTokens> {
  try {
    const response = await request('/auth/refresh', {
      method: 'POST',
      body: json({ refresh_token: tokens.refresh_token }),
    })
    const refreshed = await decodeEnvelope<AuthTokens>(response)
    ensureActive(session)
    sessionStorage.setItem(tokenStorageKey, json(refreshed))
    return refreshed
  } catch (error) {
    ensureActive(session)
    if (error instanceof ApiError && [401, 403].includes(error.status)) clearAuthTokens()
    throw error
  } finally {
    delete session.refresh
  }
}

export async function authenticatedRequest(path: string, options: RequestInit, timeoutMs: number) {
  const tokens = readAuthTokens()
  const session = active
  const response = await request(path, options, tokens?.access_token, timeoutMs)
  ensureActive(session)
  if (response.status !== 401 || !tokens || path === '/auth/refresh') return response

  // A late 401 may refer to a token already rotated by another request.
  const current = readAuthTokens()
  if (!current) return response
  if (current.refresh_token === tokens.refresh_token && current.access_token === tokens.access_token) {
    session.refresh ??= rotate(session, tokens)
  }
  const fresh = await (session.refresh ?? current)
  ensureActive(session)
  const retry = await request(path, options, fresh.access_token, timeoutMs)
  ensureActive(session)
  return retry
}

export async function apiRequest<T = unknown>(
  path: string,
  options: RequestInit = {},
  timeoutMs = DEFAULT_TIMEOUT_MS,
): Promise<T> {
  const session = active
  const attempt = async (): Promise<T> => {
    ensureActive(session)
    const response = await authenticatedRequest(path, options, timeoutMs)
    const data = await decodeEnvelope<T>(response)
    ensureActive(session)
    return data
  }
  try {
    return await attempt()
  } catch (error) {
    if (!isRetryable(error, options.method?.toUpperCase()) || session !== active) throw error
    await new Promise(resolve => setTimeout(resolve, RETRY_DELAY_MS))
    return attempt()
  }
}

export async function logout() {
  const session = active
  if (session.refresh) await session.refresh.catch(() => null)
  if (session !== active) return
  const tokens = readAuthTokens()
  try {
    const response = await request('/auth/logout', {
      method: 'POST',
      body: json({ refresh_token: tokens?.refresh_token || '' }),
    }, tokens?.access_token)
    await decodeEnvelope(response)
  } finally {
    if (session === active) clearAuthTokens()
  }
}
