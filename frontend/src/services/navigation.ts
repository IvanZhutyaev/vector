import type { Request, Proposal } from '../stores/workspace'

export type Destination = { to: string; label: string; icon: string; group: string; keywords?: string }
const overview = { to:'/dashboard', label:'Обзор', icon:'grid', group:'Работа' }
const customer: Destination[] = [
  overview,
  { to:'/management', label:'Аналитика', group:'Работа', icon:'sales', keywords:'руководитель показатели kpi' },
  { to:'/finance', label:'Финансы', group:'Работа', icon:'ruble', keywords:'бюджет портфель прогноз npv roi' },
  { to:'/copilot', label:'Копилот', group:'Анализ', icon:'copilot', keywords:'ии чат вопрос' },
  { to:'/knowledge', label:'База знаний', group:'Анализ', icon:'documents', keywords:'документы аудит модели схемы' },
  { to:'/diagnostics', label:'Диагностика', group:'Анализ', icon:'spark', keywords:'опрос история' },
  { to:'/requests', label:'Мои запросы', group:'Внедрение', icon:'briefcase', keywords:'задачи черновики пилоты' },
  { to:'/proposals', label:'Предложения', group:'Внедрение', icon:'file', keywords:'отклики' },
  { to:'/specialists', label:'Специалисты', group:'Внедрение', icon:'users', keywords:'исполнители' },
]
const developer: Destination[] = [
  overview,
  { to:'/opportunities', label:'Возможности', group:'Работа', icon:'compass', keywords:'задачи поиск' },
  { to:'/my-proposals', label:'Мои предложения', group:'Работа', icon:'send', keywords:'отклики приглашения пилоты' },
  { to:'/saved', label:'Сохранённое', group:'Работа', icon:'bookmark', keywords:'закладки' },
]
export function sections(isDeveloper:boolean, admin:boolean): Destination[] {
  const links = [...(isDeveloper ? developer : customer), {
    to:'/team', label:'Команда и защита', group:'Аккаунт', icon:'lock', keywords:'2fa безопасность права сотрудники журнал',
  }]
  return admin ? [...links, { label:'Администрирование', to:'/admin', icon:'sliders', group:'Система' }] : links
}

export function destinations(links: Destination[], tasks: Request[], isDeveloper: boolean, query: string) {
  const actions: Destination[] = [
    { to:'/profile', label:'Профиль', group:'Аккаунт', icon:'user', keywords:'настройки' },
    { to:'/demo', label:'Карта бизнеса', group:'Демо', icon:'network', keywords:'север' },
  ]
  if (!isDeveloper) actions.unshift(
    { to:'/new-request', label:'Новый запрос', group:'Действия', icon:'plus', keywords:'создать задачу' },
    { to:'/knowledge?audit=1', label:'Аудит документа', group:'Действия', icon:'documents', keywords:'затраты' },
  )
  const normalize = (s:string) => s.toLowerCase().replaceAll('ё','е')
  const words = normalize(query.trim()).split(/\s+/)
  const projects = tasks.map(t => ({
    to: (isDeveloper ? '/opportunity/' : '/request/') + t.id, label:t.title, group:'Задачи',
    icon:'briefcase', keywords:t.company + ' ' + t.category,
  }))
  return [...links, ...actions, ...projects].filter(item => {
    const haystack = normalize([item.label,item.group,item.keywords].join(' '))
    return words.every(w=>haystack.includes(w))
  })
}

export function available(task:Request) {
  return task.status === 'open' || task.status === 'review'
}

export function priorities(tasks:Request[], proposals:Proposal[], isDeveloper:boolean) {
  const rows = tasks.map(task => {
    const replies = proposals.filter(p => p.requestId === task.id)
    const ready = replies.filter(p => p.status === 'accepted')
    const to = (isDeveloper ? '/opportunity/' : '/request/') + task.id
    if (isDeveloper && task.status === 'selected' && !replies.some(p=>p.status==='selected')) return null
    if (task.state === 'PILOT_ACTIVE') return { task, to, action:'Проверить пилот', rank:1 }
    if (task.state === 'ASSIGNED') return { task, to, action:isDeveloper?'Открыть условия':'Запустить пилот', rank:2 }
    if (!isDeveloper && ready.length && task.status === 'review') {
      return ready.length > 1 ? { task, to:'/compare/'+task.id, action:'Сравнить предложения', rank:3 }
        : { task, to, action:'Рассмотреть отклик', rank:3 }
    }
    if (isDeveloper && available(task)) {
      if (replies.some(p=>p.status==='pending')) return { task, to, action:'Ответить на приглашение', rank:3 }
      if (ready.some(p=>!p.offer)) return { task, to, action:'Предложить условия', rank:4 }
    }
    if (!isDeveloper && task.status === 'draft') return { task, to, action:'Проверить черновик', rank:4 }
    return null
  })
  return rows.filter(r=>r!==null).sort((a,b) => a.rank-b.rank ||
    (a.task.deadline ?? 'z').localeCompare(b.task.deadline ?? 'z'))
}
