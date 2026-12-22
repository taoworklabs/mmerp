import { Anchor, Button, Group, Page as KitPage, Paper, Skeleton, Stack, Text, ThemeIcon } from '@mmerp/ui'
import { IconAlertCircle, IconInbox, type Icon as TablerIcon } from '@tabler/icons-react'
import type { TFunction } from 'i18next'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { errorText } from '@/shared/i18n'
import { Page } from './page'
import { Notice } from './Notice'
import { failure, type Retryable } from './queryState'
import classes from './states.module.css'
import { icon } from './theme'

// EmptyState explains why a region is empty and offers the next step.
export function EmptyState({ title, description, action, icon: Icon = IconInbox }: { title: string; description?: string; action?: ReactNode; icon?: TablerIcon }) {
  return (
    <Paper withBorder padding="xl" className={classes.empty}>
      <Stack align="center" gap="xs">
        <ThemeIcon variant="light" tone="neutral" size={48} circle aria-hidden>
          <Icon {...icon.empty} />
        </ThemeIcon>
        <Text weight={600}>{title}</Text>
        {description && (
          <Text tone="dimmed" size="sm" align="center" className={classes.hint}>
            {description}
          </Text>
        )}
        {action}
      </Stack>
    </Paper>
  )
}

type Failure = { message: string; onRetry?: () => void } | { queries: Retryable[] }

// ErrorState shows what failed. Without a retry it is a banner over content that is still there;
// with one the content itself could not load, so it takes the region's place, shaped like
// EmptyState. Given the queries a region loads from, it shows the first failure and Retry
// refetches every query that failed.
export function ErrorState(props: Failure) {
  const { t } = useTranslation()
  const { message, onRetry } = 'queries' in props ? fromQueries(props.queries, t) : props
  if (onRetry) return <LoadError message={message} onRetry={onRetry} />
  return (
    <Notice tone="danger">
      <Text>{message}</Text>
    </Notice>
  )
}

// ErrorPage is ErrorState for a whole page: framed and titled like the 404 and 403 pages.
// back points to the list the record would be in.
export function ErrorPage({ queries, back }: { queries: Retryable[]; back?: { to: string; label: string } }) {
  const { t } = useTranslation()
  return (
    <Page title={t('shared.state.page_failed')}>
      <LoadError {...fromQueries(queries, t)} back={back} />
    </Page>
  )
}

function fromQueries(queries: Retryable[], t: TFunction) {
  const f = failure(queries)
  return { message: errorText(t, f.error), onRetry: f.retry }
}

function LoadError({ message, onRetry, back }: { message: string; onRetry: () => void; back?: { to: string; label: string } }) {
  const { t } = useTranslation()
  return (
    <Paper withBorder padding="xl" className={classes.empty} role="alert">
      <Stack align="center" gap="sm">
        <ThemeIcon variant="light" tone="danger" size={48} circle aria-hidden>
          <IconAlertCircle {...icon.empty} />
        </ThemeIcon>
        <Text align="center" className={classes.hint}>
          {message}
        </Text>
        <Group gap="xs" justify="center">
          <Button variant="default" onClick={onRetry}>
            {t('shared.state.retry')}
          </Button>
          {back && (
            <Button render={<Link to={back.to} />} variant="subtle">
              {back.label}
            </Button>
          )}
        </Group>
      </Stack>
    </Paper>
  )
}

// LoadFailed is ErrorState for a single value (a key fact, a figure in a digest): one line that
// says it could not load, and Retry. A value that failed is never shown as empty.
export function LoadFailed({ onRetry }: { onRetry: () => void }) {
  const { t } = useTranslation()
  return (
    <Group gap="xs" render={<span />} role="alert">
      <Text render={<span />} size="sm" tone="danger">
        {t('shared.state.load_failed')}
      </Text>
      <Anchor render={<button />} type="button" size="sm" onClick={onRetry}>
        {t('shared.state.retry')}
      </Anchor>
    </Group>
  )
}

// PageSkeleton stands in for a whole page while its code or data loads, framed like Page.
export function PageSkeleton() {
  return (
    <KitPage header={<Skeleton height={30} width="30%" />} aria-busy="true">
      <Skeleton height={200} />
    </KitPage>
  )
}

// ContentSkeleton stands in for a region inside a page (body, tab, panel), aligned with its header.
export function ContentSkeleton() {
  return <Skeleton height={200} aria-busy="true" />
}

// NotFoundPage is the 404 of any route, with a way back.
// back points to the list the missing record would be in.
export function NotFoundPage({ back }: { back?: { to: string; label: string } }) {
  return <BlockedPage kind="notfound" back={back} />
}

// ForbiddenPage explains a 403 instead of hiding the page silently.
export function ForbiddenPage() {
  return <BlockedPage kind="forbidden" />
}

function BlockedPage({ kind, back }: { kind: 'notfound' | 'forbidden'; back?: { to: string; label: string } }) {
  const { t } = useTranslation()
  return (
    <Page title={t(`shared.${kind}.title`)}>
      <EmptyState
        title={t(`shared.${kind}.description`)}
        action={
          <Button render={<Link to={back?.to ?? '/'} />} variant="default">
            {back?.label ?? t('shared.state.home')}
          </Button>
        }
      />
    </Page>
  )
}

// ReadOnlyBanner sits on every page of an area whose product is off but still has data.
export function ReadOnlyBanner() {
  const { t } = useTranslation()
  return (
    <Notice tone="info">{t('shared.state.read_only')}</Notice>
  )
}
