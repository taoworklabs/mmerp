import { Anchor, Group, KeyFacts, Panel, RecordColumns, Stack, Text } from '@mmerp/ui'
import type { Icon as TablerIcon } from '@tabler/icons-react'
import { useEffect, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'
// Not the index: DocumentScreen, in it, is built on DetailView.
import { ActivityFeed } from '@/shared/document/ActivityFeed'
import { useAttachmentSection } from '@/shared/document/AttachmentPanel'
import { DocumentPage, RecordPage, SeeAll, type Crumb, type RecordTab } from '@/shared/ui/page'
import type { DocumentSection } from '@/shared/ui/page'
import { ContactActions } from '@/shared/ui/ContactActions'
import { icon } from '@/shared/ui/theme'
import { SectionFields, StackedFields } from './FieldEdit'

// How many comments and changes the activity shows until it is opened in full.
const digestSize = 5

type Fact = [string, ReactNode]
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

// One part of a record read on one page: a card under its values with the latest few related
// records, `to` the module's list filtered to the record.
export type RecordSection = { key: string; title: string; icon?: TablerIcon; to?: string; content: ReactNode }

// The record layout (layout="context"): the values as sections in the main column, and beside them
// an aside of fixed width: the page's own sections (who or what the record relates to, usually its
// FieldGroups of relations), then a count of the files and the recent activity, each opening its
// tab. Pages not moved to it yet keep their cards.
type Context = { layout?: 'context'; aside?: ReactNode }

// How a record's parts are laid out. Tabs (the default) for a record people work through part by
// part, with full tables (an employee); one page for one read at a glance with the latest of each
// part (a customer), its old tab links scrolling to the part.
type Arrangement =
  | ({ arrangement?: 'tabs'; tabs?: RecordTab[]; sections?: never } & Context)
  | { arrangement: 'single'; sections?: RecordSection[]; tabs?: never; layout?: never; aside?: never }

export type RecordViewProps = Header &
  Arrangement & {
  variant?: 'record'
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
  // Beside the overview: digests of related records.
  related?: ReactNode
  // Declared only where the record has them (a user has no activity).
  attachments?: DocRef
  activity?: DocRef
  // Tab values of older links and the tab, or part, they now open.
  aliases?: Record<string, string>
}

export type DocumentViewProps = Header & {
  // A wide document (a payroll) takes the whole width and moves the side column to tabs.
  variant: 'document' | 'wide-document'
  overview: ReactNode
  content?: ReactNode
  // A document-level error from its last action.
  error?: string | null
  // The side column, in this order: approval, related, attachments, activity.
  approval: ReactNode
  related?: { title: string; content: ReactNode }
  attachments?: DocRef
  activity: DocRef
}

export type DetailViewProps = RecordViewProps | DocumentViewProps

// DetailView is the frame of every record's and document's page. The header always reads back,
// title and status, subtitle, warning, key facts; the parts come in a fixed order, so a page only
// says what it has. A record shows its overview then its parts as tabs on the URL, or all on one
// page; a document its values beside approval, related, attachments and activity.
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
      {facts && facts.length > 0 && <KeyFacts facts={facts} />}
    </>
  )
}

const isDocument = (p: DetailViewProps): p is DocumentViewProps => p.variant === 'document' || p.variant === 'wide-document'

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
    const sections = [props.related && { key: 'related', ...props.related }, files].filter((s): s is DocumentSection => !!s)
    return (
      <DocumentPage
        {...header}
        error={props.error}
        approval={props.approval}
        sections={sections}
        activity={<ActivityFeed docType={props.activity.docType} id={props.activity.id} />}
        fullWidth={props.variant === 'wide-document'}
      >
        {/* The document's column spaces its parts itself. */}
        {props.overview}
        {props.content}
        {children}
      </DocumentPage>
    )
  }

  if (props.arrangement === 'single') return <OnePage {...props} files={files} header={header} />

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
      content:
        props.layout === 'context' ? (
          <ContextOverview body={body} own={props.aside} files={files} activity={props.activity} />
        ) : props.related ? (
          <StackedFields>
            <RecordColumns main={body} side={props.related} />
          </StackedFields>
        ) : (
          body
        ),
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

// ContextOverview is the overview of a record on the record layout: its values as sections, and
// beside them the page's own sections, then how many files it has and its recent activity, each leading
// to its tab. A file count of none is left out; with nothing beside them the values take the width.
function ContextOverview({ body, own, files, activity }: { body: ReactNode; own?: ReactNode; files: Files; activity?: DocRef }) {
  const { t } = useTranslation()
  const side = [
    own,
    files && !!files.count && (
      <Panel key={files.key} plain title={t('shared.attachments.title')} actions={<SeeAll tab={files.key} />}>
        <Text size="sm">{t('shared.attachments.count', { count: files.count })}</Text>
      </Panel>
    ),
    activity && <ActivityPart key="activity" doc={activity} full={false} seeAll={<SeeAll tab="activity" />} />,
  ].filter(Boolean)
  return <SectionFields>{side.length ? <RecordColumns ratio="context" main={body} side={side} /> : body}</SectionFields>
}

const partId = (key: string) => `part-${key}`

// OnePage: the values and the latest of each part on the left, attachments and the activity on the
// right, as a document's. A link to an old tab scrolls to its part; to the activity opens it in full.
function OnePage(props: RecordViewProps & { arrangement: 'single'; files: Files; header: Omit<Parameters<typeof RecordPage>[0], 'tabs'> }) {
  const { files, activity, header } = props
  const [search] = useSearchParams()
  const asked = search.get('tab') ?? ''
  // The activity took over the discussion and history tabs.
  const target = props.aliases?.[asked] ?? (asked === 'history' || asked === 'discussion' ? 'activity' : asked)
  useEffect(() => {
    if (target) document.getElementById(partId(target))?.scrollIntoView({ block: 'start' })
  }, [target])
  const main = (
    <Stack gap="lg">
      {props.overview}
      {props.content}
      {props.sections?.map((s) => (
        <Panel key={s.key} id={partId(s.key)} title={s.title} icon={s.icon && <s.icon {...icon.text} aria-hidden />} actions={s.to && <SeeAll to={s.to} />}>
          {s.content}
        </Panel>
      ))}
    </Stack>
  )
  const side = (props.related || files || activity) && (
    <>
      {props.related}
      {files && (
        <Panel plain id={partId(files.key)} title={files.title}>
          {files.content}
        </Panel>
      )}
      {activity && <ActivityPart doc={activity} full={target === 'activity'} />}
    </>
  )
  return (
    <RecordPage {...header} leading={props.leading} more={props.more}>
      {side ? (
        <StackedFields>
          <RecordColumns ratio="document" main={main} side={side} />
        </StackedFields>
      ) : (
        main
      )}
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
