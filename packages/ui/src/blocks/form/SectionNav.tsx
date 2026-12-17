import * as React from 'react'
import { TableOfContents } from '../../primitives/navigation/TableOfContents.tsx'
import { Badge } from '../../primitives/feedback/Badge.tsx'
import { cx } from '../../internal/cx.ts'
import styles from './SectionNav.module.css'

export interface SectionNavItem {
  // The section's element id; the section takes tabIndex={-1} so a jump can focus it.
  id: string
  label: string
  // Fields left to fix there after a failed save; none shows nothing.
  invalid?: number
  // Read with the count, e.g. "2 trường cần sửa".
  invalidLabel?: string
}

export interface SectionNavProps extends Omit<React.ComponentPropsWithRef<'nav'>, 'children'> {
  items: SectionNavItem[]
  'aria-label': string
}

// Which section is being read: the last one whose top has passed the upper third of the window,
// or the last one once the page is scrolled to its end.
function useActiveSection(ids: string[]) {
  const [active, setActive] = React.useState(ids[0])
  const key = ids.join(' ')
  React.useEffect(() => {
    const list = key.split(' ')
    let frame = 0
    const measure = () => {
      frame = 0
      const line = window.innerHeight / 3
      const els = list.map((id) => document.getElementById(id)).filter((el): el is HTMLElement => !!el)
      if (!els.length) return
      const last = els[els.length - 1]!
      if (last.getBoundingClientRect().bottom <= window.innerHeight) return setActive(last.id)
      const passed = els.filter((el) => el.getBoundingClientRect().top <= line)
      setActive((passed[passed.length - 1] ?? els[0]!).id)
    }
    const schedule = () => {
      if (!frame) frame = requestAnimationFrame(measure)
    }
    measure()
    // Capture: the page scrolls inside the app shell, not the window.
    document.addEventListener('scroll', schedule, { capture: true, passive: true })
    window.addEventListener('resize', schedule)
    return () => {
      cancelAnimationFrame(frame)
      document.removeEventListener('scroll', schedule, { capture: true })
      window.removeEventListener('resize', schedule)
    }
  }, [key])
  return [active, setActive] as const
}

// SectionNav lists a long form's sections beside it and marks the one being read. A link scrolls
// its section to the top and moves the focus there, so the keyboard carries on from it.
export function SectionNav({ items, className, onClick, ...props }: SectionNavProps) {
  const [active, setActive] = useActiveSection(items.map((i) => i.id))
  return (
    <TableOfContents
      {...props}
      className={cx(styles.root, className)}
      activeId={active}
      items={items.map((i) => ({
        id: i.id,
        label: (
          <span className={styles.label}>
            <span>{i.label}</span>
            {!!i.invalid && (
              <Badge tone="danger" aria-label={i.invalidLabel}>
                {i.invalid}
              </Badge>
            )}
          </span>
        ),
      }))}
      onClick={(e) => {
        onClick?.(e)
        const link = (e.target as HTMLElement).closest('a')
        const target = link && document.getElementById(link.hash.slice(1))
        if (!target) return
        e.preventDefault()
        target.scrollIntoView({ block: 'start', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
        target.focus({ preventScroll: true })
        setActive(target.id)
      }}
    />
  )
}
