<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import { diagnosticComplete, diagnosticQuestions, inferRequest } from '../services/diagnostic'
import { ApiError, platformApi, type ApiAdminPilot, type ApiAdminStats, type ApiAdminTask, type ApiAdminUser, type ApiDiagnostic, type ApiExecutorProfile, type ApiKPI, type ApiMatch, type ApiMySkill, type ApiNDAAgreement, type ApiPaged, type ApiPilot, type ApiPilotEvent, type ApiPortfolioProject, type ApiReviewList, type ApiSkill, type ApiTask, type ApiTrustScore } from '../services/api'
import { catalog, developerFor, notify, workspace, type Developer, type Proposal, type Request } from '../services/workspace'

const route = useRoute()
const router = useRouter()
const page = computed(() => String(route.params.page || 'dashboard'))
const id = computed(() => String(route.params.id || ''))
const isDeveloper = computed(() => workspace.profile.role === 'developer')
const isAdmin = computed(() => workspace.backendRole === 'admin')
const requests = computed(() => workspace.requests.filter(r => isDeveloper.value || r.companyId === workspace.companyId))
const currentRequest = computed(() => requests.value.find(r => r.id === id.value))
const currentDeveloper = computed(() => catalog.developers.find(d => d.id === id.value) || developerFor(id.value))
const requestProposals = computed(() => workspace.proposals.filter(p => p.requestId === currentRequest.value?.id))
const ownProposals = computed(() => workspace.proposals.filter(p => p.developerId === 'self'))
const relevantProposals = computed(() => workspace.proposals.filter(p => requests.value.some(r => r.id === p.requestId)))
const query = ref('')
const category = ref('Все')
const categories = ['Все', 'Клиентский сервис', 'Продажи', 'Операции']
const apiError = ref('')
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
const kpiInputs = reactive<Record<string, Record<string, string>>>({})
const kpiRows = ref<Array<{ name: string; unit: string; baseline: string; target: string; direction: string }>>([])
const mySkills = ref<ApiMySkill[]>([])
const mySkillSelection = reactive<Record<string, boolean>>({})
const myProjects = ref<ApiPortfolioProject[]>([])
const projectForm = reactive({ title: '', description: '', technologies: '', industry: '' })
const legalFormSel = ref('')
const diagnosticsList = ref<ApiDiagnostic[]>([])
const diagnosticDetail = ref<{ diagnostic: ApiDiagnostic; messages: Array<{ id: string; sender_type: string; content: string; created_at: string }> } | null>(null)
const adminStats = ref<ApiAdminStats | null>(null)
const adminUsers = ref<ApiPaged<ApiAdminUser> | null>(null)
const adminTasks = ref<ApiPaged<ApiAdminTask> | null>(null)
const adminPilots = ref<ApiPaged<ApiAdminPilot> | null>(null)
const adminTab = ref<'users' | 'tasks' | 'pilots' | 'ai'>('users')
const adminAI = ref<{ stats: { total_calls: number; total_tokens: number; total_latency_ms: number; by_provider: Array<{ provider: string; model?: string; calls: number; tokens: number }>; daily: Array<{ date: string; calls: number; tokens: number }> }; logs: Array<{ id: string; service_type?: string; provider?: string; model?: string; calls: number; total_tokens: number; latency_ms: number; created_at: string }> } | null>(null)
const executorDetail = ref<ApiExecutorProfile | null>(null)
const mentorOptions = ref<ApiExecutorProfile[]>([])
const matchExplanations = ref<Record<string, { text: string; demo: boolean }>>({})
const explainingMatch = ref('')
const customerReliability = ref<ApiTrustScore | null>(null)
const diagResult = ref<Record<string, any> | null>(null)
const diagSource = ref('')
const currentPilot = computed(() => (currentRequest.value ? pilots[currentRequest.value.id] : undefined))
const visibleRequests = computed(() => requests.value.filter(r =>
  (!isDeveloper.value || r.status !== 'selected') &&
  !workspace.declined.includes(r.id) &&
  (category.value === 'Все' || r.category === category.value) &&
  `${r.title} ${r.company} ${r.problem}`.toLowerCase().includes(query.value.toLowerCase()),
))
const draft = reactive({ title: '', category: 'Клиентский сервис', problem: '', process: '', outcome: '', budget: '', timeline: '', isMicrotask: false })
const chatInput = ref('')
const chatBusy = ref(false)
const chatLog = ref<HTMLElement | null>(null)
const selectedChatId = ref<string | null>(null)
const selectedChat = computed(() => workspace.chatHistory.find(session => session.id === selectedChatId.value))
const chatStage = computed(() => workspace.chatAnswers.length)
const chatComplete = computed(() => workspace.diagnosticCompleted && !chatBusy.value)
const chatMessages = computed(() => {
  const session = selectedChat.value
  const answers = session?.answers || workspace.chatAnswers
  const times = session?.answerTimes || workspace.chatAnswerTimes
  const assistantMessages = session?.assistantMessages || workspace.chatAssistantMessages
  const startedAt = session?.startedAt || workspace.chatStartedAt
  const messages: { from: 'assistant' | 'user'; text: string; time: string }[] = [
    { from: 'assistant', text: diagnosticQuestions[0]!, time: startedAt },
  ]
  answers.forEach((answer, index) => {
    messages.push({ from: 'user', text: answer, time: times[index] || startedAt })
    const reply = assistantMessages[index] || diagnosticQuestions[index + 1]
    if (reply) messages.push({ from: 'assistant', text: reply, time: times[index] || startedAt })
  })
  if (chatComplete.value && !session) {
    messages.push({ from: 'assistant', text: diagnosticComplete, time: workspace.chatStartedAt })
  }
  return messages
})

function chatTime(value: string) {
  return new Date(value).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })
}
function chatDate(value: string) {
  return new Date(value).toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' })
}
function openChat(chatId: string | null) {
  selectedChatId.value = chatId
  scrollChat()
}
function syncDraftFromChat(taskDraft?: {
  title: string
  problem_description: string
  goal: string
  expected_result?: string
  estimated_timeline?: string
  technology_approach?: string[]
  kpis?: Array<Record<string, unknown>>
}) {
  const answers = workspace.chatAnswers
  if (taskDraft) {
    draft.title = taskDraft.title
    draft.problem = taskDraft.problem_description
    // Позиционные answers[] ломаются с реальным ИИ (порядок вопросов плавает) —
    // берём текст процесса из результата диагностики, бюджет ищем по ключевым словам.
    draft.process = (diagResult.value?.current_process as string | undefined) || answers[1] || ''
    draft.outcome = taskDraft.expected_result || taskDraft.goal
    draft.timeline = taskDraft.estimated_timeline || answers[3] || ''
    const budgetAnswer = [...workspace.chatAnswers].reverse().find(answer =>
      /бюджет|₽|руб|тыс|млн|миллион/i.test(answer),
    )
    if (budgetAnswer) draft.budget = budgetAnswer
    const suggestion = inferRequest(`${taskDraft.title} ${taskDraft.problem_description}`)
    draft.category = suggestion.category
    workspace.diagnosticKpis = taskDraft.kpis || workspace.diagnosticKpis
    seedKpisFromResult()
    const recommended = (taskDraft.technology_approach || [])
      .map(value => availableSkills.value.find(skill => skill.name.toLocaleLowerCase('ru') === value.toLocaleLowerCase('ru'))?.skill_id)
      .filter((value): value is string => Boolean(value))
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
  }))
}

function addKpiRow() {
  kpiRows.value.push({ name: '', unit: '', baseline: '', target: '', direction: 'increase' })
}

function parseKpiRows(): ApiKPI[] | null {
  const rows = kpiRows.value.filter(row => row.name.trim() || row.unit.trim() || row.target.trim())
  if (!rows.length) return null
  const kpis = rows.map(row => {
    const baseline = row.baseline.trim() === '' ? null : Number(row.baseline.replace(',', '.'))
    const target = row.target.trim() === '' ? null : Number(row.target.replace(',', '.'))
    return {
      name: row.name.trim(),
      unit: row.unit.trim(),
      baseline: baseline !== null && Number.isFinite(baseline) ? baseline : null,
      target: target !== null && Number.isFinite(target) ? target : null,
      direction: row.direction === 'decrease' ? 'decrease' : 'increase',
      description: '',
    }
  })
  const valid = kpis.every(kpi => kpi.name && kpi.unit && kpi.target !== null)
  return valid ? kpis : null
}

function statusFromBackend(status: string): Request['status'] {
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

function money(value: number | undefined, currency = 'RUB') {
  if (value === undefined || value === null) return ''
  return `${new Intl.NumberFormat('ru-RU').format(value)} ${currency === 'RUB' ? '₽' : currency}`
}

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
    companyId: task.company_id,
    title: task.title,
    company,
    industry: task.industry || workspace.profile.industry || 'Другая отрасль',
    category: task.category || 'Другое',
    ...details,
    budget,
    timeline,
    status: statusFromBackend(task.status),
    posted: new Date(task.created_at).toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' }),
    tags: [...new Set([task.category, ...(task.required_skills || [])].filter(Boolean))],
  }
}

function matchDetails(match: ApiMatch) {
  if (typeof match.matching_details === 'string') {
    try {
      return JSON.parse(match.matching_details) as { explanation?: string[]; limitations?: string[]; task_fit?: number | null; task_fit_coverage?: number; reliability?: number | null; reliability_status?: string; repeat_collaboration?: boolean }
    } catch {
      return { explanation: [] as string[], limitations: [] as string[] }
    }
  }
  return match.matching_details || {}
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
  if (!own && !catalog.developers.some(item => item.id === developerId)) catalog.developers.push(developer)
  const status = match.status.toLowerCase()
  return {
    id: match.id,
    matchId: match.id,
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
      if (catalog.developers.some(item => item.id === profile.id)) continue
      const name = profile.headline || 'Исполнитель'
      catalog.developers.push({
        id: profile.id,
        name,
        title: profile.specialization || profile.headline || 'Специалист',
        location: '',
        experience: profile.experience_years ? `${profile.experience_years} лет опыта` : '',
        bio: profile.description || '',
        skills: [],
        initials: name.slice(0, 2).toUpperCase(),
        color: 'sage',
      })
    }
  } catch {
    // Каталог специалистов — best-effort, страница не должна падать.
  }
}

