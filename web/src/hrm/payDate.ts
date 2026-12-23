import { monthBounds } from './month'

type Paid = { period_start: string; pay_date: string; status: string }

// suggestPayDate is when the payroll of month (YYYY-MM) would pay if it keeps to the habit of the
// last one before it: the same day, as many months after. Without one, the month's last day.
export function suggestPayDate(month: string, payrolls: Paid[]): string {
  const last = payrolls
    .filter((p) => p.status !== 'cancelled' && p.period_start.slice(0, 7) < month)
    .sort((a, b) => b.period_start.localeCompare(a.period_start))[0]
  const [y, m] = month.split('-').map(Number) as [number, number]
  if (!last) return monthBounds(month).to!
  const [py, pm] = last.period_start.split('-').map(Number) as [number, number]
  const [dy, dm] = last.pay_date.split('-').map(Number) as [number, number]
  const at = new Date(Date.UTC(y, m - 1 + (dy - py) * 12 + dm - pm, 1)).toISOString().slice(0, 7)
  const end = monthBounds(at).to!
  // One paid on a month's last day goes on so, whatever the months' lengths.
  if (last.pay_date === monthBounds(last.pay_date.slice(0, 7)).to) return end
  const same = `${at}-${last.pay_date.slice(8)}`
  return same < end ? same : end
}
