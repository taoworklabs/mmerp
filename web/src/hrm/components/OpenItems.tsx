import { Anchor } from '@mmerp/ui'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import type { OpenItem } from '@/shared/api/hrm'
import { Notice } from '@/shared/ui/Notice'

// How many people a notice names before it counts the rest.
const named = 5

function who(t: TFunction, item: OpenItem) {
  if (item.legal_entity) return t('hrm.payroll.open.entity')
  if (item.employees == null) return t('hrm.payroll.open.withheld')
  const people = item.people?.map((p) => `${p.code} · ${p.full_name}`)
  if (!people) return t('hrm.payroll.open.count', { n: item.employees })
  const names = people.slice(0, named).join(', ')
  return people.length > named ? t('hrm.payroll.open.more', { names, n: people.length - named }) : names
}

// OpenItems says what a payroll's amounts only assume, and who can settle it: what nobody stated is
// for the company to state, what the law leaves open is for no one here.
export function OpenItems({ items }: { items: OpenItem[] }) {
  const { t } = useTranslation()
  // Months whose people nobody stated are told on their own, with which.
  const facts = items.filter((i) => i.kind === 'fact' && !i.key.startsWith('insured_peak'))
  const law = items.filter((i) => i.kind === 'law')
  const name = (i: OpenItem) => i.name ?? t(`hrm.payroll.open.${i.key}`, { defaultValue: i.key })
  return (
    <>
      {facts.length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.open.fact')}>
          {t('hrm.payroll.open.fact_hint')}{' '}
          {facts.map((i) => (
            <div key={i.key}>
              {t('hrm.payroll.open.item', { name: name(i), who: who(t, i) })}
              {i.key === 'relationship' && (
                <>
                  {' '}
                  <Anchor render={<Link to="/hrm/contract-types" />}>{t('hrm.payroll.open.contract_types')}</Anchor>
                </>
              )}
            </div>
          ))}
        </Notice>
      )}
      {law.length > 0 && (
        <Notice tone="warning" title={t('hrm.payroll.open.law')}>
          {t('hrm.payroll.open.law_hint')}
          {law.map((i) => (
            <div key={i.key}>{i.legal_entity ? t('hrm.payroll.open.entity_law', { name: name(i), note: i.note }) : i.case ? t('hrm.payroll.open.law_item', { name: name(i), case: i.case, who: who(t, i), note: i.note }) : t('hrm.payroll.open.item', { name: name(i), who: who(t, i) })}</div>
          ))}
        </Notice>
      )}
    </>
  )
}
