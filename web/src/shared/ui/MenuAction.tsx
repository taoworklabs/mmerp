import { Menu } from '@mmerp/ui'
import type { Icon as TablerIcon } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { icon as iconSize } from './theme'

// MenuAction is one entry of a "…" menu (MoreActions): the icon at text size, red only for an
// action that loses something.
export function MenuAction({ icon: Icon, danger, disabled, onClick, children }: { icon: TablerIcon; danger?: boolean; disabled?: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <Menu.Item tone={danger ? 'danger' : undefined} leftSection={<Icon {...iconSize.text} />} disabled={disabled} onClick={onClick}>
      {children}
    </Menu.Item>
  )
}
