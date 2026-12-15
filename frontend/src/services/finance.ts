import { forecast, type Costs } from './economics.ts'
import { csvCell, groupProcesses, type Opportunity } from './management.ts'

type Input = number | ''
export type Project = Costs & { name: string; source: string; hours: Input }
export type Candidate = Project & { document?: string; position?: number }
export type Settings = { budget: Input; rate: Input; spread: Input }
export type Baseline = Settings & { title: string; start: string; projects: Project[] }
export type Actual = { month: number; benefit: Input; cost: Input }
export type SavedPlan = { id: string; created_at: string; baseline: Baseline; revision: number; actuals: Actual[] }
export type PlanSummary = { id: string; title: string; created_at: string }
export const scenarios = ['Пессимистичный', 'Базовый', 'Оптимистичный']
export const keyOf = (name: string) => name.trim().replace(/\s+/gu,' ').toLowerCase().replaceAll('ё','е')
export const cents = (n: number) => Math.round(n * 100)
const valid = (n: Input, max: number): n is number => typeof n === 'number' && n >= 0 && n <= max
export const money = (n: Input, max = 3e12): n is number => valid(n, max) && n === cents(n) / 100
export const settingsOK = (s: Settings) => valid(s.rate, 1000) && valid(s.spread, 100) && money(s.budget)

export function sourceProjects(models: Candidate[], opportunities: Opportunity[]): Candidate[] {
  const result = models.map(m => ({...m, hours:m.hours ?? '', hourly:m.hourly ?? '', conversion:m.conversion ?? '',
    monthly:m.monthly ?? '', upfront:m.upfront ?? ''}))
  for (const [_, group] of groupProcesses(opportunities)) {
    const row = group[0]!
    result.push({ name:row.data.label, hours:row.saved ?? '', monthly:'', upfront:'', hourly:'', conversion:'',
      source: ((row.origin === 'audit' ? 'Аудит' : 'Диагностика') + ' · ' + (row.title || row.data.label)).slice(0,400) })
  }
  return result
}

export function complete<T extends Project>(p: T): p is T & Record<keyof Costs | 'hours',number> {
  return !!keyOf(p.name) && p.name.length <= 160 && valid(p.hours,1e6) && money(p.hourly,1e6) &&
    valid(p.conversion,100) && money(p.upfront,1e10) && money(p.monthly,1e10)
}

export function discounted(flow: number, month: number, rate: number) {
  return flow / Math.pow(1 + rate / 100, month / 12)
}

export function projectFlows(p: Project, spread: Input, variant = 1) {
  if (!complete(p) || !valid(spread,100)) return null
  const conversion = Math.min(100, p.conversion * (1 + (variant - 1) * spread / 100))
  const f = forecast(p.hours, { ...p, conversion })!
  return { benefit:f.benefit, cost:p.monthly, net:f.net, upfront:p.upfront }
}

export function portfolio(projects: Project[], settings: Settings, variant = 1) {
  const { rate, spread } = settings
  if (!valid(rate, 1000) || !valid(spread, 100) || !projects.length) return null
  let investment = 0, benefit = 0, monthly = 0
  const names = new Set<string>()
  for (const p of projects) {
    const value = projectFlows(p, spread, variant)
    if (!value || names.has(keyOf(p.name))) return null
    names.add(keyOf(p.name))
    investment += cents(value.upfront)
    benefit += value.benefit
    monthly += cents(value.cost)
  }
  const upfront = investment / 100, cost = monthly / 100, net = benefit - cost
  let sum = -upfront
  const balances = [sum]
  for (let month = 1; month <= 12; month++) {
    sum += discounted(net,month,rate)
    balances.push(sum)
  }
  const annual = net * 12 - upfront
  const npv = rate === 0 ? annual : sum
  balances[12] = npv
  return { upfront, benefit, cost, net, annual, balances, npv,
    roi: upfront + cost*12 ? annual / (upfront + cost*12) * 100 : null,
    payback: net > 0 ? upfront/net : null }
}
export type Projection = NonNullable<ReturnType<typeof portfolio>>

