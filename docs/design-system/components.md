# Components

What exists, how to use it, and how to build a new one. Imports are from `@/shared/ui/…` and `@/shared/document`. Storybook (`make storybook`) shows the kit primitives, grouped as [Atlassian groups its own](https://atlassian.design/components) and each saying when to use it, and, under `App`, the components here.

Areas take from `@mmerp/ui` only the layout and text primitives `Anchor`, `Button`, `Divider`, `Group`, `InlineMessage`, `List`, `Loader`, `Skeleton`, `Stack`, `Text`, `Tooltip` and the look-only blocks `Panel`, `FieldList`, `KeyFacts`, `RecordColumns`, `RecordLink`, `ActionBar` (ESLint allowlist); everything else comes from `shared/ui`. When a screen needs something more, add it to `shared/ui` (and to the allowlist only if it is a plain primitive). `shared/ui` itself builds on any `@mmerp/ui` component, with the variants below; Storybook (`make storybook`, `:6006`) shows every primitive's props and states. Only the kit imports Base UI.

## Button

| Variant | Code | Use |
| --- | --- | --- |
| Primary | `<Button>` (filled, primary) | The single main action of a view: Save, Create, Approve |
| Default | `variant="default"` (white, thin border) | Every other action: Discard changes, Export, Retry, Clear filters |
| Danger | `tone="danger"` (filled) | Only the confirm button of a destructive confirmation dialog |
| Danger text | `variant="subtle" tone="danger"` | A section's destructive action that asks first: Revoke. A page's own (Delete draft, Cancel document) are `MenuAction danger` in its "…" menu |
| Danger outline | `variant="outline" tone="danger"` | Only Reject (`ApprovalDecision`, the inbox's `ApprovalPanel`), paired with Approve |
| Subtle | `variant="subtle"` | Low-emphasis action in content: Add row, Change approver; `tone="neutral"` for the way out beside a primary button (Cancel, "Quay lại") |
| Light | `variant="light"` | Adding to a form from inside it, with `IconPlus`: "Add line" under lines (`LinesTable`), "Add case" / "Add branch" in an approval rule's split panel (steps are inserted with the diagram's ⊕), "Add sensitive details"; the selected state of a toggle-like button (header icons on their own page) |

Every button has the one size, the default `sm` (30px), with `icon.button` (18px), wherever it sits: page header, tabs, section headers, the side column, footers, among content. Never set `size` on a button; a less important action is quieter in style, not smaller.

States: hover darkens (filled) or tints (default, subtle); `loading` shows a spinner and blocks clicks (`FormActions` shows it only after 300ms); `disabled` greys out. Keep a form's submit button enabled and let validation explain what is missing.

Do:

```tsx
<Button leftSection={<IconPlus {...icon.button} />} component={Link} to="/sales/customers/new">
  {t('sales.customers.create')}
</Button>
<Button variant="default" onClick={openUpload}>{t('shared.attachments.add')}</Button>
```

Don't:

```tsx
<Button variant="outline" tone="teal">…</Button>   // invented variant and colour
<Button size="md">…</Button>                          // off the two control heights
<Button>{t('a')}</Button><Button>{t('b')}</Button>    // two primary buttons in one view
<Button tone="danger">{t('shared.export')}</Button>  // red for an action that loses nothing
```

Where each one goes, and how many per place: `actions.md`.

## Icon button

`ActionIcon variant="subtle" tone="neutral"` with the icon at `icon.button`, wrapped in a `Tooltip`, with an `aria-label` that repeats the tooltip. Keep the default `size="sm"`: it is the control height, so it lines up with buttons and inputs beside it (`xs`, 24px, only inside a dense control); a remove-row button is grey, never red.

`ActionIcon` is not on the areas' allowlist: it is used inside `shared/ui`, `shared/document` and `app` (remove-row in `LinesTable`, attachments, `DayGrid`'s previous/next). An area takes an icon button from the `shared/ui` component that owns it; if none fits, add one there.

```tsx
<Tooltip label={t('shared.attachments.remove')}>
  <ActionIcon variant="subtle" tone="neutral" aria-label={t('shared.attachments.remove')} onClick={remove}>
    <IconTrash {...icon.button} />
  </ActionIcon>
</Tooltip>
```

## More actions

`MoreActions` (`@/shared/ui/MoreActions`) is the "…" menu: children are `MenuAction`s (`@/shared/ui/MenuAction`: `icon`, `danger` for an action that loses something, `disabled`, `onClick`). `place="row"` (default) is quiet, for a table row's `menu`; `place="page"` is outlined and 30px, for page actions beyond three. Renders nothing without children.

```tsx
<MoreActions place="page">
  <MenuAction icon={IconShoppingCart} onClick={createOrder}>{t('sales.quote.create_order')}</MenuAction>
</MoreActions>
```

## Section

