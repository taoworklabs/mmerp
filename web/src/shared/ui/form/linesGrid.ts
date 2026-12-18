import type { KeyboardEvent } from 'react'

// The control of a cell a user types into or picks with: an input, or a select's trigger. Read-only
// inputs and a combobox's chevron (a button without the combobox role) are not stops.
const control = 'input:not([type=hidden]):not([disabled]):not([readonly]), button[role="combobox"]:not([disabled])'

const rowsOf = (table: HTMLTableElement) => [...(table.tBodies[0]?.rows ?? [])]

// cellControl is the control in column `col` (an index among the row's cells) of a row.
export const cellControl = (row: HTMLTableRowElement | undefined, col: number) => row?.cells[col]?.querySelector<HTMLElement>(control) ?? null

const rowControls = (row: HTMLTableRowElement) => [...row.cells].map((c) => c.querySelector<HTMLElement>(control)).filter((c): c is HTMLElement => !!c)

// focusCell focuses a control and keeps it clear of the page's sticky footer (the cells' scroll
// margin says by how much); a number's text is selected, ready to type over.
export function focusCell(el: HTMLElement | null) {
  if (!el) return false
  el.focus()
  if (el instanceof HTMLInputElement) el.select()
  el.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
  return true
}

// A picker (combobox input or select trigger) keeps the arrow keys for its own list.
const isPicker = (el: HTMLElement) => el.getAttribute('role') === 'combobox'

type Grid = {
  // Called by Enter past the last cell of the last line; false when no line was added.
  addLine: () => boolean
}

// gridKeyDown moves through a lines table the way a sheet does. Enter goes to the next cell,
// past a line's end to the next line's first, past the last line's end to a new line. Up and
// down go to the same column of the line above or below; left and right leave a text only from
// its edge. Lists keep their keys while open; a closed select takes Enter as "next" too, and
// still opens with Space or the down arrow. Runs in the capture phase, before the inputs' own
// handlers: a number field would otherwise step its value on the arrow keys.
export function gridKeyDown(e: KeyboardEvent<HTMLTableElement>, grid: Grid) {
  const target = e.target as HTMLElement
  if (!target.matches(control) || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return
  if (target.getAttribute('aria-expanded') === 'true') return
  const row = target.closest('tr') as HTMLTableRowElement | null
  const td = target.closest('td')
  if (!row || !td) return
  const rows = rowsOf(e.currentTarget)
  const r = rows.indexOf(row)
  const col = td.cellIndex
  const stop = () => {
    e.preventDefault()
    e.stopPropagation()
  }

  switch (e.key) {
    case 'Enter': {
      stop()
      const controls = rowControls(row)
      const next = controls[controls.indexOf(target) + 1]
      if (next) return void focusCell(next)
      const below = rows[r + 1]
      if (below) return void focusCell(rowControls(below)[0] ?? null)
      grid.addLine()
      return
    }
    case 'ArrowUp':
    case 'ArrowDown': {
      if (isPicker(target)) return
      stop()
      focusCell(cellControl(rows[r + (e.key === 'ArrowUp' ? -1 : 1)], col))
      return
    }
    case 'ArrowLeft':
    case 'ArrowRight': {
      if (isPicker(target)) return
      const input = target as HTMLInputElement
      const atEdge = e.key === 'ArrowLeft' ? input.selectionStart === 0 && input.selectionEnd === 0 : input.selectionEnd === input.value.length && input.selectionStart === input.value.length
      if (!atEdge) return
      const controls = rowControls(row)
      const next = controls[controls.indexOf(target) + (e.key === 'ArrowLeft' ? -1 : 1)]
      if (!next) return
      stop()
      focusCell(next)
      return
    }
  }
}

// focusAfterRemove is where focus goes once line `index` is gone: the remove button of the line
// that took its place, else of the line before, else the add button.
export function focusAfterRemove(table: HTMLTableElement | null, index: number, add: HTMLElement | null) {
  requestAnimationFrame(() => {
    const rows = table ? rowsOf(table) : []
    const row = rows[index] ?? rows[index - 1]
    const button = row?.querySelector<HTMLElement>('[data-remove-line]')
    ;(button ?? add)?.focus()
  })
}

// focusLine focuses the first control of line `index` once it is drawn.
export function focusLine(table: HTMLTableElement | null, index: number) {
  requestAnimationFrame(() => {
    const row = table ? rowsOf(table)[index] : undefined
    if (row) focusCell(rowControls(row)[0] ?? null)
  })
}