async function loadWorkspace() {
  isLoading.value = true
  apiError.value = ''
  try {
    const { items } = await platformApi.listTasks()
    let taskList = isDeveloper.value
      ? items
      : items.filter(task => task.company_id === workspace.companyId)
    let invitations: Array<{ match: ApiMatch; task: { id: string; title: string; industry: string } }> = []
    if (isDeveloper.value) {
      invitations = await platformApi.listMyMatches()
      const knownIds = new Set(taskList.map(task => task.id))
      const invitedTasks = await Promise.all(
        invitations.filter(item => !knownIds.has(item.task.id)).map(item => platformApi.getTask(item.task.id)),
      )
      taskList = [...taskList, ...invitedTasks]
    }

    const companyNames = new Map<string, string>()
    if (!isDeveloper.value && workspace.companyId) companyNames.set(workspace.companyId, workspace.profile.company)
    const missingCompanies = [...new Set(taskList.map(task => task.company_id))]
      .filter(companyId => !companyNames.has(companyId))
    const companies = await Promise.all(missingCompanies.map(companyId => platformApi.getCompany(companyId)))
    for (const company of companies) companyNames.set(String(company.id), String(company.name || 'Компания'))

    workspace.requests = taskList.map(task => mapTask(task, companyNames.get(task.company_id) || 'Компания'))
    catalog.developers.splice(0)
    if (isDeveloper.value) {
      workspace.proposals = invitations.map(item => mapMatch(item.match, true))
    } else {
      const matchableTasks = taskList.filter(task => ['MATCHING', 'IN_REVIEW', 'ASSIGNED', 'PILOT_ACTIVE', 'COMPLETED'].includes(task.status))
      const matches = await Promise.all(matchableTasks.map(task => platformApi.getMatches(task.id)))
      workspace.proposals = matches.flat().map(match => mapMatch(match))
    }
  } catch (error) {
    apiError.value = error instanceof ApiError
      ? error.message
      : error instanceof Error
        ? error.message
        : 'Не удалось загрузить данные с сервера.'
  } finally {
    isLoading.value = false
  }
}

onMounted(async () => {
  syncDraftFromChat()
  try {
    const me = await platformApi.getMe()
    workspace.backendRole = me.role
  } catch {
    workspace.backendRole = ''
  }
  await loadWorkspace()
  if (isDeveloper.value) await loadExecutorData()
  if (page.value === 'diagnostics') await loadDiagnostics()
  if (page.value === 'specialists' || page.value === 'specialist') await loadSpecialistsDirectory()
  if (workspace.diagnosticCompleted && workspace.diagnosticId) {
    try {
      const result = await platformApi.diagnosticResult(workspace.diagnosticId)
      diagResult.value = result.result as Record<string, any>
      diagSource.value = result.ai_source || ''
      syncDraftFromChat(result.task_draft)
      seedKpisFromResult()
      syncKpiRows()
      availableSkills.value = await platformApi.listSkills()
    } catch (error) {
      apiError.value = error instanceof Error ? error.message : 'Не удалось восстановить черновик диагностики.'
    }
  }
  if ((page.value === 'request' || page.value === 'opportunity') && id.value) await loadPilot(id.value)
  if (page.value === 'specialist' && id.value) await loadExecutor(id.value)
  if (page.value === 'profile' && isDeveloper.value && workspace.executorProfileId) await loadExecutor(workspace.executorProfileId)
  if (page.value === 'profile' && !isDeveloper.value) await loadCustomerReliability()
  if (page.value === 'diagnostics') await loadDiagnostics()
  if (page.value === 'specialists') await loadSpecialistsDirectory()
  if (page.value === 'admin') await loadAdmin()
})

async function scrollChat() {
  await nextTick()
  chatLog.value?.scrollTo({ top: chatLog.value.scrollHeight, behavior: 'smooth' })
}

async function sendChat() {
  const answer = chatInput.value.trim()
  if (!answer || chatBusy.value || chatComplete.value || chatStage.value >= diagnosticQuestions.length) return
  chatBusy.value = true
  apiError.value = ''
  try {
    if (!workspace.diagnosticId) {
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
    }
    const response = await platformApi.sendDiagnosticMessage(workspace.diagnosticId, answer)
    workspace.chatAnswers.push(answer)
    workspace.chatAnswerTimes.push(new Date().toISOString())
    workspace.chatAssistantMessages.push(response.content)
    chatInput.value = ''
    syncDraftFromChat()
    if (workspace.chatAnswers.length >= diagnosticQuestions.length) await finishDiagnostic()
  } catch (error) {
    apiError.value = error instanceof ApiError
      ? error.message
      : error instanceof Error
        ? error.message
        : 'Не удалось отправить сообщение в диагностику.'
  } finally {
    chatBusy.value = false
    await scrollChat()
  }
}

async function finishDiagnostic() {
  if (!workspace.diagnosticId) return
  if (!workspace.diagnosticCompleted) {
    const completed = await platformApi.completeDiagnostic(workspace.diagnosticId)
    workspace.diagnosticCompleted = true
    diagResult.value = completed.result_data || null
    diagSource.value = completed.ai_source || ''
    syncDraftFromChat(completed.task_draft)
    seedKpisFromResult()
    syncKpiRows()
  }
  if (!availableSkills.value.length) availableSkills.value = await platformApi.listSkills()
}

async function retryFinishDiagnostic() {
  chatBusy.value = true
  apiError.value = ''
  try {
    await finishDiagnostic()
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось завершить диагностику.'
  } finally {
    chatBusy.value = false
  }
}

const compareIds = ref<string[]>([])
watch(() => route.fullPath, () => {
  compareIds.value = []
  apiError.value = ''
  executorDetail.value = null
  if (page.value === 'new-request') selectedChatId.value = null
  if ((page.value === 'request' || page.value === 'opportunity') && id.value) void loadPilot(id.value)
  if (page.value === 'specialist' && id.value) void loadExecutor(id.value)
  if (page.value === 'profile' && isDeveloper.value && workspace.executorProfileId) void loadExecutor(workspace.executorProfileId)
  if (page.value === 'profile' && !isDeveloper.value) void loadCustomerReliability()
  if (page.value === 'diagnostics') void loadDiagnostics()
  if (page.value === 'admin') void loadAdmin()
  if (page.value === 'specialists' || page.value === 'specialist') void loadSpecialistsDirectory()
})
const compareProposals = computed(() => requestProposals.value.filter(p => compareIds.value.includes(p.id)))
const currentInvitation = computed(() => ownProposals.value.find(p => p.requestId === currentRequest.value?.id))
function toggleCompare(pid: string) {
  compareIds.value = compareIds.value.includes(pid)
    ? compareIds.value.filter(value => value !== pid)
    : [...compareIds.value, pid].slice(-3)
}

function parseBudget(value: string) {
  // Отбрасываем числа со сроками ("2-3 месяца"), чтобы они не попали в бюджет.
  const withoutTerms = value.replace(/\d+(?:[.,]\d+)?(?:\s*[-–—]\s*\d+(?:[.,]\d+)?)?\s*(?:месяц\w*|недел\w*|дн\w*|год\w*|час\w*)/gi, ' ')
  const numbers = withoutTerms.replace(/\s/g, '').match(/\d+(?:[.,]\d+)?/g)?.map(item => Number(item.replace(',', '.'))) || []
  const multiplier = /млн/i.test(value) ? 1_000_000 : /тыс/i.test(value) ? 1_000 : 1
  return {
    budget_min: numbers.length ? Math.min(...numbers) * multiplier : undefined,
    budget_max: numbers.length > 1 ? Math.max(...numbers) * multiplier : numbers.length ? numbers[0]! * multiplier : undefined,
  }
}

async function publish() {
  if (!chatComplete.value || !workspace.companyId) return
  apiError.value = ''
  const kpis = parseKpiRows()
  if (!kpis) {
    apiError.value = 'Укажите хотя бы один KPI с названием, единицей измерения и целевым значением — без них пилот не запустить.'
    return
  }
  workspace.diagnosticKpis = kpis
  try {
    if (!availableSkills.value.length) availableSkills.value = await platformApi.listSkills()
    if (!requiredSkills.value.length) throw new Error('Выберите хотя бы один обязательный навык для подбора.')
    if (workspace.diagnosticId && workspace.diagnosticCompleted) {
      try {
        await platformApi.updateTaskDraft(workspace.diagnosticId, {
          title: draft.title,
          problem_description: draft.problem,
          goal: draft.outcome,
          expected_result: draft.outcome,
          functional_requirements: [],
          technology_approach: [],
          acceptance_criteria: [],
          kpis: workspace.diagnosticKpis,
          limitations: [],
          estimated_timeline: draft.timeline,
          required_resources: [],
        })
      } catch {
        // Черновик диагностики сохраняется best-effort; публикация задачи не блокируется.
      }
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
      complexity: 'medium',
      kpi_data: workspace.diagnosticKpis,
    })
    const published = await platformApi.publishTask(task.id)
    try {
      await platformApi.matchTask(published.id)
    } catch (error) {
      await loadWorkspace()
      apiError.value = `Задача опубликована, но подбор не завершился: ${error instanceof Error ? error.message : 'ошибка сервера'}`
      return
    }
    const history: import('../services/workspace').ChatSession = {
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
    diagResult.value = null
    diagSource.value = ''
    requiredSkills.value = []
    await loadWorkspace()
    router.push(`/request/${published.id}`)
  } catch (error) {
    apiError.value = error instanceof ApiError
      ? error.message
      : error instanceof Error
        ? error.message
        : 'Не удалось опубликовать задачу.'
  }
}

async function selectProposal(proposal: Proposal) {
  if (!currentRequest.value || proposal.status !== 'accepted') return
  apiError.value = ''
  try {
    await platformApi.assignExecutor(currentRequest.value.id, proposal.matchId)
    await loadWorkspace()
    notify('Исполнитель выбран')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось назначить исполнителя.'
  }
}

async function respondToInvitation(decision: 'accept' | 'decline') {
  const proposal = ownProposals.value.find(item => item.requestId === currentRequest.value?.id)
  if (!proposal) return
  apiError.value = ''
  try {
    await platformApi.respondToMatch(proposal.matchId, decision)
    await loadWorkspace()
    notify(decision === 'accept' ? 'Приглашение принято' : 'Приглашение отклонено')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось ответить на приглашение.'
  }
}

async function loadPilot(taskId: string) {
  try {
    const pilot = await platformApi.getTaskPilot(taskId)
    pilots[taskId] = pilot
    if (pilot && !kpiInputs[pilot.id]) kpiInputs[pilot.id] = {}
    if (pilot && pilotException[pilot.id] === undefined) pilotException[pilot.id] = 'NONE'
    if (pilot) await loadPilotExtras(pilot.id)
  } catch {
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
    pilotEvents[pilotId] = []
    pilotAgreements[pilotId] = null
  }
}

async function acceptNda(pilot: ApiPilot) {
  apiError.value = ''
  try {
    await platformApi.acceptPilotNDA(pilot.id, pilotNdaDoc[pilot.id] || undefined)
    await loadPilotExtras(pilot.id)
    await loadPilot(pilot.task_id)
    notify('NDA подтверждено')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось подтвердить NDA.'
  }
}

function pilotEventText(event: ApiPilotEvent) {
  const labels: Record<string, string> = {
    PILOT_CREATED: 'Пилот запущен',
    RESULTS_SUBMITTED: 'Результаты отправлены',
    RESULT_ACCEPTED: 'Результат принят',
    REVISION_REQUESTED: 'Запрошена доработка',
    PILOT_CANCELLED: 'Пилот отменён',
    NDA_ACCEPTED: 'NDA подтверждено обеими сторонами',
    REVIEW_LEFT: 'Оставлен отзыв',
  }
  return labels[event.event_type] || event.event_type
}

