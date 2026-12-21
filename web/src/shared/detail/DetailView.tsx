import { Anchor, Group, KeyFacts, Panel, RecordColumns, Stack, Text } from '@mmerp/ui'
import { useEffect, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
// Not the index: DocumentScreen, in it, is built on DetailView.
import { ActivityFeed } from '@/shared/document/ActivityFeed'
import { useAttachmentSection } from '@/shared/document/AttachmentPanel'
import { DocumentPage, RecordPage, SeeAll, type Crumb, type RecordTab } from '@/shared/ui/page'
import type { DocumentSection } from '@/shared/ui/page'
import { ContactActions } from '@/shared/ui/ContactActions'

// How many comments and changes the activity shows until it is opened in full.
const digestSize = 5

// A figure that leads to action or a decision (left to receive, stock available, leave left), never
// a count a tab already shows. `to` opens where it comes from: a filtered list, or `?tab=` a tab.
export type Fact = { label: string; value: ReactNode; tone?: 'warning' | 'danger'; to?: string }
// At most four key facts: what is read first, not a second overview.
export type Facts = [] | [Fact] | [Fact, Fact] | [Fact, Fact, Fact] | [Fact, Fact, Fact, Fact]

// The record whose attachments or activity the page shows.
export type DocRef = { docType: string; id: number }

type Header = {
  title: string
  breadcrumbs: Crumb[]
  status?: ReactNode
  // One line under the title: code, unit, and the contacts worth a click.
  subtitle?: ReactNode
  // Something the reader must not miss (the employee has left), above the facts.
  warning?: ReactNode
  facts?: Facts
  actions?: ReactNode
  // Outside the tabs, e.g. a dialog an action opens.
  children?: ReactNode
}

// A record's values go as sections in the main column, and beside them an aside growing with the page:
// the page's own sections (who or what the record relates to, usually its FieldGroups of
// relations, then digests of related records), then a count of the files and the recent activity,
// each opening its tab. Without tabs of its own the record has no tab bar: the files are listed in
// the aside and the activity opens in place.
export type RecordViewProps = Header & {
  aside?: ReactNode
  variant?: 'record'
  // The record's own parts, each a tab holding a whole table (contracts, orders).
  tabs?: RecordTab[]
  // Left of the title, e.g. a person's avatar.
  leading?: ReactNode
  // Call or write from the header, beside the subtitle; the values live in the contact section.
  contact?: { phone?: string | null; email?: string | null }
  // MenuAction children: the rarer and the destructive actions.
  more?: ReactNode
  // The overview's values: FieldGroups.
  overview: ReactNode
  // Under the values, blocks that are not plain fields (a contract's terms).
  content?: ReactNode
  // Declared only where the record has them (a user has no activity).
  attachments?: DocRef
  activity?: DocRef
  // Tab values of older links and the tab, or part, they now open.
  aliases?: Record<string, string>
}

export type DocumentViewProps = Header & {
  variant: 'document'
  overview: ReactNode
  content?: ReactNode
  // A document-level error from its last action.
  error?: string | null
  // The side column: approval, then the page's own sections; attachments and activity follow the values.
  approval: ReactNode
  // What the document relates to (who else is away over a leave's days).
  aside?: DocumentSection[]
  attachments?: DocRef
  activity: DocRef
  // Values longer than the page (a payroll): files and activity stay in the side column.
  tall?: boolean
  // It only reads: no value is edited any more.
  locked?: boolean
}

export type DetailViewProps = RecordViewProps | DocumentViewProps

// DetailView is the frame of every record's and document's page. The header always reads back,
// title and status, subtitle, warning, key facts; the parts come in a fixed order, so a page only
// says what it has. A record shows its overview then its parts as tabs on the URL (none when it has
// no parts of its own); a document its values beside approval, related, attachments and activity.
export function DetailView(props: DetailViewProps) {
  if (props.attachments) return <WithAttachments {...props} attachments={props.attachments} />
  return <Frame {...props} files={null} />
}

function WithAttachments(props: DetailViewProps & { attachments: DocRef }) {
  const files = useAttachmentSection(props.attachments.docType, props.attachments.id)
  return <Frame {...props} files={files} />
}

function summary(warning: ReactNode, facts: Facts | undefined) {
  if (!warning && !facts?.length) return undefined
  return (
    <>
      {warning}
      {facts && facts.length > 0 && (
        <KeyFacts
          facts={facts.map(({ to, ...f }) => ({
            ...f,
            // A tab of the same page replaces the entry, as the tab bar does.
            link: to ? <Link to={to} replace={to.startsWith('?')} /> : undefined,
          }))}
        />
      )}
    </>
  )
}

const isDocument = (p: DetailViewProps): p is DocumentViewProps => p.variant === 'document'

// The subtitle, with the record's contact actions after it.
function description(subtitle: ReactNode, contact: RecordViewProps['contact']) {
  if (!contact?.phone && !contact?.email) return subtitle
  return (
    <Group gap="xs" render={<span />}>
      {subtitle}
      <ContactActions phone={contact.phone} email={contact.email} />
    </Group>
  )
}

type Files = (DocumentSection & { count?: number }) | null

function Frame(props: DetailViewProps & { files: Files }) {
  const { t } = useTranslation()
  const { title, breadcrumbs, status, subtitle, warning, facts, actions, children, files } = props
  const header = {
    title,
    breadcrumbs,
    status,
    description: isDocument(props) ? subtitle : description(subtitle, props.contact),
    summary: summary(warning, facts),
    actions,
  }
  if (isDocument(props)) {
    return (
      <DocumentPage
        {...header}
        error={props.error}
        approval={props.approval}
        sections={props.aside}
        files={files}
        tall={props.tall}
        locked={props.locked}
        activity={<ActivityFeed docType={props.activity.docType} id={props.activity.id} />}
      >
        {/* The document's column spaces its parts itself. */}
        {props.overview}
        {props.content}
        {children}
      </DocumentPage>
    )
  }

  if (!props.tabs?.length) return <UntabbedPage {...props} files={files} header={header} />

  const body = (
    <Stack gap="lg">
      {props.overview}
      {props.content}
    </Stack>
  )
  const tabs: RecordTab[] = [
    {
      value: 'overview',
      label: t('shared.record.overview'),
      content: <ContextOverview body={body} own={props.aside} files={files} activity={props.activity} tabbed />,
    },
    ...(props.tabs ?? []),
    ...(files ? [{ value: files.key, label: files.title, content: files.content }] : []),
    ...(props.activity ? [{ value: 'activity', label: t('shared.document.tab.activity'), content: <ActivityFeed docType={props.activity.docType} id={props.activity.id} /> }] : []),
  ]
  return (
    <RecordPage {...header} leading={props.leading} more={props.more} tabs={tabs} aliases={props.aliases}>
      {children}
    </RecordPage>
  )
}

type Overview = { body: ReactNode; own?: ReactNode; files: Files; activity?: DocRef }

// ContextOverview is the overview of a record on the record layout: its values as sections, and
// beside them the page's own sections, then its files and its activity. Beside tabs, how many files
// and the recent activity, each leading to its tab, a count of none left out; without tabs, the
// files listed and the activity opened in place (`full` when a link asked for it). With nothing
// beside them the values take the width.
function ContextOverview({ body, own, files, activity, tabbed, full = false }: Overview & { tabbed: boolean; full?: boolean }) {
  const { t } = useTranslation()
  const side = [
    own,
    files &&
      (tabbed
        ? !!files.count && (
            <Panel key={files.key} plain title={t('shared.attachments.title')} actions={<SeeAll tab={files.key} />}>
              <Text size="sm">{t('shared.attachments.count', { count: files.count })}</Text>
            </Panel>
          )
        : (
            <Panel key={files.key} plain id={partId(files.key)} title={files.title}>
              {files.content}
            </Panel>
          )),
    activity && <ActivityPart key="activity" doc={activity} full={full} seeAll={tabbed ? <SeeAll tab="activity" /> : undefined} />,
  ].filter(Boolean)
  return side.length ? <RecordColumns main={body} side={side} /> : body
}

const partId = (key: string) => `part-${key}`

type PageProps = RecordViewProps & { files: Files; header: Omit<Parameters<typeof RecordPage>[0], 'tabs'> }

// useLinkedPart: the part an old ?tab= link asks for, scrolled to; the activity took over the
// discussion and history tabs.
function useLinkedPart(aliases: Record<string, string> | undefined) {
  const [search] = useSearchParams()
  const asked = search.get('tab') ?? ''
  const target = aliases?.[asked] ?? (asked === 'history' || asked === 'discussion' ? 'activity' : asked)
  useEffect(() => {
    if (target) document.getElementById(partId(target))?.scrollIntoView({ block: 'start' })
  }, [target])
  return target
}

// UntabbedPage: a record on the record layout with no tabs of its own (a partner) has no tab bar.
function UntabbedPage(props: PageProps) {
  const target = useLinkedPart(props.aliases)
  const body = (
    <Stack gap="lg">
      {props.overview}
      {props.content}
    </Stack>
  )
  return (
    <RecordPage {...props.header} leading={props.leading} more={props.more}>
      <ContextOverview body={body} own={props.aside} files={props.files} activity={props.activity} tabbed={false} full={target === 'activity'} />
      {props.children}
    </RecordPage>
  )
}

// ActivityPart shows the latest comments and changes, and the whole feed with its filter once opened
// in place; or, beside a record's tabs, a link to the activity tab instead (seeAll).
function ActivityPart({ doc, full: asked, seeAll }: { doc: DocRef; full: boolean; seeAll?: ReactNode }) {
  const { t } = useTranslation()
  const [full, setFull] = useState(asked)
  const open = seeAll ?? (
    <Anchor render={<button />} type="button" size="sm" onClick={() => setFull(true)}>
      {t('shared.record.see_all')}
    </Anchor>
  )
  return (
    <Panel plain id={partId('activity')} title={t(seeAll ? 'shared.record.recent_activity' : 'shared.document.tab.activity')} actions={!full && open}>
      <ActivityFeed docType={doc.docType} id={doc.id} recent={full ? undefined : digestSize} />
    </Panel>
  )
}
