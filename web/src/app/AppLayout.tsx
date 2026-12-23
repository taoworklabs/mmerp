import { ActionIcon, AppShell, Box, Button, Burger, Group, Indicator, Menu, NavLink, Stack, Text, ThemeIcon, Tooltip, UnstyledButton, breakpoint, cx, useDisclosure, useLocalStorage, useMediaQuery } from '@mmerp/ui'
import { IconBell, IconBuildingSkyscraper, IconCheck, IconHourglass, IconInbox, IconChevronDown, IconChevronRight, IconLayoutSidebarLeftCollapse, IconLayoutSidebarLeftExpand, IconKey, IconDevices, IconLogout } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { Suspense, useEffect, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, Navigate, Outlet, useLocation, useNavigate } from 'react-router'
import { notificationKeys, PasswordPage } from '@/core'
import { api, unwrap } from '@/shared/api/core'
import { useAreasEntitled, useNavHidden, type AreaManifest, type NavItem } from '@/shared/area'
import { can, useMe } from '@/shared/auth/me'
import { endSession } from '@/shared/auth/session'
import { documentKeys } from '@/shared/document'
import { errorText, locales, rememberLocale, type Locale } from '@/shared/i18n'
import { PersonAvatar } from '@/shared/ui/avatar'
import { ErrorState, PageSkeleton, ReadOnlyBanner } from '@/shared/ui/states'
import { icon } from '@/shared/ui/theme'
import classes from './AppLayout.module.css'

const join = (base: string, path: string) => `${base.replace(/\/$/, '')}/${path}`
const inArea = (a: AreaManifest, pathname: string) => pathname === a.basePath || pathname.startsWith(`${a.basePath}/`)

// A temporary password must be changed first: nothing else of the app answers until then.
export function AppLayout({ areas }: { areas: AreaManifest[] }) {
  return useMe().must_change_password ? <ForcedChange /> : <Shell areas={areas} />
}

function ForcedChange() {
  const { t } = useTranslation()
  return (
    <AppShell
      header={
        <Group className={classes.bar} justify="space-between" wrap={false}>
          <Text weight={600}>{t('shared.app.title')}</Text>
          <Button variant="subtle" tone="neutral" leftSection={<IconLogout {...icon.button} />} onClick={() => void unwrap(api.POST('/auth/logout')).then(endSession)}>
            {t('core.shell.logout')}
          </Button>
        </Group>
      }
    >
      <Suspense fallback={<PageSkeleton />}>
        <PasswordPage />
      </Suspense>
    </AppShell>
  )
}

