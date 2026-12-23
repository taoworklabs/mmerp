import { Select } from '@mmerp/ui'
import type { Option } from './fields'

// RowSelect is a choice in a table row, outside any form: label names it to a screen reader, the
// row's own included, since the column header alone does not say whose it is.
export function RowSelect({ label, options, value, onChange }: { label: string; options: Option[]; value: string; onChange: (value: string) => void }) {
  return <Select aria-label={label} data={options} value={value} onChange={(v) => v !== null && onChange(v)} />
}
