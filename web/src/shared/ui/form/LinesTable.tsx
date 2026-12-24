import { breakpoint, ActionIcon, Button, CellErrors, FieldList, Group, Paper, ScrollArea, SimpleGrid, Stack, Table, Text, Tooltip, useMediaQuery } from '@mmerp/ui'
import { IconAlertCircle, IconPlus, IconTrash } from '@tabler/icons-react'
import { useCallback, useRef, useState, type KeyboardEvent, type ReactNode } from 'react'
import { get, useFieldArray, useFormContext, useFormState, type FieldErrors } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { icon } from '../theme'
import { focusAfterRemove, focusLine, gridKeyDown } from './linesGrid'
import classes from './LinesTable.module.css'

// A column of a document's lines. cell renders the field of line `index`; bare is true in the
// table, where the header names the field, and false on the stacked layout below 1024px.
// line is the line as the form started it (its id and initial values). value is the column's
// text on read-only lines. A column without cell shows only on read-only lines (a stored
// amount), one without value only while editing.
export type LineColumn<L extends object = Record<string, unknown>> = {
  key: string
  header: string
  numeric?: boolean
  required?: boolean
  // Width in pixels, kept as the frame grows. Leave it out on exactly one column, which takes
  // what is left (200px at least): if every column has one, the browser stretches them all.
  // Too narrow a frame scrolls sideways rather than squeezing the inputs.
  width?: number
  cell?: (index: number, bare: boolean, line: Record<string, unknown>) => ReactNode
  value?: (line: L, index: number) => ReactNode
  // Read-only: this first column says what the line is, so it keeps 160px and stays in view when
  // the table scrolls sideways.
  names?: boolean
  // The line's field the cell edits ("quantity"): a grid shows that field's error at the cell.
  field?: string
}

type Common<L extends object> = {
  // Accessible name of the table.
  label: string
  columns: LineColumn<L>[]
  // Title of line n on the stacked layout.
  lineLabel: (n: number) => string
  // Under the table, right-aligned: usually LinesTotals.
  footer?: ReactNode
}

type EditProps<L extends object> = Common<L> & {
  readOnly?: false
  // The form's array field holding the lines, e.g. "lines".
  name: string
  newLine: () => Record<string, unknown>
  addLabel: string
  // The remove button's name for line n.
  removeLabel: (n: number) => string
  // Lines that cannot be removed below this count (a document needs one).
  minLines?: number
  // grid moves through the cells as a sheet does (Enter, arrows, a new line past the last), keeps
  // errors out of the cells' height (shown on focus or hover, an icon by the line's number), and
  // keeps the first column in view when the table scrolls sideways. Its columns name their
  // field. basic is the plain table; forms move to grid once checked with it.
  interaction?: 'basic' | 'grid'
}

// Read-only: the saved lines as text, with the same columns; no form needed.
type ReadOnlyProps<L extends object> = Common<L> & { readOnly: true; lines: L[] }

// LinesTable edits a document's lines: one row per line, typed cells, Tab or Enter to the next
// cell, a line added at the end, a grey remove button per line. Below 1024px each line is a card.
// readOnly shows saved lines in the same columns, as text.
export function LinesTable<L extends object = Record<string, unknown>>(props: EditProps<L> | ReadOnlyProps<L>) {
  return props.readOnly ? <ReadOnlyLines {...props} /> : <EditLines {...props} />
}

