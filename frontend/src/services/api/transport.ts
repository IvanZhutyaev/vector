export type HealthStatus = {
  status: string
  service: string
}

export type DependencyHealth = {
  status: string
  ai?: HealthStatus
  error?: string
}

type ApiEnvelope<T> = {
  success: boolean
  data: T
  error: null | { code?: string; message?: string }
}

export const DEFAULT_TIMEOUT_MS = 30_000
// AI-эндпоинты (диагностика, matching, explain) могут идти до ~90с на бэке.
export const LONG_TIMEOUT_MS = 120_000
export const RETRY_DELAY_MS = 800
const RETRYABLE_STATUSES = new Set([502, 503, 504])

// Пустой VITE_API_BASE_URL = same-origin запросы через vite-прокси /api.
// Это работает с любого устройства в LAN и не требует CORS.
// Для статического прод-развёртывания без прокси задайте абсолютный URL.
const apiBase = () => {
  const value = import.meta.env.VITE_API_BASE_URL
  return value === undefined || value === '' ? '' : value.replace(/\/+$/, '')
}

export class ApiError extends Error {
  readonly status: number
  readonly code?: string

  constructor(message: string, status: number, code?: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

export const json = (value: unknown) => JSON.stringify(value)

export async function decodeEnvelope<T>(response: Response): Promise<T> {
  const body: unknown = await response.json().catch(() => null)
  if (!response.ok) {
    const envelope = body as Partial<ApiEnvelope<unknown>> | null
    throw new ApiError(
      envelope?.error?.message || `API request failed: ${response.status}`,
      response.status,
      envelope?.error?.code,
    )
  }
  if (
    typeof body !== 'object' ||
    body === null ||
    !('success' in body) ||
    body.success !== true ||
    !('data' in body)
  ) {
    throw new ApiError('Backend returned an unexpected response', response.status)
  }
  return body.data as T
}

export async function request(path: string, options: RequestInit, token?: string, timeoutMs = DEFAULT_TIMEOUT_MS): Promise<Response> {
  const headers = new Headers(options.headers)
  if (options.body) headers.set('Content-Type', 'application/json')
  if (token) headers.set('Authorization', `Bearer ${token}`)
  try {
    return await fetch(`${apiBase()}/api/v1${path}`, {
      ...options,
      headers,
      signal: options.signal ? AbortSignal.any([options.signal, AbortSignal.timeout(timeoutMs)]) : AbortSignal.timeout(timeoutMs),
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'TimeoutError') {
      throw new ApiError('Сервер не ответил вовремя. Попробуйте ещё раз.', 0, 'TIMEOUT')
    }
    if (error instanceof TypeError) {
      throw new ApiError('Не удалось связаться с сервером. Проверьте, что backend запущен.', 0, 'NETWORK')
    }
    throw error
  }
}

export function isRetryable(error: unknown, method?: string): boolean {
  if (method && method !== 'GET') return false
  if (!(error instanceof ApiError)) return false
  return error.code === 'NETWORK' || error.code === 'TIMEOUT' || RETRYABLE_STATUSES.has(error.status)
}

async function getJson<T>(path: string): Promise<T> {
  const response = await fetch(`${apiBase()}${path}`)
  const body = (await response.json()) as T
  if (!response.ok) throw new Error(`request failed: ${response.status}`)
  return body
}

export function getBackendHealth() {
  return getJson<HealthStatus>('/health')
}

export function getDependencyHealth() {
  return getJson<DependencyHealth>('/health/dependencies')
}

// Keep provisioning independent of the current tab's credentials until it succeeds.
export async function provisionDemo<T>(path: string, token: string, data: unknown): Promise<T> {
  const response = await request(path, { method: 'POST', body: json(data) }, token, LONG_TIMEOUT_MS)
  return decodeEnvelope<T>(response)
}
