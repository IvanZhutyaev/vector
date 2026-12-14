import type { CompanyReport, Opportunity } from './management'

export function managementDemo(now = new Date()): CompanyReport {
  const ago = (days: number) => new Date(now.getTime() - days * 86400000).toISOString()
  const series = [
    [3,1,0,0], [3,2,1,90], [4,1,2,190], [2,3,1,125], [3,2,2,240], [4,2,2,185],
    [5,3,2,240], [4,2,1,130], [6,4,3,370], [5,3,3,285], [8,5,4,510], [6,4,3,420],
  ] as const
  const history = series.map(([requests,pilots,accepted,amount], i) => ({
    month: new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth()-11+i, 1)).toISOString().slice(0,7),
    requests, pilots, accepted, amount: amount * 1000, other_currency: 0, measured: accepted*2,
    achieved: accepted*2 - (i%3 === 1 ? 1 : 0),
  }))
  const cases = [
    ['Склад', 1200, 8, 3, 'Ручная сверка', 'Сопоставить остатки по артикулам и направлять кладовщику только расхождения.'],
    ['Поддержка', 900, 7, 3, 'Поиск ответа', 'Предложить оператору черновики ответов со ссылками на регламент.'],
    ['Документы', 600, 9, 5, 'Повторный ввод', 'Заполнять карточки по сканам счетов. Оставить сверку сумм бухгалтеру.'],
    ['Продажи', 480, 5, 2, 'Передача заявок', 'Проверять дубли и назначать ответственного при поступлении заявки.'],
    ['Логистика', 300, 6, null, 'Нет цели', 'Замерить длительность согласования маршрута на типовых заказах.'],
  ] as const
  const opportunities = cases.map(([label,volume,minutes,target,signal,action], i): Opportunity => ({
    id: 'demo'+i, title: 'Пример оценки процесса', origin: i%2 ? 'diagnostic' : 'audit', position: 1,
    measured_at: ago(i+1), data: { label, volume, minutes, target, signal, action },
  }))
  return {
    company: 'Сеть магазинов «Маяк»', as_of: now.toISOString(), history, opportunities,
    portfolio: { selection: 18, assigned: 3, running: 8, completed: 24, pending: 1, overdue: 1, unpriced: 0,
      committed: 950000, budget: 1760000 },
    attention: [
      { id:'1', title:'Сверка остатков на складе', status:'PILOT_ACTIVE', pilot:'SUBMITTED', deadline:ago(-3) },
      { id:'2', title:'Распределение заявок в CRM', status:'PILOT_ACTIVE', pilot:'ACTIVE', deadline:ago(2) },
      { id:'3', title:'Распознавание счетов поставщиков', status:'IN_REVIEW', pilot:null, deadline:ago(-7) },
    ],
  }
}