function EditLines<L extends object>(props: EditProps<L>) {
  const { name, label, columns: all, newLine, addLabel, lineLabel, removeLabel, minLines = 0, footer, interaction = 'basic' } = props
  const wide = useMediaQuery(`(min-width: ${breakpoint.md})`, true)
  const { control, getValues } = useFormContext()
  const lines = useFieldArray({ control, name })
  const columns = all.filter((c) => c.cell)
  const removable = lines.fields.length > minLines
  const grid = interaction === 'grid' && wide
  const table = useRef<HTMLTableElement>(null)
  const addButton = useRef<HTMLButtonElement>(null)
  const [scrolled, setScrolled] = useState(false)
  const watchScroll = useWatchScroll(setScrolled)
  // A new line is focused by the grid itself, at its first cell.
  const append = () => {
    lines.append(newLine(), { shouldFocus: !grid })
    if (grid) focusLine(table.current, lines.fields.length)
  }
  const remove = (i: number) => (
    <Tooltip label={removeLabel(i + 1)}>
      <ActionIcon
        variant="subtle"
        tone="neutral"
        aria-label={removeLabel(i + 1)}
        data-remove-line=""
        onClick={() => {
          lines.remove(i)
          if (grid) focusAfterRemove(table.current, i, addButton.current)
        }}
      >
        <IconTrash {...icon.button} />
      </ActionIcon>
    </Tooltip>
  )
  const add = (
    <Group className={classes.add}>
      <Button ref={addButton} variant="light" leftSection={<IconPlus {...icon.button} />} onClick={append}>
        {addLabel}
      </Button>
    </Group>
  )

  if (!wide)
    return (
      <Stack gap="sm">
        {lines.fields.map((line, i) => (
          <Paper key={line.id} withBorder padding="sm">
            <Stack gap="sm">
              <Group justify="space-between" wrap={false}>
                <Text weight={600} size="sm">
                  {lineLabel(i + 1)}
                </Text>
                {removable && remove(i)}
              </Group>
              <SimpleGrid cols={1} spacing="sm">
                {columns.map((c) => (
                  <div key={c.key}>{c.cell?.(i, false, line)}</div>
                ))}
              </SimpleGrid>
            </Stack>
          </Paper>
        ))}
        {add}
        {footer}
      </Stack>
    )

  const body = (
    <Table.Tbody>
      {lines.fields.map((line, i) => (
        <Table.Tr key={line.id}>
          <Table.Td className={classes.n}>{grid ? <LineNumber name={name} index={i} columns={columns} /> : i + 1}</Table.Td>
          {columns.map((c, j) =>
            grid ? (
              <Table.Td key={c.key} look={c.numeric && !c.field ? 'numeric' : undefined} sticky={j === 0} className={classes.cell}>
                <GridCell name={`${name}.${i}.${c.field}`} field={c.field}>
                  {c.cell?.(i, true, line)}
                </GridCell>
              </Table.Td>
            ) : (
              <Table.Td key={c.key}>{c.cell?.(i, true, line)}</Table.Td>
            ),
          )}
          <Table.Td className={classes.remove}>{removable && remove(i)}</Table.Td>
        </Table.Tr>
      ))}
    </Table.Tbody>
  )

  return (
    <Stack gap="sm">
      <Paper withBorder className={classes.frame}>
        <ScrollArea viewportRef={grid ? watchScroll : undefined}>
          <Table
            ref={table}
            aria-label={label}
            className={classes.table}
            onKeyDown={grid ? undefined : nextCellOnEnter}
            onKeyDownCapture={
              grid
                ? (e) =>
                    gridKeyDown(e, {
                      // Past the last line: a new one, unless the last is still empty.
                      addLine: () => {
                        const first = columns[0]?.field
                        const last = getValues(`${name}.${lines.fields.length - 1}`) as Record<string, unknown> | undefined
                        if (first && (last?.[first] ?? '') === '') return false
                        append()
                        return true
                      },
                    })
                : undefined
            }
            scrolled={grid && scrolled}
          >
            <Head columns={columns} sticky={grid} />
            {grid ? <CellErrors>{body}</CellErrors> : body}
          </Table>
        </ScrollArea>
      </Paper>
      {add}
      {footer}
    </Stack>
  )
}

// useWatchScroll tells whether the table has scrolled sideways, so the column kept in view shows its edge.
function useWatchScroll(set: (scrolled: boolean) => void) {
  return useCallback(
    (el: HTMLDivElement | null) => {
      if (!el) return
      const update = () => set(el.scrollLeft > 0)
      el.addEventListener('scroll', update, { passive: true })
      return () => el.removeEventListener('scroll', update)
    },
    [set],
  )
}

const lineErrors = (errors: FieldErrors, name: string, index: number) => get(errors, `${name}.${index}`) as Record<string, { message?: string }> | undefined

// LineNumber is the line's number, with an icon when one of its fields has an error: a mark
// that is not colour alone, its tooltip listing the line's messages.
function LineNumber<L extends object>({ name, index, columns }: { name: string; index: number; columns: LineColumn<L>[] }) {
  const { t } = useTranslation()
  const { errors } = useFormState({ name: `${name}.${index}` })
  const found = lineErrors(errors, name, index)
  const messages: string[] = found ? columns.flatMap((c) => {
        const message = c.field && found[c.field]?.message
        return message ? [`${c.header}: ${message}`] : []
      }) : []
  // The mark's place is kept when there is none, so the columns never move when one appears.
  return (
    <Group gap="xxs" wrap={false}>
      {messages.length > 0 ? (
        <Tooltip
          label={
            <>
              {messages.map((m) => (
                <div key={m}>{m}</div>
              ))}
            </>
          }
        >
          <Text render={<span />} role="img" tone="danger" aria-label={t('shared.lines.line_errors', { n: index + 1, count: messages.length })} className={classes.mark}>
            <IconAlertCircle {...icon.text} />
          </Text>
        </Tooltip>
      ) : (
        <span className={classes.mark} data-empty="" aria-hidden>
          <IconAlertCircle {...icon.text} />
        </span>
      )}
      {index + 1}
    </Group>
  )
}

// GridCell shows its field's error beside the cell while the cell has focus or the pointer,
// instead of under the input; the input's own aria-describedby still reads it out.
function GridCell({ name, field, children }: { name: string; field?: string; children: ReactNode }) {
  const { errors } = useFormState({ name, disabled: !field })
  const message = field ? (get(errors, name)?.message as string | undefined) : undefined
  const [focused, setFocused] = useState(false)
  const [hovered, setHovered] = useState(false)
  return (
    <Tooltip label={message} disabled={!message} open={!!message && (focused || hovered)} onOpenChange={setHovered} side="bottom">
      <div
        onFocus={() => setFocused(true)}
        onBlur={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setFocused(false)
        }}
      >
        {children}
      </div>
    </Tooltip>
  )
}