function ndaStatusText(agreement: ApiNDAAgreement | null | undefined) {
  if (!agreement) return ''
  return {
    PENDING: 'ожидает подтверждения обеих сторон',
    ACCEPTED_BY_CUSTOMER: 'подтверждено заказчиком',
    ACCEPTED_BY_EXECUTOR: 'подтверждено исполнителем',
    ACCEPTED: 'подтверждено обеими сторонами',
    REJECTED: 'отклонено',
    CANCELLED: 'отменено',
  }[agreement.status] || agreement.status
}

function myNdaAccepted(pilot: ApiPilot) {
  const agreement = pilotAgreements[pilot.id]
  if (!agreement) return false
  const isCustomer = !isDeveloper.value
  return isCustomer
    ? Boolean(agreement.accepted_by_customer_at)
    : Boolean(agreement.accepted_by_executor_at)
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
    apiError.value = 'Выберите оценку от 1 до 5.'
    return
  }
  apiError.value = ''
  try {
    await platformApi.createPilotReview(pilot.id, rating, (reviewText[pilot.id] || '').trim())
    reviewDone[pilot.id] = true
    notify('Отзыв опубликован')
    if (isDeveloper.value && workspace.executorProfileId) {
      executorReviews.value = await platformApi.listExecutorReviews(workspace.executorProfileId)
    }
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось отправить отзыв.'
  }
}

async function createPilot() {
  if (!currentRequest.value) return
  const amount = Number(pilotAmount[currentRequest.value.id])
  if (!Number.isFinite(amount) || amount <= 0) {
    apiError.value = 'Укажите положительную согласованную стоимость пилота.'
    return
  }
  apiError.value = ''
  try {
    await platformApi.startPilotRequest(currentRequest.value.id, amount, Boolean(pilotNdaRequired[currentRequest.value.id]))
    await loadPilot(currentRequest.value.id)
    await loadWorkspace()
    notify('Пилот запущен')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось запустить пилот.'
  }
}

function pilotKpiActual(pilot: ApiPilot, name: string) {
  return pilot.results?.find(result => result.name === name)?.actual_value
}

async function submitPilotResults() {
  const pilot = currentPilot.value
  if (!pilot) return
  const kpis: ApiKPI[] = pilot.kpi_snapshot || []
  const results = kpis.map(kpi => {
    const raw = kpiInputs[pilot.id]?.[kpi.name]
    const value = raw === undefined || raw === '' ? null : Number(String(raw).replace(',', '.'))
    return { name: kpi.name, actual_value: value !== null && Number.isFinite(value) ? value : null }
  })
  if (results.some(result => result.actual_value === null)) {
    apiError.value = 'Заполните фактические значения всех KPI пилота.'
    return
  }
  apiError.value = ''
  try {
    await platformApi.submitPilot(pilot.id, results)
    await loadPilot(pilot.task_id)
    await loadWorkspace()
    notify('Результаты пилота переданы заказчику')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось отправить результаты.'
  }
}

async function decidePilotAction(decision: 'accept' | 'revise' | 'cancel') {
  const pilot = currentPilot.value
  if (!pilot) return
  const note = (pilotNote[pilot.id] || '').trim()
  if (decision !== 'accept' && !note) {
    apiError.value = 'Укажите комментарий к решению.'
    return
  }
  apiError.value = ''
  try {
    await platformApi.decidePilot(pilot.id, {
      decision,
      note,
      nda_accepted: decision === 'accept' ? Boolean(pilotNda[pilot.id]) : undefined,
      deadline_exception_reason: decision === 'accept' ? (pilotException[pilot.id] || 'NONE') : undefined,
    })
    await loadPilot(pilot.task_id)
    await loadWorkspace()
    notify(decision === 'accept' ? 'Пилот принят' : decision === 'revise' ? 'Запрошена доработка' : 'Пилот отменён')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось сохранить решение.'
  }
}

async function loadExecutorData() {
  try {
    const list = await platformApi.listExecutors()
    mentorOptions.value = list.filter(e => e.id !== workspace.executorProfileId && e.level !== 'junior')
  } catch { mentorOptions.value = [] }
  try {
    const profile = await platformApi.getMyExecutorProfile()
    if (profile.legal_form && !legalFormSel.value) legalFormSel.value = profile.legal_form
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
    if (!availableSkills.value.length) availableSkills.value = await platformApi.listSkills()
  } catch {
    availableSkills.value = []
  }
}

async function saveSkills() {
  apiError.value = ''
  try {
    const selected = mySkills.value
      .filter(skill => mySkillSelection[skill.skill_id])
      .map(skill => ({ skill_id: skill.skill_id, proficiency_level: 3 }))
    await platformApi.replaceMySkills(selected)
    mySkills.value = await platformApi.getMySkills()
    notify('Навыки сохранены')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось сохранить навыки.'
  }
}

function onCatalogSkillChange(event: Event) {
  const skillId = (event.target as HTMLSelectElement).value
  ;(event.target as HTMLSelectElement).value = ''
  if (!skillId) return
  const skill = availableSkills.value.find(item => item.skill_id === skillId)
  if (skill) void toggleCatalogSkill(skill)
}

async function toggleCatalogSkill(skill: ApiSkill) {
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
    apiError.value = 'Укажите название проекта.'
    return
  }
  apiError.value = ''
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
    notify('Проект добавлен в портфолио')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось добавить проект.'
  }
}

async function submitVerification() {
  apiError.value = ''
  try {
    await platformApi.submitExecutorVerification(legalFormSel.value || undefined)
    if (workspace.executorProfileId) await loadExecutor(workspace.executorProfileId)
    notify('Профиль отправлен на верификацию')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось отправить на верификацию.'
  }
}

async function loadDiagnostics() {
  try {
    diagnosticsList.value = await platformApi.listDiagnostics(50)
  } catch {
    diagnosticsList.value = []
  }
}

async function openDiagnostic(idValue: string) {
  try {
    diagnosticDetail.value = await platformApi.getDiagnostic(idValue)
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось загрузить диагностику.'
  }
}

function diagnosticTitle(item: ApiDiagnostic) {
  const draft = item.task_draft as { title?: string } | undefined
  return draft?.title || 'Диагностика задачи'
}

function diagnosticStatusText(status: string) {
  return { IN_PROGRESS: 'В работе', COMPLETED: 'Завершена', CANCELLED: 'Отменена', FAILED: 'Ошибка' }[status] || status
}

function resumeDiagnostic(item: ApiDiagnostic) {
  workspace.diagnosticId = item.id
  workspace.diagnosticCompleted = item.status === 'COMPLETED'
  router.push('/new-request')
}

async function loadAdmin() {
  if (!isAdmin.value) return
  try {
    const [stats, users, tasks, pilots, aiUsage] = await Promise.all([
      platformApi.adminStats(),
      platformApi.adminUsers({ limit: 50 }),
      platformApi.adminTasks(50),
      platformApi.adminPilots(50),
      platformApi.adminAIUsage(30, 50),
    ])
    adminStats.value = stats
    adminUsers.value = users
    adminTasks.value = tasks
    adminPilots.value = pilots
    adminAI.value = aiUsage
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Нет доступа к панели администратора.'
  }
}

async function moderate(userId: string, action: 'block' | 'unblock' | 'verify' | 'reject') {
  apiError.value = ''
  try {
    await platformApi.moderateUser(userId, action)
    await loadAdmin()
    notify('Действие применено')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось выполнить действие.'
  }
}

function pilotStatusText(status: string) {
  return {
    ACTIVE: 'Выполняется',
    SUBMITTED: 'На проверке',
    REVISION_REQUESTED: 'Требуется доработка',
    ACCEPTED: 'Принят',
    CANCELLED: 'Отменён',
  }[status] || status
}

function escrowStatusText(status: string) {
  return { HELD: 'зарезервированы', RELEASED: 'готовы к выплате', REFUNDED: 'возвращены' }[status] || status
}

function trustStatusText(status?: string) {
  return {
    INSUFFICIENT_DATA: 'Недостаточно данных',
    PRELIMINARY: 'Предварительный',
    FINAL: 'Подтверждённый',
    UNDER_REVIEW: 'На проверке',
  }[status || ''] || status || 'Нет данных'
}

function trustCriterionName(name: string) {
  return {
    confirmed_experience: 'Подтверждённый опыт',
    kpi_achievement: 'Достижение KPI',
    on_time_delivery: 'Соблюдение сроков',
    repeat_customers: 'Повторные заказчики',
    timely_invitation_response: 'Ответы на приглашения',
    decision_speed: 'Скорость решений',
    fair_decisions: 'Взвешенность решений',
    platform_engagement: 'Активность на платформе',
  }[name] || name
}

