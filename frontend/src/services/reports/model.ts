import { forecast, paybackText, roiText, rub, type Costs } from '../economics.ts'
import { asHours, displayDate, fmt, taskStatus, totals, type CompanyReport, type Month, type Priority } from '../management.ts'
import { cents, monthName, portfolio, reconcile, scenarios, settingsOK, type Actual, type Baseline } from '../finance.ts'

export type Value = string | number | null
export type Section = {
  title: string
  sheet: string
  headers: string[]
  widths: number[] // percentages shared by the print renderers
  rows: Value[][]
  note?: string
  newPage?: boolean
}
export type Report = {
  kind: 'management' | 'finance'
  title: string
  company: string
  date: string
  demo: boolean
  period: string
  state: string
  lead: string
  sections: Section[]
  calculator?: Baseline
  balances?: number[]
  denseSummary?: boolean
}

// XML 1.0 does not accept control characters, even in otherwise valid JSON.
export function clean(s: string) {
  return s.replace(/[\p{Cc}\p{Cs}\uFFFE\uFFFF]/gu, ' ').trim()
}
export function display(v: Value) {
  if (v === null) return '—'
  if (typeof v === 'string') return clean(v)
  if (v !== 0 && Math.abs(v) < 0.01) return v > 0 ? '< 0,01' : '> −0,01'
  return fmt(v)
}
export const stamp = (r: Report) => [
  r.demo ? 'Учебные данные' : '', r.state, displayDate(r.date),
].filter(Boolean).join('  ·  ')