// Multiple-choice knapsack. Compare alternatives for one name only against
// the previous frontier. A cheaper state with equal or higher NPV dominates.
type State = { spend:number; score:number; mask:bigint }
export function pick(projects: Project[], settings: Settings) {
  if (!settingsOK(settings) || settings.budget === '') return null
  const budget = cents(settings.budget)
  const groups = new Map<string,State[]>()
  projects.forEach((p,i) => {
    const result = portfolio([p], settings)
    if (!result || result.npv <= 0 || cents(result.upfront) > budget) return
    const name = keyOf(p.name)
    const group = groups.get(name) ?? []
    group.push({spend:cents(result.upfront),score:result.npv,mask:1n << BigInt(i)})
    groups.set(name,group)
  })
  let states: State[] = [{ spend:0, score:0, mask:0n }]
  let exact = true
  for (const choices of groups.values()) {
    const byCost = new Map(states.map(s => [s.spend,s]))
    for (const item of choices) {
      for (const s of states) {
        const spend = s.spend + item.spend
        if (spend > budget) break
        const score = s.score + item.score
        if ((byCost.get(spend)?.score ?? -Infinity) < score)
          byCost.set(spend,{spend, score, mask:s.mask | item.mask})
      }
    }
    const frontier: State[] = []
    for (const s of [...byCost.values()].sort((a,b)=>a.spend-b.spend))
      if (s.score > (frontier.at(-1)?.score ?? -Infinity)) frontier.push(s)
    // Keep the UI responsive for unusual portfolios with thousands of distinct
    // non-dominated sums. Preserve actual spend and label this result approximate.
    if (frontier.length > 8192) {
      exact = false
      states = Array.from({length:8192}, (_,i) => frontier[Math.round(i*(frontier.length-1)/8191)]!)
    } else states = frontier
  }
  const best = states.at(-1)!
  return { indices:projects.flatMap((_,i) => best.mask & (1n << BigInt(i)) ? [i] : []), exact }
}

export function actualRows(entries: Actual[]) {
  return Array.from({ length:13 }, (_,month):Actual => {
    const a = entries.find(e=>e.month===month)
    return {month, benefit:a?.benefit ?? (month ? '' : 0), cost:a?.cost ?? ''}
  })
}

export function reconcile(plan: Projection, rate: number, entries: Actual[]) {
  let planned=0, actual=0, plannedPV=0, actualPV=0, months=0, invalid=false
  const rows = actualRows(entries).map(a => {
    const expected = a.month ? plan.net : -plan.upfront
    const filled = a.cost !== '' || (a.month > 0 && a.benefit !== '')
    const net = money(a.benefit) && money(a.cost) && (a.month > 0 || !a.benefit) ? a.benefit-a.cost : null
    if (filled && net===null) invalid=true
    if (net!==null) {
      planned+=expected
      actual+=net
      plannedPV+=discounted(expected,a.month,rate)
      actualPV+=discounted(net,a.month,rate)
      if (a.month) months++
    }
    return { ...a, expected, net, delta:net===null ? null : net-expected }
  })
  const measured=rows.filter(r=>r.net!==null)
  const actualBenefit=measured.reduce((sum,r)=>sum+Number(r.benefit),0)
  return {rows, months, invalid, measured:measured.length, planned, actual, plannedPV, actualPV,
    actualBenefit, plannedBenefit:plan.benefit*months,
    entries:measured.map(({month,benefit,cost})=>({month,benefit,cost}))}
}
export function monthName(start:string, month:number) {
  if (!month) return 'Внедрение'
  const d=new Date(start+'-01T00:00:00Z')
  if (Number.isNaN(d.getTime())) return 'Месяц '+month
  d.setUTCMonth(d.getUTCMonth()+month-1)
  return d.toLocaleDateString('ru-RU',{year:'numeric', month:'short',timeZone:'UTC'})
}
export function exportFinance(b:Baseline, entries:Actual[], demo:boolean) {
  const base=portfolio(b.projects,b)
  if (!base || b.rate==='' || !settingsOK(b)) return ''
  const actuals=reconcile(base,b.rate,entries)
  if (actuals.invalid) return ''
  const rows = [
    [demo?'Учебный пример':'Финансовый план',b.title,b.start],
    ['Бюджет, ₽',b.budget,'Годовая ставка, %',b.rate,'Отклонение доли экономии, %',b.spread],
    ['Проект','Источник','Часов в месяц','Ставка, ₽/ч','Доля, %','Внедрение, ₽','Поддержка, ₽/мес.','Базовый NPV, ₽'],
    ...b.projects.map(p=>[p.name,p.source,p.hours,p.hourly,p.conversion,p.upfront,p.monthly,portfolio([p],b)?.npv]),
    [],['Сценарий','Эффект в месяц, ₽','За год, ₽','NPV, ₽','ROI, %','Окупаемость, мес.'],
    ...scenarios.map((name,i)=>{const s=portfolio(b.projects,b,i)!;return [name,s.net,s.annual,s.npv,s.roi,s.payback]}),
    [],['Месяц','План, ₽','Экономия, ₽','Расходы, ₽','Факт, ₽','Отклонение, ₽','Накопленный NPV плана, ₽'],
    ...actuals.rows.map(r=>[monthName(b.start,r.month),r.expected,r.benefit,r.cost,r.net,r.delta,base.balances[r.month]]),
    ...(actuals.months ? [['Валовая экономия за заполненные месяцы',actuals.plannedBenefit,null,null,actuals.actualBenefit,actuals.actualBenefit-actuals.plannedBenefit]]:[]),
    ...(actuals.measured ? [['Сопоставимые периоды',actuals.planned,null,null,actuals.actual,actuals.actual-actuals.planned],
      ['С учётом дисконтирования',actuals.plannedPV,null,null,actuals.actualPV,actuals.actualPV-actuals.plannedPV]]:[]),
  ]
  return '\uFEFF'+rows.map(row=>row.map(csvCell).join(';')).join('\r\n')
}