function toggleSaved(rid: string) {
  workspace.saved = workspace.saved.includes(rid)
    ? workspace.saved.filter(value => value !== rid)
    : [...workspace.saved, rid]
  notify(workspace.saved.includes(rid) ? 'Добавлено в сохранённое' : 'Удалено из сохранённого')
}
function decline(rid: string) {
  if (!workspace.declined.includes(rid)) workspace.declined.push(rid)
  notify('Возможность скрыта')
  router.push('/opportunities')
}
async function explainProposal(proposal: Proposal) {
  const matchId = proposal.matchId
  if (!matchId || matchExplanations.value[matchId]) return
  explainingMatch.value = matchId
  apiError.value = ''
  try {
    const result = await platformApi.explainMatch(matchId)
    matchExplanations.value[matchId] = { text: result.explanation, demo: !!result.demo }
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось получить объяснение.'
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

async function saveProfile() {
  apiError.value = ''
  try {
    if (isDeveloper.value) {
      await platformApi.updateExecutorProfile(workspace.executorProfileId, {
        headline: workspace.profile.specialty,
        description: workspace.profile.expertise,
        specialization: workspace.profile.specialty,
        experience_years: Number.parseInt(workspace.profile.experience.match(/\d+/)?.[0] || '0', 10),
        availability: 'available',
        legal_form: '',
        level: executorDetail.value?.level || 'specialist',
        mentor_id: executorDetail.value?.mentor_id || '',
      })
    } else {
      await platformApi.updateCompany(workspace.companyId, {
        name: workspace.profile.company,
        industry: workspace.profile.industry,
        description: workspace.profile.description,
      })
    }
    notify('Профиль сохранён')
  } catch (error) {
    apiError.value = error instanceof Error ? error.message : 'Не удалось сохранить профиль.'
  }
}
function statusText(r: Request) {
  return r.status === 'selected' ? 'Исполнитель выбран' : r.status === 'review' ? 'Подбор / ответы' : 'Открыт'
}
</script>
<template>
  <div class="page-wrap">
    <div v-if="apiError" class="surface empty-block" role="alert">
      <p>{{ apiError }}</p>
    </div>
    <p v-if="isLoading" role="status">Загружаем данные с сервера…</p>
    <template v-if="page === 'dashboard' && !isDeveloper">
      <div class="page-intro"><div><span class="eyebrow">РАБОЧЕЕ ПРОСТРАНСТВО</span><h1>Добрый день<span v-if="workspace.profile.company">, {{ workspace.profile.company }}</span></h1><p>Здесь собраны ваши задачи, предложения специалистов и следующие шаги.</p></div><RouterLink class="button primary" :class="{ 'dashboard-primary-action': !relevantProposals.length }" to="/new-request"><AppIcon name="plus" :size="18" /> Новый запрос</RouterLink></div>
      <div class="summary-grid"><div class="summary-card"><span>Активные запросы</span><strong>{{ requests.length }}</strong><small>Задачи вашего бизнеса</small></div><div class="summary-card"><span>Предложения</span><strong>{{ relevantProposals.length }}</strong><small>Подходы специалистов</small></div><div class="summary-card"><span>Ожидают решения</span><strong>{{ relevantProposals.filter(p => p.status === 'pending').length }}</strong><small>Можно сравнить сейчас</small></div></div>
      <div class="dashboard-grid"><section class="surface main-surface"><div class="section-heading"><div><span class="eyebrow">ВАШИ ПРОЕКТЫ</span><h2>Запросы в работе</h2></div><RouterLink class="subtle-link" to="/requests">Все запросы <AppIcon name="arrow" :size="16" /></RouterLink></div><RouterLink v-for="r in requests.slice(0, 3)" :key="r.id" class="project-row" :to="`/request/${r.id}`"><span class="project-icon"><AppIcon name="briefcase" /></span><span class="project-row-main"><strong>{{ r.title }}</strong><small>{{ r.category }} · {{ r.posted }}</small></span><span class="status" :class="r.status">{{ statusText(r) }}</span><AppIcon name="arrow" :size="17" /></RouterLink><div v-if="!requests.length" class="empty-block"><p>Пока нет запросов. Опишите первую задачу, чтобы получить предложения.</p><RouterLink class="button primary" to="/new-request">Создать запрос</RouterLink></div></section><aside class="surface next-card"><span class="eyebrow">СЛЕДУЮЩИЙ ШАГ</span><div class="next-symbol"><AppIcon :name="relevantProposals.length ? 'file' : 'plus'" :size="27" /></div><h2>{{ relevantProposals.length ? 'Сравните подходы' : 'Опишите задачу' }}</h2><p>{{ relevantProposals.length ? 'У вас есть предложения. Посмотрите, как специалисты планируют решить проблему и какой результат обещают.' : 'Расскажите о проблеме обычными словами. Детали можно уточнить вместе со специалистом.' }}</p><RouterLink class="button dark" :class="{ 'redundant-action': !relevantProposals.length }" :to="relevantProposals.length ? '/proposals' : '/new-request'">{{ relevantProposals.length ? 'Смотреть предложения' : 'Создать запрос' }} <AppIcon name="arrow" :size="17" /></RouterLink></aside></div>
    </template>

    <template v-else-if="page === 'dashboard' && isDeveloper"><div class="page-intro"><div><span class="eyebrow">ПРОФЕССИОНАЛЬНОЕ ПРОСТРАНСТВО</span><h1>Новые возможности для вас</h1><p>Изучайте задачи бизнеса и предлагайте решения там, где ваш опыт действительно подходит.</p></div><RouterLink class="button primary" to="/opportunities">Смотреть возможности <AppIcon name="arrow" :size="17" /></RouterLink></div><div class="summary-grid"><div class="summary-card"><span>Открытые запросы</span><strong>{{ workspace.requests.filter(r => r.status !== 'selected').length }}</strong><small>Доступны для изучения</small></div><div class="summary-card"><span>Мои предложения</span><strong>{{ ownProposals.length }}</strong><small>Отправлены заказчикам</small></div><div class="summary-card"><span>Сохранено</span><strong>{{ workspace.saved.length }}</strong><small>Вернуться позже</small></div></div><div class="dashboard-grid"><section class="surface main-surface"><div class="section-heading"><div><span class="eyebrow">АКТУАЛЬНОЕ</span><h2>Открытые запросы</h2></div><RouterLink class="subtle-link" to="/opportunities">Все возможности <AppIcon name="arrow" :size="16" /></RouterLink></div><RouterLink v-for="r in visibleRequests.slice(0, 3)" :key="r.id" class="project-row" :to="`/opportunity/${r.id}`"><span class="project-icon"><AppIcon name="briefcase" /></span><span class="project-row-main"><strong>{{ r.title }}</strong><small>{{ r.company }} · {{ r.category }}</small></span><span class="row-budget">{{ r.budget }}</span><AppIcon name="arrow" :size="17" /></RouterLink></section><aside class="surface next-card"><span class="eyebrow">ВАШ ПРОФИЛЬ</span><div class="next-symbol"><AppIcon name="user" :size="27" /></div><h2>Расскажите о подходе</h2><p>Заказчики оценивают не только инструменты. Покажите, какие задачи вы решаете и как работаете с бизнесом.</p><RouterLink class="button dark" to="/profile">Открыть профиль <AppIcon name="arrow" :size="17" /></RouterLink></aside></div></template>

    <template v-else-if="page === 'requests' || page === 'opportunities' || page === 'saved'"><div class="page-intro"><div><span class="eyebrow">{{ isDeveloper ? 'ПОИСК ПРОЕКТОВ' : 'ВАШИ ПРОЕКТЫ' }}</span><h1>{{ page === 'saved' ? 'Сохранённое' : isDeveloper ? 'Возможности' : 'Мои запросы' }}</h1><p>{{ isDeveloper ? 'Изучите контекст бизнеса, требования и ожидаемый результат.' : 'Отслеживайте задачи и предложения в одном месте.' }}</p></div><RouterLink v-if="!isDeveloper" class="button primary" to="/new-request"><AppIcon name="plus" :size="18" /> Новый запрос</RouterLink></div><div class="list-tools"><div class="search-field"><AppIcon name="search" :size="19" /><input v-model="query" aria-label="Поиск запросов" placeholder="Поиск по задачам и компаниям" /></div><div class="filter-pills"><button v-for="c in categories" :key="c" :class="{ active: category === c }" @click="category = c">{{ c }}</button></div></div><div class="request-grid"><template v-for="r in visibleRequests" :key="r.id"><article v-if="page !== 'saved' || workspace.saved.includes(r.id)" class="surface request-card"><div class="card-top"><span class="eyebrow">{{ isDeveloper ? r.company : r.category }}</span><button v-if="isDeveloper" class="icon-button save-button" :class="{ selected: workspace.saved.includes(r.id) }" :aria-label="workspace.saved.includes(r.id) ? 'Удалить из сохранённого' : 'Сохранить'" @click="toggleSaved(r.id)"><AppIcon name="bookmark" :size="19" /></button><span v-else class="status" :class="r.status">{{ statusText(r) }}</span></div><h2>{{ r.title }}</h2><p>{{ r.problem }}</p><div class="tag-row"><span v-for="tag in r.tags" :key="tag">{{ tag }}</span></div><div class="card-foot"><span><AppIcon name="clock" :size="16" /> {{ r.timeline }}</span><RouterLink class="subtle-link" :to="`/${isDeveloper ? 'opportunity' : 'request'}/${r.id}`">Подробнее <AppIcon name="arrow" :size="16" /></RouterLink></div></article></template></div><div v-if="page === 'saved' && !workspace.saved.length" class="surface empty-block"><h2>Пока ничего не сохранено</h2><p>Добавляйте интересные возможности, чтобы вернуться к ним позже.</p><RouterLink class="button primary" to="/opportunities">Смотреть возможности</RouterLink></div><div v-else-if="!visibleRequests.length" class="surface empty-block"><h2>Ничего не найдено</h2><p>Попробуйте изменить поиск или фильтр.</p></div></template>

    <template v-else-if="page === 'new-request' && !isDeveloper">
      <div class="page-intro narrow"><div><RouterLink class="back-link" to="/requests"><AppIcon name="back" :size="17" /> К запросам</RouterLink><span class="eyebrow">НОВЫЙ ЗАПРОС</span><h1>Расскажите о задаче</h1><p>Помощник задаст несколько вопросов и соберёт черновик, который вы проверите перед публикацией.</p></div></div>
      <div class="request-chat-layout">
        <section class="surface request-chat" aria-label="Диалог о задаче">
          <div class="chat-top"><span class="chat-avatar"><AppIcon name="spark" :size="20" /></span><div><strong>{{ selectedChat ? selectedChat.title : 'Помощник VECTOR' }}</strong><small>{{ selectedChat ? `Опубликовано ${chatDate(selectedChat.startedAt)}` : 'Помогает сформулировать задачу' }}</small></div><span v-if="!selectedChat" class="chat-progress">{{ Math.min(chatStage, diagnosticQuestions.length) }} / {{ diagnosticQuestions.length }}</span></div>
          <div ref="chatLog" class="conversation" aria-live="polite"><div v-for="(message, index) in chatMessages" :key="index" class="chat-message" :class="message.from"><span v-if="message.from === 'assistant'" class="chat-avatar small"><AppIcon name="spark" :size="14" /></span><div class="chat-message-body"><div class="chat-message-meta"><strong>{{ message.from === 'assistant' ? 'VECTOR' : 'Вы' }}</strong><time :datetime="message.time">{{ chatTime(message.time) }}</time></div><div class="chat-bubble"><p>{{ message.text }}</p></div></div></div><div v-if="chatBusy && !selectedChat" class="chat-message assistant"><span class="chat-avatar small"><AppIcon name="spark" :size="14" /></span><div class="chat-message-body"><div class="chat-message-meta"><strong>VECTOR</strong><span>печатает…</span></div><div class="chat-bubble chat-typing" role="status" aria-label="Помощник готовит ответ"><i></i><i></i><i></i></div></div></div></div>
          <form v-if="!selectedChat && !chatComplete && chatStage < diagnosticQuestions.length" class="chat-composer" @submit.prevent="sendChat"><div class="chat-input-wrap"><label class="sr-only" for="request-chat-answer">Ваш ответ</label><textarea id="request-chat-answer" v-model="chatInput" rows="2" :disabled="chatBusy" placeholder="Напишите ответ своими словами" @keydown.enter.exact.prevent="sendChat"></textarea><small>Enter — отправить · Shift+Enter — новая строка</small></div><button class="button primary" type="submit" :disabled="!chatInput.trim() || chatBusy" aria-label="Отправить сообщение"><AppIcon name="send" :size="17" /><span>Отправить</span></button></form>
          <button v-else-if="!selectedChat && !chatComplete" class="button primary" type="button" :disabled="chatBusy" @click="retryFinishDiagnostic">Завершить диагностику <AppIcon name="arrow" :size="17" /></button>
          <div v-else-if="selectedChat" class="chat-finished"><AppIcon name="check" :size="18" /> Запрос опубликован. <RouterLink :to="`/request/${selectedChat.requestId}`">Открыть запрос</RouterLink></div>
          <div v-else-if="chatComplete" class="chat-finished"><AppIcon name="check" :size="18" /> Диагностика завершена. Проверьте черновик перед публикацией.</div>
        </section>
        <aside class="surface chat-context"><span class="eyebrow">ДИАЛОГИ</span><h2>История запросов</h2><button class="chat-history-item" :class="{ active: !selectedChat }" type="button" @click="openChat(null)"><strong>Новый запрос</strong><small>{{ chatStage ? `В работе · ${chatStage} из ${diagnosticQuestions.length}` : 'Начните с описания проблемы' }}</small></button><button v-for="session in workspace.chatHistory" :key="session.id" class="chat-history-item" :class="{ active: selectedChatId === session.id }" type="button" @click="openChat(session.id)"><strong>{{ session.title }}</strong><small>{{ chatDate(session.startedAt) }}</small></button><p v-if="!workspace.chatHistory.length" class="chat-history-empty">После публикации запроса его диалог появится здесь.</p></aside>
      </div>
      <form v-if="chatComplete && !selectedChat" class="surface chat-review" @submit.prevent="publish"><div class="section-heading"><div><span class="eyebrow">ПЕРЕД ПУБЛИКАЦИЕЙ</span><h2>Проверьте черновик запроса</h2></div></div><p>Вы можете изменить текст, сроки и бюджет. Запрос станет виден специалистам после вашего подтверждения.</p><div v-if="diagResult" class="content-block"><span>РЕЗУЛЬТАТ ДИАГНОСТИКИ</span><p v-if="diagResult.identified_problem"><strong>Выявленная проблема:</strong> {{ diagResult.identified_problem }}</p><p v-if="diagResult.proposed_solution"><strong>Предлагаемое решение:</strong> {{ diagResult.proposed_solution }}</p><p v-if="diagResult.ai_fit"><strong>Применимость ИИ:</strong> {{ diagResult.ai_fit }}</p><p v-if="diagResult.complexity"><strong>Сложность:</strong> {{ diagResult.complexity }}</p><p v-if="Array.isArray(diagResult.risks) && diagResult.risks.length"><strong>Риски:</strong> {{ diagResult.risks.join('; ') }}</p><p v-if="diagResult.economic_assessment &amp;&amp; Array.isArray(diagResult.economic_assessment.assumptions)" class="demo-note">{{ diagResult.economic_assessment.assumptions.join(' ') }}</p><p v-if="diagSource === 'demo' || diagResult.demo" class="demo-note">Демонстрационный режим: результат сформирован резервным модулем, а не внешней ИИ-моделью.</p></div><div class="chat-review-fields"><label>Название запроса <input v-model="draft.title" required maxlength="100" /></label><label>Что сейчас не работает? <textarea v-model="draft.problem" required rows="3"></textarea></label><label>Как устроен процесс сейчас? <textarea v-model="draft.process" required rows="3"></textarea></label><label>Ожидаемый результат <textarea v-model="draft.outcome" required rows="3"></textarea></label><div class="field-row"><label>Направление <select v-model="draft.category"><option>Клиентский сервис</option><option>Продажи</option><option>Операции</option><option>Другое</option></select></label><label>Срок <input v-model="draft.timeline" required /></label></div><label>Ориентир бюджета <input v-model="draft.budget" placeholder="Например, 250–400 тыс. ₽" /></label><label class="check-line"><input v-model="draft.isMicrotask" type="checkbox" /> Микрозадача для начинающего специалиста (ограниченный объём, возможен наставник)</label><label>Обязательные навыки для подбора <select v-model="requiredSkills" multiple required><option v-for="skill in availableSkills" :key="skill.skill_id" :value="skill.skill_id">{{ skill.name }}</option></select></label><small>Навыки сопоставляются с профилями исполнителей каталога.</small><div class="content-block"><span>KPI ДЛЯ БУДУЩЕГО ПИЛОТА</span><div v-for="(kpi, kpiIndex) in kpiRows" :key="kpiIndex" class="field-row"><label>Название KPI <input v-model="kpi.name" placeholder="Например, время ответа" /></label><label>Ед. изм. <input v-model="kpi.unit" placeholder="минуты, %, шт." /></label><label>Базовое значение <input v-model="kpi.baseline" type="number" step="any" placeholder="Необязательно" /></label><label>Целевое значение <input v-model="kpi.target" type="number" step="any" placeholder="Обязательно" /></label><label>Направление <select v-model="kpi.direction"><option value="increase">Рост</option><option value="decrease">Снижение</option></select></label><button class="button quiet" type="button" @click="kpiRows.splice(kpiIndex, 1)">Удалить</button></div><button class="button quiet" type="button" @click="addKpiRow">Добавить KPI</button><small>Для запуска пилота у каждого KPI нужны название, единица измерения и целевое значение.</small></div></div><div class="form-actions"><RouterLink class="button quiet" to="/requests">Вернуться к запросам</RouterLink><button class="button primary" type="submit" :disabled="isLoading">Опубликовать задачу <AppIcon name="arrow" :size="17" /></button></div></form>
    </template>

    <template v-else-if="(page === 'request' || page === 'opportunity') && currentRequest">
      <div class="page-intro detail-intro">
        <div><RouterLink class="back-link" :to="isDeveloper ? '/opportunities' : '/requests'"><AppIcon name="back" :size="17" /> {{ isDeveloper ? 'К возможностям' : 'К запросам' }}</RouterLink><span class="eyebrow">{{ currentRequest.category }} · {{ currentRequest.posted }}</span><h1>{{ currentRequest.title }}</h1><p>{{ currentRequest.company }} · {{ currentRequest.industry }}</p></div>
        <span class="status" :class="currentRequest.status">{{ statusText(currentRequest) }}</span>
      </div>
      <div class="detail-grid">
        <div class="detail-main">
          <section class="surface content-section">
            <h2>О бизнесе и задаче</h2>
            <div class="content-block"><span>ПРОБЛЕМА</span><p>{{ currentRequest.problem }}</p></div>
            <div v-if="currentRequest.process" class="content-block"><span>ТЕКУЩИЙ ПРОЦЕСС</span><p>{{ currentRequest.process }}</p></div>
            <div v-if="currentRequest.outcome" class="content-block"><span>ЖЕЛАЕМЫЙ РЕЗУЛЬТАТ</span><p>{{ currentRequest.outcome }}</p></div>
          </section>
          <section v-if="!isDeveloper" class="surface content-section">
            <div class="section-heading"><div><span class="eyebrow">ПОДБОР</span><h2>Подходящие специалисты</h2></div><RouterLink v-if="requestProposals.length > 1" class="subtle-link" :to="`/compare/${currentRequest.id}`">Сравнить <AppIcon name="arrow" :size="16" /></RouterLink></div>
            <div v-if="requestProposals.length" class="proposal-list">
              <article v-for="proposal in requestProposals" :key="proposal.id" class="proposal-row">
                <div class="proposal-person"><span class="person-avatar" :class="developerFor(proposal.developerId).color">{{ developerFor(proposal.developerId).initials }}</span><div><strong>{{ developerFor(proposal.developerId).name }}</strong><small>{{ developerFor(proposal.developerId).title }}</small></div></div>
                <p>{{ proposal.approach }}</p><p v-if="matchExplanations[proposal.matchId]" class="demo-note"><strong>Почему этот исполнитель:</strong> {{ matchExplanations[proposal.matchId].text }}<template v-if="matchExplanations[proposal.matchId].demo"> (демо-режим)</template></p>
                <div class="proposal-meta"><span>{{ proposal.duration }}</span><strong>{{ proposal.price }}</strong><span v-if="proposal.status === 'selected'" class="status selected">Выбран</span></div>
                <div class="proposal-actions"><button v-if="!isDeveloper" class="button quiet" type="button" :disabled="explainingMatch === proposal.matchId" @click="explainProposal(proposal)">{{ explainingMatch === proposal.matchId ? 'Думаю…' : 'Объяснить ИИ' }}</button><RouterLink class="button quiet" :to="`/specialist/${proposal.developerId}`">Профиль</RouterLink><button v-if="proposal.status === 'accepted' && currentRequest.status !== 'selected'" class="button outline" @click="selectProposal(proposal)">Выбрать специалиста</button><span v-else-if="proposal.status === 'pending'" class="status">Ожидает ответа</span></div>
              </article>
            </div>
            <div v-else class="empty-block"><p>Подходящих специалистов пока нет. Matching учитывает навыки и подтверждённые данные профилей.</p></div>
          </section>
          <section v-else class="surface content-section">
            <h2>Приглашение</h2>
            <p v-if="currentInvitation">Вы получили персональное приглашение по результатам matching. {{ currentInvitation.approach }}</p>
            <p v-else>На эту задачу пока нет приглашения для вашего профиля.</p>
            <div v-if="currentInvitation?.status === 'pending'" class="form-actions"><button class="button quiet" type="button" @click="respondToInvitation('decline')">Отклонить</button><button class="button primary" type="button" @click="respondToInvitation('accept')">Принять приглашение <AppIcon name="arrow" :size="17" /></button></div>
            <span v-else-if="currentInvitation?.status === 'accepted'" class="status selected">Приглашение принято · ожидается решение заказчика</span>
            <span v-else-if="currentInvitation?.status === 'selected'" class="status selected">Вы выбраны для проекта</span>
          </section>
          <section v-if="!isDeveloper" class="surface content-section">
            <div class="section-heading"><div><span class="eyebrow">БЕЗОПАСНЫЙ ПИЛОТ</span><h2>Пилотное внедрение</h2></div></div>
            <template v-if="currentRequest.status === 'selected' && !currentPilot">
              <p>Исполнитель выбран. Запустите ограниченный пилот с согласованной стоимостью — KPI уже зафиксированы в задаче.</p>
              <div class="field-row"><label>Согласованная стоимость пилота <input v-model="pilotAmount[currentRequest.id]" type="number" min="1" step="0.01" placeholder="Сумма" /></label></div>
              <label class="check-line"><input v-model="pilotNdaRequired[currentRequest.id]" type="checkbox" /> Требуется соглашение о конфиденциальности (NDA)</label>
              <div class="form-actions"><button class="button primary" type="button" :disabled="isLoading" @click="createPilot">Запустить пилот <AppIcon name="arrow" :size="17" /></button></div>
            </template>
            <template v-else-if="currentPilot">
              <div class="proposal-meta"><span class="status" :class="{ selected: currentPilot.status === 'ACCEPTED' }">{{ pilotStatusText(currentPilot.status) }}</span><strong>{{ money(currentPilot.agreed_amount, currentPilot.currency) }}</strong></div>
              <p class="demo-note">Демонстрационная эскроу-модель: средства {{ escrowStatusText(currentPilot.simulated_escrow.status) }}. Реальные платежи не проводятся.</p>
              <div v-if="pilotAgreements[currentPilot.id] || currentPilot.nda_required" class="content-block"><span>NDA</span><p v-if="pilotAgreements[currentPilot.id]">Статус: {{ ndaStatusText(pilotAgreements[currentPilot.id]) }}</p><p v-else>Требуется подтверждение NDA обеими сторонами.</p><template v-if="!['ACCEPTED', 'CANCELLED'].includes(currentPilot.status) && pilotAgreements[currentPilot.id] && !myNdaAccepted(currentPilot)"><div class="field-row"><label>Реквизиты документа <input v-model="pilotNdaDoc[currentPilot.id]" placeholder="Необязательно" /></label></div><div class="form-actions"><button class="button quiet" type="button" @click="acceptNda(currentPilot)">Подтвердить NDA</button></div></template><p v-else-if="currentPilot.nda_accepted || pilotAgreements[currentPilot.id]?.status === 'ACCEPTED'" class="demo-note">NDA подтверждено обеими сторонами.</p></div>
              <div v-if="pilotEvents[currentPilot.id]?.length" class="content-block"><span>ИСТОРИЯ ПИЛОТА</span><ul class="kpi-list"><li v-for="event in pilotEvents[currentPilot.id]" :key="event.id"><strong>{{ pilotEventText(event) }}</strong><small>{{ new Date(event.created_at).toLocaleString('ru-RU') }}</small></li></ul></div>
              <div v-if="currentPilot.kpi_snapshot?.length" class="content-block"><span>KPI пилота</span><ul class="kpi-list"><li v-for="kpi in currentPilot.kpi_snapshot" :key="kpi.name"><strong>{{ kpi.name }}</strong><span v-if="kpi.baseline != null || kpi.target != null">: {{ kpi.baseline ?? '—' }} → {{ kpi.target ?? '—' }} {{ kpi.unit || '' }}</span><span v-if="pilotKpiActual(currentPilot, kpi.name) != null"> · факт: {{ pilotKpiActual(currentPilot, kpi.name) }}</span></li></ul></div>
              <p v-if="currentPilot.customer_note" class="demo-note">Комментарий: {{ currentPilot.customer_note }}</p>
              <p v-if="currentPilot.status === 'REVISION_REQUESTED'">Исполнитель дорабатывает результат по вашему комментарию.</p>
              <p v-else-if="currentPilot.status === 'ACCEPTED'">Результат принят. Подтверждение зафиксировано и повлияет на Trust Score исполнителя.</p>
              <p v-else-if="currentPilot.status === 'CANCELLED'">Пилот отменён.</p>
              <div v-if="currentPilot.status === 'ACCEPTED'" class="content-block"><span>ОТЗЫВ</span><template v-if="!reviewDone[currentPilot.id]"><p>{{ isDeveloper ? 'Оцените заказчика — отзыв зафиксирует репутацию по проекту.' : 'Оцените исполнителя — отзыв будет виден в его профиле.' }}</p><div class="field-row"><label>Оценка <select v-model.number="reviewRating[currentPilot.id]"><option :value="0" disabled>Выберите</option><option v-for="n in 5" :key="n" :value="n">{{ n }}</option></select></label></div><label>Комментарий <textarea v-model="reviewText[currentPilot.id]" rows="2" placeholder="Что получилось хорошо, что можно улучшить"></textarea></label><div class="form-actions"><button class="button quiet" type="button" @click="submitReview(currentPilot)">Отправить отзыв</button></div></template><p v-else class="demo-note">Спасибо! Ваш отзыв опубликован.</p></div>
              <template v-if="currentPilot.status === 'SUBMITTED'">
                <div class="field-row"><label>Комментарий к решению <input v-model="pilotNote[currentPilot.id]" placeholder="Необязательно для принятия" /></label></div>
                <label class="check-line"><input v-model="pilotNda[currentPilot.id]" type="checkbox" /> Стороны подтверждают соблюдение условий конфиденциальности (NDA)</label>
                <div class="field-row" v-if="currentPilot.deadline_exception_reason !== 'CUSTOMER_DELAY' && currentPilot.deadline_exception_reason !== 'SCOPE_CHANGE'"><label>Исключение по сроку <select v-model="pilotException[currentPilot.id]"><option value="NONE">Нет</option><option value="CUSTOMER_DELAY">Задержка на стороне заказчика</option><option value="SCOPE_CHANGE">Согласованное изменение объёма</option></select></label></div>
                <div class="form-actions"><button class="button quiet" type="button" @click="decidePilotAction('cancel')">Отменить пилот</button><button class="button quiet" type="button" @click="decidePilotAction('revise')">На доработку</button><button class="button primary" type="button" @click="decidePilotAction('accept')">Принять результат <AppIcon name="check" :size="17" /></button></div>
              </template>
            </template>
            <p v-else>Пилот появится после выбора исполнителя.</p>
          </section>
          <section v-else class="surface content-section">
            <div class="section-heading"><div><span class="eyebrow">ВАШ ПИЛОТ</span><h2>Выполнение</h2></div></div>
            <template v-if="currentPilot">
              <div class="proposal-meta"><span class="status" :class="{ selected: currentPilot.status === 'ACCEPTED' }">{{ pilotStatusText(currentPilot.status) }}</span><strong>{{ money(currentPilot.agreed_amount, currentPilot.currency) }}</strong></div>
              <p class="demo-note">Демонстрационная эскроу-модель: средства {{ escrowStatusText(currentPilot.simulated_escrow.status) }}. Реальные платежи не проводятся.</p>
              <div v-if="pilotAgreements[currentPilot.id] || currentPilot.nda_required" class="content-block"><span>NDA</span><p v-if="pilotAgreements[currentPilot.id]">Статус: {{ ndaStatusText(pilotAgreements[currentPilot.id]) }}</p><p v-else>Требуется подтверждение NDA обеими сторонами.</p><template v-if="!['ACCEPTED', 'CANCELLED'].includes(currentPilot.status) && pilotAgreements[currentPilot.id] && !myNdaAccepted(currentPilot)"><div class="field-row"><label>Реквизиты документа <input v-model="pilotNdaDoc[currentPilot.id]" placeholder="Необязательно" /></label></div><div class="form-actions"><button class="button quiet" type="button" @click="acceptNda(currentPilot)">Подтвердить NDA</button></div></template><p v-else-if="currentPilot.nda_accepted || pilotAgreements[currentPilot.id]?.status === 'ACCEPTED'" class="demo-note">NDA подтверждено обеими сторонами.</p></div>
              <div v-if="pilotEvents[currentPilot.id]?.length" class="content-block"><span>ИСТОРИЯ ПИЛОТА</span><ul class="kpi-list"><li v-for="event in pilotEvents[currentPilot.id]" :key="event.id"><strong>{{ pilotEventText(event) }}</strong><small>{{ new Date(event.created_at).toLocaleString('ru-RU') }}</small></li></ul></div>
              <p v-if="currentPilot.customer_note" class="demo-note">Комментарий заказчика: {{ currentPilot.customer_note }}</p>
              <template v-if="['ACTIVE', 'REVISION_REQUESTED'].includes(currentPilot.status)">
                <div v-if="currentPilot.kpi_snapshot?.length" class="content-block"><span>Введите фактические значения KPI</span><div v-for="kpi in currentPilot.kpi_snapshot" :key="kpi.name" class="field-row"><label>{{ kpi.name }} <small>цель: {{ kpi.target ?? '—' }} {{ kpi.unit || '' }}</small><input v-model="kpiInputs[currentPilot.id][kpi.name]" type="number" step="any" placeholder="Фактическое значение" /></label></div></div>
                <div class="form-actions"><button class="button primary" type="button" :disabled="isLoading" @click="submitPilotResults">Передать результат заказчику <AppIcon name="arrow" :size="17" /></button></div>
              </template>
              <p v-else-if="currentPilot.status === 'SUBMITTED'">Результат передан заказчику и ожидает проверки.</p>
              <p v-else-if="currentPilot.status === 'ACCEPTED'">Пилот принят заказчиком. Проект завершён.</p>
              <p v-else-if="currentPilot.status === 'CANCELLED'">Пилот отменён.</p>
              <div v-if="currentPilot.status === 'ACCEPTED'" class="content-block"><span>ОТЗЫВ</span><template v-if="!reviewDone[currentPilot.id]"><p>{{ isDeveloper ? 'Оцените заказчика — отзыв зафиксирует репутацию по проекту.' : 'Оцените исполнителя — отзыв будет виден в его профиле.' }}</p><div class="field-row"><label>Оценка <select v-model.number="reviewRating[currentPilot.id]"><option :value="0" disabled>Выберите</option><option v-for="n in 5" :key="n" :value="n">{{ n }}</option></select></label></div><label>Комментарий <textarea v-model="reviewText[currentPilot.id]" rows="2" placeholder="Что получилось хорошо, что можно улучшить"></textarea></label><div class="form-actions"><button class="button quiet" type="button" @click="submitReview(currentPilot)">Отправить отзыв</button></div></template><p v-else class="demo-note">Спасибо! Ваш отзыв опубликован.</p></div>
            </template>
            <p v-else>Пилот будет создан заказчиком после выбора вас исполнителем.</p>
          </section>
        </div>
        <aside class="detail-side">
          <section class="surface facts-card">
            <span class="eyebrow">УСЛОВИЯ ПРОЕКТА</span>
            <div class="fact"><span>Бюджет</span><strong>{{ currentRequest.budget }}</strong></div>
            <div class="fact"><span>Срок</span><strong>{{ currentRequest.timeline }}</strong></div>
            <div class="fact"><span>Направление</span><strong>{{ currentRequest.category }}</strong></div>
            <template v-if="isDeveloper"><div class="side-actions"><button class="text-button" @click="toggleSaved(currentRequest.id)"><AppIcon name="bookmark" :size="17" /> {{ workspace.saved.includes(currentRequest.id) ? 'Сохранено' : 'Сохранить' }}</button><button class="text-button" @click="decline(currentRequest.id)"><AppIcon name="close" :size="17" /> Не подходит</button></div></template>
            <RouterLink v-else-if="requestProposals.length > 1" class="button dark full" :to="`/compare/${currentRequest.id}`">Сравнить специалистов <AppIcon name="arrow" :size="17" /></RouterLink>
          </section>
          <section class="surface company-card"><span class="eyebrow">КОМПАНИЯ</span><div class="company-logo">{{ currentRequest.company.slice(0, 1) }}</div><h3>{{ currentRequest.company }}</h3><p>{{ currentRequest.industry }}</p><p v-if="!isDeveloper && currentRequest.company === workspace.profile.company">{{ workspace.profile.description }}</p></section>
        </aside>
      </div>
    </template>

    <template v-else-if="page === 'proposals' || page === 'my-proposals'"><div class="page-intro"><div><span class="eyebrow">{{ isDeveloper ? 'ВАШИ ОТКЛИКИ' : 'ВЫБОР РЕШЕНИЯ' }}</span><h1>{{ isDeveloper ? 'Мои предложения' : 'Предложения' }}</h1><p>{{ isDeveloper ? 'Следите за предложениями, которые отправили заказчикам.' : 'Изучите подходы специалистов и выберите подходящее решение.' }}</p></div></div><div class="proposal-index"><article v-for="p in (isDeveloper ? ownProposals : relevantProposals)" :key="p.id" class="surface proposal-index-card"><div class="proposal-person"><span class="person-avatar" :class="developerFor(p.developerId).color">{{ developerFor(p.developerId).initials }}</span><div><strong>{{ isDeveloper ? workspace.requests.find(r => r.id === p.requestId)?.company : developerFor(p.developerId).name }}</strong><small>{{ isDeveloper ? workspace.requests.find(r => r.id === p.requestId)?.title : developerFor(p.developerId).title }}</small></div></div><h2>{{ workspace.requests.find(r => r.id === p.requestId)?.title }}</h2><p>{{ p.approach }}</p><div class="proposal-index-foot"><span>{{ p.duration }} · {{ p.price }}</span><RouterLink class="subtle-link" :to="`/${isDeveloper ? 'opportunity' : 'request'}/${p.requestId}`">Открыть запрос <AppIcon name="arrow" :size="16" /></RouterLink></div></article></div><div v-if="!(isDeveloper ? ownProposals : relevantProposals).length" class="surface empty-block"><h2>Пока нет предложений</h2><p>{{ isDeveloper ? 'Изучите доступные запросы и отправьте первый отклик.' : 'Предложения появятся, когда специалисты откликнутся на ваши запросы.' }}</p><RouterLink class="button primary" :to="isDeveloper ? '/opportunities' : '/requests'">{{ isDeveloper ? 'Смотреть возможности' : 'Мои запросы' }}</RouterLink></div></template>

    <template v-else-if="page === 'compare' && currentRequest">
      <div class="page-intro"><div><RouterLink class="back-link" :to="`/request/${currentRequest.id}`"><AppIcon name="back" :size="17" /> К запросу</RouterLink><span class="eyebrow">СРАВНЕНИЕ</span><h1>Сравните специалистов</h1><p>{{ currentRequest.title }}</p></div></div>
      <div class="compare-select"><span>Выберите до трёх специалистов:</span><label v-for="proposal in requestProposals" :key="proposal.id"><input type="checkbox" :checked="compareIds.includes(proposal.id)" @change="toggleCompare(proposal.id)" />{{ developerFor(proposal.developerId).name }}</label></div>
      <div class="compare-grid">
        <article v-for="proposal in (compareProposals.length ? compareProposals : requestProposals)" :key="proposal.id" class="surface compare-card">
          <div class="proposal-person"><span class="person-avatar" :class="developerFor(proposal.developerId).color">{{ developerFor(proposal.developerId).initials }}</span><div><strong>{{ developerFor(proposal.developerId).name }}</strong><small>{{ developerFor(proposal.developerId).title }}</small></div></div>
          <div class="compare-field"><span>ОБЪЯСНЕНИЕ ПОДБОРА</span><p>{{ proposal.approach }}</p></div>
          <div class="compare-field"><span>РЕЗУЛЬТАТ MATCHING</span><p>{{ proposal.outcome }}</p></div>
          <div class="compare-field"><span>ПРОФИЛЬ</span><strong>{{ proposal.duration }} · {{ proposal.price }}</strong></div>
          <RouterLink class="subtle-link" :to="`/specialist/${proposal.developerId}`">Открыть профиль <AppIcon name="arrow" :size="16" /></RouterLink>
          <button v-if="proposal.status === 'accepted' && currentRequest.status !== 'selected'" class="button primary full" @click="selectProposal(proposal)">Выбрать специалиста</button>
          <span v-else-if="proposal.status === 'selected'" class="status selected">Выбран</span>
          <span v-else-if="proposal.status === 'pending'" class="status">Ожидает ответа исполнителя</span>
        </article>
      </div>
    </template>

    <template v-else-if="page === 'specialists'"><div class="page-intro"><div><span class="eyebrow">СООБЩЕСТВО СПЕЦИАЛИСТОВ</span><h1>Специалисты</h1><p>Узнайте об опыте и подходе разработчиков, прежде чем выбрать решение.</p></div></div><div class="people-grid"><article v-for="d in catalog.developers" :key="d.id" class="surface person-card"><span class="person-avatar large" :class="d.color">{{ d.initials }}</span><h2>{{ d.name }}</h2><p class="person-title">{{ d.title }}</p><div class="tag-row"><span v-for="skill in d.skills" :key="skill">{{ skill }}</span></div><p class="person-bio">{{ d.bio }}</p><RouterLink class="subtle-link" :to="`/specialist/${d.id}`">Смотреть профиль <AppIcon name="arrow" :size="16" /></RouterLink></article></div></template>
    <template v-else-if="page === 'specialist'"><div class="page-intro"><div><RouterLink class="back-link" to="/specialists"><AppIcon name="back" :size="17" /> К специалистам</RouterLink><span class="eyebrow">ПРОФИЛЬ СПЕЦИАЛИСТА</span><h1>{{ currentDeveloper.name }}</h1><p>{{ currentDeveloper.title }}</p></div></div><div class="detail-grid"><section class="surface content-section"><div class="profile-heading"><span class="person-avatar extra-large" :class="currentDeveloper.color">{{ currentDeveloper.initials }}</span><div><h2>{{ currentDeveloper.name }}</h2><p>{{ currentDeveloper.title }} · {{ currentDeveloper.location }}</p></div></div><div class="content-block"><span>О СПЕЦИАЛИСТЕ</span><p>{{ currentDeveloper.bio }}</p></div><div v-if="executorDetail?.trust_rating" class="content-block"><span>VECTOR TRUST SCORE</span><p><strong>{{ executorDetail.trust_rating.score == null ? '—' : Math.round(executorDetail.trust_rating.score) }}</strong> · {{ trustStatusText(executorDetail.trust_rating.status) }} · покрытие данных {{ Math.round(executorDetail.trust_rating.data_coverage) }}% · подтверждённых проектов: {{ executorDetail.trust_rating.confirmed_pilot_count }}</p><ul class="kpi-list"><li v-for="criterion in executorDetail.trust_rating.criteria" :key="criterion.name">{{ trustCriterionName(criterion.name) }}: {{ criterion.score == null ? 'недостаточно данных' : Math.round(criterion.score) }} <small>(вес {{ criterion.weight }}%)</small></li></ul></div><div v-if="executorReviews?.summary?.count" class="content-block"><span>ОТЗЫВЫ · {{ executorReviews.summary.count }} · ср. оценка {{ executorReviews.summary.avg_rating != null ? executorReviews.summary.avg_rating.toFixed(1) : '—' }}</span><ul class="kpi-list"><li v-for="review in executorReviews.items" :key="review.id"><strong>{{ review.author.name }}</strong> · {{ review.rating }}/5 <small>{{ new Date(review.created_at).toLocaleDateString('ru-RU') }}</small><p>{{ review.text }}</p></li></ul></div><div v-else-if="executorReviews" class="content-block"><span>ОТЗЫВЫ</span><p>Отзывов пока нет — они появятся после завершённых пилотов.</p></div><div v-if="executorDetail" class="content-block"><span>ЮРИДИЧЕСКИЙ СТАТУС</span><p>{{ executorDetail.legal_form || 'Не указан' }} · {{ executorDetail.legal_verification_status === 'verified' ? 'проверен' : 'не проверен' }}</p></div><div class="content-block"><span>НАВЫКИ И ИНСТРУМЕНТЫ</span><div class="tag-row"><span v-for="skill in currentDeveloper.skills" :key="skill">{{ skill }}</span></div></div></section><aside class="surface facts-card"><span class="eyebrow">КРАТКО</span><div class="fact"><span>Опыт</span><strong>{{ currentDeveloper.experience }}</strong></div><div class="fact"><span>Город</span><strong>{{ currentDeveloper.location }}</strong></div><RouterLink class="button dark full" to="/proposals">Смотреть предложения <AppIcon name="arrow" :size="17" /></RouterLink></aside></div></template>

    <template v-else-if="page === 'profile'"><div class="page-intro"><div><span class="eyebrow">ВАШЕ ПРОСТРАНСТВО</span><h1>{{ isDeveloper ? 'Профессиональный профиль' : 'Профиль компании' }}</h1><p>Информация помогает другой стороне лучше понять ваш контекст.</p></div></div><form class="surface profile-form" @submit.prevent="saveProfile"><template v-if="isDeveloper"><div class="field-row"><label>Имя <input v-model="workspace.profile.name" required /></label><label>Специализация <input v-model="workspace.profile.specialty" required /></label></div><div v-if="executorDetail" class="field-row"><label>Уровень <select v-model="executorDetail.level"><option value="specialist">Специалист</option><option value="junior">Начинающий специалист</option></select></label><label v-if="executorDetail.level === 'junior'">Наставник <select v-model="executorDetail.mentor_id"><option value="">— без наставника —</option><option v-for="m in mentorOptions" :key="m.id" :value="m.id">{{ m.headline || m.id }}</option></select></label></div><label>Технологии и инструменты <input v-model="workspace.profile.tools" required /></label><label>Области экспертизы <textarea v-model="workspace.profile.expertise" rows="4" required></textarea></label><label>Предыдущий опыт <textarea v-model="workspace.profile.experience" rows="4" required></textarea></label><label>Интересующие проекты <textarea v-model="workspace.profile.interests" rows="3" required></textarea></label></template><template v-else><div class="field-row"><label>Компания <input v-model="workspace.profile.company" required /></label><label>Отрасль <input v-model="workspace.profile.industry" required /></label></div><label>Тип бизнеса <input v-model="workspace.profile.businessType" required /></label><label>О компании <textarea v-model="workspace.profile.description" rows="4" required></textarea></label><label>Основные процессы <textarea v-model="workspace.profile.process" rows="4" required></textarea></label><label>Текущие сложности <textarea v-model="workspace.profile.challenge" rows="3" required></textarea></label><label>Цель <textarea v-model="workspace.profile.goal" rows="3" required></textarea></label></template><div class="form-actions"><button class="button primary" type="submit">Сохранить изменения <AppIcon name="check" :size="17" /></button></div></form><section v-if="isDeveloper && executorDetail?.trust_rating" class="surface content-section"><span class="eyebrow">ВАШ TRUST SCORE</span><p><strong>{{ executorDetail.trust_rating.score == null ? '—' : Math.round(executorDetail.trust_rating.score) }}</strong> · {{ trustStatusText(executorDetail.trust_rating.status) }} · покрытие данных {{ Math.round(executorDetail.trust_rating.data_coverage) }}% · подтверждённых проектов: {{ executorDetail.trust_rating.confirmed_pilot_count }}</p><ul class="kpi-list"><li v-for="criterion in executorDetail.trust_rating.criteria" :key="criterion.name">{{ trustCriterionName(criterion.name) }}: {{ criterion.score == null ? 'недостаточно данных' : Math.round(criterion.score) }} <small>(вес {{ criterion.weight }}%)</small></li></ul></section><section v-if="isDeveloper" class="surface content-section"><div class="section-heading"><div><span class="eyebrow">НАВЫКИ</span><h2>Навыки из каталога</h2></div><button class="button quiet" type="button" @click="saveSkills">Сохранить навыки</button></div><div class="tag-row"><label v-for="skill in mySkills" :key="skill.skill_id" class="check-line"><input v-model="mySkillSelection[skill.skill_id]" type="checkbox" /> {{ skill.name }} <small v-if="skill.verified">✓</small></label></div><div v-if="!mySkills.length" class="empty-block"><p>Навыки пока не выбраны.</p></div><div class="field-row"><label>Добавить навык из каталога <select @change="onCatalogSkillChange"><option value="">— выберите —</option><option v-for="skill in availableSkills.filter(s => !mySkills.some(m => m.skill_id === s.skill_id))" :key="skill.skill_id" :value="skill.skill_id">{{ skill.name }}</option></select></label></div></section><section v-if="isDeveloper" class="surface content-section"><div class="section-heading"><div><span class="eyebrow">ПОРТФОЛИО</span><h2>Проекты</h2></div></div><div v-for="project in myProjects" :key="project.id" class="content-block"><span>{{ project.project_status }}</span><p><strong>{{ project.title }}</strong><template v-if="project.industry"> · {{ project.industry }}</template></p><p v-if="project.description">{{ project.description }}</p><div v-if="project.technologies?.length" class="tag-row"><span v-for="tech in project.technologies" :key="tech">{{ tech }}</span></div></div><div v-if="!myProjects.length" class="empty-block"><p>Портфолио пока пустое. Проекты учитываются в критериях matching.</p></div><div class="chat-review-fields"><label>Название проекта <input v-model="projectForm.title" maxlength="255" /></label><label>Описание <textarea v-model="projectForm.description" rows="2" maxlength="5000"></textarea></label><div class="field-row"><label>Технологии <input v-model="projectForm.technologies" placeholder="Через запятую" /></label><label>Отрасль <input v-model="projectForm.industry" maxlength="100" /></label></div></div><div class="form-actions"><button class="button quiet" type="button" @click="addProject">Добавить проект</button></div></section><section v-if="isDeveloper" class="surface content-section"><div class="section-heading"><div><span class="eyebrow">ВЕРИФИКАЦИЯ</span><h2>Юридический статус</h2></div></div><p v-if="executorDetail">Статус: {{ executorDetail.verification_status || 'unverified' }} · правовая форма: {{ executorDetail.legal_form || 'не указана' }} · проверка документов: {{ executorDetail.legal_verification_status || 'unverified' }}</p><div class="field-row"><label>Правовая форма <select v-model="legalFormSel"><option value="">Не указана</option><option value="individual">Физическое лицо</option><option value="self_employed">Самозанятый</option><option value="individual_entrepreneur">ИП</option><option value="company">Юридическое лицо</option></select></label></div><div class="form-actions"><button class="button quiet" type="button" @click="submitVerification">Отправить на верификацию</button></div></section><section v-if="!isDeveloper && customerReliability" class="surface content-section"><span class="eyebrow">НАДЁЖНОСТЬ ЗАКАЗЧИКА</span><p><strong>{{ customerReliability.score == null ? '—' : Math.round(customerReliability.score) }}</strong> · {{ trustStatusText(customerReliability.status) }} · покрытие данных {{ Math.round(customerReliability.data_coverage) }}% · принятых пилотов: {{ customerReliability.confirmed_pilot_count }}</p><ul class="kpi-list"><li v-for="criterion in customerReliability.criteria" :key="criterion.name">{{ trustCriterionName(criterion.name) }}: {{ criterion.score == null ? 'недостаточно данных' : Math.round(criterion.score) }} <small>(вес {{ criterion.weight }}%)</small></li></ul><p class="demo-note">Этот рейтинг виден исполнителям: он отражает, как быстро вы принимаете результаты пилотов и насколько взвешенны ваши решения.</p></section></template>
    <template v-else-if="page === 'diagnostics'"><div class="page-intro"><div><span class="eyebrow">ИСТОРИЯ</span><h1>Диагностики</h1><p>Все сессии AI-диагностики вашего аккаунта.</p></div><RouterLink class="button primary" to="/new-request"><AppIcon name="plus" :size="18" /> Новая диагностика</RouterLink></div><div class="proposal-index"><article v-for="item in diagnosticsList" :key="item.id" class="surface proposal-index-card"><div class="proposal-person"><span class="person-avatar sage">Д</span><div><strong>{{ diagnosticTitle(item) }}</strong><small>{{ item.created_at ? new Date(item.created_at).toLocaleDateString('ru-RU') : '' }}<template v-if="item.ai_source === 'demo'"> · демо-режим</template></small></div></div><p>Статус: {{ diagnosticStatusText(item.status) }}</p><div class="proposal-index-foot"><span>{{ item.status }}</span><span class="proposal-actions"><button class="button quiet" type="button" @click="openDiagnostic(item.id)">Открыть</button><button v-if="item.status === 'IN_PROGRESS'" class="button primary" type="button" @click="resumeDiagnostic(item)">Продолжить</button></span></div></article></div><div v-if="!diagnosticsList.length" class="surface empty-block"><h2>Диагностик пока нет</h2><p>Начните новую диагностику, чтобы сформировать запрос.</p><RouterLink class="button primary" to="/new-request">Новая диагностика</RouterLink></div><section v-if="diagnosticDetail" class="surface content-section"><div class="section-heading"><div><span class="eyebrow">ДИАГНОСТИКА</span><h2>{{ diagnosticTitle(diagnosticDetail.diagnostic) }}</h2></div><button class="icon-button" type="button" aria-label="Закрыть" @click="diagnosticDetail = null"><AppIcon name="close" :size="17" /></button></div><div v-for="message in diagnosticDetail.messages" :key="message.id" class="content-block"><span>{{ message.sender_type === 'user' ? 'ВЫ' : 'VECTOR' }}</span><p>{{ message.content }}</p></div></section></template>
    <template v-else-if="page === 'admin' && isAdmin"><div class="page-intro"><div><span class="eyebrow">АДМИНИСТРИРОВАНИЕ</span><h1>Панель платформы</h1><p>Пользователи, задачи, пилоты и модерация.</p></div></div><div v-if="adminStats" class="summary-grid"><div class="summary-card"><span>Пользователи</span><strong>{{ adminStats.users_total }}</strong><small>клиентов: {{ adminStats.customers }} · исполнителей: {{ adminStats.executors }}</small></div><div class="summary-card"><span>Задачи</span><strong>{{ adminStats.tasks_total }}</strong><small>опубликовано: {{ adminStats.tasks_published }}</small></div><div class="summary-card"><span>Пилоты</span><strong>{{ adminStats.pilots_total }}</strong><small>принято: {{ adminStats.pilots_accepted }}</small></div><div class="summary-card"><span>События доверия</span><strong>{{ adminStats.trust_events_total }}</strong><small>диагностик: {{ adminStats.diagnostics_total }}</small></div></div><div class="filter-pills"><button :class="{ active: adminTab === 'users' }" @click="adminTab = 'users'">Пользователи</button><button :class="{ active: adminTab === 'tasks' }" @click="adminTab = 'tasks'">Задачи</button><button :class="{ active: adminTab === 'pilots' }" @click="adminTab = 'pilots'">Пилоты</button><button :class="{ active: adminTab === 'ai' }" @click="adminTab = 'ai'">AI-расходы</button></div><template v-if="adminTab === 'users' && adminUsers"><div class="proposal-index"><article v-for="user in adminUsers.items" :key="user.id" class="surface proposal-index-card"><div class="proposal-person"><span class="person-avatar sage">{{ (user.first_name || user.email).slice(0, 1).toUpperCase() }}</span><div><strong>{{ user.first_name || user.email }} {{ user.last_name || '' }}</strong><small>{{ user.email }} · {{ user.role }}</small></div></div><p>Статус: {{ user.status }}</p><div class="proposal-index-foot"><span>{{ new Date(user.created_at).toLocaleDateString('ru-RU') }}</span><span class="proposal-actions"><template v-if="user.role === 'executor'"><button class="button quiet" type="button" @click="moderate(user.id, 'verify')">Верифицировать</button><button class="button quiet" type="button" @click="moderate(user.id, 'reject')">Отклонить</button></template><button v-if="user.status !== 'blocked'" class="button quiet" type="button" @click="moderate(user.id, 'block')">Заблокировать</button><button v-else class="button quiet" type="button" @click="moderate(user.id, 'unblock')">Разблокировать</button></span></div></article></div></template><template v-else-if="adminTab === 'tasks' && adminTasks"><div class="proposal-index"><article v-for="task in adminTasks.items" :key="task.id" class="surface proposal-index-card"><div class="proposal-person"><span class="person-avatar sage">З</span><div><strong>{{ task.title }}</strong><small>{{ task.customer_email }} · {{ task.status }}</small></div></div><p>{{ task.category || '' }} {{ task.industry || '' }}</p><div class="proposal-index-foot"><span>{{ task.currency }} · {{ new Date(task.created_at).toLocaleDateString('ru-RU') }}</span></div></article></div></template><template v-else-if="adminTab === 'pilots' && adminPilots"><div class="proposal-index"><article v-for="pilot in adminPilots.items" :key="pilot.id" class="surface proposal-index-card"><div class="proposal-person"><span class="person-avatar sage">П</span><div><strong>{{ pilot.task_title }}</strong><small>{{ pilot.customer_email }} → {{ pilot.executor_email }}</small></div></div><p>{{ pilot.status }} · {{ pilot.agreed_amount }} {{ pilot.currency }}<template v-if="pilot.nda_required"> · NDA: {{ pilot.nda_accepted ? 'подтверждено' : 'ожидается' }}</template></p><div class="proposal-index-foot"><span>{{ new Date(pilot.created_at).toLocaleDateString('ru-RU') }}</span></div></article></div></template><template v-else-if="adminTab === 'ai' && adminAI"><div class="summary-grid"><div class="summary-card"><span>Вызовы AI</span><strong>{{ adminAI.stats.total_calls }}</strong><small>за 30 дней</small></div><div class="summary-card"><span>Токены</span><strong>{{ adminAI.stats.total_tokens }}</strong><small>суммарно</small></div><div class="summary-card"><span>Латентность</span><strong>{{ Math.round(adminAI.stats.total_latency_ms / 1000) }}с</strong><small>суммарно</small></div></div><template v-if="adminAI.stats.by_provider?.length"><h3>По провайдерам</h3><div class="proposal-index"><article v-for="p in adminAI.stats.by_provider" :key="p.provider + p.model" class="surface proposal-index-card"><div class="proposal-person"><span class="person-avatar sage">AI</span><div><strong>{{ p.provider }}<template v-if="p.model"> · {{ p.model }}</template></strong></div></div><p>{{ p.calls }} вызовов · {{ p.tokens }} токенов</p></article></div></template><template v-if="adminAI.stats.daily?.length"><h3>По дням</h3><div class="proposal-index"><article v-for="d in adminAI.stats.daily" :key="d.date" class="surface proposal-index-card"><div class="proposal-person"><span class="person-avatar sage">{{ d.date }}</span></div><p>{{ d.calls }} вызовов · {{ d.tokens }} токенов</p></article></div></template><h3>Последние вызовы</h3><div class="proposal-index"><article v-for="log in adminAI.logs" :key="log.id" class="surface proposal-index-card"><div class="proposal-person"><span class="person-avatar sage">AI</span><div><strong>{{ log.service_type || 'llm' }} · {{ log.provider }}<template v-if="log.model"> · {{ log.model }}</template></strong><small>{{ new Date(log.created_at).toLocaleString('ru-RU') }}</small></div></div><p>{{ log.calls }} вызовов · {{ log.total_tokens }} токенов · {{ log.latency_ms }} мс</p></article></div></template></template>
    <template v-else-if="page === 'admin'"><div class="surface empty-block"><h2>Доступ запрещён</h2><p>Панель администратора доступна только роли admin.</p><RouterLink class="button primary" to="/dashboard">Вернуться</RouterLink></div></template>
    <div v-else class="surface empty-block"><h2>Страница не найдена</h2><RouterLink class="button primary" to="/dashboard">Вернуться к обзору</RouterLink></div>
  </div>
</template>
