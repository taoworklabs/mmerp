import { Select } from '@mmerp/ui'
import type { Option } from './fields'

// RowSelect is a choice in a table row, outside any form: label names it to a screen reader, the
// row's own included, since the column header alone does not say whose it is. A null value shows placeholder.
export function RowSelect({ label, options, value, onChange, placeholder }: { label: string; options: Option[]; value: string | null; onChange: (value: string) => void; placeholder?: string }) {
  return <Select aria-label={label} data={options} value={value} placeholder={placeholder} onChange={(v) => v !== null && onChange(v)} />
}
