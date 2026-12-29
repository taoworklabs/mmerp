import { IconCalendarEvent } from '@tabler/icons-react'
import type { TFunction } from 'i18next'
import type { EmployeeListItem, LegalEntityAnswers, LegalEntityMonth, PITAuthorisationPerson, PolicyChange, PolicyValue } from '@/shared/api/hrm'
import { formatDate } from '@/shared/i18n'
import type { EntityData, StateData } from '@/shared/ui/value'
import { defineActive, defineEntity, defineState } from '@/shared/value'
import { EmployeeLink } from './components/EmployeeLink'

type EmployeeState = EmployeeListItem['status']

export const employee = defineEntity({ identity: 'name-first', nature: 'person', link: EmployeeLink })

// employeeOf is who a document is about. It has no id, so no link: an approver may be asked about
// someone whose profile they may not open.
export const employeeOf = (d: { employee_code: string; employee_name: string }): EntityData => ({ name: d.employee_name, code: d.employee_code })

// personOf names someone a document is of alone, linked no more than employeeOf is.
export const personOf = (p: { code: string; full_name: string } | null): EntityData | null => p && { name: p.full_name, code: p.code }

export const employeeState = defineState<EmployeeState>({
  active: { label: 'hrm.employee.status.active', tone: 'success' },
  terminated: { label: 'hrm.employee.status.terminated', tone: 'neutral' },
})

// employeeStateOf warns of who is about to leave. The API sends the last day of someone still here
// only to who may know of it, so its being there is the permission.
export function employeeStateOf(t: TFunction, e: Pick<EmployeeListItem, 'status' | 'termination_date'>): StateData<EmployeeState> {
  if (e.status !== 'active' || !e.termination_date) return { state: e.status }
  return { state: e.status, notice: { severity: 'warning', icon: IconCalendarEvent, text: t('hrm.employee.status.leaving', { date: formatDate(e.termination_date) }) } }
}

export const jobTitleState = defineActive({ on: 'hrm.job_title.in_use', off: 'hrm.job_title.retired' })
export const contractTypeState = defineActive({ on: 'hrm.contract_type.in_use', off: 'hrm.contract_type.retired' })
// A contract type from before its kind was asked: someone has to say it.
export const missingCategory = defineState<'none'>({
  none: { label: 'hrm.contract_type.category.none', tone: 'warning' },
})
export const payComponentState = defineActive({ on: 'hrm.pay_component.in_use', off: 'hrm.pay_component.retired' })
export const leaveTypeState = defineActive({ on: 'hrm.leave_type.in_use', off: 'hrm.leave_type.retired' })
export const shiftTypeState = defineActive({ on: 'hrm.shift_type.in_use', off: 'hrm.shift_type.retired' })

// Deferred is a pending change put off; its day follows the word.
export const policyChangeState = defineState<PolicyChange['status'] | 'deferred'>({
  pending: { label: 'hrm.policy.undecided', tone: 'warning', mine: 'shared.document.status.awaiting_me' },
  deferred: { label: 'hrm.policy.deferred_until', tone: 'neutral' },
  approved: { label: 'hrm.policy.status.approved', tone: 'success' },
  replaced: { label: 'hrm.policy.status.replaced', tone: 'neutral' },
  rejected: { label: 'hrm.policy.status.rejected', tone: 'danger' },
})

// Where a statutory value comes from. One of unknown origin waits for someone to settle it.
export const policySource = defineState<PolicyValue['source']>({
  bundle: { label: 'hrm.policy.source.bundle', tone: 'neutral' },
  own: { label: 'hrm.policy.source.own', tone: 'info' },
  legacy_unknown: { label: 'hrm.policy.source.legacy_unknown', tone: 'warning' },
})

// A new bundle that would change what the company set itself: whoever approves it must look.
export const policyConflict = defineState<'conflict'>({
  conflict: { label: 'hrm.policy.update_conflict', tone: 'warning' },
})

type AnswerState = 'unconfirmed' | 'outdated' | 'held' | 'confirmed'

export const answerState = defineState<AnswerState>({
  unconfirmed: { label: 'hrm.question.unconfirmed', tone: 'warning' },
  outdated: { label: 'hrm.question.outdated', tone: 'warning' },
  held: { label: 'hrm.question.held', tone: 'danger' },
  confirmed: { label: 'hrm.question.confirmed', tone: 'success' },
})

// answerStateOf is where a legal entity stands on a question: its latest answer decides, and one
// that no longer counts matters before the payrolls it holds back.
export function answerStateOf({ answers: [last] }: Pick<LegalEntityAnswers, 'answers'>): StateData<AnswerState> {
  if (!last) return { state: 'unconfirmed' }
  return { state: last.outdated ? 'outdated' : last.unserved_from ? 'held' : 'confirmed' }
}

// How many people a legal entity insured in a month: told by its payroll, stated by someone, or not
// known. One whose payroll came out otherwise has to be put right.
export const entityMonthState = defineState<LegalEntityMonth['source'] | 'changed'>({
  payroll: { label: 'hrm.entity_months.counted', tone: 'success' },
  stated: { label: 'hrm.entity_months.stated', tone: 'success' },
  missing: { label: 'hrm.entity_months.missing', tone: 'warning' },
  changed: { label: 'hrm.entity_months.changed', tone: 'danger' },
})

// What an employee stated under a rule since changed, or for a time now past: it has to be asked again.
export const factState = defineState<'outdated' | 'expired'>({
  outdated: { label: 'hrm.fact.outdated', tone: 'warning' },
  expired: { label: 'hrm.fact.expired', tone: 'warning' },
})

// Whether someone confirmed under which class the tax returns have a payroll line.
export const taxClassState = defineState<'open' | 'changed' | 'confirmed'>({
  open: { label: 'hrm.pit_classes.state.open', tone: 'warning' },
  changed: { label: 'hrm.pit_classes.state.changed', tone: 'warning' },
  confirmed: { label: 'hrm.pit_classes.state.confirmed', tone: 'success' },
})

type Eligibility = NonNullable<PITAuthorisationPerson['eligibility']>

// Whether someone lets the legal entity finalise their tax, or why they cannot.
export type AuthorisationState = Exclude<Eligibility, 'eligible'> | 'authorised' | 'not_authorised' | 'elsewhere'
export const authorisationState = defineState<AuthorisationState>({
  authorised: { label: 'hrm.pit_authorisations.authorised', tone: 'success' },
  not_authorised: { label: 'hrm.pit_authorisations.not_authorised', tone: 'neutral' },
  elsewhere: { label: 'hrm.pit_authorisations.elsewhere', tone: 'neutral' },
  review: { label: 'hrm.pit_authorisations.eligibility.review', tone: 'warning' },
  ineligible: { label: 'hrm.pit_authorisations.eligibility.ineligible', tone: 'danger' },
  unsupported: { label: 'hrm.pit_authorisations.eligibility.unsupported', tone: 'neutral' },
})
