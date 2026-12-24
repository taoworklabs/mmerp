import { IconBook2, IconListNumbers } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type LedgerLine } from '@/shared/api/accounting'
import { formatDate, formatMoney } from '@/shared/i18n'
import { orgUnit, partner } from '@/shared/master'
import { type Column } from '@/shared/ui/DataTable'
import { DateFilter, FilterChip, LegalEntityFilter, useOrgUnits } from '@/shared/ui/form'
import { ListPage } from '@/shared/ui/page'
import { EmptyState } from '@/shared/ui/states'
import { amount, code, valueColumn } from '@/shared/value'
import { kindLabel, splitBalance } from '../balance'
import { DocumentNumber } from '../components/DocumentNumber'
import { accountOptions, asList, useAccounts, useReportParams } from '../hooks/useAccounting'
import { accountingKeys } from '../keys'
import { balanceSide, blankOn, entrySide } from '../values'

// The opening balance heads the lines; the closing one is the table's footer.
type Row = LedgerLine & { key: string; edge?: 'opening' | 'closing' }
const isEdge = (r: Row) => !!r.edge

const edgeRow = (edge: 'opening' | 'closing', date: string, balance: number): Row => ({
  key: edge,
  edge,
  date,
  balance,
  entry_id: 0,
  doc_type: '',
  doc_id: 0,
  doc_number: '',
  kind: null,
  description: null,
  partner_id: null,
  partner_code: null,
  partner_name: null,
  org_unit_id: null,
  account_code: '',
  debit: 0,
  credit: 0,
})

// LedgerPage: the general ledger of one account over a range; a parent account shows its children's lines.
export function LedgerPage() {
  const { t } = useTranslation()
  const accounts = useAccounts()
  const units = useOrgUnits({}).data ?? []
  const { p, put, entities } = useReportParams()
  const ready = !!p.legal_entity_id && !!p.account_id
  const tracked = !!accounts.data?.find((a) => a.id === p.account_id)?.by_partner
  const range = { legal_entity_id: p.legal_entity_id, account_id: p.account_id, from: p.from, to: p.to }

  const ledger = useQuery({
    queryKey: accountingKeys.ledger(range),
    queryFn: () => unwrap(api.GET('/accounting/ledger', { params: { query: range } })),
    enabled: ready,
    placeholderData: keepPreviousData,
  })

  const columns: Column<Row>[] = [
    { key: 'date', header: t('accounting.ledger.date'), role: 'title', kind: 'date', render: (r) => (r.edge ? t(`accounting.ledger.${r.edge}`) : formatDate(r.date)) },
    blankOn(isEdge, {
      key: 'document',
      header: t('accounting.ledger.document'),
      role: 'meta',
      kind: 'code',
      render: (r) => <DocumentNumber docType={r.doc_type} id={r.doc_id} number={r.doc_number} />,
    }),
    { key: 'description', header: t('accounting.ledger.description'), role: 'meta', render: (r) => r.description ?? (r.kind ? kindLabel(t, r.kind) : '') },
    // Named without the code: the widest of the ledgers has no room for it at 1280px.
    ...(tracked ? [blankOn(isEdge, valueColumn(partner.as('reference'), { key: 'partner', header: t('accounting.ledger.partner'), role: 'meta', value: (r: Row) => (r.partner_id ? { id: r.partner_id, name: r.partner_name } : null) }))] : []),
    blankOn(isEdge, valueColumn(orgUnit.as('reference'), { key: 'org_unit', header: t('accounting.ledger.org_unit'), role: 'hidden', value: (r: Row) => units.find((u) => u.id === r.org_unit_id) ?? null })),
    blankOn(isEdge, valueColumn(code, { key: 'account', header: t('accounting.ledger.account'), role: 'hidden', value: (r: Row) => r.account_code })),
    valueColumn(amount, { key: 'debit', header: t('accounting.side.debit_money'), band: t('accounting.ledger.movement'), role: 'meta', value: (r) => entrySide(r.debit) }),
    valueColumn(amount, { key: 'credit', header: t('accounting.side.credit_money'), band: t('accounting.ledger.movement'), role: 'meta', value: (r) => entrySide(r.credit) }),
    valueColumn(amount, { key: 'balance_debit', header: t('accounting.side.debit_money'), band: t('accounting.ledger.balance'), role: 'meta', strong: true, value: (r) => balanceSide(r.balance, 'debit') }),
    valueColumn(amount, { key: 'balance_credit', header: t('accounting.side.credit_money'), band: t('accounting.ledger.balance'), role: 'meta', strong: true, value: (r) => balanceSide(r.balance, 'credit') }),
  ]
  const lines = ledger.data?.lines ?? []
  // Without lines the opening and closing balance are one figure, said in the empty state.
  const rows = ledger.data && (lines.length ? [edgeRow('opening', p.from, ledger.data.opening), ...lines.map((l, i) => ({ ...l, key: String(i) }))] : [])
  const still = ledger.data ? splitBalance(ledger.data.closing) : { debit: 0, credit: 0 }

  return (
    <ListPage
      title={t('accounting.ledger.title')}
      description={t('accounting.ledger.description_text')}
      filters={
        <>
          <LegalEntityFilter label={t('accounting.common.legal_entity')} options={entities.options} value={p.legal_entity_id || undefined} onChange={put('legal_entity_id')} />
          <FilterChip
            label={t('accounting.ledger.account')}
            icon={IconListNumbers}
            data={accountOptions(accounts.data)}
            searchable
            clearable={false}
            value={p.account_id ? String(p.account_id) : null}
            onChange={put('account_id')}
          />
          <DateFilter label={t('accounting.common.from')} value={p.from} onChange={put('from')} clearable={false} />
          <DateFilter label={t('accounting.common.to')} value={p.to} onChange={put('to')} clearable={false} />
        </>
      }
      list={
        ready
          ? {
              query: asList(ledger, rows),
              table: {
                label: t('accounting.ledger.title'),
                columns,
                rowKey: (r) => r.key,
                footer: ledger.data && edgeRow('closing', p.to, ledger.data.closing),
              },
              empty: {
                title: t('accounting.ledger.no_lines'),
                description: t(still.credit ? 'accounting.ledger.no_lines_credit' : 'accounting.ledger.no_lines_debit', { amount: formatMoney(still.debit || still.credit) }),
              },
              noResults: t('accounting.common.no_results'),
            }
          : undefined
      }
    >
      {!ready && <EmptyState icon={IconBook2} title={t('accounting.ledger.pick')} description={t('accounting.ledger.pick_description')} />}
    </ListPage>
  )
}
