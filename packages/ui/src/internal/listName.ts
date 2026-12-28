import type * as React from 'react'

type Named = Pick<React.AriaAttributes, 'aria-label' | 'aria-labelledby'>

// A field's list carries the field's name itself: while its popup closes, no combobox points at
// the list any more, and a screen reader would meet a list without a name.
export function listName(label: React.ReactNode, labelId: string, own: Named): Named {
  if (label !== undefined && !own['aria-labelledby']) return { 'aria-labelledby': labelId }
  return { 'aria-label': own['aria-label'], 'aria-labelledby': own['aria-labelledby'] }
}
