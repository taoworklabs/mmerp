import { Button, Menu } from '@mmerp/ui'
import { IconPlus, IconX, type Icon } from '@tabler/icons-react'
import { useRef, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { icon } from '../theme'

// A filter asked for less often: its chip shows once picked from the menu, or while it is set.
export type MoreFilter = { key: string; label: string; icon: Icon; set: boolean; chip: ReactNode }

// MoreFilters ends a filter bar: the chips of the filters in use, then "+ Bộ lọc" offering the rest and,
// while anything is filtered, clearing it all.
export function MoreFilters({ filters, onClear }: { filters: MoreFilter[]; onClear?: () => void }) {
  const { t } = useTranslation()
  const [added, setAdded] = useState<string[]>([])
  const picked = useRef<string | null>(null)
  const chips = useRef<HTMLDivElement>(null)
  const shown = filters.filter((f) => f.set || added.includes(f.key))
  const rest = filters.filter((f) => !shown.includes(f))
  return (
    <>
      <div ref={chips} style={{ display: 'contents' }}>
        {shown.map((f) => (
          <div key={f.key} data-filter={f.key} style={{ display: 'contents' }}>
            {f.chip}
          </div>
        ))}
      </div>
      {(rest.length > 0 || onClear) && (
        <Menu.Root>
          <Menu.Trigger
            render={
              <Button variant="subtle" tone="neutral" data-quiet="" leftSection={<IconPlus {...icon.button} />}>
                {t('shared.list.filters')}
              </Button>
            }
          />
          {/* A filter just added takes the focus, ready to be opened. */}
          <Menu.Popup
            finalFocus={() => {
              const chip = picked.current && chips.current?.querySelector<HTMLElement>(`[data-filter="${picked.current}"] [role="combobox"]`)
              picked.current = null
              return chip || true
            }}
          >
            {rest.map((f) => (
              <Menu.Item
                key={f.key}
                leftSection={<f.icon {...icon.text} />}
                onClick={() => {
                  picked.current = f.key
                  setAdded([...added, f.key])
                }}
              >
                {f.label}
              </Menu.Item>
            ))}
            {onClear && rest.length > 0 && <Menu.Separator />}
            {onClear && (
              <Menu.Item
                leftSection={<IconX {...icon.text} />}
                onClick={() => {
                  setAdded([])
                  onClear()
                }}
              >
                {t('shared.list.clear_filters')}
              </Menu.Item>
            )}
          </Menu.Popup>
        </Menu.Root>
      )}
    </>
  )
}
