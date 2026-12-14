import { company, measurements, workload } from './sever.ts'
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
  const opportunities: Opportunity[] = measurements.map(({label, volume, minutes, target, signal, action}, i) => ({
    id: 'demo-workload', title: workload.title, origin: 'audit', position: i + 1,
    measured_at: ago(1), data: { label, volume, minutes, target, signal, action, location: 'Раздел ' + (i + 1) },
  }))
  opportunities.push({
    id: 'demo-logistics', title: 'Планирование доставки', origin: 'diagnostic', position: 1, measured_at: ago(2),
    data: { label: 'Логистика', volume: 300, minutes: 6, target: null, signal: 'Нет цели',
      action: 'Замерить длительность согласования маршрута на типовых заказах.' },
  })
  return {
    company, as_of: now.toISOString(), history, opportunities,
    portfolio: { selection: 18, assigned: 3, running: 8, completed: 24, pending: 1, overdue: 1, unpriced: 0,
      committed: 950000, budget: 1760000 },
    attention: [
      { id:'1', title:'Сверка остатков на складе', status:'PILOT_ACTIVE', pilot:'SUBMITTED', deadline:ago(-3) },
      { id:'2', title:'Распределение заявок в CRM', status:'PILOT_ACTIVE', pilot:'ACTIVE', deadline:ago(2) },
      { id:'3', title:'Распознавание счетов поставщиков', status:'IN_REVIEW', pilot:null, deadline:ago(-7) },
    ],
  }
}
