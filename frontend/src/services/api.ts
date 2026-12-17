import { accounts } from './api/accounts'
import { tasks } from './api/tasks'
import { admin } from './api/admin'
import { diagnostics } from './api/diagnostics'
import { logout } from './api/session'

export { apiRequest, clearAuthTokens, hasAuthTokens, saveAuthTokens } from './api/session'
export { ApiError, getBackendHealth, getDependencyHealth, provisionDemo } from './api/transport'
export type { DependencyHealth, HealthStatus } from './api/transport'
export type * from './api/types'
export type * from './api/accounts'
export type * from './api/tasks'
export type * from './api/admin'
export type * from './api/diagnostics'

export const platformApi = {
  ...accounts,
  ...tasks,
  ...diagnostics,
  ...admin,
  logout,
}
