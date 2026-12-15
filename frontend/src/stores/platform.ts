import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'
import { router } from '../router'
import { inferRequest } from '../services/diagnostic'
import {
  ApiError,
  platformApi,
  type ApiAdminPilot,
  type ApiAdminStats,
  type ApiAdminTask,
  type ApiAdminUser,
  type ApiAdminVerificationQueue,
  type ApiDiagnostic,
  type ApiExecutorProfile,
  type ApiKPI,
  type ApiMatch,
  type ApiMatchDetails,
  type ApiMatchMessage,
  type ApiMentorPilot,
  type ApiMySkill,
  type ApiNDAAgreement,
  type ApiPaged,
  type ApiPilot,
  type ApiPilotEvent,
  type ApiPortfolioProject,
  type ApiReviewList,
  type ApiSkill,
  type ApiTask,
  type ApiTrustScore,
} from '../services/api'
import { money } from '../utils/labels'
import { useWorkspaceStore, type ChatSession, type Developer, type Proposal, type Request } from './workspace'

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback
}

// Автоподбор навыков из текста ТЗ: заказчик не выбирает технологии вручную —
// их выводит ИИ в task_draft.technology_approach, а здесь маппим на каталог.
function inferSkillIds(text: string, skills: ApiSkill[]): string[] {
  const t = text.toLocaleLowerCase('ru')
  const found = new Set<string>()
  const escapeRe = (value: string) => value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  for (const skill of skills) {
    const name = skill.name.toLocaleLowerCase('ru')
    const re = new RegExp(`(^|[^a-zа-яё0-9])${escapeRe(name)}([^a-zа-яё0-9]|$)`, 'i')
    if (re.test(t)) found.add(skill.skill_id)
  }
  const byName = (names: string[]) => {
    for (const name of names) {
      const skill = skills.find(item => item.name.toLocaleLowerCase('ru') === name)
      if (skill) found.add(skill.skill_id)
    }
  }
  if (/\b(llm|gpt|нейросет|языков\w*\s+модел|ии[-\s]?(ассистент|помощник|бот|агент)|чат[-\s]?бот)\b/i.test(t)) byName(['llm'])
  if (/python|питон/i.test(t)) byName(['python'])
  if (/postgres|postgresql/i.test(t)) byName(['postgresql'])
  if (/fastapi/i.test(t)) byName(['fastapi'])
  if (/rest|api[-\s]?integration|интеграц/i.test(t)) byName(['rest api', 'api integration'])
  if (/vue|фронтенд|frontend/i.test(t)) byName(['vue.js'])
  if (/\bgo(lang)?\b/i.test(t)) byName(['go'])
  return [...found]
}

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

type AdminAIUsage = {
  stats: {
    total_calls: number
    total_tokens: number
    total_latency_ms: number
    total_cost_rub?: number
    by_provider: Array<{ provider: string; model?: string; calls: number; tokens: number }>
    by_service?: Array<{ service_type: string; calls: number; tokens: number; cost_rub: number }>
    daily: Array<{ day: string; calls: number; tokens: number }>
  }
  economics?: {
    currency?: string
    diagnostics_completed?: number
    tasks_published?: number
    ai_users?: number
    cost_per_diagnostic?: number
    cost_per_task?: number
    cost_per_user?: number
  }
  logs: Array<{ id: string; service_type?: string; provider?: string; model?: string; calls: number; total_tokens: number; latency_ms: number; estimated_cost?: number; created_at: string }>
}

