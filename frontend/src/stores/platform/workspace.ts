import {
  ApiError, platformApi, type ApiKPI, type ApiMatch, type ApiMatchDetails, type ApiTask,
} from '../../services/api'
import { type Developer, type Proposal, type Request } from '../workspace'
import { money } from '../../utils/labels'
import type { PlatformContext } from './state'
import { errorMessage } from './errors'

function statusFromBackend(status: string): Request['status'] {
  if (status === 'CANCELLED') return 'cancelled'
  if (status === 'DRAFT') return 'draft'
  if (['ASSIGNED', 'PILOT_ACTIVE', 'COMPLETED'].includes(status)) return 'selected'
  if (['MATCHING', 'IN_REVIEW'].includes(status)) return 'review'
  return 'open'
}

function parseDescription(description: string) {
  const extract = (label: string, nextLabel: string) => {
    const pattern = new RegExp(`${label}:\\s*([\\s\\S]*?)(?=\\n\\n${nextLabel}:|$)`, 'i')
    return description.match(pattern)?.[1]?.trim() || ''
  }
  const problem = extract('Проблема', 'Текущий процесс')
  if (!problem) return { problem: description, process: '', outcome: '' }
  return {
    problem,
    process: extract('Текущий процесс', 'Ожидаемый результат'),
    outcome: description.match(/Ожидаемый результат:\\s*([\\s\\S]*)$/i)?.[1]?.trim() || '',
  }
}

function matchDetails(match: ApiMatch): ApiMatchDetails {
  try {
    const raw = match.matching_details
    const details = typeof raw === 'string' ? JSON.parse(raw) : raw
    return details && typeof details === 'object' ? details : {}
  } catch {
    return {}
  }
}

