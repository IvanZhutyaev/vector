export type HealthStatus = {
  status: string
  service: string
}

export type DependencyHealth = {
  status: string
  ai?: HealthStatus
  error?: string
}

const apiBase = () => import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

// Frontend API boundary. Responses are intentionally unknown until backend contracts are finalized.
// The UI currently uses clearly marked demonstration data; wire these methods into views when ready.
export type ApiPayload = Record<string, unknown>

export async function apiRequest<T = unknown>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers)
  if (options.body) headers.set('Content-Type', 'application/json')
  const response = await fetch(`${apiBase()}/api/v1${path}`, {
    ...options,
    headers,
  })
  const body = await response.json().catch(() => null)
  if (!response.ok) throw new Error(`API request failed: ${response.status}`)
  return body as T
}

export const platformApi = {
  register: (data: ApiPayload) => apiRequest('/auth/register', { method: 'POST', body: JSON.stringify(data) }),
  login: (data: ApiPayload) => apiRequest('/auth/login', { method: 'POST', body: JSON.stringify(data) }),
  createCompany: (data: ApiPayload) => apiRequest('/companies', { method: 'POST', body: JSON.stringify(data) }),
  createExecutorProfile: (data: ApiPayload) => apiRequest('/executors/profile', { method: 'POST', body: JSON.stringify(data) }),
  createDiagnostic: () => apiRequest('/diagnostics', { method: 'POST' }),
  sendDiagnosticMessage: (id: string, text: string) => apiRequest(`/diagnostics/${id}/messages`, { method: 'POST', body: JSON.stringify({ message: text }) }),
  diagnosticResult: (id: string) => apiRequest(`/diagnostics/${id}/result`),
  listTasks: () => apiRequest('/tasks'),
  updateTask: (id: string, data: ApiPayload) => apiRequest(`/tasks/${id}`, { method: 'PATCH', body: JSON.stringify(data) }),
  publishTask: (id: string) => apiRequest(`/tasks/${id}/publish`, { method: 'POST' }),
  getMatches: (taskId: string) => apiRequest(`/tasks/${taskId}/matches`),
  createPilot: (data: ApiPayload) => apiRequest('/pilots', { method: 'POST', body: JSON.stringify(data) }),
  getPilot: (id: string) => apiRequest(`/pilots/${id}`),
  getKpis: (pilotId: string) => apiRequest(`/pilots/${pilotId}/kpis`),
  getTrustScore: (executorId: string) => apiRequest(`/executors/${executorId}/trust-score`),
}

async function getJson<T>(path: string): Promise<T> {
  const response = await fetch(`${apiBase()}${path}`)
  const body = (await response.json()) as T
  if (!response.ok) {
    throw new Error(`request failed: ${response.status}`)
  }
  return body
}

export function getBackendHealth() {
  return getJson<HealthStatus>('/health')
}

export function getDependencyHealth() {
  return getJson<DependencyHealth>('/health/dependencies')
}
