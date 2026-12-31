import { Anchor, Button, Text } from '@mmerp/ui'
import { IconArrowBackUp, IconPencil, IconPlus, IconTrash } from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type PayDayRule, type PayPeriod } from '@/shared/api/hrm'
import { useMe } from '@/shared/auth/me'
import { currentYear, formatDate, formatMonthShort } from '@/shared/i18n'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import { DateField, Form, FormActions, IntegerField, LegalEntityFilter, MonthField, RadioField, SelectField, TextField, useLegalEntities, YearFilter } from '@/shared/ui/form'
import { MenuAction } from '@/shared/ui/MenuAction'
import { Notice } from '@/shared/ui/Notice'
import { notifySuccess } from '@/shared/ui/notify'
import { ColumnsPage, FormModal } from '@/shared/ui/page'
import { ContentSkeleton, EmptyState, ErrorState } from '@/shared/ui/states'
import { Section } from '@/shared/ui/Section'
import { icon } from '@/shared/ui/theme'
import { useAction } from '@/shared/ui/useAction'
import { useListParams } from '@/shared/url/listParams'
import { hrmKeys } from '../keys'

const defaults = { filters: { legal_entity_id: '', year: '' }, sort: '', sorts: [], pageSize: 50 }

const months = (all: string[]) => all.map((m) => formatMonthShort(m)).join(', ')
const weekday = (t: TFunction, date: string) => t(`hrm.calendar.day.${new Date(`${date}T00:00:00Z`).getUTCDay()}`)
const ruleText = (t: TFunction, r: PayDayRule) =>
  t('hrm.pay_calendar.rule', {
    day: r.day === null ? t('hrm.pay_calendar.last_day') : t('hrm.pay_calendar.on_day', { day: r.day }),
    month: t(`hrm.pay_calendar.after.${r.months_after}`),
    off: t(`hrm.pay_calendar.when_off.${r.when_off}`),
  })

// The overview and the payrolls tell of the calendar too.
function useSaved() {
  const { t } = useTranslation()
  const qc = useQueryClient()
  return async () => {
    await Promise.all([hrmKeys.calendars(), hrmKeys.payrolls.all(), hrmKeys.timesheets.lists()].map((queryKey) => qc.invalidateQueries({ queryKey })))
    notifySuccess(t('hrm.pay_calendar.saved'))
  }
}

