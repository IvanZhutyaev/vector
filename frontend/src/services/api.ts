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
