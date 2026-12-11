import { reactive, watch } from 'vue'

export type Role = 'customer' | 'developer'
export type ProposalStatus = 'pending' | 'selected'
export type Request = { id: string; title: string; company: string; industry: string; category: string; problem: string; outcome: string; process: string; budget: string; timeline: string; status: 'open' | 'review' | 'selected'; posted: string; tags: string[] }
export type Proposal = { id: string; requestId: string; developerId: string; approach: string; outcome: string; duration: string; price: string; status: ProposalStatus }
export type Developer = { id: string; name: string; title: string; location: string; experience: string; bio: string; skills: string[]; initials: string; color: string }
export type Profile = { role: Role; name: string; email: string; company: string; industry: string; businessType: string; description: string; process: string; challenge: string; goal: string; specialty: string; tools: string; expertise: string; experience: string; interests: string }
export type ChatSession = { id: string; requestId: string; title: string; startedAt: string; answers: string[]; answerTimes: string[] }
type State = { registered: boolean; profile: Profile; requests: Request[]; proposals: Proposal[]; declined: string[]; saved: string[]; chatAnswers: string[]; chatAnswerTimes: string[]; chatStartedAt: string; chatHistory: ChatSession[]; toast: string }

const developers: Developer[] = [
  { id: 'maria', name: 'Мария Соколова', title: 'AI и клиентский сервис', location: 'Москва', experience: '6 лет опыта', bio: 'Проектирую помощников для сервисных команд. Начинаю с карты обращений и измеримого пилота, затем подключаю автоматизацию там, где она действительно помогает.', skills: ['NLP', 'CRM', 'Клиентский сервис'], initials: 'МС', color: 'peach' },
  { id: 'andrey', name: 'Андрей Белов', title: 'Интеграции и автоматизация', location: 'Санкт-Петербург', experience: '8 лет опыта', bio: 'Соединяю разрозненные данные и процессы в работающие инструменты. Фокус — надежная интеграция с текущими системами компании.', skills: ['Интеграции', 'Python', 'Аналитика'], initials: 'АБ', color: 'sage' },
  { id: 'elena', name: 'Елена Ким', title: 'Аналитика и AI продукты', location: 'Казань', experience: '5 лет опыта', bio: 'Помогаю командам превращать операционные данные в решения. Строю понятные модели, отчеты и инструменты для ежедневной работы.', skills: ['Аналитика', 'ML', 'Автоматизация'], initials: 'ЕК', color: 'lavender' },
]
const seedRequests: Request[] = [
  { id: 'req-1', title: 'Ускорить ответы на обращения клиентов', company: 'Кофе и город', industry: 'Рестораны и кафе', category: 'Клиентский сервис', problem: 'Каждый день команда получает вопросы о бронировании, меню и доставке из нескольких каналов. Сотрудники повторяют одни и те же ответы, а в часы пик клиенты долго ждут.', outcome: 'Сократить время первого ответа и освободить команду для сложных запросов, сохранив качество общения.', process: 'Около 120 обращений в день. Сейчас сообщения вручную распределяются между менеджерами.', budget: '250–400 тыс. ₽', timeline: '4–6 недель', status: 'review', posted: '12 дек', tags: ['Клиентский сервис', 'NLP', 'CRM'] },
  { id: 'req-2', title: 'Приоритизировать входящие заявки', company: 'Форма', industry: 'B2B услуги', category: 'Продажи', problem: 'Заявки из сайта, почты и мессенджеров попадают в разные таблицы. Менеджеры не видят, какие из них требуют быстрого ответа.', outcome: 'Собирать заявки в одном месте и показывать команде приоритет и следующий шаг.', process: '30–50 новых заявок в неделю; используются CRM и электронная почта.', budget: '180–300 тыс. ₽', timeline: '3–5 недель', status: 'open', posted: '11 дек', tags: ['Продажи', 'CRM', 'Интеграции'] },
  { id: 'req-3', title: 'Сократить ручную подготовку отчетов', company: 'Северная логистика', industry: 'Логистика', category: 'Операции', problem: 'Еженедельный отчет собирается вручную из таблиц и системы учета. На сверку уходит почти два рабочих дня.', outcome: 'Получать единый проверяемый отчет к началу рабочей недели.', process: 'Данные поступают из трех источников; итог сверяется финансовой командой.', budget: '300–500 тыс. ₽', timeline: '6–8 недель', status: 'open', posted: '9 дек', tags: ['Аналитика', 'Интеграции', 'Операции'] },
]
const seedProposals: Proposal[] = [
  { id: 'prop-1', requestId: 'req-1', developerId: 'maria', approach: 'Сначала разберу темы обращений и границы автоматизации. Затем настрою помощника для типовых вопросов с передачей сложных случаев сотрудникам.', outcome: 'Быстрые ответы на частые вопросы при сохранении контроля команды.', duration: '5 недель', price: '340 тыс. ₽', status: 'pending' },
  { id: 'prop-2', requestId: 'req-1', developerId: 'andrey', approach: 'Объединю каналы обращений в одном окне и настрою маршрутизацию. Автоматические ответы добавлю после измерения частых сценариев.', outcome: 'Меньше переключений между каналами и понятная очередь для команды.', duration: '6 недель', price: '380 тыс. ₽', status: 'pending' },
  { id: 'prop-3', requestId: 'req-1', developerId: 'elena', approach: 'Создам базу знаний и аналитическую панель для измерения тем, времени ответа и качества. На основе данных внедрим ограниченный AI пилот.', outcome: 'Прозрачные показатели и постепенное улучшение сервиса.', duration: '4 недели', price: '290 тыс. ₽', status: 'pending' },
]
const defaultProfile: Profile = { role: 'customer', name: '', email: '', company: '', industry: '', businessType: '', description: '', process: '', challenge: '', goal: '', specialty: '', tools: '', expertise: '', experience: '', interests: '' }
function restore(): State {
  try { const raw = localStorage.getItem('vector-workspace-v2'); if (raw) { const data = JSON.parse(raw); const previous = data.profile || {}; const registered = data.registered ?? Boolean(previous.completed); delete previous.completed; return { registered, profile: { ...defaultProfile, ...previous, role: previous.role || 'customer' }, requests: data.requests || seedRequests, proposals: data.proposals || seedProposals, declined: data.declined || [], saved: data.saved || [], chatAnswers: Array.isArray(data.chatAnswers) ? data.chatAnswers : [], chatAnswerTimes: Array.isArray(data.chatAnswerTimes) ? data.chatAnswerTimes : [], chatStartedAt: data.chatStartedAt || new Date().toISOString(), chatHistory: Array.isArray(data.chatHistory) ? data.chatHistory : [], toast: '' } } } catch { /* use initial data */ }
  return { registered: false, profile: { ...defaultProfile }, requests: [...seedRequests], proposals: [...seedProposals], declined: [], saved: [], chatAnswers: [], chatAnswerTimes: [], chatStartedAt: new Date().toISOString(), chatHistory: [], toast: '' }
}
export const workspace = reactive<State>(restore())
watch(workspace, () => localStorage.setItem('vector-workspace-v2', JSON.stringify({ registered: workspace.registered, profile: workspace.profile, requests: workspace.requests, proposals: workspace.proposals, declined: workspace.declined, saved: workspace.saved, chatAnswers: workspace.chatAnswers, chatAnswerTimes: workspace.chatAnswerTimes, chatStartedAt: workspace.chatStartedAt, chatHistory: workspace.chatHistory })), { deep: true })
export const catalog = { developers }
export function notify(message: string) { workspace.toast = message; window.setTimeout(() => { if (workspace.toast === message) workspace.toast = '' }, 4000) }
export function createRequest(input: Pick<Request, 'title' | 'problem' | 'outcome' | 'process' | 'budget' | 'timeline' | 'category'>) {
  const request: Request = { ...input, id: `req-${Date.now()}`, company: workspace.profile.company || 'Моя компания', industry: workspace.profile.industry || 'Другая отрасль', status: 'review', posted: 'Сегодня', tags: [input.category] }
  workspace.requests.unshift(request)
  workspace.proposals.push(
    { id: `prop-${Date.now()}-1`, requestId: request.id, developerId: 'maria', approach: `Начну с разбора текущего процесса: ${input.process} Затем проверю, какие шаги можно упростить и где автоматизация даст измеримый эффект.`, outcome: input.outcome, duration: input.timeline, price: input.budget, status: 'pending' },
    { id: `prop-${Date.now()}-2`, requestId: request.id, developerId: 'andrey', approach: `Сначала уточню источники данных и рабочие ограничения. Предложу небольшой пилот для задачи «${input.title}» с проверкой результата вместе с командой.`, outcome: input.outcome, duration: input.timeline, price: input.budget, status: 'pending' },
  )
  notify('Запрос опубликован. Доступны примеры предложений')
  return request
}
export function createProposal(requestId: string, input: Pick<Proposal, 'approach' | 'outcome' | 'duration' | 'price'>) {
  workspace.proposals.push({ ...input, id: `prop-${Date.now()}`, requestId, developerId: 'self', status: 'pending' })
  notify('Предложение отправлено заказчику')
}
export function selectProposal(id: string) {
  const proposal = workspace.proposals.find(p => p.id === id)
  if (!proposal) return
  workspace.proposals.filter(p => p.requestId === proposal.requestId).forEach(p => { p.status = p.id === id ? 'selected' : 'pending' })
  const request = workspace.requests.find(r => r.id === proposal.requestId)
  if (request) request.status = 'selected'
  notify('Исполнитель выбран')
}
export function developerFor(id: string) { return developers.find(d => d.id === id) || { id: 'self', name: workspace.profile.name || 'Вы', title: workspace.profile.specialty || 'Разработчик', location: '', experience: workspace.profile.experience || 'Опыт не указан', bio: workspace.profile.expertise || '', skills: workspace.profile.tools.split(',').map(s => s.trim()).filter(Boolean), initials: (workspace.profile.name || 'ВЫ').slice(0, 2).toUpperCase(), color: 'sage' } }
