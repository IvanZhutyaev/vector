import { ApiError, platformApi, type ApiKPI, type ApiPilot } from '../../services/api'
import type { PlatformContext } from './state'
import { errorMessage } from './errors'

export function createPilotsActions(
  { workspace, state }: PlatformContext,
  loadWorkspace: () => Promise<void>,
) {
  const {
    error, pilots, pilotAmount, pilotNote, pilotNda, pilotNdaRequired, pilotException, pilotEvents,
    pilotAgreements, pilotNdaDoc, reviewRating, reviewText, reviewDone, executorReviews, kpiNotes,
    kpiInputs,
  } = state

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

  return {
    loadPilot, myNdaAccepted, acceptNda, submitReview, createPilot, pilotKpiActual,
    submitPilotResults, decidePilotAction,
  }
}
