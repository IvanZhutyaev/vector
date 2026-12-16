import { ApiError, platformApi, type ApiDiagnostic, type ApiKPI, type ApiSkill } from '../../services/api'
import { inferRequest } from '../../services/diagnostic'
import type { PlatformContext } from './state'
import { errorMessage } from './errors'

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

export function createDiagnosticsActions(
  { workspace, state }: PlatformContext,
  navigate: (path: string) => void,
) {
  const {
    error, availableSkills, requiredSkills, kpiRows, diagnosticsList, diagnosticDetail, diagResult,
    diagSource, draft, chatBusy, pendingAnswer, chatPreview, preparingReport, chatTiming,
    chatMissing, chatLimit,
  } = state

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
    navigate('/new-request')
  }

  return {
    syncDraftFromChat, addKpiRow, finishDiagnostic, sendChat, restoreDiagnosticDraft,
    retryFinishDiagnostic, loadDiagnostics, openDiagnostic, resumeDiagnostic,
  }
}