export const usePlatformStore = defineStore('platform', () => {
  const workspace = useWorkspaceStore()

  const error = ref('')
  const proposalWarning = ref('')
  const isLoading = ref(false)
  const availableSkills = ref<ApiSkill[]>([])
  const requiredSkills = ref<string[]>([])
  const pilots = reactive<Record<string, ApiPilot | null>>({})
  const pilotAmount = reactive<Record<string, string>>({})
  const pilotNote = reactive<Record<string, string>>({})
  const pilotNda = reactive<Record<string, boolean>>({})
  const pilotNdaRequired = reactive<Record<string, boolean>>({})
  const pilotException = reactive<Record<string, string>>({})
  const pilotEvents = reactive<Record<string, ApiPilotEvent[]>>({})
  const pilotAgreements = reactive<Record<string, ApiNDAAgreement | null>>({})
  const pilotNdaDoc = reactive<Record<string, string>>({})
  const reviewRating = reactive<Record<string, number>>({})
  const reviewText = reactive<Record<string, string>>({})
  const reviewDone = reactive<Record<string, boolean>>({})
  const executorReviews = ref<ApiReviewList | null>(null)
  const kpiNotes = reactive<Record<string, Record<string, string>>>({})
  const kpiInputs = reactive<Record<string, Record<string, string>>>({})
  const kpiRows = ref<Array<{ name: string; unit: string; baseline: string | number; target: string | number; direction: string; method: string; description: string }>>([])
  const mySkills = ref<ApiMySkill[]>([])
  const mySkillSelection = reactive<Record<string, boolean>>({})
  const myProjects = ref<ApiPortfolioProject[]>([])
  const mentorPilots = ref<ApiMentorPilot[]>([])
  const projectForm = reactive({ title: '', description: '', technologies: '', industry: '' })
  const legalFormSel = ref('')
  const verificationInn = ref('')
  const verificationPortfolio = ref('')
  const diagnosticsList = ref<ApiDiagnostic[]>([])
  const diagnosticDetail = ref<{ diagnostic: ApiDiagnostic; messages: Array<{ id: string; sender_type: string; content: string; created_at: string }> } | null>(null)
  const adminStats = ref<ApiAdminStats | null>(null)
  const companyVerification = ref<{ inn: string; verification_status: string; verification_note: string } | null>(null)
  const adminUsers = ref<ApiPaged<ApiAdminUser> | null>(null)
  const adminTasks = ref<ApiPaged<ApiAdminTask> | null>(null)
  const adminPilots = ref<ApiPaged<ApiAdminPilot> | null>(null)
  const adminTab = ref<'users' | 'tasks' | 'pilots' | 'ai' | 'verification'>('users')
  const adminAI = ref<AdminAIUsage | null>(null)
  const adminVerifications = ref<ApiAdminVerificationQueue | null>(null)
  const executorDetail = ref<ApiExecutorProfile | null>(null)
  const mentorOptions = ref<ApiExecutorProfile[]>([])
  const matchExplanations = ref<Record<string, { text: string; demo: boolean }>>({})
  const explainingMatch = ref('')
  const customerReliability = ref<ApiTrustScore | null>(null)
  const diagResult = ref<Record<string, any> | null>(null)
  const diagSource = ref('')
  const draft = reactive({ title: '', category: 'Клиентский сервис', problem: '', process: '', outcome: '', budget: '', timeline: '', isMicrotask: false })
  const chatBusy = ref(false)
  const pendingAnswer = ref('')
  const chatPreview = ref('')
  const preparingReport = ref(false)
  const publishing = ref(false)
  const chatTiming = ref<{ model?: string; latency_ms?: number; demo?: boolean }>()
  const chatMissing = ref<string[]>([])
  const chatLimit = 15
  const matchChatMatchId = ref('')
  const matchMessages = ref<ApiMatchMessage[]>([])
  const matchChatLoading = ref(false)
  const matchChatSending = ref(false)

  const isDeveloper = computed(() => workspace.profile.role === 'developer')
  const isAdmin = computed(() => workspace.backendRole === 'admin')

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

  function syncDraftFromChat(taskDraft?: {
    title: string
    problem_description: string
    goal: string
    expected_result?: string
    estimated_timeline?: string
    estimated_budget?: string
    technology_approach?: string[]
    kpis?: Array<Record<string, unknown>>
  }) {
    const answers = workspace.chatAnswers
    if (taskDraft) {
      draft.title = taskDraft.title
      draft.problem = taskDraft.problem_description
      // Позиционные answers[] ломаются с реальным ИИ (порядок вопросов плавает) —
      // берём текст процесса из результата диагностики, срок и бюджет из расчёта.
      draft.process = (diagResult.value?.current_process as string | undefined) || answers[1] || ''
      draft.outcome = taskDraft.expected_result || taskDraft.goal
      draft.timeline = taskDraft.estimated_timeline || ''
      draft.budget = taskDraft.estimated_budget || ''
      const suggestion = inferRequest(`${taskDraft.title} ${taskDraft.problem_description}`)
      draft.category = suggestion.category
      workspace.diagnosticKpis = taskDraft.kpis || workspace.diagnosticKpis
      seedKpisFromResult()
      const techText = [
        taskDraft.title,
        taskDraft.problem_description,
        taskDraft.goal,
        taskDraft.expected_result,
        ...(taskDraft.technology_approach || []),
      ].filter(Boolean).join(' ')
      const recommended = inferSkillIds(techText, availableSkills.value)
      requiredSkills.value = recommended
      return
    }
    if (answers[0]) {
      draft.problem = answers[0]
      const suggestion = inferRequest(answers[0])
      if (!draft.title) draft.title = suggestion.title
      draft.category = suggestion.category
    }
    if (answers[1]) draft.process = answers[1]
    if (answers[2]) draft.outcome = answers[2]
    if (answers[3]) draft.timeline = answers[3]
    if (answers[4]) draft.budget = answers[4]
  }

  function seedKpisFromResult() {
    if (workspace.diagnosticKpis.length) return
    const kpis = (diagResult.value?.task_draft?.kpis || diagResult.value?.preliminary_kpis || []) as ApiKPI[]
    if (kpis.length) workspace.diagnosticKpis = kpis
  }

  function syncKpiRows() {
    kpiRows.value = (workspace.diagnosticKpis as ApiKPI[]).map(kpi => ({
      name: kpi.name || '',
      unit: kpi.unit || '',
      baseline: kpi.baseline != null ? String(kpi.baseline) : '',
      target: kpi.target != null ? String(kpi.target) : '',
      direction: kpi.direction === 'decrease' ? 'decrease' : 'increase',
      method: kpi.measurement_method || '', description: kpi.description || '',
    }))
  }

  function addKpiRow() {
    kpiRows.value.push({ name: '', unit: '', baseline: '', target: '', direction: 'increase', method: '', description: '' })
  }

  function parseKpiRows(): ApiKPI[] {
    const numberOrNull = (value: string | number) => {
      const text = String(value).trim().replace(',', '.')
      if (!text) return null
      const n = Number(text)
      if (!Number.isFinite(n)) throw new Error('Проверьте числовые значения KPI.')
      return n
    }
    const names = new Set<string>()
    const length = (text: string) => new TextEncoder().encode(text).length
    if (!kpiRows.value.length || kpiRows.value.length > 50) throw new Error('Добавьте от 1 до 50 показателей пилота.')
    return kpiRows.value.map((row, i) => {
      const name = row.name.trim()
      const unit = row.unit.trim()
      const baseline = numberOrNull(row.baseline)
      const target = numberOrNull(row.target)
      const method = row.method.trim()
      if (!name || !unit || target === null) throw new Error(`KPI №${i + 1}. Укажите название, единицу измерения и цель.`)
      if (length(name) > 200 || length(method) > 500) throw new Error(`KPI №${i + 1}. Сократите название или описание замера.`)
      if (names.has(name.toLowerCase())) throw new Error('Названия KPI должны отличаться.')
      names.add(name.toLowerCase())
      if (baseline !== null && (row.direction === 'decrease' ? target >= baseline : target <= baseline)) {
        throw new Error(`KPI «${name}». Цель должна быть ${row.direction === 'decrease' ? 'ниже' : 'выше'} исходного значения.`)
      }
      return { name, unit, baseline, target, direction: row.direction, measurement_method: method, description: row.description }
    })
  }

  async function finishDiagnostic() {
    preparingReport.value = true
    if (!workspace.diagnosticId) return
    if (!availableSkills.value.length) availableSkills.value = await platformApi.listSkills()
    if (!workspace.diagnosticCompleted) {
      const completed = await platformApi.completeDiagnostic(workspace.diagnosticId)
      chatTiming.value = undefined
      chatMissing.value = []
      workspace.diagnosticCompleted = true
      diagResult.value = completed.result_data || null
      diagSource.value = completed.ai_source || ''
      syncDraftFromChat(completed.task_draft)
      seedKpisFromResult()
      syncKpiRows()
    }
  }

  // companyId/diagnosticId живут в sessionStorage и могут принадлежать
  // другому аккаунту — поэтому companyId всегда обновляем с backend,
  // а чужой diagnosticId сбрасываем и создаём диагностику заново.
  async function ensureDiagnostic(): Promise<boolean> {
    if (workspace.diagnosticId) return true
    const mine = await platformApi.getMyCompany().catch(() => null)
    if (mine?.id) workspace.companyId = String((mine as Record<string, unknown>).id)
    if (!workspace.companyId) {
      error.value = 'Не удалось определить компанию аккаунта. Заполните профиль компании и попробуйте снова.'
      return false
    }
    if (!workspace.chatAnswers.length) workspace.chatStartedAt = new Date().toISOString()
    const diagnostic = await platformApi.createDiagnostic({
      company_id: workspace.companyId,
      context: {
        industry: workspace.profile.industry,
        description: workspace.profile.description,
        process: workspace.profile.process,
        challenge: workspace.profile.challenge,
        goal: workspace.profile.goal,
      },
    })
    workspace.diagnosticId = diagnostic.id
    return true
  }

  async function sendChat(answer: string) {
    if (!answer || chatBusy.value || workspace.diagnosticCompleted || workspace.chatAnswers.length >= chatLimit) return
    pendingAnswer.value = answer
    const preview = (value: string) => { chatPreview.value = value }
    chatBusy.value = true
    error.value = ''
    try {
      if (!(await ensureDiagnostic())) return
      let response
      try {
        response = await platformApi.sendDiagnosticMessage(workspace.diagnosticId, answer, preview)
      } catch (err) {
        if (!(err instanceof ApiError && err.status === 403)) throw err
        // diagnosticId из sessionStorage принадлежит другому пользователю.
        workspace.diagnosticId = ''
        workspace.diagnosticCompleted = false
        if (!(await ensureDiagnostic())) return
        response = await platformApi.sendDiagnosticMessage(workspace.diagnosticId, answer, preview)
      }
      pendingAnswer.value = ''
      chatPreview.value = ''
      workspace.chatAnswers.push(answer)
      workspace.chatAnswerTimes.push(new Date().toISOString())
      workspace.chatAssistantMessages.push(response.content)
      chatTiming.value = response.metadata
      chatMissing.value = Array.isArray(response.metadata?.missing) ? response.metadata.missing : []
      syncDraftFromChat()
      if (response.metadata?.ready === true || workspace.chatAnswers.length >= chatLimit) await finishDiagnostic()
    } catch (err) {
      error.value = err instanceof ApiError
        ? err.message
        : errorMessage(err, 'Не удалось отправить сообщение в диагностику.')
    } finally {
      chatBusy.value = false
      preparingReport.value = false
      pendingAnswer.value = ''
      chatPreview.value = ''
    }
  }

  async function restoreDiagnosticDraft() {
    if (!workspace.diagnosticCompleted || !workspace.diagnosticId) return
    try {
      const result = await platformApi.diagnosticResult(workspace.diagnosticId)
      diagResult.value = result.result as Record<string, any>
      diagSource.value = result.ai_source || ''
      availableSkills.value = await platformApi.listSkills()
      syncDraftFromChat(result.task_draft)
      seedKpisFromResult()
      syncKpiRows()
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось восстановить черновик диагностики.')
    }
  }

  async function retryFinishDiagnostic() {
    if (chatBusy.value || !workspace.chatAnswers.length) return
    chatBusy.value = true
    error.value = ''
    try {
      await finishDiagnostic()
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось завершить диагностику.')
    } finally {
      chatBusy.value = false
      preparingReport.value = false
      pendingAnswer.value = ''
      chatPreview.value = ''
    }
  }

  function parseBudget(value: string) {
    // Отбрасываем числа со сроками ("2-3 месяца"), чтобы они не попали в бюджет.
    const withoutTerms = value.replace(/\d+(?:[.,]\d+)?(?:\s*[-–—]\s*\d+(?:[.,]\d+)?)?\s*(?:месяц\w*|недел\w*|дн\w*|год\w*|час\w*)/gi, ' ')
      // Склеиваем разряды: "600 000" — это одно число, а не два.
      .replace(/(\d)\s+(?=\d)/g, '$1')
    const numbers = [...withoutTerms.matchAll(/\d+(?:[.,]\d+)?/g)]
    const UNIT_RE = /млрд\.?|млн\.?|тыс\.?|\bк\b|\bk\b/i
    const multiplierOf = (unit: string) =>
      unit.toLowerCase().startsWith('млрд') ? 1_000_000_000
        : unit.toLowerCase().startsWith('млн') ? 1_000_000
          : unit.toLowerCase().startsWith('тыс') || unit.toLowerCase() === 'к' || unit.toLowerCase() === 'k' ? 1_000
            : 1
    // Единица берётся из текста сразу после числа ("500 тыс."), а для чисел
    // без своей единицы — из ближайшей единицы правее ("300–500 тыс." → обе в тыс.).
    // Это чинит смешанные диапазоны вида "от 300 тыс. до 1 млн", где старый
    // код брал один множитель на всю строку и ломал budget_min > budget_max.
    const parsed = numbers.map((match, index) => {
      const value = Number(match[0].replace(',', '.'))
      if (!Number.isFinite(value)) return null
      const gapEnd = index + 1 < numbers.length ? numbers[index + 1]!.index! : withoutTerms.length
      const gap = withoutTerms.slice(match.index! + match[0].length, gapEnd)
      let unit = gap.match(UNIT_RE)?.[0] || ''
      if (!unit) {
        const rest = withoutTerms.slice(match.index! + match[0].length)
        unit = rest.match(UNIT_RE)?.[0] || ''
      }
      return { value: value * multiplierOf(unit), scaled: multiplierOf(unit) > 1 }
    }).filter((item): item is { value: number; scaled: boolean } => item !== null && item.value > 0)
    // Если в строке есть числа с единицами, «голые» мелкие числа — это
    // обычно не деньги ("500 тыс. ₽, 2 этапа"), отбрасываем их.
    const hasScaled = parsed.some(item => item.scaled)
    const values = parsed
      .filter(item => !hasScaled || item.scaled || item.value >= 1000)
      .map(item => item.value)
    return {
      budget_min: values.length ? Math.min(...values) : undefined,
      budget_max: values.length > 1 ? Math.max(...values) : values.length ? values[0]! : undefined,
    }
  }

  async function publish() {
    // Раньше при пустом companyId/diagnosticCompleted функция молча
    // возвращалась — кнопка «Опубликовать» выглядела сломанной.
    if (publishing.value) return
    if (!workspace.diagnosticCompleted) {
      error.value = 'Сначала завершите ИИ-диагностику — без неё задача не публикуется.'
      return
    }
    publishing.value = true
    error.value = ''
    try {
      workspace.diagnosticKpis = parseKpiRows()
      if (!requiredSkills.value.length) throw new Error('Выберите хотя бы один навык для подбора исполнителей.')
      const mine = await platformApi.getMyCompany()
      if (!mine?.id) throw new Error('Заполните профиль компании перед публикацией.')
      workspace.companyId = String(mine.id)
      const original = diagResult.value?.task_draft
      if (workspace.diagnosticId) {
        await platformApi.updateTaskDraft(workspace.diagnosticId, {
          title: draft.title,
          problem_description: draft.problem,
          goal: draft.outcome,
          expected_result: draft.outcome,
          functional_requirements: original?.functional_requirements || [],
          technology_approach: availableSkills.value.filter(skill => requiredSkills.value.includes(skill.skill_id)).map(skill => skill.name),
          acceptance_criteria: original?.acceptance_criteria || [],
          kpis: workspace.diagnosticKpis,
          limitations: original?.limitations || [],
          estimated_timeline: draft.timeline,
          estimated_budget: draft.budget,
          estimate_rationale: diagResult.value?.task_draft?.estimate_rationale || '',
          required_resources: original?.required_resources || [],
        })
      }
      const budget = parseBudget(draft.budget)
      // Срок может быть в месяцах/днях/годах — раньше любое число считалось неделями.
      const timelineNums = draft.timeline.match(/\d+(?:[.,]\d+)?/g)?.map(item => Number(item.replace(',', '.'))) || []
      const timelineValue = timelineNums.length ? Math.max(...timelineNums) : 0
      let weeks = timelineValue
      if (/месяц/i.test(draft.timeline)) weeks = timelineValue * 4.3
      else if (/год/i.test(draft.timeline)) weeks = timelineValue * 52
      else if (/дн/i.test(draft.timeline)) weeks = timelineValue / 7
      const task = await platformApi.createTask({
        company_id: workspace.companyId,
        title: draft.title,
        description: `Проблема: ${draft.problem}\n\nТекущий процесс: ${draft.process}\n\nОжидаемый результат: ${draft.outcome}`,
        category: draft.category,
        is_microtask: draft.isMicrotask,
        industry: workspace.profile.industry,
        required_skills: requiredSkills.value.map(skillId => availableSkills.value.find(skill => skill.skill_id === skillId)?.name).filter(Boolean),
        technologies: requiredSkills.value.map(skillId => availableSkills.value.find(skill => skill.skill_id === skillId)?.name).filter(Boolean),
        budget_min: budget.budget_min,
        budget_max: budget.budget_max,
        currency: 'RUB',
        deadline: weeks > 0 ? new Date(Date.now() + weeks * 7 * 24 * 60 * 60 * 1000).toISOString() : undefined,
        complexity: diagResult.value?.complexity || 'medium',
        kpi_data: workspace.diagnosticKpis,
      })
      const published = await platformApi.publishTask(task.id)
      try {
        await platformApi.matchTask(published.id)
      } catch (matchError) {
        // Задача уже опубликована — не блокируем переход на её страницу,
        // иначе повторная публикация создаст дубликат задачи.
        workspace.notify(`Задача опубликована, но автоподбор исполнителей не завершился: ${matchError instanceof Error ? matchError.message : 'ошибка сервера'}. Исполнители смогут откликнуться сами.`)
      }
      const history: ChatSession = {
        id: workspace.diagnosticId,
        requestId: published.id,
        title: draft.title,
        startedAt: workspace.chatStartedAt,
        answers: [...workspace.chatAnswers],
        answerTimes: [...workspace.chatAnswerTimes],
        assistantMessages: [...workspace.chatAssistantMessages],
      }
      workspace.chatHistory.unshift(history)
      workspace.chatAnswers = []
      workspace.chatAnswerTimes = []
      workspace.chatAssistantMessages = []
      workspace.chatStartedAt = new Date().toISOString()
      workspace.diagnosticId = ''
      workspace.diagnosticCompleted = false
      workspace.diagnosticKpis = []
      draft.isMicrotask = false
      diagResult.value = null
      diagSource.value = ''
      requiredSkills.value = []
      chatTiming.value = undefined
      chatMissing.value = []
      await loadWorkspace()
      router.push(`/request/${published.id}`)
    } catch (err) {
      error.value = err instanceof ApiError
        ? err.message
        : errorMessage(err, 'Не удалось опубликовать задачу.')
    } finally {
      publishing.value = false
    }
  }

  function currentRequestOf(requestId: string) {
    return workspace.requests.find(r => r.id === requestId)
  }

  async function selectProposal(proposal: Proposal, requestId: string) {
    const request = currentRequestOf(requestId)
    if (!request || proposal.status !== 'accepted') return
    const terms = proposal.offer ? money(proposal.offer.amount,request.currency) + ' до ' + new Date(proposal.offer.deadline).toLocaleString('ru-RU') : 'без фиксированного предложения'
    if (!confirm('Выбрать исполнителя ' + workspace.developerFor(proposal.developerId).name + ' (' + terms + ')? Остальные отклики будут закрыты.')) return
    error.value = ''
    try {
      await platformApi.assignExecutor(request.id, proposal.matchId, proposal.offer?.revision ?? 0)
      await loadWorkspace()
      await loadPilot(request.id)
      workspace.notify('Исполнитель выбран. Теперь можно запустить пилот в карточке запроса.')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось назначить исполнителя.')
    }
  }

  async function applyToTask(taskId: string) {
    error.value = ''
    try {
      await platformApi.applyToTask(taskId)
      await loadWorkspace()
      workspace.notify('Отклик отправлен заказчику')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось отправить отклик.')
    }
  }

  async function respondToInvitation(requestId: string, decision: 'accept' | 'decline') {
    const proposal = workspace.proposals.find(item => item.requestId === requestId && item.developerId === 'self')
    if (!proposal) return
    error.value = ''
    try {
      await platformApi.respondToMatch(proposal.matchId, decision)
      await loadWorkspace()
      workspace.notify(decision === 'accept' ? 'Приглашение принято' : 'Приглашение отклонено')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось ответить на приглашение.')
    }
  }

  let chatSequence = 0
  async function openMatchChat(matchId: string) {
    if (matchId !== matchChatMatchId.value) matchMessages.value = []
    matchChatMatchId.value = matchId
    await refreshMatchChat()
  }

  async function refreshMatchChat() {
    const id = matchChatMatchId.value
    if (!id) return
    const sequence = ++chatSequence
    matchChatLoading.value = true
    try {
      const messages = await platformApi.listMatchMessages(id)
      if (sequence === chatSequence) matchMessages.value = messages
    } catch (err) {
      if (sequence === chatSequence) error.value = errorMessage(err, 'Не удалось загрузить переписку.')
    } finally {
      if (sequence === chatSequence) matchChatLoading.value = false
    }
  }

  async function sendMatchChat(content: string) {
    const id = matchChatMatchId.value
    const text = content.trim()
    if (!id || !text || matchChatSending.value) return false
    matchChatSending.value = true
    error.value = ''
    try {
      const message = await platformApi.sendMatchMessage(id, text)
      if (id === matchChatMatchId.value) {
        ++chatSequence
        matchChatLoading.value = false
        if (!matchMessages.value.some(m => m.id === message.id)) matchMessages.value.push(message)
      }
      return true
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось отправить сообщение.')
      return false
    } finally {
      matchChatSending.value = false
    }
  }

  async function closeMatchChat() {
    ++chatSequence
    matchChatMatchId.value = ''
    matchChatLoading.value = false
    matchMessages.value = []
  }

  async function loadPilot(taskId: string) {
    try {
      const pilot = await platformApi.getTaskPilot(taskId)
      if (pilot && pilots[taskId]?.submitted_at !== pilot.submitted_at) pilotNote[pilot.id] = ''
      pilots[taskId] = pilot
      if (pilot && !kpiInputs[pilot.id]) {
        kpiInputs[pilot.id] = Object.create(null)
        kpiNotes[pilot.id] = Object.create(null)
      }
      if (pilot && pilotException[pilot.id] === undefined) pilotException[pilot.id] = 'NONE'
      if (pilot) await loadPilotExtras(pilot.id)
    } catch (err) {
      if (!(err instanceof ApiError && err.status === 404)) {
        error.value = errorMessage(err, 'Не удалось загрузить пилот.')
        return
      }
      pilots[taskId] = null
    }
  }

  async function loadPilotExtras(pilotId: string) {
    try {
      const [events, agreement] = await Promise.all([
        platformApi.getPilotEvents(pilotId),
        platformApi.getPilotNDA(pilotId),
      ])
      pilotEvents[pilotId] = events
      pilotAgreements[pilotId] = agreement
    } catch {
      error.value = 'Не удалось загрузить историю и NDA. Обновите карточку пилота.'
      pilotEvents[pilotId] = []
      pilotAgreements[pilotId] = null
    }
  }

  function myNdaAccepted(pilot: ApiPilot) {
    const agreement = pilotAgreements[pilot.id]
    if (!agreement) return false
    const isCustomer = workspace.profile.role !== 'developer'
    return isCustomer
      ? Boolean(agreement.accepted_by_customer_at)
      : Boolean(agreement.accepted_by_executor_at)
  }

  async function acceptNda(pilot: ApiPilot) {
    error.value = ''
    try {
      await platformApi.acceptPilotNDA(pilot.id, pilotNdaDoc[pilot.id] || undefined)
      await loadPilotExtras(pilot.id)
      await loadPilot(pilot.task_id)
      workspace.notify('NDA подтверждено')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось подтвердить NDA.')
    }
  }

  async function loadExecutor(profileId: string) {
    try {
      const [profile, reviews] = await Promise.all([
        platformApi.getExecutorProfile(profileId),
        platformApi.listExecutorReviews(profileId),
      ])
      executorDetail.value = profile
      executorReviews.value = reviews
    } catch {
      executorDetail.value = null
      executorReviews.value = null
    }
  }

  async function submitReview(pilot: ApiPilot) {
    const rating = reviewRating[pilot.id]
    if (!rating || rating < 1 || rating > 5) {
      error.value = 'Выберите оценку от 1 до 5.'
      return
    }
    error.value = ''
    try {
      await platformApi.createPilotReview(pilot.id, rating, (reviewText[pilot.id] || '').trim())
      reviewDone[pilot.id] = true
      workspace.notify('Отзыв опубликован')
      if (workspace.profile.role === 'developer' && workspace.executorProfileId) {
        executorReviews.value = await platformApi.listExecutorReviews(workspace.executorProfileId)
      }
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось отправить отзыв.')
    }
  }

  async function createPilot(taskId: string) {
    const selected = workspace.proposals.find(p => p.requestId === taskId && p.status === 'selected')
    const amount = selected?.offer?.amount ?? Number(pilotAmount[taskId])
    if (!Number.isFinite(amount) || amount <= 0) {
      error.value = 'Укажите положительную согласованную стоимость пилота.'
      return
    }
    error.value = ''
    try {
      await platformApi.startPilotRequest(taskId, amount, Boolean(pilotNdaRequired[taskId]))
      await loadPilot(taskId)
      await loadWorkspace()
      workspace.notify('Пилот запущен')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось запустить пилот.')
    }
  }

  function pilotKpiActual(pilot: ApiPilot, name: string) {
    return pilot.results?.find(result => result.name === name)?.actual_value
  }

  async function submitPilotResults(taskId: string) {
    const pilot = pilots[taskId]
    if (!pilot) return
    const kpis: ApiKPI[] = pilot.kpi_snapshot || []
    const results = kpis.map(kpi => {
      const raw = kpiInputs[pilot.id]?.[kpi.name]
      const value = raw === undefined || raw === '' ? null : Number(String(raw).replace(',', '.'))
      return { name: kpi.name, notes: kpiNotes[pilot.id]?.[kpi.name]?.trim(), actual_value: value !== null && Number.isFinite(value) ? value : null }
    })
    if (results.some(result => result.actual_value === null)) {
      error.value = 'Заполните фактические значения всех KPI пилота.'
      return
    }
    error.value = ''
    try {
      await platformApi.submitPilot(pilot.id, results)
      await loadPilot(pilot.task_id)
      await loadWorkspace()
      workspace.notify('Результаты пилота переданы заказчику')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось отправить результаты.')
    }
  }

  async function decidePilotAction(taskId: string, decision: 'accept' | 'revise' | 'cancel') {
    const pilot = pilots[taskId]
    if (!pilot) return
    const note = (pilotNote[pilot.id] || '').trim()
    if (decision === 'cancel' && !confirm('Отменить пилот и закрыть задачу?')) return
    if (decision !== 'accept' && !note) {
      error.value = 'Укажите комментарий к решению.'
      return
    }
    error.value = ''
    try {
      await platformApi.decidePilot(pilot.id, {
        decision,
        submitted_at: pilot.submitted_at ?? undefined,
        note,
        nda_accepted: decision === 'accept' ? Boolean(pilotNda[pilot.id]) : undefined,
        deadline_exception_reason: decision === 'accept' ? (pilotException[pilot.id] || 'NONE') : undefined,
      })
      await loadPilot(pilot.task_id)
      await loadWorkspace()
      workspace.notify(decision === 'accept' ? 'Пилот принят' : decision === 'revise' ? 'Запрошена доработка' : 'Пилот отменён')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось сохранить решение.')
    }
  }

  async function loadExecutorData() {
    try {
      const list = await platformApi.listExecutors()
      mentorOptions.value = list.filter(e => e.id !== workspace.executorProfileId && e.level !== 'junior')
    } catch { mentorOptions.value = [] }
    try {
      const profile = await platformApi.getMyExecutorProfile()
      if (profile.id && !workspace.executorProfileId) workspace.executorProfileId = String(profile.id)
      if (profile.legal_form && !legalFormSel.value) legalFormSel.value = profile.legal_form
      if (profile.inn) verificationInn.value = profile.inn
      if (profile.portfolio_url) verificationPortfolio.value = profile.portfolio_url
    } catch {
      // Профиль исполнителя может отсутствовать у части аккаунтов.
    }
    try {
      const skills = await platformApi.getMySkills()
      mySkills.value = skills
      for (const skill of skills) mySkillSelection[skill.skill_id] = true
    } catch {
      mySkills.value = []
    }
    try {
      myProjects.value = await platformApi.listMyProjects()
    } catch {
      myProjects.value = []
    }
    try {
      mentorPilots.value = await platformApi.listMentorPilots()
    } catch {
      mentorPilots.value = []
    }
    try {
      if (!availableSkills.value.length) availableSkills.value = await platformApi.listSkills()
    } catch {
      availableSkills.value = []
    }
  }

  async function saveSkills() {
    error.value = ''
    try {
      const selected = mySkills.value
        .filter(skill => mySkillSelection[skill.skill_id])
        .map(skill => ({ skill_id: skill.skill_id, proficiency_level: 3 }))
      await platformApi.replaceMySkills(selected)
      mySkills.value = await platformApi.getMySkills()
      workspace.notify('Навыки сохранены')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось сохранить навыки.')
    }
  }

  function toggleCatalogSkill(skill: ApiSkill) {
    if (mySkillSelection[skill.skill_id]) {
      mySkillSelection[skill.skill_id] = false
      return
    }
    mySkillSelection[skill.skill_id] = true
    if (!mySkills.value.some(item => item.skill_id === skill.skill_id)) {
      mySkills.value.push({ skill_id: skill.skill_id, name: skill.name, category: skill.category, proficiency_level: 3, verified: false })
    }
  }

  async function addProject() {
    if (!projectForm.title.trim()) {
      error.value = 'Укажите название проекта.'
      return
    }
    error.value = ''
    try {
      await platformApi.createProject({
        title: projectForm.title.trim(),
        description: projectForm.description.trim(),
        technologies: projectForm.technologies.split(',').map(item => item.trim()).filter(Boolean),
        industry: projectForm.industry.trim(),
      })
      projectForm.title = ''
      projectForm.description = ''
      projectForm.technologies = ''
      projectForm.industry = ''
      myProjects.value = await platformApi.listMyProjects()
      workspace.notify('Проект добавлен в портфолио')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось добавить проект.')
    }
  }

  async function submitVerification() {
    error.value = ''
    try {
      await platformApi.submitExecutorVerification(
        legalFormSel.value || undefined,
        verificationInn.value || undefined,
        verificationPortfolio.value || undefined,
      )
      if (workspace.executorProfileId) await loadExecutor(workspace.executorProfileId)
      workspace.notify('Профиль отправлен на верификацию')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось отправить на верификацию.')
    }
  }

  async function loadDiagnostics() {
    try {
      diagnosticsList.value = await platformApi.listDiagnostics(50)
    } catch {
      error.value = 'Не удалось загрузить историю диагностик.'
      diagnosticsList.value = []
    }
  }

  async function openDiagnostic(idValue: string) {
    try {
      diagnosticDetail.value = await platformApi.getDiagnostic(idValue)
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось загрузить диагностику.')
    }
  }

  async function resumeDiagnostic(item: ApiDiagnostic) {
    if (item.status === 'IN_PROGRESS' || item.status === 'COMPLETED') {
      try {
        const detail = await platformApi.getDiagnostic(item.id)
        workspace.diagnosticId = item.id
        workspace.diagnosticCompleted = detail.diagnostic.status === 'COMPLETED'
        workspace.diagnosticKpis = []
        chatTiming.value = undefined
        chatMissing.value = []
        diagResult.value = null
        diagSource.value = ''
        requiredSkills.value = []
        draft.isMicrotask = false
        const answers: string[] = []
        const times: string[] = []
        const replies: string[] = []
        for (const message of detail.messages) {
          if (message.sender_type === 'user') {
            answers.push(message.content)
            times.push(message.created_at)
          } else if (message.sender_type === 'assistant') {
            replies.push(message.content)
          }
        }
        workspace.chatAnswers = answers
        workspace.chatAnswerTimes = times
        workspace.chatAssistantMessages = replies
        if (detail.messages[0]?.created_at) workspace.chatStartedAt = detail.messages[0].created_at
      } catch (err) {
        error.value = errorMessage(err, 'Не удалось открыть историю.')
        return
      }
    }
    router.push('/new-request')
  }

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

  async function explainProposal(matchId: string) {
    if (!matchId || matchExplanations.value[matchId]) return
    explainingMatch.value = matchId
    error.value = ''
    try {
      const result = await platformApi.explainMatch(matchId)
      matchExplanations.value[matchId] = { text: result.explanation, demo: !!result.demo }
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось получить объяснение.')
    } finally {
      explainingMatch.value = ''
    }
  }

  async function loadCustomerReliability() {
    try {
      customerReliability.value = await platformApi.getCustomerReliability()
    } catch {
      customerReliability.value = null
    }
  }

  async function loadCompanyVerification() {
    if (!workspace.companyId) {
      companyVerification.value = null
      return
    }
    try {
      const company = (await platformApi.getCompany(workspace.companyId)) as Record<string, unknown>
      companyVerification.value = {
        inn: String(company.inn || ''),
        verification_status: String(company.verification_status || 'unverified'),
        verification_note: String(company.verification_note || ''),
      }
      if (company.inn && !workspace.profile.inn) workspace.profile.inn = String(company.inn)
    } catch {
      companyVerification.value = null
    }
  }

  async function saveProfile() {
    error.value = ''
    try {
      if (workspace.profile.role === 'developer') {
        const profilePayload = {
          headline: workspace.profile.specialty,
          description: workspace.profile.expertise,
          specialization: workspace.profile.specialty,
          experience_years: Number.parseInt(workspace.profile.experience.match(/\d+/)?.[0] || '0', 10),
          availability: 'available',
          legal_form: '',
          level: executorDetail.value?.level || 'specialist',
          mentor_id: executorDetail.value?.mentor_id || '',
        }
        // Профиля может не быть (регистрация оборвалась) — создаём, а не падаем с 404.
        if (!workspace.executorProfileId) {
          const created = await platformApi.createExecutorProfile(profilePayload)
          workspace.executorProfileId = String((created as Record<string, unknown>).id || '')
        }
        if (workspace.executorProfileId) {
          await platformApi.updateExecutorProfile(workspace.executorProfileId, profilePayload)
        }
      } else {
        // process/challenge/goal/businessType хранятся в business_context —
        // без них поля профиля не переживают перезаход на другое устройство.
        // При обновлении мержим с существующим контекстом: в нём могут быть
        // данные диагностики/сида (pain_points, goals, channels, products...),
        // а backend заменяет jsonb целиком — без merge они бы стёрлись.
        let existingContext: Record<string, unknown> = {}
        if (workspace.companyId) {
          const current = await platformApi.getMyCompany().catch(() => null)
          const ctx = (current as Record<string, unknown> | null)?.business_context
          if (ctx && typeof ctx === 'object') existingContext = ctx as Record<string, unknown>
        }
        const businessContext = {
          ...existingContext,
          business_type: workspace.profile.businessType,
          process: workspace.profile.process,
          challenge: workspace.profile.challenge,
          goal: workspace.profile.goal,
        }
        if (!workspace.companyId) {
          const company = await platformApi.createCompany({
            name: workspace.profile.company,
            industry: workspace.profile.industry,
            description: workspace.profile.description,
            inn: workspace.profile.inn || '',
            business_context: businessContext,
          })
          workspace.companyId = String((company as Record<string, unknown>).id || '')
        } else {
          await platformApi.updateCompany(workspace.companyId, {
            name: workspace.profile.company,
            industry: workspace.profile.industry,
            description: workspace.profile.description,
            inn: workspace.profile.inn || '',
            business_context: businessContext,
          })
        }
        await loadCompanyVerification()
      }
      workspace.notify('Профиль сохранён')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось сохранить профиль.')
    }
  }

  return {
    error,
    proposalWarning,
    isLoading,
    isDeveloper,
    isAdmin,
    availableSkills,
    requiredSkills,
    pilots,
    pilotAmount,
    pilotNote,
    pilotNda,
    pilotNdaRequired,
    pilotException,
    pilotEvents,
    pilotAgreements,
    pilotNdaDoc,
    reviewRating,
    reviewText,
    reviewDone,
    executorReviews,
    kpiInputs, kpiNotes,
    kpiRows,
    mySkills,
    mySkillSelection,
    myProjects,
    mentorPilots,
    projectForm,
    legalFormSel,
    verificationInn,
    verificationPortfolio,
    diagnosticsList,
    diagnosticDetail,
    adminStats,
    adminUsers,
    adminTasks,
    adminPilots,
    adminTab,
    adminAI,
    adminVerifications,
    moderateCompany,
    executorDetail,
    mentorOptions,
    matchExplanations,
    explainingMatch,
    customerReliability,
    companyVerification,
    loadCompanyVerification,
    diagResult,
    diagSource,
    draft,
    chatBusy,
    pendingAnswer,
    chatPreview,
    preparingReport,
    publishing,
    chatMissing, chatTiming,
    chatLimit,
    matchChatMatchId,
    matchMessages,
    matchChatLoading,
    matchChatSending,
    openMatchChat,
    refreshMatchChat,
    sendMatchChat,
    closeMatchChat,
    loadWorkspace,
    refreshMe,
    loadSpecialistsDirectory,
    syncDraftFromChat,
    sendChat,
    addKpiRow,
    restoreDiagnosticDraft,
    finishDiagnostic,
    retryFinishDiagnostic,
    publish,
    selectProposal,
    applyToTask,
    respondToInvitation,
    loadPilot,
    loadExecutor,
    submitReview,
    createPilot,
    pilotKpiActual,
    submitPilotResults,
    decidePilotAction,
    loadExecutorData,
    saveSkills,
    toggleCatalogSkill,
    addProject,
    submitVerification,
    loadDiagnostics,
    openDiagnostic,
    resumeDiagnostic,
    loadAdmin,
    moderate,
    explainProposal,
    loadCustomerReliability,
    saveProfile,
    myNdaAccepted,
    acceptNda,
  }
})