export function managementReport(data: CompanyReport, history: Month[], priorities: Priority[],
                                 included: string[], costs: Costs, demo: boolean): Report {
  const p = data.portfolio
  const sum = totals(history)
  const selected = new Set(included)
  const hours = priorities.reduce((n,r) => n + (selected.has(r.key) ? r.saved ?? 0 : 0), 0)
  const f = hours ? forecast(hours, costs) : null
  const kpi = sum.measured ? fmt(100 * sum.achieved / sum.measured) + '% (' + sum.achieved + ' из ' + sum.measured + ')' : 'Нет измерений'
  const sections: Section[] = [{
    title:'Результаты за период', sheet:'Результаты',
    headers:['Показатель','Значение','Как считали'], widths:[32,25,43],
    rows:[
      ['Создано запросов',sum.requests,'Без черновиков и отмен'],
      ['Запущено пилотов',sum.pilots,'По дате запуска'],
      ['Принято пилотов',sum.accepted,'По дате приёмки'],
      ['Стоимость принятых, ₽',sum.amount,'Только рубли. В другой валюте — '+sum.other_currency+' шт.'],
      ['Достигнуто KPI',kpi,'По измеренным целям принятых пилотов'],
    ],
    note:'Источник — задачи, соглашения и результаты приёмки. Платежи моделируются. Текущий месяц может быть неполным.',
  }, {
    title:'Портфель на дату отчёта', sheet:'Портфель',
    headers:['Статус','Проекты','Показатель','Значение'], widths:[22,16,39,23],
    rows:[
      ['Подбор',p.selection,'Бюджет до пилота, максимум, ₽',p.budget],
      ['Назначены',p.assigned,'В активных пилотах, ₽',p.committed],
      ['В пилоте',p.running,'Без верхней границы в ₽, шт.',p.unpriced],
      ['Завершены',p.completed,'Просрочено, шт.',p.overdue],
    ],
    note:'Статусы за всё время. На приёмке — '+p.pending+'. Прочерк означает отсутствие данных.',
  }]
  if (history.length) sections.push({
    title:'Динамика проектов', sheet:'История',
    headers:['Месяц UTC','Запросы','Запуски','Принято','Сумма, ₽','Иная валюта, шт.','KPI достигнуто','KPI измерено'],
    widths:[14,11,11,11,17,12,12,12],
    rows:history.map(m => [m.month,m.requests,m.pilots,m.accepted,m.amount,m.other_currency,m.achieved,m.measured]),
  })
  if (data.attention.length) sections.push({
    title:'Требуют внимания', sheet:'Действия', headers:['Проект','Действие или статус','Срок UTC'], widths:[43,32,25],
    rows:data.attention.map(t=>[t.title,taskStatus(t),t.deadline ?
      displayDate(t.deadline)+(Date.parse(t.deadline)<Date.parse(data.as_of)?' · просрочено':'') : null]),
  })
  if (priorities.length) {
    sections.push({
      title:'Приоритеты автоматизации', sheet:'Приоритеты', newPage:true,
      headers:['Процесс','Объём / мес.','Сейчас, мин','Цель, мин','Нагрузка, ч/мес.','Резерв, ч/мес.','В прогнозе'],
      widths:[25,12,12,11,14,13,13],
      rows:priorities.map(r=>[r.data.label,r.data.volume??null,r.data.minutes??null,r.data.target??null,r.hours,r.saved,selected.has(r.key)?'Да':'Нет']),
      note:'Резерв равен объёму операций за месяц, умноженному на разницу времени в минутах и делённому на 60. Без замера или цели резерв не рассчитан.',
    }, {
      title:'Источники и следующие шаги', sheet:'Источники',
      headers:['Процесс','Выбранный замер','Дата UTC','Действие'], widths:[19,33,16,32],
      rows:priorities.map(r=>[r.data.label,[r.origin==='audit'?'Аудит':'Диагностика',r.title||r.data.label,r.data.location].filter(Boolean).join(' · '),
        displayDate(r.measured_at),r.data.action||r.data.signal]),
    })
  }
  if (f) sections.push({
    title:'Прогноз на 12 месяцев', sheet:'Прогноз',
    headers:['Допущения','Значение','Результат','Значение'], widths:[30,18,31,21],
    rows:[
      ['Резерв, ч/мес.',hours,'До расходов, ₽/мес.',f.benefit],
      ['Ставка, ₽/ч',Number(costs.hourly),'Эффект, ₽/мес.',f.net],
      ['Доля экономии, %',Number(costs.conversion),'Эффект за год, ₽',f.annual],
      ['Внедрение, ₽',Number(costs.upfront),'ROI, %',f.roi ?? 'Нет затрат'],
      ['Поддержка, ₽/мес.',Number(costs.monthly),'Окупаемость, мес.',f.payback ?? 'Не окупается'],
    ],
    note:'Прогноз по выбранным процессам без дисконтирования. Годовой эффект учитывает внедрение и 12 месяцев поддержки. Пересекающиеся процессы могут завысить резерв.',
  })
  return {
    kind:'management', title:'Отчёт руководителя', company:data.company, date:data.as_of, demo,
    denseSummary:history.length>6, state:'Аналитика', period:history.length ? history[0]!.month+' — '+history.at(-1)!.month+' · UTC' : 'Нет истории',
    lead:'Принято пилотов — '+sum.accepted+' на сумму '+rub(sum.amount)+'. На приёмке — '+p.pending+', просрочено — '+p.overdue+'. '+
      (f ? 'Выбранный резерв — '+asHours(hours)+'/мес. Прогноз эффекта за год — '+rub(f.annual)+'.'
         : hours ? 'Выбрано '+asHours(hours)+'/мес. Для прогноза проверьте параметры затрат.' : 'Для прогноза выберите процессы с измеренным резервом.'),
    sections,
  }
}

