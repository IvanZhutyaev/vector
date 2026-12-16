import { ApiError, platformApi, type ApiKPI } from '../../services/api'
import type { ChatSession } from '../workspace'
import type { PlatformContext } from './state'
import { errorMessage } from './errors'

export function createPublishActions(
  { workspace, state }: PlatformContext,
  loadWorkspace: () => Promise<void>,
  navigate: (path: string) => void,
) {
  const {
    error, availableSkills, requiredSkills, kpiRows, diagResult, diagSource, draft, publishing,
    chatTiming, chatMissing,
  } = state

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
      const skillNames = requiredSkills.value
        .map(skillId => availableSkills.value.find(skill => skill.skill_id === skillId)?.name)
        .filter(Boolean)
      const task = await platformApi.createTask({
        company_id: workspace.companyId,
        title: draft.title,
        description: `Проблема: ${draft.problem}\n\nТекущий процесс: ${draft.process}\n\nОжидаемый результат: ${draft.outcome}`,
        category: draft.category,
        is_microtask: draft.isMicrotask,
        industry: workspace.profile.industry,
        required_skills: skillNames,
        technologies: skillNames,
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
      navigate(`/request/${published.id}`)
    } catch (err) {
      error.value = err instanceof ApiError
        ? err.message
        : errorMessage(err, 'Не удалось опубликовать задачу.')
    } finally {
      publishing.value = false
    }
  }

  return {
    publish,
  }
}
