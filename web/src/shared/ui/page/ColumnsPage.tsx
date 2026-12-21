import { breakpoint, FilterBar, RecordColumns, Stack, useMediaQuery } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Page, type PageHeaderProps } from './Page'

type Props = Omit<PageHeaderProps, 'tabs' | 'summary' | 'withBack' | 'plain'> & {
  // What the whole page is about (the legal entity); a filter of one part sits on that part's title line.
  filters?: ReactNode
  // Under the header, over both columns: a page-level error.
  banner?: ReactNode
  // The short part, a Section: beside the main one from 1024px, before it below. Without it (still loading, failed) the
  // main part takes the width.
  side?: ReactNode
  // The long part, a Section.
  children: ReactNode
}

// ColumnsPage: a settings page of two related parts, a long list and a short one read with it.
// The page scrolls as a whole, unlike a list's.
export function ColumnsPage({ filters, banner, side, children, ...header }: Props) {
  const { t } = useTranslation()
  const wide = useMediaQuery(`(min-width: ${breakpoint.md})`, true)
  return (
    <Page {...header} summary={filters && <FilterBar label={t('shared.list.filters')} filters={filters} />}>
      {banner}
      {!side ? (
        children
      ) : wide ? (
        <RecordColumns main={children} side={side} />
      ) : (
        // Reordered in the document, not by CSS, so reading and tabbing follow what is seen.
        <Stack gap={0}>
          {side}
          {children}
        </Stack>
      )}
    </Page>
  )
}
