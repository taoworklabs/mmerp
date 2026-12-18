import { Anchor, Group, Text, Tooltip, useDebouncedValue } from '@mmerp/ui'
import { IconAlertCircle } from '@tabler/icons-react'
import { keepPreviousData, useQuery, type QueryKey } from '@tanstack/react-query'
import { createContext, useContext, type ReactNode } from 'react'
import { useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { codeText, formatNumber } from '@/shared/i18n'
import { LinesTotals, ReadValue } from '@/shared/ui/form'
import { icon } from '@/shared/ui/theme'
import classes from './LineCells.module.css'

// What a line's amounts depend on, as the preview endpoints take it.
export type PreviewLine = { quantity: string; unit_price: number; discount_percent: string; vat_rate: string }
// Without the date and org unit the server prices the nets only: VAT and total come back null.
export type PreviewRequest = { date?: string; org_unit_id?: number; lines: PreviewLine[] }
export type PreviewResponse = {
  lines: { amount: number; discount: number; net: number; vat: number | null; error?: string }[]
  totals: { subtotal: number; discount_total: number; vat_total: number | null; total: number | null }
}

type FormLine = { item_id?: string | null; quantity?: string; unit_price?: number | null; discount_percent?: string; vat_rate?: string | null }

// A line is sent once it has an item and what its amounts depend on; the others show none yet.
// This only tells whether a line is filled in: every amount is the server's.
function toPreviewLine(l: FormLine): PreviewLine | null {
  if (!l.item_id || !l.quantity || l.unit_price == null || !l.vat_rate) return null
  return { quantity: l.quantity, unit_price: l.unit_price, discount_percent: l.discount_percent || '0', vat_rate: l.vat_rate }
}

// Typing a figure waits this long before asking, so a number is priced once, not per digit.
const delay = 400

type Status = 'incomplete' | 'pending' | 'calculated' | 'failed'

type Preview = {
  status: Status
  // The line's preview, undefined while it has none (not filled in, or the lines moved since).
  line: (index: number) => PreviewResponse['lines'][number] | undefined
  totals?: PreviewResponse['totals']
  retry: () => void
}

const PreviewContext = createContext<Preview | null>(null)

type Asked = { body: PreviewRequest; positions: number[]; count: number }

// LinesPreview prices a draft's lines on the server while they are typed (the server is the
// only one to count money), for PreviewNet and PreviewTotals inside it. It watches the form
// itself, so a new price re-renders those two and not the lines' inputs. Stale answers never
// show: each answer belongs to the request it was asked for, and a newer one cancels it.
export function LinesPreview({
  queryKey,
  fetch,
  date = 'date',
  orgUnit = 'org_unit_id',
  lines = 'lines',
  children,
}: {
  queryKey: QueryKey
  fetch: (body: PreviewRequest, signal: AbortSignal) => Promise<PreviewResponse>
  // Names of the form's fields.
  date?: string
  orgUnit?: string
  lines?: string
  children: ReactNode
}) {
  const [d, unit, rows] = useWatch({ name: [date, orgUnit, lines] }) as [string | null, string | null, FormLine[] | undefined]
  const all = rows ?? []
  const sent = all.map(toPreviewLine)
  const positions = sent.flatMap((l, i) => (l ? [i] : []))
  const body: PreviewRequest = { lines: positions.map((i) => sent[i]!) }
  if (d) body.date = d
  if (unit) body.org_unit_id = Number(unit)
  const asked: Asked | null = positions.length > 0 ? { body, positions, count: all.length } : null
  const key = JSON.stringify(asked)
  const [settled] = useDebouncedValue(key, delay)
  const ask = JSON.parse(settled) as Asked | null
  const query = useQuery({
    queryKey: [...queryKey, settled],
    queryFn: async ({ signal }) => ({ asked: ask!, answer: await fetch(ask!.body, signal) }),
    enabled: !!ask,
    placeholderData: keepPreviousData,
    retry: false,
    staleTime: 30_000,
  })
  const waiting = key !== settled || query.isFetching
  // incomplete: the nets are priced but VAT waits for the date and org unit.
  const status: Status = waiting ? 'pending' : query.isError ? 'failed' : !d || !unit ? 'incomplete' : 'calculated'
  const data = asked ? query.data : undefined
  const preview: Preview = {
    status,
    line: (index) => {
      if (!data || data.asked.count !== all.length) return undefined
      const at = data.asked.positions.indexOf(index)
      return at < 0 || !sent[index] ? undefined : data.answer.lines[at]
    },
    totals: data?.answer.totals,
    retry: () => void query.refetch(),
  }
  return <PreviewContext.Provider value={preview}>{children}</PreviewContext.Provider>
}

// PreviewNet is line `index`'s net amount (amount less discount) from the preview: dimmed while
// a newer one is being priced, "—" while the line has none, the reason when a save would refuse
// the line. label shows it with its label, for a line laid out as a card.
export function PreviewNet({ index, label }: { index: number; label?: string }) {
  const { t } = useTranslation()
  const preview = useContext(PreviewContext)
  const line = preview?.line(index)
  const busy = preview?.status === 'pending'
  let value: ReactNode = (
    <Text size="sm" align="end" tone={busy || !line ? 'dimmed' : undefined} aria-busy={busy || undefined}>
      {line && !line.error ? formatNumber(line.net) : '—'}
    </Text>
  )
  if (line?.error) {
    const reason = codeText(t, line.error, { line: index + 1 })
    value = (
      <Group gap="xxs" justify="end" wrap={false}>
        <Tooltip label={reason}>
          <Text render={<span />} role="img" tone="danger" aria-label={reason} className={classes.mark}>
            <IconAlertCircle {...icon.text} />
          </Text>
        </Tooltip>
        {value}
      </Group>
    )
  }
  return label ? <ReadValue label={label}>{value}</ReadValue> : value
}

// PreviewTotals sums the previewed lines under the table. Its note, always one line so nothing
// moves, says what the figures are: an estimate the save counts again, being counted, or not
// counted (with a retry). A draft is saved whatever the preview's state.
export function PreviewTotals({ labels }: { labels: { subtotal: string; discount_total: string; vat_total: string; total: string } }) {
  const { t } = useTranslation()
  const preview = useContext(PreviewContext)
  const totals = preview?.status === 'failed' ? undefined : preview?.totals
  const figure = (v: number | null | undefined) => (v == null ? '—' : formatNumber(v))
  const note: Record<Status, ReactNode> = {
    incomplete: t('shared.lines.preview_incomplete'),
    pending: t('shared.lines.preview_pending'),
    calculated: t('shared.lines.preview_estimate'),
    failed: (
      <>
        {t('shared.lines.preview_failed')}{' '}
        <Anchor render={<button />} type="button" size="sm" onClick={preview?.retry}>
          {t('shared.lines.preview_retry')}
        </Anchor>
      </>
    ),
  }
  return (
    <LinesTotals
      note={note[preview?.status ?? 'incomplete']}
      busy={preview?.status === 'pending'}
      rows={[
        [labels.subtotal, figure(totals?.subtotal)],
        [labels.discount_total, figure(totals?.discount_total)],
        [labels.vat_total, figure(totals?.vat_total)],
        [labels.total, figure(totals?.total)],
      ]}
    />
  )
}
