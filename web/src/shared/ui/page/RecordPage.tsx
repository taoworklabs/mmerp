import { Anchor, Group, Stack, Tabs } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
import { useUnsaved } from '../form'
import { MoreActions } from '../MoreActions'
import { Notice } from '../Notice'
import { Page, type PageHeaderProps } from './Page'

// A part of the record: its tab's value on the URL, label (a count once known) and content.
export type RecordTab = { value: string; label: string; content: ReactNode }

type Props = Omit<PageHeaderProps, 'tabs' | 'withBack' | 'plain'> & {
  // MenuAction children: the rarer and the destructive actions, in a "…" menu after the buttons.
  more?: ReactNode
  // The record's parts, the first (its overview) open by default; a label may carry a count.
  // Without tabs the record reads on one page, its children the whole of it.
  tabs?: RecordTab[]
  // Tab values of older links and the tab they now open.
  aliases?: Record<string, string>
  // Outside the tabs, e.g. a modal the header opens.
  children?: ReactNode
}

// RecordPage: one record with much to read (an employee). A summary header (breadcrumb ending with
// the page, title with status, key facts, actions on the right), then the record's parts as tabs on
// the header's rule, each the full width; the open tab is on the URL. The whole width, as a list.
export function RecordPage({ more, actions, tabs, aliases, children, ...header }: Props) {
  const all = (actions || more) && (
    <Group gap="xs" justify="end" wrap={false}>
      {actions}
      {more && <MoreActions place="page">{more}</MoreActions>}
    </Group>
  )
  if (!tabs)
    return (
      <Page {...header} withBack actions={all}>
        {children}
      </Page>
    )
  return (
    <Tabbed tabs={tabs} aliases={aliases} header={header} actions={all}>
      {children}
    </Tabbed>
  )
}

function Tabbed({
  tabs,
  aliases,
  header,
  actions: all,
  children,
}: {
  tabs: RecordTab[]
  aliases?: Record<string, string>
  header: Omit<Props, 'more' | 'actions' | 'tabs' | 'aliases' | 'children'>
  actions: ReactNode
  children: ReactNode
}) {
  const [search, setSearch] = useSearchParams()
  const unsaved = useUnsaved()
  const first = tabs[0]?.value ?? ''
  const asked = search.get('tab') ?? ''
  const wanted = aliases?.[asked] ?? asked
  const tab = tabs.some((x) => x.value === wanted) ? wanted : first
  return (
    <Tabs
      value={tab}
      onChange={(v) => {
        const next = new URLSearchParams(search)
        if (!v || v === first) next.delete('tab')
        else next.set('tab', v)
        // Replaced, not pushed: Back leaves the record rather than walking back through its tabs.
        setSearch(next, { replace: true })
      }}
    >
      <Page
        {...header}
        withBack
        actions={all}
        tabs={
          <Tabs.List scroll onRule activateOnFocus={!unsaved}>
            {tabs.map((x) => (
              <Tabs.Tab key={x.value} value={x.value}>
                {x.label}
              </Tabs.Tab>
            ))}
          </Tabs.List>
        }
      >
        {tabs.map((x) => (
          <Tabs.Panel key={x.value} value={x.value}>
            {x.content}
          </Tabs.Panel>
        ))}
        {children}
      </Page>
    </Tabs>
  )
}

// SeeAll, on a digest's title line, opens the tab holding the whole of it; over a tab cut short,
// the list holding the whole of it (`to`, filtered to the record).
export function SeeAll(props: { tab: string } | { to: string }) {
  const { t } = useTranslation()
  const tab = 'tab' in props
  return (
    <Anchor render={<Link to={tab ? `?tab=${props.tab}` : props.to} replace={tab} />} size="sm">
      {t('shared.record.see_all')}
    </Anchor>
  )
}

// TabContent is the body of a tab holding a list: its actions on the right like the page's own,
// the failure of the last action, then the list (and the tab's dialogs).
export function TabContent({ actions, error, children }: { actions?: ReactNode; error?: string | null; children: ReactNode }) {
  return (
    <Stack gap="md">
      {actions && <Group justify="end">{actions}</Group>}
      {error && <Notice tone="danger">{error}</Notice>}
      {children}
    </Stack>
  )
}
