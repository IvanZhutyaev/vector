import { platformApi } from '../../services/api'
import type { PlatformContext } from './state'
import { errorMessage } from './errors'

export function createAdminActions({ workspace, state }: PlatformContext) {
  const {
    error, adminStats, adminUsers, adminTasks, adminPilots, adminAI, adminVerifications,
  } = state

  async function loadAdmin() {
    if (workspace.backendRole !== 'admin') return
    try {
      const [stats, users, tasks, pilots, aiUsage, verifications] = await Promise.all([
        platformApi.adminStats(),
        platformApi.adminUsers({ limit: 50 }),
        platformApi.adminTasks(50),
        platformApi.adminPilots(50),
        platformApi.adminAIUsage(30, 50),
        platformApi.adminVerifications(),
      ])
      adminStats.value = stats
      adminUsers.value = users
      adminTasks.value = tasks
      adminPilots.value = pilots
      adminAI.value = aiUsage
      adminVerifications.value = verifications
    } catch (err) {
      error.value = errorMessage(err, 'Нет доступа к панели администратора.')
    }
  }

  async function moderate(userId: string, action: 'block' | 'unblock' | 'verify' | 'reject') {
    error.value = ''
    try {
      await platformApi.moderateUser(userId, action)
      await loadAdmin()
      workspace.notify('Действие применено')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось выполнить действие.')
    }
  }

  async function moderateCompany(companyId: string, action: 'verify' | 'reject') {
    error.value = ''
    try {
      await platformApi.moderateCompanyVerification(companyId, action)
      await loadAdmin()
      workspace.notify('Решение по верификации применено')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось выполнить действие.')
    }
  }

  return {
    loadAdmin, moderate, moderateCompany,
  }
}
