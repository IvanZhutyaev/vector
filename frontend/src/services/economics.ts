export type Costs = {
  hourly: number | ''
  conversion: number | ''
  upfront: number | ''
  monthly: number | ''
}

export function demoCosts(): Costs {
  return { hourly: 900, conversion: 50, upfront: 180000, monthly: 14000 }
}

export function forecast(savedHours: number | '', { hourly, conversion, upfront, monthly }: Costs) {
  if (savedHours === '' || hourly === '' || conversion === '' || upfront === '' || monthly === '') return null
  const values = [savedHours, hourly, conversion, upfront, monthly]
  if (values.some(n => !Number.isFinite(n) || n < 0) || savedHours > 1e6 || hourly > 1e6 ||
      conversion > 100 || upfront > 1e10 || monthly > 1e10) return null
  const benefit = savedHours * hourly * (conversion / 100)
  const net = benefit - monthly
  const totalCost = upfront + 12 * monthly
  const annual = net * 12 - upfront
  const roi = totalCost > 0 ? 100 * annual / totalCost : null
  const payback = net > 0 ? upfront / net : null
  const balances = Array.from({ length: 13 }, (_, i) => i * net - upfront)
  return { benefit, net, annual, roi, payback, balances }
}

const fmt = (n: number) => n.toLocaleString('ru-RU', { maximumFractionDigits: 1 })
export const rub = (n: number) => Math.round(n).toLocaleString('ru-RU') + ' ₽'
export const roiText = (value: number | null) => value === null ? 'Нет затрат' : fmt(value) + '%'
export const paybackText = (value: number | null) => {
  if (value === null) return 'Не окупается'
  if (value === 0) return 'Сразу'
  if (value < 0.1) return 'Менее 0,1 мес.'
  return fmt(value) + ' мес.'
}

export function economicsText(hours: number, costs: Costs) {
  const result = forecast(hours, costs)
  if (!result) return ''
  return [
    `Час работы — ${rub(Number(costs.hourly))}. Доля времени, которая даст экономию, — ${costs.conversion}%.`,
    `Внедрение — ${rub(Number(costs.upfront))}, сопровождение — ${rub(Number(costs.monthly))} в месяц.`,
    `Эффект за 12 месяцев — ${rub(result.annual)}. ROI — ${roiText(result.roi)}. Окупаемость — ${paybackText(result.payback)}.`,
  ].join(' ')
}
