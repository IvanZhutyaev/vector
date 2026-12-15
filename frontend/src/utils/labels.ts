import type { ApiDiagnostic, ApiNDAAgreement, ApiPilotEvent, ApiTrustScore } from '../services/api'
import type { Request } from '../stores/workspace'

export function money(value: number | undefined, currency = 'RUB') {
  if (value === undefined || value === null) return ''
  return `${new Intl.NumberFormat('ru-RU').format(value)} ${currency === 'RUB' ? '₽' : currency}`
}

export function requestStatusText(r: Request) {
  if (r.state === 'COMPLETED') return 'Завершён'
  if (r.state === 'PILOT_ACTIVE') return 'Пилот в работе'
  if (r.status === 'cancelled') return 'Отменён'
  if (r.status === 'draft') return 'Черновик'
  return r.status === 'selected' ? 'Исполнитель выбран' : r.status === 'review' ? 'Подбор / ответы' : 'Открыт'
}

export function pilotStatusText(status: string) {
  return {
    ACTIVE: 'Выполняется',
    SUBMITTED: 'На проверке',
    REVISION_REQUESTED: 'Требуется доработка',
    ACCEPTED: 'Принят',
    CANCELLED: 'Отменён',
  }[status] || status
}

export function escrowStatusText(status: string) {
  return { HELD: 'зарезервированы', RELEASED: 'готовы к выплате', REFUNDED: 'возвращены' }[status] || status
}

export function trustStatusText(status?: string) {
  return {
    INSUFFICIENT_DATA: 'Недостаточно данных',
    PRELIMINARY: 'Предварительный',
    FINAL: 'Подтверждённый',
    UNDER_REVIEW: 'На проверке',
  }[status || ''] || status || 'Нет данных'
}

export function verificationStatusText(status?: string) {
  return {
    unverified: 'Не пройдена',
    pending: 'На проверке',
    verified: 'Подтверждена',
    rejected: 'Отклонена',
  }[status || ''] || status || 'Не пройдена'
}

export function trustCriterionName(name: string) {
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

export function pilotEventText(event: ApiPilotEvent) {
  const labels: Record<string, string> = {
    MILESTONE_REPORTED: 'Отчёт по этапу №' + event.details.position,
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

export function ndaStatusText(agreement: ApiNDAAgreement | null | undefined) {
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

export function diagnosticTitle(item: ApiDiagnostic) {
  const draft = item.task_draft as { title?: string } | undefined
  return draft?.title || 'Диагностика задачи'
}

export function diagnosticStatusText(status: string) {
  return { IN_PROGRESS: 'В работе', COMPLETED: 'Завершена', CANCELLED: 'Отменена', FAILED: 'Ошибка' }[status] || status
}

export function trustScoreSummary(score: ApiTrustScore | null | undefined) {
  if (!score) return ''
  return `${score.score == null ? '—' : Math.round(score.score)} · ${trustStatusText(score.status)} · покрытие ${Math.round(score.data_coverage)}%`
}
