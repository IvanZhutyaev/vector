import { forecast } from './economics.ts'

export type Entry = number | null | ''
export interface Operation {
  source: number
  quote: string
  location: string
  action: string
  role: string
  proposal: string
  owner: string
  minutes: Entry
  target: Entry
  depends: number[]
}
export interface Plan {
  name: string
  volume: Entry
  hourly: Entry
  conversion: Entry
  monthly: Entry
  upfront: Entry
  steps: Operation[]
}
export interface Snapshot {
  version: number
  revision: number
  processes: Plan[]
  history: { revision: number; created_at: string }[]
}
export interface Discovery {
  version: number
  processes: Plan[]
  provider: 'local' | 'gigachat' | 'fallback' | 'rules'
  total: number
  blocked: number
  omitted: number
  assisted: number
  model?: string
  latency_ms?: number
}

export function newStep(previous: number): Operation {
  return { source: 0, quote: '', location: '', action: '', role: '', proposal: '', owner: '',
    minutes: null, target: null, depends: previous ? [previous] : [] }
}

export function newPlan(): Plan {
  return { name: '', volume: null, hourly: null, conversion: null, monthly: null, upfront: null,
    steps: [newStep(0)] }
}

export function removeStep(plan: Plan, index: number) {
  if (index < 0 || index >= plan.steps.length || plan.steps.length <= 1) return
  plan.steps.splice(index, 1)
  for (const step of plan.steps) {
    step.depends = step.depends.filter(id => id !== index + 1).map(id => id > index + 1 ? id - 1 : id)
  }
}

function known(value: Entry, max = 1440): value is number {
  return typeof value === 'number' && value >= 0 && value <= max
}

export function projection(plan: Plan) {
  const { hourly, monthly, upfront, volume, conversion } = plan
  const longest = Math.max(0, ...plan.steps.map(s => known(s.minutes) ? s.minutes : 0))
  const total = (key: 'minutes' | 'target') => {
    let minutes = 0
    for (const step of plan.steps) {
      const n = step[key]
      if (!known(n)) return null
      minutes += n
    }
    return minutes
  }
  const before = total('minutes'), after = total('target')
  const hours = before !== null && after !== null && known(volume, 1e6) && volume && Number.isInteger(volume)
    ? (before - after) * volume / 60 : null
  const cost = hours !== null && known(hourly, 1e6) ? hourly * hours : null
  const net = cost !== null && cost >= 0 && known(monthly, 1e10) && known(conversion, 100)
    ? cost * conversion / 100 - monthly : null
  const full = hours !== null && hourly !== null && monthly !== null && upfront !== null && conversion !== null
    ? forecast(hours, { hourly, monthly, upfront, conversion }) : null
  return { before, after, longest, hours, cost, net, full }
}

export function serialize(plans: Plan[]) {
  // Empty number inputs become an empty string in Vue. Only explicit zero means zero labour.
  return plans.map(plan => ({
    ...plan, volume: plan.volume === '' ? null : plan.volume, hourly: plan.hourly === '' ? null : plan.hourly,
    monthly: plan.monthly === '' ? null : plan.monthly, upfront: plan.upfront === '' ? null : plan.upfront,
    conversion: plan.conversion === '' ? null : plan.conversion,
    steps: plan.steps.map(s => ({ ...s, minutes: s.minutes === '' ? null : s.minutes, target: s.target === '' ? null : s.target })),
  }))
}