// PayCalendarPage: when a legal entity pays each period of a year, by its rules or on a day set for one
// period, with the payrolls made for them.
export function PayCalendarPage() {
  const { t } = useTranslation()
  const me = useMe()
  const saved = useSaved()
  const [params, set] = useListParams(defaults)
  const [rule, setRule] = useState<{ rule: PayDayRule | null; from?: PayDayRule; others?: PayDayRule[] } | null>(null)
  const [period, setPeriod] = useState<PayPeriod | null>(null)
  const action = useAction()
  const units = useLegalEntities({ product: 'hrm', permission: 'hrm.payroll.view' }, params.filters.legal_entity_id)
  const entity = units.chosen
  const thisYear = currentYear(me.timezone)
  const year = Number(params.filters.year) || thisYear
  const cal = useQuery({
    queryKey: hrmKeys.payCalendar(entity ?? 0, year),
    queryFn: () => unwrap(api.GET('/hrm/pay-calendars/{legal_entity}', { params: { path: { legal_entity: entity! }, query: { year } } })),
    enabled: entity !== undefined,
  })
  const manage = cal.data?.allowed_actions.includes('manage') ?? false

  const columns: Column<PayPeriod>[] = [
    { key: 'month', header: t('hrm.payroll.month'), role: 'title', kind: 'date', render: (p) => formatMonthShort(p.month) },
    { key: 'pay_date', header: t('hrm.payroll.pay_date'), role: 'meta', kind: 'date', render: (p) => p.pay_date && `${formatDate(p.pay_date)} · ${weekday(t, p.pay_date)}` },
    { key: 'note', header: t('hrm.pay_calendar.note'), role: 'meta', render: (p) => <Notes period={p} /> },
    {
      key: 'payroll',
      header: t('hrm.pay_calendar.payroll'),
      role: 'meta',
      render: (p) =>
        p.payroll && (
          <Text size="sm">
            <Anchor render={<Link to={`/hrm/payrolls/${p.payroll.id}`} />}>{p.payroll.number}</Anchor>
            {` · ${t(`shared.document.status.${p.payroll.status}`)}`}
            {p.payroll.pay_date !== p.pay_date && ` · ${t('hrm.payroll.paid_on', { date: formatDate(p.payroll.pay_date) })}`}
          </Text>
        ),
    },
  ]
  const ruleColumns: Column<PayDayRule>[] = [
    { key: 'from', header: t('hrm.pay_calendar.from_month'), role: 'title', kind: 'date', render: (r) => formatMonthShort(r.from_month) },
    { key: 'rule', header: t('hrm.pay_calendar.pays'), role: 'meta', render: (r) => ruleText(t, r) },
  ]

  const removeRule = async (r: PayDayRule) => {
    const path = { legal_entity: entity!, month: r.from_month }
    const done = await action.run(() => unwrap(api.DELETE('/hrm/pay-calendars/{legal_entity}/rules/{month}', { params: { path } })), {
      confirm: { title: t('hrm.pay_calendar.delete_title'), message: t('hrm.pay_calendar.delete_message', { month: formatMonthShort(r.from_month) }), confirmLabel: t('hrm.calendar.delete'), danger: true },
    })
    if (done) await saved()
  }
  const byRule = async (p: PayPeriod) => {
    const path = { legal_entity: entity!, month: p.month }
    if (await action.run(() => unwrap(api.DELETE('/hrm/pay-calendars/{legal_entity}/periods/{month}', { params: { path } })))) await saved()
  }

  let main
  let side
  if (units.isPending || (entity !== undefined && cal.isPending)) main = <ContentSkeleton />
  else if (units.isError || cal.isError) main = <ErrorState queries={[units, cal]} />
  else if (entity === undefined || !cal.data) main = <EmptyState title={t('hrm.pay_calendar.no_entities')} />
  else {
    const { rules, suggested, periods, no_holidays } = cal.data
    main = (
      <Section
        title={t('hrm.pay_calendar.periods', { year })}
        actions={<YearFilter label={t('hrm.calendar.year')} value={year} years={[thisYear - 1, thisYear, thisYear + 1]} onChange={(y) => set({ filters: { year: String(y) } })} />}
      >
        {rules.length === 0 && (
          <Notice tone="info" title={t('hrm.pay_calendar.no_rule')}>
            {t('hrm.pay_calendar.no_rule_hint')}{' '}
            {suggested && t('hrm.pay_calendar.suggested', { rule: ruleText(t, suggested) })}{' '}
            {suggested && manage && (
              <Button variant="subtle" onClick={() => setRule({ rule: null, from: suggested })}>
                {t('hrm.pay_calendar.use_suggested')}
              </Button>
            )}
          </Notice>
        )}
        {no_holidays.length > 0 && (
          <Notice tone="warning" title={t('hrm.pay_calendar.no_holidays', { years: no_holidays.join(', ') })}>
            {t('hrm.pay_calendar.no_holidays_hint')}{' '}
            {manage && <Anchor render={<Link to={`/hrm/work-calendar?legal_entity=${entity}&year=${no_holidays[0]}`} />}>{t('hrm.nav.work_calendar')}</Anchor>}
          </Notice>
        )}
        <DataTable
          label={t('hrm.pay_calendar.periods', { year })}
          columns={columns}
          rows={periods}
          rowKey={(p) => p.month}
          menu={
            manage
              ? (p) => (
                  <>
                    <MenuAction icon={IconPencil} onClick={() => setPeriod(p)}>
                      {t('hrm.pay_calendar.set_day')}
                    </MenuAction>
                    {p.reason !== null && (
                      <MenuAction icon={IconArrowBackUp} onClick={() => void byRule(p)}>
                        {t('hrm.pay_calendar.by_rule')}
                      </MenuAction>
                    )}
                  </>
                )
              : undefined
          }
        />
      </Section>
    )
    side = (
      <Section
        title={t('hrm.pay_calendar.rules')}
        actions={
          manage && (
            <Button variant="default" leftSection={<IconPlus {...icon.button} />} onClick={() => setRule({ rule: null, from: rules.at(-1), others: rules })}>
              {t('hrm.pay_calendar.add_rule')}
            </Button>
          )
        }
      >
        {rules.length === 0 ? (
          <Text tone="dimmed">{t('hrm.pay_calendar.no_rule')}</Text>
        ) : (
          <DataTable
            label={t('hrm.pay_calendar.rules')}
            columns={ruleColumns}
            rows={rules}
            rowKey={(r) => r.from_month}
            menu={
              manage
                ? (r) => (
                    <>
                      <MenuAction icon={IconPencil} onClick={() => setRule({ rule: r })}>
                        {t('hrm.calendar.edit')}
                      </MenuAction>
                      <MenuAction icon={IconTrash} danger onClick={() => void removeRule(r)}>
                        {t('hrm.calendar.delete')}
                      </MenuAction>
                    </>
                  )
                : undefined
            }
          />
        )}
      </Section>
    )
  }

  return (
    <ColumnsPage
      title={t('hrm.pay_calendar.title')}
      description={t('hrm.pay_calendar.description')}
      filters={<LegalEntityFilter label={t('hrm.calendar.legal_entity')} options={units.options} value={entity} onChange={(v) => set({ filters: { legal_entity_id: v } })} />}
      banner={action.error && <ErrorState message={action.error} />}
      side={side}
    >
      {main}
      {entity !== undefined && rule && <RuleModal entity={entity} rule={rule.rule} from={rule.from} others={rule.others} onClose={() => setRule(null)} />}
      {entity !== undefined && period && <PeriodModal entity={entity} period={period} onClose={() => setPeriod(null)} />}
      {action.dialog}
    </ColumnsPage>
  )
}