function Shell({ areas }: { areas: AreaManifest[] }) {
  const { t, i18n } = useTranslation()
  const me = useMe()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const at = areas.findIndex((a) => inArea(a, pathname))
  const area = areas[at]
  // An area the user may not enter sends them home; its own pages (notifications…) to the root's.
  const entitled = useAreasEntitled(areas)[at]
  const hidden = useNavHidden(areas)
  // Notifications, inbox, delegations and jobs open inside the current area; from home, at the root.
  const own = (page: string) => (area ? join(area.basePath, page) : `/${page}`)
  const onOwn = ['notifications', 'inbox', 'delegations', 'jobs'].some((page) => pathname === own(page))
  // Home has no sidebar.
  const nav = area && entitled ? area.nav.filter((item) => can(me, item.permission) && !hidden.has(item)) : []
  const [drawer, { toggle: toggleDrawer, close: closeDrawer }] = useDisclosure()
  // Capture phase: the burger's tooltip consumes Escape before it bubbles.
  useEffect(() => {
    if (!drawer) return
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && closeDrawer()
    document.addEventListener('keydown', onKey, true)
    return () => document.removeEventListener('keydown', onKey, true)
  }, [drawer, closeDrawer])
  const wide = useMediaQuery(`(min-width: ${breakpoint.lg})`, true)
  // Controls are taller below 1024px and fill the bar, whose top would cut a count at their corner.
  const badge = useMediaQuery(`(min-width: ${breakpoint.md})`, true) ? 4 : 10
  // Remembered per user; until the user chooses, it collapses below 1280px.
  const [pref, setPref] = useLocalStorage<boolean | null>(`mmerp.nav.collapsed.${me.id}`, null)
  const collapsed = pref ?? !wide

  const [error, setError] = useState<string | null>(null)
  // Both counts are polled: they change through other users' actions, with nothing on this page
  // to refresh them.
  const inbox = useQuery({ queryKey: documentKeys.inbox(), queryFn: () => unwrap(api.GET('/approvals/inbox')), refetchInterval: 60_000 })
  const waiting = inbox.data?.items.length ?? 0
  const unread = useQuery({
    queryKey: notificationKeys.unread(),
    queryFn: () => unwrap(api.GET('/notifications/unread-count')),
    refetchInterval: 60_000,
  }).data?.count ?? 0
  const narrow = collapsed && !drawer

  // A 401 ends the session in the API client; any other failure stays on screen.
  async function run(action: () => Promise<unknown>, then: () => void) {
    setError(null)
    try {
      await action()
    } catch (err) {
      setError(errorText(t, err))
      return
    }
    then()
  }

  const setLocale = (locale: Locale) =>
    run(
      () => unwrap(api.PATCH('/me', { body: { locale } })),
      () => {
        rememberLocale(locale)
        location.reload()
      },
    )

  // Only a logout the server confirmed ends the session; otherwise the cookie would still work.
  const logout = () => run(() => unwrap(api.POST('/auth/logout')), endSession)

  return (
    <AppShell
      header={
        <Group className={classes.bar} justify="space-between" wrap={false}>
          <Group gap="xs" wrap={false} shrink>
            {nav.length > 0 && (
              <Tooltip label={t('core.shell.menu')}>
                <Burger open={drawer} onOpenChange={toggleDrawer} className={classes.burger} aria-label={t('core.shell.menu')} />
              </Tooltip>
            )}
            {/* The logo goes home, where the products are. */}
            <Tooltip label={t('core.nav.home')}>
              <UnstyledButton render={<Link to="/" />} aria-label={t('core.nav.home')} onClick={closeDrawer}>
                <ThemeIcon size={28} aria-hidden>
                  <IconBuildingSkyscraper {...icon.text} />
                </ThemeIcon>
              </UnstyledButton>
            </Tooltip>
            <Text weight={600} truncate>{t(area?.label ?? 'shared.app.title')}</Text>
          </Group>
          <Group gap="xs" wrap={false} className={cx(classes.noShrink, classes.tools)}>
            {/* Every user has notifications, an inbox and background jobs, wherever they are. */}
            <Tooltip label={t('core.nav.notifications')}>
              <Indicator label={unread} disabled={unread === 0} offset={badge}>
                <ActionIcon
                  render={<Link to={own('notifications')} />}
                  variant={pathname === own('notifications') ? 'light' : 'subtle'}
                  tone={pathname === own('notifications') ? undefined : 'neutral'}
                  aria-label={unread > 0 ? t('core.nav.notifications_count', { count: unread }) : t('core.nav.notifications')}
                >
                  <IconBell {...icon.button} />
                </ActionIcon>
              </Indicator>
            </Tooltip>
            <Tooltip label={t('core.nav.inbox')}>
              <Indicator label={waiting} disabled={waiting === 0} offset={badge}>
                <ActionIcon
                  render={<Link to={own('inbox')} />}
                  variant={pathname === own('inbox') ? 'light' : 'subtle'}
                  tone={pathname === own('inbox') ? undefined : 'neutral'}
                  aria-label={waiting > 0 ? t('core.nav.inbox_count', { count: waiting }) : t('core.nav.inbox')}
                >
                  <IconInbox {...icon.button} />
                </ActionIcon>
              </Indicator>
            </Tooltip>
            <Tooltip label={t('core.nav.jobs')}>
              <ActionIcon
                render={<Link to={own('jobs')} />}
                variant={pathname === own('jobs') ? 'light' : 'subtle'}
                tone={pathname === own('jobs') ? undefined : 'neutral'}
                aria-label={t('core.nav.jobs')}
              >
                <IconHourglass {...icon.button} />
              </ActionIcon>
            </Tooltip>
            <Menu.Root>
              <Tooltip label={t('core.shell.account')}>
                <Menu.Trigger
                  render={
                    <UnstyledButton aria-label={`${t('core.shell.account')}: ${me.name}`} className={classes.account}>
                      <Group gap="xs" wrap={false}>
                        <PersonAvatar name={me.name} />
                        <Text truncate weight={500} className={classes.accountName}>{me.name}</Text>
                        <IconChevronDown {...icon.text} className={classes.accountMore} />
                      </Group>
                    </UnstyledButton>
                  }
                />
              </Tooltip>
              <Menu.Popup align="end">
                <Menu.Label>{t('core.shell.language')}</Menu.Label>
                {locales.map((l) => (
                  <Menu.Item
                    key={l}
                    lang={l}
                    aria-current={l === i18n.language ? 'true' : undefined}
                    onClick={() => l !== i18n.language && void setLocale(l)}
                    rightSection={l === i18n.language ? <IconCheck {...icon.text} /> : null}
                  >
                    {t(`shared.locale.${l}`)}
                  </Menu.Item>
                ))}
                <Menu.Separator />
                <Menu.Item leftSection={<IconKey {...icon.text} />} onClick={() => void navigate(own('account/password'))}>
                  {t('core.shell.password')}
                </Menu.Item>
                <Menu.Item leftSection={<IconDevices {...icon.text} />} onClick={() => void navigate(own('account/sessions'))}>
                  {t('core.shell.sessions')}
                </Menu.Item>
                <Menu.Separator />
                <Menu.Item leftSection={<IconLogout {...icon.text} />} onClick={() => void logout()}>
                  {t('core.shell.logout')}
                </Menu.Item>
              </Menu.Popup>
            </Menu.Root>
          </Group>
        </Group>
      }
      // Only the open area's menu; other areas are reached from home. Ungrouped items first, then
      // each group in manifest order; a group emptied by permissions is gone.
      navbarLabel={t('core.shell.nav')}
      navbar={
        nav.length > 0 &&
        area && (
          <Stack gap={0}>
            {[...new Set(nav.map((item) => item.group))].map((group) => {
              const links = nav.filter((item) => item.group === group).map((item) => <AreaLink key={item.path} area={area} item={item} narrow={narrow} onClick={closeDrawer} />)
              return group && !narrow ? (
                <NavGroup key={group} userId={me.id} group={group} collapsible={area.collapsibleGroups?.includes(group) ?? false}>
                  {links}
                </NavGroup>
              ) : (
                links
              )
            })}
          </Stack>
        )
      }
      navbarOpen={drawer}
      navbarCollapsed={collapsed}
      navbarFooter={
        nav.length > 0 && (
          <Tooltip label={t(collapsed ? 'core.shell.expand' : 'core.shell.collapse')} side="right">
            <ActionIcon
              variant="subtle"
              tone="neutral"
              aria-label={t(collapsed ? 'core.shell.expand' : 'core.shell.collapse')}
              onClick={() => setPref(!collapsed)}
            >
              {collapsed ? <IconLayoutSidebarLeftExpand {...icon.button} /> : <IconLayoutSidebarLeftCollapse {...icon.button} />}
            </ActionIcon>
          </Tooltip>
        )
      }
    >
      {error && (
        <Box className={classes.banner}>
          <ErrorState message={error} />
        </Box>
      )}
      {area && !onOwn && area.product !== 'core' && !area.shared && !me.products.includes(area.product) && (
        <Box className={cx(classes.banner, classes.bannerFramed)}>
          <ReadOnlyBanner />
        </Box>
      )}
      {/* Keyed by area, so entering one shows the skeleton rather than the previous page. */}
      <Suspense key={pathname.split('/')[1]} fallback={<PageSkeleton />}>
        {area && entitled === false ? <Navigate to={onOwn ? pathname.slice(area.basePath.length) : '/'} replace /> : area && entitled === undefined ? <PageSkeleton /> : <Outlet />}
      </Suspense>
    </AppShell>
  )
}

