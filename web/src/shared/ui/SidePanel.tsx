import { Button, Drawer, Group, Stack } from '@mmerp/ui'
import { IconArrowRight } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
import { readingWidth } from './page/Page'
import { icon } from './theme'

// SidePanel previews one record of a list without leaving it: read-only, with a link to the full
// page where it is edited. The list keeps the open record in its URL (?peek=), so Back closes it. What
// has no page of its own gives its actions instead of href.
export function SidePanel({ title, href, actions, open, onOpenChange, children }: { title: string; href?: string; actions?: ReactNode; open: boolean; onOpenChange: (open: boolean) => void; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    // Not modal: the list stays usable beside it, so clicking another row switches the panel.
    <Drawer open={open} onOpenChange={onOpenChange} position="right" size={readingWidth} title={title} modal={false} closeLabel={t('shared.modal.close')}>
      <Stack gap="md">
        <Group gap="xs">
          {href && (
            <Button render={<Link to={href} />} variant="default" rightSection={<IconArrowRight {...icon.button} />}>
              {t('shared.panel.open')}
            </Button>
          )}
          {actions}
        </Group>
        {children}
      </Stack>
    </Drawer>
  )
}

// usePeek is the list's open side-panel record, kept on the URL as ?peek=<id>; opening adds a
// history entry, so the browser's Back closes the panel.
export function usePeek() {
  const [search, setSearch] = useSearchParams()
  const id = search.get('peek')
  const open = (key: string | number) =>
    setSearch((prev) => {
      const next = new URLSearchParams(prev)
      next.set('peek', String(key))
      return next
    })
  const close = () =>
    setSearch((prev) => {
      const next = new URLSearchParams(prev)
      next.delete('peek')
      return next
    })
  return { id, open, close }
}