// Notes says why the period pays when it does, and what that does to the tax.
function Notes({ period: p }: { period: PayPeriod }) {
  const { t } = useTranslation()
  return (
    <>
      {p.reason !== null && <Text size="sm">{t('hrm.pay_calendar.own', { reason: p.reason })}</Text>}
      {p.moved_from && p.moved_by && (
        <Text size="sm" tone="dimmed">
          {t(`hrm.pay_calendar.moved.${p.moved_by}`, { date: formatDate(p.moved_from) })}
        </Text>
      )}
      {p.shares_month_with.length > 0 && (
        <Text size="sm" tone="warning">
          {t('hrm.pay_calendar.shares', { months: months(p.shares_month_with) })}
        </Text>
      )}
      {p.unpaid_before.length > 0 && (
        <Text size="sm" tone="warning">
          {t('hrm.pay_calendar.unpaid', { months: months(p.unpaid_before) })}
        </Text>
      )}
    </>
  )
}

type RuleForm = { from_month: string | null; months_after: string; end: 'last' | 'day'; day: number | null; when_off: PayDayRule['when_off'] }

// RuleModal edits a rule, or adds one like another (from). Added in the month of one of others it would
// replace that one, so it is refused, and the month is left to pick.
function RuleModal({ entity, rule, from, others = [], onClose }: { entity: number; rule: PayDayRule | null; from?: PayDayRule; others?: PayDayRule[]; onClose: () => void }) {
  const { t } = useTranslation()
  const saved = useSaved()
  const like = rule ?? from
  const form = useForm<RuleForm>({
    mode: 'onTouched',
    defaultValues: {
      from_month: others.length > 0 ? null : (like?.from_month ?? null),
      months_after: String(like?.months_after ?? 0),
      end: like?.day ? 'day' : 'last',
      day: like?.day ?? null,
      when_off: like?.when_off ?? 'earlier',
    },
  })
  const end = useWatch({ control: form.control, name: 'end' })
  async function save(v: RuleForm) {
    if (others.some((o) => o.from_month === v.from_month)) {
      form.setError('from_month', { message: t('hrm.pay_calendar.month_taken') }, { shouldFocus: true })
      return false
    }
    await unwrap(
      api.PUT('/hrm/pay-calendars/{legal_entity}/rules/{month}', {
        params: { path: { legal_entity: entity, month: v.from_month ?? '' } },
        body: { months_after: Number(v.months_after), day: v.end === 'day' ? Number(v.day) : null, when_off: v.when_off },
      }),
    )
    await saved()
    onClose()
  }
  return (
    <FormModal open title={t(rule ? 'hrm.pay_calendar.edit_rule' : 'hrm.pay_calendar.add_rule')} onOpenChange={onClose}>
      <Form form={form} onSubmit={save}>
        <MonthField name="from_month" label={t('hrm.pay_calendar.from_month')} description={t('hrm.pay_calendar.from_month_hint')} readOnly={!!rule} required />
        <SelectField name="months_after" label={t('hrm.pay_calendar.in_month')} required data={[0, 1, 2].map((n) => ({ value: String(n), label: t(`hrm.pay_calendar.in_month.${n}`) }))} />
        <RadioField
          name="end"
          label={t('hrm.pay_calendar.which_day')}
          required
          data={[
            { value: 'day', label: t('hrm.pay_calendar.a_day') },
            { value: 'last', label: t('hrm.pay_calendar.last_day') },
          ]}
        />
        {end === 'day' && (
          <IntegerField name="day" label={t('hrm.pay_calendar.day')} description={t('hrm.pay_calendar.day_hint')} required min={1} max={31} rules={{ min: { value: 1, message: t('hrm.pay_calendar.day_range') }, max: { value: 31, message: t('hrm.pay_calendar.day_range') } }} />
        )}
        <SelectField
          name="when_off"
          label={t('hrm.pay_calendar.off')}
          description={t('hrm.pay_calendar.off_hint')}
          required
          data={(['earlier', 'later', 'keep'] as const).map((k) => ({ value: k, label: t(`hrm.pay_calendar.off.${k}`) }))}
        />
        <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}

function PeriodModal({ entity, period, onClose }: { entity: number; period: PayPeriod; onClose: () => void }) {
  const { t } = useTranslation()
  const saved = useSaved()
  const form = useForm<{ pay_date: string | null; reason: string }>({ mode: 'onTouched', defaultValues: { pay_date: period.pay_date, reason: period.reason ?? '' } })
  async function save(v: { pay_date: string | null; reason: string }) {
    await unwrap(
      api.PUT('/hrm/pay-calendars/{legal_entity}/periods/{month}', {
        params: { path: { legal_entity: entity, month: period.month } },
        body: { pay_date: v.pay_date ?? '', reason: v.reason.trim() },
      }),
    )
    await saved()
    onClose()
  }
  return (
    <FormModal open title={t('hrm.pay_calendar.set_day_title', { month: formatMonthShort(period.month) })} onOpenChange={onClose}>
      <Form form={form} onSubmit={save} errorFields={{ invalid_pay_date: 'pay_date' }}>
        <DateField name="pay_date" label={t('hrm.payroll.pay_date')} description={t('hrm.pay_calendar.set_day_hint')} required />
        <TextField name="reason" label={t('hrm.pay_calendar.reason')} required maxLength={500} />
        {period.payroll && (
          <Text size="sm" tone="dimmed">
            {t('hrm.pay_calendar.keeps', { number: period.payroll.number })}
          </Text>
        )}
        <FormActions submitLabel={t('hrm.common.save')} onCancel={onClose} cancelLabel={t('hrm.common.cancel')} />
      </Form>
    </FormModal>
  )
}