function AreaLink({ area, item, narrow, onClick }: { area: AreaManifest; item: NavItem; narrow: boolean; onClick: () => void }) {
  const { t } = useTranslation()
  const { pathname } = useLocation()
  const to = join(area.basePath, item.path)
  const label = t(item.label)
  const link = (
    <NavLink
      render={<Link to={to} />}
      label={narrow ? undefined : label}
      aria-label={label}
      leftSection={<item.icon {...icon.text} />}
      active={pathname === to || pathname.startsWith(`${to}/`)}
      compact
      onClick={onClick}
    />
  )
  return narrow ? (
    <Tooltip label={label} side="right">
      {link}
    </Tooltip>
  ) : (
    link
  )
}

// NavGroup heads a group of an area's items; a collapsible one folds, remembered per user.
function NavGroup({ userId, group, collapsible, children }: { userId: number; group: string; collapsible: boolean; children: ReactNode }) {
  const { t } = useTranslation()
  const label = t(group)
  // Keyed by the i18n key, so the state survives a language change.
  const [folded, setFolded] = useLocalStorage<boolean>(`mmerp.nav.folded.${userId}.${group}`, false)
  const open = !collapsible || !folded
  return (
    <Stack gap={0} role="group" aria-label={label}>
      {collapsible ? (
        <UnstyledButton className={classes.groupHead} onClick={() => setFolded(open)} aria-expanded={open}>
          <Group gap="xxs" justify="space-between" wrap={false}>
            <Text size="xs" tone="dimmed">
              {label}
            </Text>
            {open ? <IconChevronDown {...icon.text} /> : <IconChevronRight {...icon.text} />}
          </Group>
        </UnstyledButton>
      ) : (
        <Text size="xs" tone="dimmed" className={classes.groupHead}>
          {label}
        </Text>
      )}
      {open && children}
    </Stack>
  )
}