`Section` (`@/shared/ui/Section`) is a titled region of a page that is not a form: a table, a group of facts. Title (`h2`, 16px; left out where a tab already names it), optional description, optional `actions` on the right (default-size buttons); consecutive sections are separated by a rule. Inside a form use `FormSection`; on a `DetailPage` every block is a plain `Panel` instead.

```tsx
<Section title={t('hrm.calendar.weeks')} actions={<Button variant="default" onClick={addWeek}>{t('hrm.calendar.add_week')}</Button>}>
  <DataTable … />
</Section>
```

## Status

| Component | Use |
| --- | --- |
| `DocumentState` (`shared/document`) | A document's `draft` / `pending_approval` / `posted` / `cancelled`, on its own page and preview (`place="detail"`) and where another record names it. Colours are fixed: neutral, warning, success, and neutral with a ⊘ icon, which tells a cancelled document from a draft. A document type may rename the label (`<doc_type>.status.<status>`), never recolour it |
| `DocumentStatus` (`shared/document`) | A status by itself, of no document in particular: one a history entry names |
| `StatusLozenge tone=…` (`shared/ui/StatusLozenge`) | A mark that is no state, in a table or a form: `success`, `neutral`, `info`, `warning`, `danger` |
| `Badge` (`@mmerp/ui`) | A count, round: the fields still to fix in a section. On the corner of an icon it is an `Indicator` |

