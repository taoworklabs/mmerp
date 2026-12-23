import { ThemeIcon } from '@mmerp/ui'
import type { Icon } from '@tabler/icons-react'
import { icon } from './theme'

// ListIcon leads a list page's title with the icon its menu entry has.
export function ListIcon({ icon: Glyph }: { icon: Icon }) {
  return (
    <ThemeIcon size={40} aria-hidden>
      <Glyph {...icon.empty} />
    </ThemeIcon>
  )
}