function ReadOnlyLines<L extends object>({ label, columns: all, lines, lineLabel, footer }: ReadOnlyProps<L>) {
  const wide = useMediaQuery(`(min-width: ${breakpoint.md})`, true)
  const columns = all.filter((c) => c.value)
  const named = columns[0]?.names
  const [scrolled, setScrolled] = useState(false)
  const watchScroll = useWatchScroll(setScrolled)
  return (
    <Stack gap="sm">
      {wide ? (
        <Paper withBorder className={classes.frame}>
          <ScrollArea viewportRef={named ? watchScroll : undefined}>
            <Table aria-label={label} className={classes.table} data-readonly scrolled={named && scrolled}>
              <Head columns={columns} readOnly sticky={named} />
              <Table.Tbody>
                {lines.map((line, i) => (
                  <Table.Tr key={i}>
                    <Table.Td className={classes.n}>{i + 1}</Table.Td>
                    {columns.map((c, j) => (
                      <Table.Td key={c.key} look={c.numeric ? 'numeric' : undefined} sticky={named && j === 0}>
                        {c.value?.(line, i)}
                      </Table.Td>
                    ))}
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </ScrollArea>
        </Paper>
      ) : (
        lines.map((line, i) => (
          <Paper key={i} withBorder padding="sm">
            <Stack gap="xs">
              <Text weight={600} size="sm">
                {lineLabel(i + 1)}
              </Text>
              <FieldList rows={columns.map((c) => [c.header, c.value?.(line, i)])} />
            </Stack>
          </Paper>
        ))
      )}
      {footer}
    </Stack>
  )
}

// Head is the header row; read-only lines take only their text's width and mark nothing required.
// A column with a width keeps it, so the spare width goes to the one column without; when every
// column is required, a * on each says nothing and is left out.
function Head<L extends object>({ columns, readOnly, sticky }: { columns: LineColumn<L>[]; readOnly?: boolean; sticky?: boolean }) {
  const mark = !readOnly && !columns.every((c) => c.required)
  return (
    <Table.Thead>
      <Table.Tr>
        <Table.Th className={classes.n}>#</Table.Th>
        {columns.map((c, j) => (
          <Table.Th
            key={c.key}
            style={readOnly ? (c.names ? { minWidth: 160 } : undefined) : c.width ? { width: c.width, minWidth: c.width } : { minWidth: 200 }}
            look={c.numeric ? 'numeric' : undefined}
            sticky={sticky && j === 0}
          >
            {c.header}
            {c.required && mark && (
              <Text render={<span />} tone="danger" aria-hidden>
                {' *'}
              </Text>
            )}
          </Table.Th>
        ))}
        {!readOnly && <Table.Th className={classes.remove} aria-hidden />}
      </Table.Tr>
    </Table.Thead>
  )
}

// nextCellOnEnter moves Enter to the next input of the table, as in a spreadsheet, instead of
// submitting the form; an open dropdown keeps Enter to pick its option.
function nextCellOnEnter(e: KeyboardEvent<HTMLTableElement>) {
  const target = e.target as HTMLElement
  if (e.key !== 'Enter' || target.tagName !== 'INPUT' || target.getAttribute('aria-expanded') === 'true') return
  e.preventDefault()
  const inputs = [...e.currentTarget.querySelectorAll<HTMLInputElement>('input:not([type=hidden]):not([disabled]):not([readonly])')]
  inputs[inputs.indexOf(target as HTMLInputElement) + 1]?.focus()
}

// LinesTotals sums a document under its lines, right-aligned; the last row is the total, in bold.
// note says where the figures come from (the server computes them when the draft is saved, or
// prices it while typed); busy dims the figures while newer ones are being counted.
export function LinesTotals({ rows, note, busy }: { rows: [string, string][]; note?: ReactNode; busy?: boolean }) {
  return (
    <Stack gap="xxs" align="end">
      {note && (
        <Text size="sm" tone="dimmed">
          {note}
        </Text>
      )}
      <dl className={classes.totals} data-busy={busy ? '' : undefined} aria-busy={busy || undefined}>
        {rows.map(([label, value], i) => (
          <div key={label} className={i === rows.length - 1 ? classes.grand : undefined}>
            <dt>{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
    </Stack>
  )
}

// CellAside puts a short text after a cell's input, on the same line: the unit after a quantity,
// a mark after a price. The input takes the rest of the cell.
export function CellAside({ children, aside }: { children: ReactNode; aside: ReactNode }) {
  return (
    <Group gap="xs" wrap={false} align="end" className={classes.aside}>
      {children}
      {aside}
    </Group>
  )
}
