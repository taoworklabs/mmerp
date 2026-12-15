import { KeyFacts, Panel, RecordColumns, Stack } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
// Not the index: DocumentScreen, in it, is built on DetailView.
import { ActivityFeed } from '@/shared/document/ActivityFeed'
import { useAttachmentSection } from '@/shared/document/AttachmentPanel'
import { DocumentPage, RecordPage, SeeAll, type Crumb, type RecordTab } from '@/shared/ui/page'
import type { DocumentSection } from '@/shared/ui/page'
import { StackedFields } from './FieldEdit'

// How many comments and changes the overview's activity digest shows.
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

export type RecordViewProps = Header & {
  variant?: 'record'
  // Left of the title, e.g. a person's avatar.
  leading?: ReactNode
  // MenuAction children: the rarer and the destructive actions.
  more?: ReactNode
  // The overview's values: FieldGroups.
  overview: ReactNode
  // Under the values, blocks that are not plain fields (a contract's terms).
  content?: ReactNode
  // Beside the overview: digests of related records.
  related?: ReactNode
  // The record's own parts, between the overview and the attachments.
  tabs?: RecordTab[]
  // Declared only where the record has them (a user has no activity).
  attachments?: DocRef
  activity?: DocRef
  // Beside the overview, under related: the latest comments and changes, leading to the activity
  // tab. For a record of a few groups, whose values read best next to what happened to them.
  activityDigest?: boolean
  // Tab values of older links and the tab they now open.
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
// says what it has. A record shows its overview then its parts as tabs on the URL; a document its
// values beside approval, related, attachments and activity.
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

function Frame(props: DetailViewProps & { files: DocumentSection | null }) {
  const { t } = useTranslation()
  const { title, breadcrumbs, status, subtitle, warning, facts, actions, children, files } = props
  const header = { title, breadcrumbs, status, description: subtitle, summary: summary(warning, facts), actions }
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

  const body = (
    <Stack gap="lg">
      {props.overview}
      {props.content}
    </Stack>
  )
  const digest = props.activityDigest && props.activity && (
    <Panel plain title={t('shared.document.tab.activity')} actions={<SeeAll tab="activity" />}>
      <ActivityFeed docType={props.activity.docType} id={props.activity.id} recent={digestSize} />
    </Panel>
  )
  const side = (props.related || digest) && (
    <>
      {props.related}
      {digest}
    </>
  )
  const tabs: RecordTab[] = [
    {
      value: 'overview',
      label: t('shared.record.overview'),
      content: side ? (
        <StackedFields>
          <RecordColumns main={body} side={side} />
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