export function financeReport(company:string, plan:Baseline, entries:Actual[], demo:boolean, state:string,
                              now=new Date()): Report {
  const base=portfolio(plan.projects,plan)
  if (!base || !settingsOK(plan) || plan.budget==='' || plan.rate==='' || plan.spread==='' ||
      cents(base.upfront)>cents(plan.budget) || !plan.title.trim() || !/^\d{4}-(0[1-9]|1[0-2])$/.test(plan.start))
    throw new Error('Проверьте состав портфеля, бюджет и параметры плана.')
  const payback=paybackText(base.payback).replace(/\.$/,'')
  const actual=reconcile(base,plan.rate,entries)
  if (actual.invalid) throw new Error('Для каждого заполненного месяца укажите и экономию, и расходы с точностью до копейки.')
  const sections:Section[]=[{
    title:'Условия плана', sheet:'Параметры',
    headers:['Показатель','Значение','Показатель','Значение'], widths:[30,20,30,20],
    rows:[
      ['Бюджет, ₽',plan.budget,'Внедрение, ₽',base.upfront],
      ['Остаток бюджета, ₽',(cents(plan.budget)-cents(base.upfront))/100,'Поддержка, ₽/мес.',base.cost],
      ['Дисконт за год, %',plan.rate,'Разброс доли, %',plan.spread],
    ],
    note:'Источник — финансовый план «'+plan.title+'». В расчёт входят только выбранные проекты.',
  },{
    title:'Сценарии на 12 месяцев', sheet:'Сценарии',
    headers:['Сценарий','Эффект, ₽/мес.','За год, ₽','NPV, ₽','ROI, %','Окупаемость, мес.'], widths:[20,16,17,17,12,18],
    rows:scenarios.map((name,i)=>{
      const s=portfolio(plan.projects,plan,i)!
      return [name,s.net,s.annual,s.npv,s.roi??'Нет затрат',s.payback??'Не окупается']
    }),
    note:'Разброс меняет долю экономии относительно базы, максимум до 100%. NPV учитывает дисконт. Годовой эффект, ROI и окупаемость рассчитаны без дисконта.',
  },{
    title:'Проекты в базовом сценарии', sheet:'Проекты',
    headers:['Проект','Резерв, ч/мес.','Ставка, ₽/ч','Доля, %','Внедрение, ₽','Поддержка, ₽/мес.','NPV, ₽'],
    widths:[21,11,12,10,15,15,16],
    rows:plan.projects.map(p=>[p.name,p.hours,p.hourly,p.conversion,p.upfront,p.monthly,portfolio([p],plan)!.npv]),
  },{
    title:'Источники проектов', sheet:'Источники', headers:['Проект','Основание'], widths:[35,65],
    rows:plan.projects.map(p=>[p.name,p.source]),
    note:'Резерв, ставка и доля экономии задают ожидаемую экономию до расходов. Параметры можно менять при составлении плана.',
  },{
    title:'План и факт по месяцам', sheet:'План и факт', newPage:true,
    headers:['Период','План, ₽','Экономия, ₽','Расходы, ₽','Факт, ₽','Разница, ₽','NPV плана нарастающим итогом, ₽'],
    widths:[16,13,13,13,13,13,19],
    rows:actual.rows.map(r=>[monthName(plan.start,r.month),r.expected,r.month && r.benefit!==''?r.benefit:null,
      r.cost===''?null:r.cost,r.net,r.delta,base.balances[r.month]??null]),
    note:'Базовый сценарий. Факт — введённая экономия за вычетом расходов. Прочерк означает отсутствие данных. Месяцев с фактом — '+actual.months+' из 12. '+
      (actual.rows[0]!.net===null?'Внедрение в факте пока не учтено.':'Внедрение учтено в факте.'),
  }]
  if (actual.measured) sections.push({
    title:'Сопоставимые периоды', sheet:'Отклонения',
    headers:['Показатель','План, ₽','Факт, ₽','Отклонение, ₽'], widths:[40,20,20,20],
    rows:[
      ...(actual.months ? [['Экономия до расходов',actual.plannedBenefit,actual.actualBenefit,actual.actualBenefit-actual.plannedBenefit]] : []),
      ['Чистый эффект',actual.planned,actual.actual,actual.actual-actual.planned],
      ['С учётом дисконтирования',actual.plannedPV,actual.actualPV,actual.actualPV-actual.plannedPV],
    ],
    note:'Сравнение учитывает только периоды с введёнными суммами. Источник факта — записи по этому плану.',
  })
  return {
    kind:'finance', title:'Финансовый план автоматизации', company, date:now.toISOString(), demo, state,
    period:monthName(plan.start,1)+' — '+monthName(plan.start,12),
    lead:'Базовый NPV — '+rub(base.npv)+'. Эффект за год — '+rub(base.annual)+'. ROI — '+roiText(base.roi)+
      '. Окупаемость — '+payback+'. '+(actual.measured ? 'Отклонение за сопоставимые периоды — '+rub(actual.actual-actual.planned)+'.' : 'Фактические суммы пока не внесены.'),
    sections, calculator:plan, balances:base.balances,
  }
}