export function createWorkspaceActions({ workspace, state }: PlatformContext) {
  const {
    error, proposalWarning, isLoading,
  } = state

  function mapTask(task: ApiTask, company: string): Request {
    const details = parseDescription(task.description || '')
    const budget = task.budget_min == null && task.budget_max == null
      ? 'Обсуждается'
      : task.budget_min == null
        ? `до ${money(task.budget_max, task.currency)}`
        : task.budget_max == null
          ? `от ${money(task.budget_min, task.currency)}`
          : task.budget_min === task.budget_max
            ? money(task.budget_min, task.currency)
            : `${money(task.budget_min, task.currency)} – ${money(task.budget_max, task.currency)}`
    const timeline = task.deadline
      ? new Date(task.deadline).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' })
      : 'Не указан'
    return {
      id: task.id,
      currency: task.currency, deadline: task.deadline, kpis: task.kpi_data as ApiKPI[],
      companyId: task.company_id,
      title: task.title,
      company,
      industry: task.industry || workspace.profile.industry || 'Другая отрасль',
      category: task.category || 'Другое',
      ...details,
      budget,
      timeline,
      state: task.status, status: statusFromBackend(task.status),
      posted: new Date(task.created_at).toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' }),
      tags: [...new Set([task.category, ...(task.required_skills || [])].filter(Boolean))],
    }
  }

  function mapMatch(match: ApiMatch, own = false): Proposal {
    const developerId = own ? 'self' : match.executor.profile_id || match.executor_id
    const details = matchDetails(match)
    const developer: Developer = {
      id: developerId,
      name: own ? workspace.profile.name : match.executor.headline || 'Исполнитель',
      title: match.executor.specialization || match.executor.headline || 'Специалист',
      location: '',
      experience: `${match.executor.experience_years || 0} лет опыта`,
      bio: (details.explanation || []).join(' '),
      skills: [],
      initials: (own ? workspace.profile.name : match.executor.headline || 'И').slice(0, 2).toUpperCase(),
      color: 'sage',
    }
    if (!own && !workspace.catalog.developers.some(item => item.id === developerId)) workspace.catalog.developers.push(developer)
    const status = match.status.toLowerCase()
    return {
      id: match.id,
      matchId: match.id,
      evidence: details,
      offer: match.offer,
      requestId: match.task_id,
      developerId,
      approach: ((match.executor.level === 'junior' ? 'Начинающий специалист' + (match.executor.mentor_name ? `, наставник: ${match.executor.mentor_name}` : '') + '. ' : '') + (details.explanation || []).join(' ')) || 'Подбор выполнен по требованиям задачи и данным профиля.',
      outcome: `Совпадение: ${Math.round(match.match_score)}%${details.task_fit != null ? ` · Task Fit ${Math.round(details.task_fit)}%` : ''}${details.reliability != null ? ` · Надёжность ${Math.round(details.reliability)}${details.reliability_status === 'insufficient_data' ? ' (нейтр.)' : ''}` : ''} · покрытие данных: ${Math.round(match.score_coverage)}%`,
      duration: match.executor.trust_score == null ? 'Доверие пока не рассчитано' : `Trust Score: ${match.executor.trust_score}`,
      price: match.executor.hourly_rate == null ? 'Ставка не указана' : `${money(match.executor.hourly_rate)} / час`,
      status: status === 'selected' ? 'selected' : status === 'accepted' ? 'accepted' : status === 'declined' || status === 'not_selected' ? 'declined' : 'pending',
    }
  }

  async function loadSpecialistsDirectory() {
    try {
      const executors = await platformApi.listExecutors()
      for (const profile of executors) {
        const existing = workspace.catalog.developers.find(item => item.id === profile.id)
        if (existing) {
          if (!existing.memberSince && profile.created_at) existing.memberSince = profile.created_at
          continue
        }
        const name = profile.headline || 'Исполнитель'
        workspace.catalog.developers.push({
          id: profile.id,
          name,
          title: profile.specialization || profile.headline || 'Специалист',
          location: '',
          experience: profile.experience_years ? `${profile.experience_years} лет опыта` : '',
          bio: profile.description || '',
          skills: (profile.skills || []).map(skill => skill.name),
          initials: name.slice(0, 2).toUpperCase(),
          color: 'sage',
          memberSince: profile.created_at,
        })
      }
    } catch {
      // Каталог специалистов — best-effort, страница не должна падать.
    }
  }

  async function loadWorkspace() {
    isLoading.value = true
    error.value = ''
    proposalWarning.value = ''
    function missingProposals() {
      proposalWarning.value = 'Не все предложения удалось загрузить. Число откликов и список действий могут быть неполными.'
      return []
    }
    try {
      await hydrateAccountProfile()
      // Задачи грузим отдельно: сбой /tasks не должен обнулять весь workspace
      // (каталог специалистов, приглашения и предложения живут независимо).
      let rawTasks: ApiTask[] = []
      try {
        rawTasks = (await platformApi.listTasks()).items
      } catch (err) {
        error.value = err instanceof ApiError
          ? err.message
          : errorMessage(err, 'Не удалось загрузить задачи.')
      }
      let taskList = workspace.profile.role === 'developer'
        ? rawTasks
        : rawTasks.filter(task => task.company_id === workspace.companyId)
      let invitations: Array<{ match: ApiMatch; task: { id: string; title: string; industry: string } }> = []
      if (workspace.profile.role === 'developer') {
        invitations = await platformApi.listMyMatches().catch(missingProposals)
        const knownIds = new Set(taskList.map(task => task.id))
        const invitedTasks = (await Promise.all(
          invitations.filter(item => !knownIds.has(item.task.id)).map(item =>
            platformApi.getTask(item.task.id).catch(() => null),
          ),
        )).filter((task): task is ApiTask => task !== null)
        taskList = [...taskList, ...invitedTasks]
      }

      const companyNames = new Map<string, string>()
      if (workspace.profile.role !== 'developer' && workspace.companyId) companyNames.set(workspace.companyId, workspace.profile.company)
      const missingCompanies = [...new Set(taskList.map(task => task.company_id))]
        .filter(companyId => !companyNames.has(companyId))
      const companies = await Promise.all(missingCompanies.map(companyId =>
        platformApi.getCompany(companyId).catch(() => null),
      ))
      for (const company of companies) {
        if (company) companyNames.set(String(company.id), String(company.name || 'Компания'))
      }

      workspace.requests = taskList.map(task => mapTask(task, companyNames.get(task.company_id) || 'Компания'))
      workspace.catalog.developers.splice(0)
      await loadSpecialistsDirectory()
      if (workspace.profile.role === 'developer') {
        workspace.proposals = invitations.map(item => mapMatch(item.match, true))
      } else {
        const matchableTasks = taskList.filter(task => ['MATCHING', 'IN_REVIEW', 'ASSIGNED', 'PILOT_ACTIVE', 'COMPLETED', 'CANCELLED'].includes(task.status))
        const matchesPerTask = await Promise.all(matchableTasks.map(task =>
          platformApi.getMatches(task.id).catch(missingProposals),
        ))
        workspace.proposals = matchesPerTask.flat().map(match => mapMatch(match))
      }
    } catch (err) {
      error.value = err instanceof ApiError
        ? err.message
        : errorMessage(err, 'Не удалось загрузить данные с сервера.')
    } finally {
      isLoading.value = false
    }
  }

  async function refreshMe() {
    try {
      const me = await platformApi.getMe()
      workspace.backendRole = me.role
    } catch {
      workspace.backendRole = ''
    }
  }

  // Догружает данные аккаунта с backend: при логине с другого устройства
  // или после очистки sessionStorage profile/companyId пустые — отсюда
  // «пустой» интерфейс. Заполняем только пустые поля, чтобы не затирать
  // несохранённые правки профиля.
  async function hydrateAccountProfile() {
    try {
      const me = await platformApi.getMe()
      workspace.backendRole = me.role
      workspace.profile.role = me.role === 'executor' ? 'developer' : 'customer'
      const fullName = [me.first_name, me.last_name].filter(Boolean).join(' ')
      if (fullName && !workspace.profile.name) workspace.profile.name = fullName
      if (me.email && !workspace.profile.email) workspace.profile.email = me.email
      if (me.role === 'customer') {
        // Подтягиваем компанию и business_context, если чего-то не хватает —
        // поля process/challenge/goal/businessType живут только там.
        const needsCompany = !workspace.companyId ||
          !workspace.profile.businessType || !workspace.profile.process ||
          !workspace.profile.challenge || !workspace.profile.goal
        if (needsCompany) {
          const company = await platformApi.getMyCompany().catch(() => null)
          const c = company as Record<string, any> | null
          if (c?.id) {
            workspace.companyId = String(c.id)
            if (!workspace.profile.company && c.name) workspace.profile.company = String(c.name)
            if (!workspace.profile.industry && c.industry) workspace.profile.industry = String(c.industry)
            if (!workspace.profile.description && c.description) workspace.profile.description = String(c.description)
            if (!workspace.profile.inn && c.inn) workspace.profile.inn = String(c.inn)
            const ctx = (c.business_context || {}) as Record<string, any>
            const joinList = (value: unknown) =>
              Array.isArray(value) ? value.filter(item => typeof item === 'string' && item).join('; ') : ''
            // Демо-сид хранит контекст в другом формате: pain_points/goals —
            // массивы строк, business_type может лежать в ctx.company.
            const businessType = ctx.business_type || ctx.company?.business_type || ''
            const process = ctx.process || ''
            const challenge = ctx.challenge || joinList(ctx.pain_points)
            const goal = ctx.goal || joinList(ctx.goals)
            if (!workspace.profile.businessType && businessType) workspace.profile.businessType = String(businessType)
            if (!workspace.profile.process && process) workspace.profile.process = String(process)
            if (!workspace.profile.challenge && challenge) workspace.profile.challenge = String(challenge)
            if (!workspace.profile.goal && goal) workspace.profile.goal = String(goal)
          }
        }
      }
      if (me.role === 'executor') {
        const needsProfile = !workspace.executorProfileId ||
          !workspace.profile.specialty || !workspace.profile.tools || !workspace.profile.experience
        if (needsProfile) {
          const profile = await platformApi.getMyExecutorProfile().catch(() => null)
          if (profile?.id) {
            if (!workspace.executorProfileId) workspace.executorProfileId = String(profile.id)
            if (!workspace.profile.specialty) workspace.profile.specialty = String(profile.specialization || profile.headline || '')
            if (!workspace.profile.expertise) workspace.profile.expertise = String(profile.description || '')
            if (!workspace.profile.experience && profile.experience_years) workspace.profile.experience = `${profile.experience_years} лет`
            if (!workspace.profile.tools && profile.skills?.length) {
              workspace.profile.tools = profile.skills.map(skill => skill.name).join(', ')
            }
          }
        }
      }
    } catch {
      // Профиль best-effort: страницы не должны падать из-за гидратации.
    }
  }

  return {
    loadSpecialistsDirectory, loadWorkspace, refreshMe,
  }
}