All but `Badge` render one `Lozenge`, the same in a table as on a page: 20px tall, 12px text, weight 500, radius 4, sentence case, dark text (`text-<tone>-bolder`) on its tint (`background-<tone>-subtlest`) inside a 1px edge (`border-<tone>-subtle`); `StatusLozenge` takes an `icon` where the state asks for attention. The label always names the state. The lozenge is a `span`, so it may sit inside a sentence (the activity feed's "moved to Pending"). How far a document has come (delivered, invoiced, paid) is a `defineProgress` value: an empty, half or full ring and "Chưa", "Một phần", "Đủ", named by the column's heading or the field's label, and by itself elsewhere ("Giao hàng: Một phần"). The stage is the API's, never worked out from figures. Only a posted document has progress; one with none of it says so ("Không cần"). What is no stage (a quotation ordered) is a state, in `neutral` or `info`, so the document colours keep their meaning.

A state is said through its definition (`defineState`, `@/shared/value`), which gives its words and its tone:

| The state | In a table, or on a line under a title | On the record's own page |
| --- | --- | --- |
| Any | Its lozenge | The same lozenge |
| Waits for the viewer | The same lozenge, in words of its own ("Chờ bạn duyệt") | The same |
| Carries a notice the module judged (`warning`, `critical`) | The notice's own lozenge with an icon stands for it; an action asked of the viewer stays beside it | Both |

A document's list takes its status column from `useStatusColumn(docType)` (`shared/document`); a type whose posted documents go further (a quotation ordered) builds its own from `documentLooks` and `documentStateOf`. The approvals inbox tells whose move it is. A request to cancel leaves the document posted, so its approver sees "Chờ bạn duyệt hủy" as a notice. While the inbox is not known, a pending document says "Chờ duyệt".

A `StatusLozenge` of an area's own is left for a mark that is no state (the default warehouse, what is left in stock).

What a lozenge is for, after [Atlassian's](https://atlassian.design/components/lozenge/usage):

- Only what changes what someone does or how they read the record: a state, a permission, something short or due. What merely sorts a record (an account tracked by partner, a type) is quiet text after the name ("· Theo đối tác"), never a lozenge.
- The tone is the meaning: `neutral` a draft, a default, something cancelled or no longer used; `info` under way; `success` done, approved, in use; `warning` waits for someone or is about to be due; `danger` failed, refused or blocked; `discovery` something new.
- One to three words, in sentence case. A longer one is cut with "…" where there is no room, and what is cut cannot be read, so shorten the words first.
- An icon only for a warning or a meaning everyone knows; the words say it all without the colour or the icon.
- It does nothing when pressed. Where it opens something (the approval's steps), a chevron beside it says so.

A document list filters by status with `DocumentStatusFilter` (`shared/document`). Any other status label outside the lozenge comes from `useStatusLabel()` (`shared/document`): `label(docType, status)`, with the same `docType` the area passes to `DocumentStatus` (its record type, e.g. `docTypeOf(kind)` in sales).

```tsx
// sales/values.ts
export const customerState = defineActive({ on: 'sales.customer.status.active', off: 'sales.customer.status.inactive' })
// a list, then the record's page
valueColumn(customerState, { key: 'active', header: t('sales.customer.status'), role: 'status', value: (c) => c.active })
status={customerState.render(c.active, 'detail')}
```

## Notice (banner)

`Notice` (`@/shared/ui/Notice`): `tone` (`info`, `success`, `warning`, `danger`, `discovery`) picks the colour and the icon; `title` optional. Use for a warning about the data on screen, the result of a job, or the read-only notice (`ReadOnlyBanner`). It sits at the top of the region it is about. `danger` is announced (`role="alert"`); `announce="alert"` or `"polite"` makes another tone heard; `icon` replaces the tone's icon only for progress (a `Loader`). An error message alone is `ErrorState` (a `Notice` in `danger`; given `onRetry` or `queries` it takes the place of the region that failed to load, with Retry).

```tsx
{error && <ErrorState message={error} />}
<Notice tone="warning" title={t('hrm.payroll.warnings')}>{list}</Notice>
```

## InlineMessage

`InlineMessage` (`@mmerp/ui`): one line with its tone's icon, about the one value, cell or button beside it (a figure that leaves people out, a punch that could not be added). `tone` is `info`, `success`, `warning` or `danger`; `size="xs"` under small text; `action` a short link after the words. It is not read out unless `announce` says so: `"alert"` for what just went wrong, `"polite"` for a result. A region's message is a `Notice`, a field's own error the field's `error`. Never colour a `Text` to say something is wrong.

```tsx
<InlineMessage tone="danger" announce="alert">{action.error}</InlineMessage>
```

## Fields (`shared/ui/form`)

Every field is wired to React Hook Form and renders: label above (12px, 600, `dimmed`), `*` when required, description under the input, error under that (in a grid's cells, beside the cell instead: `forms.md`). Inputs are 40px among a form section's fields and in a modal's body, 30px elsewhere (filter bar, lines table), radius 6, input border token (`--mmerp-color-input-border`, see `tokens.md`), focus ring primary. Every field takes `short` (a third of a section row instead of half); `DateField` and `MonthField` show a calendar icon and their format as placeholder (not when `bare` or read-only); `TextField` takes `placeholder` for a "VD:" sample.

Under the fields, every `@mmerp/ui` input takes `value`, `defaultValue` and `onChange`, so it works controlled or uncontrolled (`Tabs` too). The native ones (`TextInput`, `Textarea`, `PasswordInput`) call `onChange(event)`, every other `onChange(value)`; `Checkbox` alone takes `checked`, `defaultChecked` and `onChange(checked)`, its `value` being what a form submits.

| Field | Data |
| --- | --- |
| `TextField` (`multiline`, `wide`) | Text; long text spans the row |
| `CodeField` | A master-data record's code: typed or left empty to be issued at creation, read-only once it exists (`existing`) |
| `PasswordField` | Password, with show/hide |
| `CheckboxField` | Yes/no, inside `InputRow` when next to inputs |
| `DateField`, `MonthField` | A date (DD/MM/YYYY), a month |
| `RadioField` | One of two to five fixed choices whose meaning has to be read first: each has a `description` under it (how to settle tax withheld in excess, the nature of a contract type). A long, plain or server-fed list is a `SelectField` |
| `SelectField` | One of a list; search box past 7 options; no check mark, the chosen option is tinted |
| `MultiSelectField` | Several of a list (e.g. several approvers); like `SelectField` but wired to a `string[]`; `max` caps the selection |
| `MoneyField` | Integer minor units, thousands separators, right-aligned |
| `DecimalField` | Fractional quantity with declared decimals |
| `IntegerField` | A whole number without digit grouping (port, year, levels) |
| `FileField` | One file |
| `SensitiveField` | Masked value with a "Hiện" (Show) link that underlines on hover; once shown and not edited, an eye-off button inside the input masks it again; each reveal is audited |
| `SensitiveValue` | The read-only face of a sensitive value in a `FieldList`: masked (with `tail`, the last four digits the API sends: `•••••• 4821`), "Hiện" shows it as text with "Ẩn" beside it; each reveal is audited; `revealAll` reveals it for a card's "Hiện tất cả" |
| `OrgUnitField` | An org unit within the user's scope; the chosen unit shows its kind icon, as in the list |
| `LegalEntityField` | A legal entity where the user holds a permission; the only one is picked already |
| `RemoteSelectField` | A record searched on the server (debounced, a page of 20), labelled `code · name`; keeps the label of its value when a search does not return it. Areas wrap it in their picker (`EmployeeField`, `CustomerField`, `ItemField`) |

Every field takes `bare` for a table cell: no visible label (kept as `aria-label`), no description, numbers right-aligned without spin buttons.

| Form part | Use |
| --- | --- |
| `Form` | The form: validation, focus on the first error, server errors at their field via `errorFields` (code → field, `lines.*.<field>` for a line), leave guard, Ctrl/Cmd+S; tells an enclosing `UnsavedProvider` whether it holds unsaved edits |
| `UnsavedProvider`, `useUnsaved` | Whether a form of the page has unsaved edits; `DocumentPage` provides it, `DocumentActions` reads it. A page-level action that reloads the record reads `useUnsaved()` the same way |
| `FormSection` | Titled group of fields: title 16/650, description 12px; fields on six columns from 1280px (half a row each, `short` a third, `wide` the whole row); `wide` on the section puts the title on top and the content full width (for a table); `compact` puts the title on top with four fields to a row (a short request; two to a row on a document's page); at most 1200px wide; a read-only field is a grey fill without an edge. On a document's page and a new document's page (`DocumentForms`, set by `DocumentPage` and `CreatePage`) the title stays on top of the six columns (kit `layout="top"`) and a read-only field shows its value as text (`ReadValue`), label over value; a field in a table cell (`bare`) keeps its look |
| `FormRow`, `InputRow` | Something that spans the field grid; a control level with the inputs beside it |
| `FormActions` | The footer: sticky on a page (no `onCancel`), its rule and background across the page's whole width while the form runs on under it, the buttons ending where the fields do; editing, it shows once dirty with "Unsaved changes" and Discard; creating (`cancelTo`: the list), it shows from the start with Cancel. On a `CreatePage` with `send` it adds "create and send"; `noSend` hides it while what is entered cannot be sent yet (a leave type that needs a file). In a modal (`onCancel`): Cancel + submit, in a `ModalFooter`. Cancel is quiet grey everywhere |
| `LinesTable` + `LineColumn` | A document's lines: one row per line, typed cells (`cell(index, bare, line)`), Enter to the next cell, add/remove (`minLines`), `footer`; cards below 1024px. `readOnly` with `lines` shows saved lines as text through each column's `value`, without a form. `interaction="grid"` with each column's `field`: sheet keys, errors beside the cell, first column kept in view (`forms.md`) |
| `LinesPreview` + `PreviewNet`, `PreviewTotals` | A draft's line amounts and totals priced by the server while typed (`forms.md`) |
| `CellAside`, `LinePrice` | A mark after a line cell's input: the catalogue price mark, a stock warning |
| `LineUnit` | A line's unit, inside its quantity's box (`DecimalField unit`) |
| `LinesTotals` | Totals under the lines, right-aligned, the last row bold, with a `note` on where the figures come from |

A list's filter bar holds `SearchInput` and filter chips: `FilterChip` (options from `data`; `icon` is the icon component, the chip sizes it; `searchable`; `clearable={false}` for a filter that always holds a value), `OrgUnitFilter`, `LegalEntityFilter` (always holds one: `useLegalEntities(scope, picked)` gives the options and the chosen one, the first by default), `MonthFilter`, `DateFilter` (one day, e.g. expiring before; `clearable={false}` for a period's start or end), `YearFilter`, `RemoteFilter` (a record searched on the server, like `RemoteSelectField`). Never put a form field (`DateField`, `RemoteSelectField`, …) in a filter bar: its label above breaks the bar's line. A chip is named after its filter and reads "Name: value", tinted with its own ✕ (with a tooltip), once set; `{...filterBar.bind(key)}` from `useListParams` wires one to the URL; areas set no width (`tables.md`).

To switch between views of one feed (an activity feed's All · Comments · Changes · Views), use the kit's `SegmentedControl` (inside `shared/ui` or `shared/document`, e.g. `ActivityFeed`, `PeriodNav`; areas do not import it, so an area needing one gets a `shared/ui` component for it): it draws as a thin frame of plain labels with the chosen one tinted and edged in primary (`SegmentedControl.module.css`); set nothing on it but its value, data and `aria-label`.

## Data display

| Component | Use |
| --- | --- |
| `DataTable` | Every table. Columns declare `role` (`title`, `status`, `meta`, `hidden`), `kind` (`text`, the default, `person`, `code`, `date`, `number`, `status`: look and width), `sortable`, `band`, `strong`, `width`; a zero figure or an empty cell shows "–". Framed (1px `border`, radius 6) wherever it is part of a page; as a list page's whole content it fills the page unframed (`ListPage` drops the frame); rows 40px, header 36px on the table header tone (12px, 600) over a rule, row hover tint, cards below 1024px or with `cards` (a narrow place that must not scroll sideways). Props: `href` (first column links the row), `onRowClick` (side panel, settings modal), `menu` (row "…"), `selection` (checkbox column), `onResize` (drag or ←/→ on a column edge), `group`, `footer`, `muted` (rows that step back in the placeholder colour, only where the list is about the others: who left among who works here, never in a list of who left), `maxHeight` (without it the table takes the height its parent gives, e.g. a list page's frame). Rules in `tables.md` |
| `TreeList` | A hierarchy (the org tree): rows 36px joined to their parent by guide lines, each branch folds (all open at first; from 1024px a folded one says how many units sit directly under it). Props: `nodes` (nested), `render` (the name), `meta` (quiet facts after it), `menu` (row "…"), `toggleLabel`. Unframed; below 1024px rows and toggles are 44px and `meta` is left out |
| `ListPage` | `tabs` (ways to view the same list, e.g. tree and table: a `Tabs` element under the header, its line replacing the header rule; the choice is on the URL), `filters` (left), `moreFilters` (behind "+ Bộ lọc", see `tables.md`), `onClearFilters` (given while a filter is set: "Clear filters" ends the chips), `tools` (right: `useListView().tools`), `bulk` (replaces the bar while rows are selected), `list` (the list query, the `DataTable` props but `rows`, the `empty` and `noResults` texts and `paging`: it shows loading, error, empty, no results with "Clear filters", or the table, then the paging bar; children come before it). From 1024px it fills the window and only its content scrolls |
| `useListView(listKey, columns)` | The user's saved views and column choices for a list, stored on the server; returns `columns`, `onResize`, `tools` |
| `BulkBar` | "N selected", the bulk actions (children), Clear selection |
| `SidePanel` + `usePeek` | Read-only preview of a list row on the right, 480px, not modal, with "Open full page"; the open id on the URL (`?peek=`) |
| `Panel` (`@mmerp/ui`) | A card: 1px border, radius 6, 16px padding, `title` (16px, 650), optional `icon` and `actions` on its line, an optional `description` (`xs`, `dimmed`) under it; `plain` drops the frame, for a section of a record's main column, the context column of a record's or document's page, where rules part the panels, unless a theme fills them (`tokens.md`) |
| `SectionStack` (`@mmerp/ui`) | Stacks `Panel plain` sections in one column with a rule between each two; used by `FieldGroups` on a record's page and by `FieldForm`; `filled` makes each section a spaced card on the sunken surface, for the page's own sections in the context column |
| `RecordLink` (`@mmerp/ui`) | One related record as a line: `leading` (an avatar or an icon) spanning two rows, `title` (usually a link) with an optional `badge`, then `meta` (a code, a date) and an optional `value` on the second row. A relation in a record's context column (manager, system account, termination) |
| `PartnerRoles`, `PartnerLink` (`shared/master`) | A partner's roles (its customers and suppliers in the units the user may see, from `GET /partners/{id}/roles`) as `RecordLink`s with their status, `except` the record showing them; and the partner a customer or supplier is made over, linking to its page for who may see partners. Both live in a record's context column |
| `TabTable` (`shared/ui/page`) | A record tab holding a whole list of related records: the `DataTable` and the list page's `PagingBar`, an `EmptyState` when there are none |
| `TabContent` | The body of a `RecordPage` tab holding a list: `actions` right-aligned at its top, `error` (the last action's failure) under them, then the list and the tab's dialogs |
| `ActivityFeed` (`shared/document`) | A record's or document's comments and audit log in one timeline: comment box, filter (All · Comments · Changes · Views), days as uppercase headings with a rule, each a button (chevron, `aria-expanded`) that closes its day to "· N mục" and opens it again, the day's lines indented under its label; each line the time of day (3rem column), a 20px bullet (avatar for plain doings and comments; a coloured round icon for a status reached, a decision, a creation, a sensitive read) and a sentence (who 600, doing `dimmed`, what 600); a comment or two or more changed fields in a sunken well, tied to the bullet by a thread; consecutive reads fold; 30 lines, then "Show more". Passed as `activity` to `DocumentPage`; on a record with tabs it is the "Hoạt động" tab, and `recent={5}` its context column's digest leading to it; on a record without tabs the digest opens the whole feed in place; the comment box is one line until focused; never build a separate history or discussion panel |
| `DocumentScreen` (`shared/document`) | A document's whole page, a `DetailView` document: `list` (breadcrumb, where a deleted draft leaves for), `subtitle` parts joined by "·", `DocumentStatus`, `badges`, `ApprovalDecision`, the page's own buttons (`extraActions`, given the banner's `onError`), `DocumentActions` (print from `printLabel`/`printKind`), `ApprovalStatus` (the steps behind the status lozenge, `subject`), attachments (`attachments`) and `ActivityFeed`, both under the values rather than in the side column for a document of a few values (`short`); `tabs` and `notice` make it a sheet (`layout.md`). Without the `edit` action its forms are locked: values in a list, label left. A detail page passes only its fields and form |
| `DocumentPreview` (`shared/document`) | An area's read-only preview of a document (inbox, side panel): loading and error states, `DocumentStatus`, an optional `notice`, then `rows` as a `FieldList`; a falsy row is left out |
| `CreatePage` (`shared/document`) | A new document's page: `<PageSkeleton>` while the actions load, `<ForbiddenPage>` without `action` (default `create`), then the form, given `onCreated` that refreshes the record, toasts `created` and opens it (`createGate` and `useOpenCreated` from `shared/detail`, shared with `NewRecordView`); `send` offers to send it in the same press ([actions.md](./actions.md#lifecycle-status-changes)) |
| `KeyFacts` | A record's 0–4 key facts under its title (`RecordPage` `summary`), figures that lead to action or a decision, derived or read from other records, never its own editable values nor a count a tab label already shows: a tile each on the sunken surface, label `xs` `dimmed` over value `lg` 600 in tabular figures, as wide as it reads (at least 9rem), `xs` apart and wrapping, two to a row below 768px. A fact's `tone` (`warning`, `danger`) colours its value; its `link` (a router `Link`) covers the tile, which darkens on hover and shows a chevron |
| `MissingValue` | An empty value: "+ Bổ sung" for who may fill it (`onAdd` opens the form, `to` goes where it is entered), else "Chưa cập nhật" in `dimmed`. Never "—" for a value the user can add |
| `RecordPage` (`shared/ui/page`), `RecordColumns` (`@mmerp/ui`) | What `DetailView` builds a record on; an area does not use them directly. One record with much to read: summary header, then its parts as full-width tabs on the header's rule (`tabs`, `aliases` for old values), or without `tabs` the whole record as its children; the overview in `RecordColumns`: the main column beside a context column of 30% of their width, 340px to 560px; a document's page (`DetailPage`) uses the same columns |
| `FieldList` | Read-only label/value pairs, label left in `dimmed`, at most 40% of the width and wrapping, a long value keeping its line breaks and stopping at 75 characters (`stacked`: label over value, two to a row from 768px, a row's third item `'wide'` spans both); a value may be a node (a lozenge, a `SensitiveValue`); a container may fix the label width with `--field-list-label`. On a record's or document's page it is `stacked`, except a locked document's values, which read label-left (`layout.md`); label-left is also for narrow places (a preview, a table row as a card) |
| `CellGrid` | A grid of number inputs on two axes (timesheet). Inside a form, pass `invalidId={fieldId('<field>')}` and `errorId` and render the field's error under the grid: the first invalid cell then takes the focus from the footer's "Go to next field" |
| `DayGrid` / `PeriodNav` | A read-only calendar of day cells (seven to a row, one column on a phone) and its Month / Week switch with previous and next. A tint (`rest`, `holiday`) always comes with text in the cell |
| `TileGrid`, `LinkTile` | The home page: a destination each |
| `CountList`, `CountRow` | Overview pages: a figure a row, opening the list it counts; loading without `value`, failed with `onRetry` |
| `StepList`, `Step` | How an amount came about: what each step comes to, with the sum it stands for under it |
| `PersonName`, `PersonAvatar` | A person: initials on a colour derived from the name, round |
| `defineEntity`, `defineState`, `defineActive`, `defineProgress`, `defineMoney`, `defineQuantity`, `amount`, `quantity`, `figure`, `percent`, `phone`, `email`, `code`, `valueColumn` (`@/shared/value`); `partner`, `item`, `warehouse`, `docNumber`, `orgUnit` (`@/shared/master`) | What a value is, said once (`<area>/values.ts`, or `shared/master` for master data), and the table column showing it. An entity declares what tells its records apart (`name-first`, `code-first`, `name-only`, `code-only`), whether it is a person, and its own link; a page says only the part it plays (`as('primary' \| 'reference' \| 'metadata')`). A page never picks the avatar, icon, colour, weight or lozenge. A quantity comes from the API as a string and stays one, with its unit after it (`quantity`), or named by the heading or the row (`figure`); a zero is a dimmed "0". A missing value says why: absent ("–"), not applicable, no permission |
| `OrgUnitName`, `OrgUnitIcon` | An org unit with its kind icon (square, radius 4); `OrgUnitIcon` is the kind's tinted icon alone (`size`) |

## Detail pages (`shared/detail`)

Record and document pages are built from these, so a page configures its layout instead of assembling it. An area may not import `RecordPage`, `DocumentPage`, `DetailPage`, `RecordColumns` or `KeyFacts` (ESLint `detail/detail-view`, by name, whatever the path); only a page that is no record's or document's page (the personal days dashboard) is exempt, listed in `web/eslint.config.js`. `FieldList` stays for previews and read-only places.

| Component | Use |
|---|---|
| `DetailView` | A record's or document's whole page (`variant`: `record`, `document`). The header always reads back, title and `status`, `subtitle` (code, unit, contacts), `contact` (a record's phone and email as `ContactActions` after the subtitle), `warning`, at most four `facts` (`KeyFacts`, each `{ label, value, tone?, to? }`, `to` a filtered list or `?tab=` a tab), `actions` and `more`. A record's overview: `aside` (its relations, usually `FieldGroups` with `keys`, and digests) in a context column beside the values, with its files under it (the latest five, "Xem tất cả" listing them all in place; added and removed there; left out for who can neither see nor add any), then the latest five activity lines, "Xem tất cả" opening their tab; the overview's groups render as flat sections. A record: `overview` (and `content`, blocks that are not plain fields), then its own `tabs` (each a whole table, often a `TabTable`), then the activity; files and activity only when declared (`attachments`, `activity`: `{ docType, id }`); without `tabs` there is no tab bar and the activity opens in place. A document: its values beside `aside`, attachments and activity, in that order, or its `tabs` over the full width (a sheet). No generic save: the page's adapter owns data, permissions and mutations |
| `RecentRecords` | A digest in a record's context column: `title`, `seeAll` (where "Xem tất cả" leads: `{ to }`, the module's list filtered to the record, or `{ tab }`, the record's own tab), the list `query` newest first and `row` giving each its link, lozenge, meta and value; shows the latest three as `RecordLink`s, a skeleton while loading, nothing when empty or not readable |
| `useStatusChange` | A master record's status in the page's "…" menu: `deactivate` asks first when it holds back other documents (`ask` returns the confirm options naming the consequence) and otherwise applies at once with Undo, `reactivate` applies at once and toasts Undo, which writes again at the version shown by then; returns `item` for `more`, `dialog` and `error` for the page's warning (`actions.md`) |
| `FieldEditProvider` | Runs a page's field editors: `model` (the record as the page edits it), `save(patch)` (the adapter sends the changed fields with the version and refreshes before resolving), `reload` (after a conflict), `mode="draft"` for a document draft saved as a whole ("Áp dụng vào bản nháp", no "Đã lưu") |
| `FieldGroups` | The overview: `groups` (only those in `keys`, in the groups' own order, when given) as flat sections parted by rules, in the main and the context column of a record's or document's page, each with its optional `description` under the title. Each field is label over value on a grid measured on the section's width (one column below 520px, two from 520px, three from 900px; `span: 2` or `'full'`, a `textarea` the row) and has its own `access`: `hidden` (left out), `readonly` (plain text, no pencil), `editable` (a pencil after the value; only the pencil opens a popover anchored under it, a sheet below 768px; the value stays plain text, with no hover frame or highlight). In the popover Enter or Lưu saves, Esc or Hủy drops the draft and returns focus to the pencil, a click outside keeps the draft ("Có thay đổi chưa lưu" beside the label), Tab stays inside; one popover open at a time; the error shows under the input, "Đã lưu" beside the label after a save; a version conflict (409 or 412) shows in the popover with "Xem bản mới" (reload, keep the draft) and "Bỏ thay đổi của tôi". Nothing on the page moves while editing |
| `NewRecordView` | A new master record's page (`layout.md`, Record create): `actions` gate it on `create`, then `FieldForm` under the record's header; once created, `created` toasts and the record opens (`openAt`, or the area's link for `docType`) |
| `FieldForm` | The groups, as flat sections in one column at the form's width (`FormColumns`), titles without icons, the ones from the first `optional` group on under "Thông tin bổ sung", and a `SectionNav` beside them from four sections, with the fields a new record asks (`create`, not `hidden`; `readonly` ones shown read-only) as their kinds' inputs, checked when left, in a `Form` with a sticky `FormActions`; `initial` the blank model, `create(record)` given it with what was asked and resolving with the id (or `undefined` when it handled a failure itself), `errorFields` by field key, `children` a notice above the sections, `form` the adapter's own `useRecordForm(initial)` when its fields hang on each other. A group with `later` waits behind its "Add …" button. An editor passes `readOnly` and `onBlur` on to its input |
| `arrange(groups, sections)` | A record's groups laid out for its create page, its own page untouched: each section either `{ from: groupKey }` (the group as it is) or `{ key, title, fields: [keys], later?, optional? }`; throws when a field asked on creation is not placed, placed twice or unknown. `useNewEmployeeFields` is the example |
| `defineFields<Model>()` | The field builders, typed against the model the page edits, not the read DTO: `field(key, kind, { label, access, required, span, display, create })` (`span`: `2` or `'full'`) only compiles when the kind edits that key's type (`create: false`: not asked of a new record); `derived(key, { label, value })` for a value worked out from others (display only, never asked); `custom(key, kind, …)` for a value held outside the model (a masked one) |
| `kinds` | The shared field kinds, each a display, an editor, a normalisation and a check: `text`, `textarea`, `phone`, `email`, `date`, `select(choices)`, `selectId(choices)`, `flag({on, off})` (yes or no, chosen between two named states), `orgUnit({product, permission})`, `number`, `money`, `sensitive` (presence and tail, "Hiện" an audited read, a new value typed into an empty input), `password` (a new record's first password, never trimmed or shown back). A module defines its own with `defineKind` (an employee lookup lives in HRM); its `Editor` is declared once at module level and takes its settings through `options`. The editor serves both the popover (`autoFocus`) and a new record's form (no `autoFocus`), so it passes `autoFocus` on to its first input. After a save or a cancel the closing popover keeps showing the last draft |

| `ContactActions` (`shared/ui`) | A phone and an email as subtle icon buttons (`tel:`, `mailto:`) with a tooltip naming them; nothing when both are empty. `DetailView` puts them after a record's subtitle |

The kit blocks under them (`SectionStack`, `FieldGrid` with `FieldCell` (`size="short"` a third of a row of inputs), `FieldValue`, `FieldPopover`, `FormColumns`, `SectionNav` in `@mmerp/ui`) are used only by `shared/detail`. A kind marked `short` (`date`, `select`, `selectId`, `flag`, `number`, `money`, `phone`) takes a third of the row as an input.

## Feedback and overlays

| Component | Use |
| --- | --- |
| `FormModal` | A form of at most 6 fields (create on a list, a settings row, a separate action like transfer); never a group of a record's values, which edits in its card: 440px, one column (`wide`: 620px, for long text or a table), a header band (title 20/24 weight 650) under a rule, padding 24px at the sides and 16px above and below, radius 6, fullscreen below 1024px |
| `ModalFooter` | A modal's buttons, right-aligned in a band across the modal under a rule; every modal's buttons sit in it: `FormActions` in a modal, `useConfirm`, and modals with their own buttons |
| `useConfirm` | Before deleting, cancelling a posted document, rejecting; the confirm button repeats the verb; `danger: true` for destructive steps |
| `useAction` | A region's own action: `run(fn, { confirm, success })` asks first (`useConfirm`), keeps the failure as `error` for the region (`TabContent`'s `error`, or an `ErrorState` at the top), toasts `success`; render `dialog` once |
| `notifySuccess` | After a save: top centre under the header, closes after 3 seconds. Every toast is a white overlay as wide as its text (at most 480px), with the same icon and colour for its tone as `Notice` |
| `notifyUndo(message, undoLabel, onUndo)` | A reversible action that already took effect, with Undo, 5 seconds (`actions.md`): a success toast whose action button (`undoLabel`) calls `onUndo` |
| `notifyError` | A background job failed: stays until closed. Errors of the current action go next to their cause, not here |
| `QueryView` | A region fed by one query: `ContentSkeleton` while loading, `ErrorState` with Retry, `empty` when there is nothing, else `children(data)`. `select` shapes the data first (sort, flatten pages, filter); `noResults` shows when a filter empties a non-empty result; `notFound` answers a 404 |
| `EmptyState`, `ErrorState`, `ErrorPage`, `PageSkeleton`, `ContentSkeleton`, `ForbiddenPage`, `NotFoundPage`, `ReadOnlyBanner` | The states of a region (see `patterns.md`). `EmptyState`'s icon is a 24px glyph (`icon.empty`) in a 48px neutral circle; pass another Tabler icon with `icon` |
| `Menu` | Secondary actions behind "…"; radius 8, overlay shadow |
| `Tooltip` | Name of an icon-only control; radius 4 |
| `Tabs` | Tabs of a `RecordPage` and the view tabs of a `ListPage` (`tabs`); the selected tab lives in the URL |
| `InboxList`, `InboxGroup`, `InboxRow` | A feed: `InboxList` (`framed`: one frame, rows ruled apart, scrolling inside itself in a list page), `InboxGroup` (a sticky group heading on the sunken tone, e.g. a day), `InboxRow` (`icon` leads, `aside` ends, an 8px dot while unread), `InboxIcon` (the item kind's icon, tinted in a circle, for `InboxRow`'s `icon`) |

## Building a new component

1. Check this file and Storybook first; extend an existing component with a prop before adding a new one.
2. Decide where it lives: no business concept → `shared/ui`; a document feature → `shared/document`; a product concept (employee picker, payroll breakdown) → that product's area, assembled from `shared/ui` pieces.
3. Build it on `@mmerp/ui` primitives and tokens. Styling that props cannot express goes in a CSS module next to it, using only `var(--mmerp-…)` variables; a size specific to the component is allowed there with a one-line comment saying why.
4. Pick the variant, size, radius and colour from the tables above and in `tokens.md`; a new look needs a new row here first, agreed before code.
5. Cover every state it can be in: loading, empty, error, disabled, selected, focus, read-only; keyboard reachable, `aria-label` on icon-only controls.
6. Add a story beside it (`Example.stories.tsx`, title `App/<group>/<Name>`): one story per state, a `play` function for what the user does with it (`make test-storybook` runs them, axe included). Sample text in a story is plain Vietnamese, not i18n keys. Add a row to this file.

```tsx
// shared/ui/Example.tsx
import { Paper, Stack, Text } from '@mmerp/ui'
import classes from './Example.module.css'

// Example frames a summary block on the page; a flat surface, framed, not shadowed.
export function Example({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <Paper withBorder padding="md">
      <Stack gap="xs">
        <Text size="sm" tone="dimmed">{title}</Text>
        <div className={classes.body}>{children}</div>
      </Stack>
    </Paper>
  )
}
```

```css
/* Example.module.css: tokens only. */
.body {
  border-top: 1px solid var(--mmerp-color-border);
  padding-top: var(--mmerp-space-xs);
}
```
