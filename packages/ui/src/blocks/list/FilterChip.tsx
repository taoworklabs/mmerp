import type * as React from 'react'
import { cx } from '../../internal/cx.ts'
import { useControllable } from '../../internal/useControllable.ts'
import { ChevronDownIcon, CloseIcon } from '../../internal/icons.tsx'
import { Button } from '../../primitives/input/Button.tsx'
import { ComboboxButton } from '../../primitives/input/ComboboxButton.tsx'
import type { SelectItem } from '../../primitives/input/Select.tsx'
import { Tooltip } from '../../primitives/overlay/Tooltip.tsx'
import styles from './List.module.css'

export interface FilterChipProps extends Omit<React.ComponentPropsWithRef<'div'>, 'children' | 'onChange' | 'defaultValue'> {
  label: string
  icon: React.ReactNode
  data: SelectItem[]
  value?: string | null
  defaultValue?: string | null
  onChange?(value: string | null): void
  // How the chosen value reads once set, e.g. "Legal entity: Acme Co".
  valueText(label: string, value: string): string
  clearLabel: string
  nothingFound: React.ReactNode
  // A filter that always holds a value (a legal entity, a year) is never cleared nor tinted.
  clearable?: boolean
  searchable?: boolean
  searchLabel?: string
  // Server-side search: called with the search text, `data` is then the matching options.
  onSearch?(query: string): void
  renderOption?: (item: SelectItem) => React.ReactNode
}

// FilterChip is one filter of a FilterBar: a quiet "Label" and a chevron while unset, "Label: value" tinted
// with its own clear button once set, so what the list is filtered by stays visible.
export function FilterChip({
  label,
  icon,
  data,
  value: valueProp,
  defaultValue = null,
  onChange: onChangeProp,
  valueText,
  clearLabel,
  nothingFound,
  clearable = true,
  searchable,
  searchLabel,
  onSearch,
  renderOption,
  className,
  ...props
}: FilterChipProps) {
  const [value, onChange] = useControllable(valueProp, defaultValue, onChangeProp)
  const chosen = data.find((item) => item.value === value)?.label ?? null
  const active = chosen !== null && clearable
  const quiet = !active && clearable
  const variant = active ? 'light' : quiet ? 'subtle' : 'default'
  const text = chosen !== null ? valueText(label, chosen) : label
  return (
    <Button.Group className={cx(styles.chip, className)} {...props}>
      <ComboboxButton
        trigger={
          // role="combobox" takes no accessible name from its content, so the visible text doubles as the label.
          <Button
            aria-label={text}
            variant={variant}
            tone={quiet ? 'neutral' : undefined}
            data-quiet={quiet ? '' : undefined}
            leftSection={icon}
            rightSection={!active && <ChevronDownIcon />}
            title={chosen !== null ? text : undefined}
            className={styles.main}
          >
            <span className={styles.text}>{text}</span>
          </Button>
        }
        data={data}
        value={value}
        onChange={onChange}
        nothingFound={nothingFound}
        searchable={searchable}
        searchLabel={searchLabel}
        onSearch={onSearch}
        renderOption={renderOption}
      />
      {active && (
        <Tooltip label={clearLabel}>
          <Button variant={variant} aria-label={clearLabel} onClick={() => onChange(null)} className={styles.clear}>
            <CloseIcon />
          </Button>
        </Tooltip>
      )}
    </Button.Group>
  )
}
