import type { TFunction } from 'i18next'
import type { Policy, PolicyChange, PolicyContent, PolicyValue } from '@/shared/api/hrm'
import { formatDecimal, formatNumber } from '@/shared/i18n'

export type PolicyKind = PolicyValue['kind']

// The groups values are listed in, and their order. A value this version does not know goes last.
const groups: { group: string; keys: string[] }[] = [
  { group: 'wages', keys: ['base_salary', 'min_wage_region_1', 'min_wage_region_2', 'min_wage_region_3', 'min_wage_region_4'] },
  {
    group: 'insurance',
    keys: ['si_employee', 'hi_employee', 'ui_employee', 'si_employer', 'oa_employer', 'oa_decided', 'oa_new', 'oa_new_months', 'oa_new_max_people', 'hi_employer', 'ui_employer', 'union_employer', 'insurance_cap_multiplier', 'insurance_skip_days', 'si_min_months', 'si_foreign_min_months'],
  },
  { group: 'tax', keys: ['personal_deduction', 'personal_deduction_months', 'pit_authorisation_contract_months', 'dependent_deduction', 'pit_brackets', 'pit_flat_rate', 'pit_flat_threshold', 'pit_flat_contract_months', 'pit_non_resident_rate', 'meal_exempt'] },
  { group: 'overtime', keys: ['ot_exempt_hours_month', 'ot_exempt_hours_year', 'ot_hours_per_day'] },
]

export const policyName = (t: TFunction, key: string) => t(`hrm.legal_param.${key}`, { defaultValue: key })

// shift moves the decimal point of a plain decimal in the string itself, so 0.07 is 7 and never
// 7.000000000000001.
export function shift(v: string, places: number): string {
  const m = /^(-?)(\d*)\.?(\d*)$/.exec(v.trim())
  if (!m || !(m[2] + m[3]!)) return ''
  let digits = m[2] + m[3]!
  let point = m[2]!.length + places
  if (point < 1) {
    digits = '0'.repeat(1 - point) + digits
    point = 1
  }
  digits = digits.padEnd(point, '0')
  const whole = digits.slice(0, point).replace(/^0+(?=\d)/, '')
  const frac = digits.slice(point).replace(/0+$/, '')
  return `${m[1]}${whole}${frac && `.${frac}`}`
}

const percent = (fraction: string) => `${formatDecimal(shift(fraction, 2), 6)}%`

// contentText is a value as people read it: a rate as a percentage, a schedule step by step.
export function contentText(t: TFunction, kind: PolicyKind, c: PolicyContent | undefined): string {
  if (!c) return '–'
  if (c.brackets)
    return c.brackets
      .map((b, i, all) =>
        b.upper !== null
          ? t('hrm.legal_param.bracket_upto', { upper: formatNumber(Number(b.upper)), rate: percent(b.rate) })
          : t('hrm.legal_param.bracket_over', { lower: formatNumber(Number(all[i - 1]?.upper ?? 0)), rate: percent(b.rate) }),
      )
      .join(' · ')
  return kind === 'rate' ? percent(c.value ?? '') : formatDecimal(c.value, 6)
}

export const kindOf = (values: PolicyValue[], key: string): PolicyKind => values.find((v) => v.key === key)?.kind ?? 'number'

export type PolicyRow = { key: string; group: string; current?: PolicyValue; next?: PolicyValue }

// policyRows is one row per value: the version in force on day and the first one after it.
export function policyRows(values: PolicyValue[], day: string): PolicyRow[] {
  const known = groups.flatMap((g) => g.keys.map((key) => ({ key, group: g.group })))
  const others = [...new Set(values.map((v) => v.key))].filter((key) => !known.some((k) => k.key === key)).map((key) => ({ key, group: 'other' }))
  return [...known, ...others].flatMap((row) => {
    const versions = values.filter((v) => v.key === row.key).sort((a, b) => a.effective_from.localeCompare(b.effective_from))
    if (versions.length === 0) return []
    return [{ ...row, current: versions.filter((v) => v.effective_from <= day).at(-1), next: versions.find((v) => v.effective_from > day) }]
  })
}

// toDecide counts what waits for this user: changes someone else proposed and a new bundle, none
// of it deferred on day.
export function toDecide(p: Policy, day: string): number {
  const changes = p.waiting.filter((c) => c.allowed_actions.includes('approve') && !deferred(c, day)).length
  return changes + (p.update && !deferred(p.update, day) && p.allowed_actions.includes('approve') ? 1 : 0)
}

// deferred: its last day of waiting has not passed.
export const deferred = (x: Pick<PolicyChange, 'deferred_until'>, day: string) => !!x.deferred_until && x.deferred_until >= day

export type ContentForm = { value: string | number | null; brackets: { upper: string | number | null; rate: string | number }[] }

// toForm and fromForm turn a value into what the form edits, rates as percentages, and back.
export function toForm(kind: PolicyKind, c: PolicyContent | undefined): ContentForm {
  return {
    value: c?.value == null ? '' : kind === 'rate' ? shift(c.value, 2) : c.value,
    brackets: (c?.brackets ?? []).map((b) => ({ upper: b.upper, rate: shift(b.rate, 2) })),
  }
}

export function fromForm(kind: PolicyKind, f: ContentForm): PolicyContent {
  if (kind === 'brackets')
    return { value: null, brackets: f.brackets.map((b) => ({ upper: b.upper === null || b.upper === '' ? null : String(b.upper), rate: shift(String(b.rate), -2) })) }
  const v = String(f.value ?? '')
  return { value: kind === 'rate' ? shift(v, -2) : v, brackets: null }
}
