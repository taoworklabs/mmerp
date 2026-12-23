import { TextInput } from '@mmerp/ui'

// RowText is a short text typed in a table row, outside any form: label names it to a screen
// reader, the row's own included, as RowSelect's does.
export function RowText({ label, value, onChange, maxLength, placeholder }: { label: string; value: string; onChange: (value: string) => void; maxLength: number; placeholder?: string }) {
  return <TextInput aria-label={label} value={value} onChange={(e) => onChange(e.target.value)} maxLength={maxLength} placeholder={placeholder} />
}
