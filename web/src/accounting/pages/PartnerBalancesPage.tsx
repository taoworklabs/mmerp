import { Anchor } from '@mmerp/ui'
import { IconListNumbers, IconUsers } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type PartnerBalanceRow } from '@/shared/api/accounting'
import { partner } from '@/shared/master'
import { type Column } from '@/shared/ui/DataTable'
import { DateFilter, FilterChip, LegalEntityFilter } from '@/shared/ui/form'
import { ListPage } from '@/shared/ui/page'
import { EmptyState } from '@/shared/ui/states'
import { amount, code, dong, valueColumn } from '@/shared/value'
import { accountOptions, asList, useAccounts, useReportParams } from '../hooks/useAccounting'
import { accountingKeys } from '../keys'
import { balanceSide, blankOn } from '../values'

// The totals row carries only the period's debits and credits; balances on both sides do not add up.
type Row = PartnerBalanceRow & { total?: boolean }
const isTotal = (r: Row) => !!r.total

// PartnerBalancesPage: per partner and tracked account, the opening balance, the period's debits
// and credits and the closing balance; a partner opens their ledger over the same range.
export function PartnerBalancesPage() {
  const { t } = useTranslation()
  const accounts = useAccounts()
  const { p, put, entities } = useReportParams()
  const range = { legal_entity_id: p.legal_entity_id, from: p.from, to: p.to, ...(p.account_id ? { account_id: p.account_id } : {}) }
  const balances = useQuery({
    queryKey: accountingKeys.partnerBalances(range),
    queryFn: () => unwrap(api.GET('/accounting/partner-balances', { params: { query: range } })),
    enabled: !!range.legal_entity_id,
    placeholderData: keepPreviousData,
  })

  const ledgerOf = (r: Row) =>
    `/accounting/partner-ledger?${new URLSearchParams({ legal_entity_id: String(p.legal_entity_id), partner_id: String(r.partner_id), account_id: String(r.account_id), from: p.from, to: p.to })}`
  const opening = t('accounting.trial.opening')
  const movement = t('accounting.trial.movement')
  const closing = t('accounting.trial.closing')
  const columns: Column<Row>[] = [
    {
      key: 'partner',
      header: t('accounting.partners.partner'),
      role: 'title',
      render: (r) => (r.total ? r.partner_name : <Anchor render={<Link to={ledgerOf(r)} />}>{partner.as('primary').render({ id: r.partner_id, name: r.partner_name, code: r.partner_code }, 'cell')}</Anchor>),
    },
    blankOn(isTotal, valueColumn(code, { key: 'account', header: t('accounting.partners.account'), role: 'meta', value: (r: Row) => r.account_code })),
    blankOn(isTotal, valueColumn(amount, { key: 'opening_debit', header: t('accounting.side.debit_money'), band: opening, role: 'hidden', value: (r: Row) => balanceSide(r.opening, 'debit') })),
    blankOn(isTotal, valueColumn(amount, { key: 'opening_credit', header: t('accounting.side.credit_money'), band: opening, role: 'hidden', value: (r: Row) => balanceSide(r.opening, 'credit') })),
    valueColumn(amount, { key: 'debit', header: t('accounting.side.debit_money'), band: movement, role: 'meta', value: (r) => dong(r.debit) }),
    valueColumn(amount, { key: 'credit', header: t('accounting.side.credit_money'), band: movement, role: 'meta', value: (r) => dong(r.credit) }),
    blankOn(isTotal, valueColumn(amount, { key: 'closing_debit', header: t('accounting.side.debit_money'), band: closing, role: 'meta', strong: true, value: (r: Row) => balanceSide(r.closing, 'debit') })),
    blankOn(isTotal, valueColumn(amount, { key: 'closing_credit', header: t('accounting.side.credit_money'), band: closing, role: 'meta', strong: true, value: (r: Row) => balanceSide(r.closing, 'credit') })),
  ]
  const d = balances.data
  const footer: Row | undefined = d && {
    total: true,
    account_id: 0,
    account_code: '',
    partner_id: 0,
    partner_code: '',
    partner_name: t('accounting.trial.total'),
    opening: d.total_opening,
    debit: d.total_debit,
    credit: d.total_credit,
    closing: d.total_closing,
  }

  return (
    <ListPage
      title={t('accounting.partners.title')}
      description={t('accounting.partners.description')}
      filters={
        <>
          <LegalEntityFilter label={t('accounting.common.legal_entity')} options={entities.options} value={p.legal_entity_id || undefined} onChange={put('legal_entity_id')} />
          <FilterChip
            label={t('accounting.partners.account')}
            icon={IconListNumbers}
            data={accountOptions(accounts.data, (a) => !!a.by_partner)}
            value={p.account_id ? String(p.account_id) : null}
            onChange={put('account_id')}
          />
          <DateFilter label={t('accounting.common.from')} value={p.from} onChange={put('from')} clearable={false} />
          <DateFilter label={t('accounting.common.to')} value={p.to} onChange={put('to')} clearable={false} />
        </>
      }
      list={
        range.legal_entity_id
          ? {
              query: asList(balances, d?.rows),
              table: { label: t('accounting.partners.title'), columns, rowKey: (r) => `${r.account_id}-${r.partner_id}`, footer },
              empty: { title: t('accounting.partners.empty'), description: t('accounting.partners.empty_description') },
              noResults: t('accounting.common.no_results'),
            }
          : undefined
      }
    >
      {!range.legal_entity_id && !entities.isPending && <EmptyState icon={IconUsers} title={t('accounting.common.no_legal_entity')} />}
    </ListPage>
  )
}
