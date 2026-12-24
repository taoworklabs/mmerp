import { Anchor } from '@mmerp/ui'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import type { Payroll } from '@/shared/api/hrm'
import { formatMonthShort, formatNumber } from '@/shared/i18n'
import { Notice } from '@/shared/ui/Notice'

// EntityStanding says why the legal entity pays a rate other than the ordinary one, and which
// earlier months its rate still waits for.
export function EntityStanding({ payroll: p, standing: s, link }: { payroll: Payroll; standing: NonNullable<Payroll['legal_entity']>; link: boolean }) {
  const { t } = useTranslation()
  const open = link && (
    <>
      {' '}
      <Anchor render={<Link to="/hrm/policy" />}>{t('hrm.payroll.months_open')}</Anchor>
    </>
  )
  const cost = (n: number) => (n > 0 ? t('hrm.payroll.months_changed_more', { amount: formatNumber(n) }) : t('hrm.payroll.months_changed_less', { amount: formatNumber(-n) }))
  return (
    <>
      {s.missing_months.length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.months_missing')}>
          {t('hrm.payroll.months_missing_hint', { name: p.legal_entity_name, months: s.missing_months.map(formatMonthShort).join(', ') })}
          {open}
        </Notice>
      )}
      {s.changed_months.length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.months_changed')}>
          {t('hrm.payroll.months_changed_hint')}
          {open}
          {s.changed_months.map((m) => (
            <div key={m.payroll_id}>
              {t('hrm.payroll.months_changed_item', { month: formatMonthShort(m.month) })} ·{' '}
              <Anchor render={<Link to={`/hrm/payrolls/${m.payroll_id}`} />}>{m.number}</Anchor>
              {m.cost ? `: ${cost(m.cost)}` : ''}
            </div>
          ))}
        </Notice>
      )}
      {s.classes.length > 0 && (
        <Notice tone="info" title={t(s.missing_months.length > 0 ? 'hrm.payroll.entity_trial' : 'hrm.payroll.entity', { name: p.legal_entity_name })}>
          {s.classes.map((c) => (
            <div key={c.name}>{t('hrm.payroll.coverage.item', { name: c.name, what: c.value })}</div>
          ))}
          {s.most != null && (s.least === s.most ? t('hrm.payroll.entity_people', { n: s.most }) : t('hrm.payroll.entity_people_between', { least: s.least, most: s.most }))}
        </Notice>
      )}
    </>
  )
}
