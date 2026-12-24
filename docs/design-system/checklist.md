# Review checklist

Run every item against the change before calling it done. An item that does not apply is marked so, not skipped.

## Tokens

- [ ] No colour code, `rgb(`, `hsl(` in `web/src`; colours live in the `@mmerp/ui` tokens (`make lint` checks).
- [ ] No pixel or rem number for spacing, font size or radius in a component; only token keys (`gap="xs"`, `size="xs"`) or `var(--mmerp-…)`. A component-specific size sits in a `shared/ui` CSS module with a comment.
- [ ] Colours named by meaning (`tone="danger"`, `tone="dimmed"`), never by hue (`"red"`, `"orange"`) or step (`"gray.6"`); accent hues only name a kind (avatars, org unit kinds, file types), never a state.
- [ ] Icons through `icon.text` / `icon.button` / `icon.empty`.
- [ ] No `style` attribute and no CSS file in an area.

## Components

- [ ] Built from an existing `shared/ui` template and components; anything new and generic is in `shared/ui` with a story and a row in `components.md`.
- [ ] One primary button per view; others by `components.md` (default, subtle, light); the way out beside the primary is `subtle` grey; `tone="danger"` only for a step that loses data.
- [ ] Buttons keep the default size (30px) everywhere, with `icon.button`; no `size` on a button. Controls in one strip share one height.
- [ ] Status through `DocumentState` (documents), a `defineState` or `StatusLozenge` (everything else).
- [ ] Comments and history through `ActivityFeed` (`activity` on `DocumentPage`; on a `RecordPage` the "Hoạt động" tab, and `recent` in the overview's digest), never a history or discussion panel of their own.
- [ ] Selection shown by the primary tint and primary text only.
- [ ] Shadows only on overlays; cards are `Paper withBorder`.

## Layout (`layout.md`)

- [ ] The screen type is named (list, document, record, record create, create page, modal, settings, dashboard, report, inbox) and uses that type's template; no page-level layout of its own.
- [ ] Create in a `FormModal` only for ≤ 6 fields whose result lives in a list or is worked on its own page; otherwise a page.
- [ ] A record's page is a `DetailView`: values in `FieldGroups` (flat sections), each value edited in its popover, never in a `FormModal`; a document's is a `DocumentScreen` with the form that created it, a draft saved as a whole; read values are label–value pairs, never read-only inputs; an empty value the user may fill in is a `MissingValue` (on a document, only while the draft may be edited).
- [ ] An empty value the user can add is a `MissingValue`, not "—".
- [ ] A record's own lists are full-width `RecordPage` tabs (first tab the overview, the tab on the URL; the tab body in `TabContent`; full `DataTable`s, not cards); its overview's context column is unframed sections (relations, digests, files, activity), and a document's context column is the same, growing with the page from 340px to 560px and unframed.
- [ ] On a record's page: the subtitle holds code and identifiers only (phone and email as `contact`); `KeyFacts` are figures that lead to action, derived or from other records, never the record's own editable values nor a count a tab label already shows; relations go in `aside`; a value is shown in one place only.
- [ ] A master record's status changes from `more` through `useStatusChange`, never as a field: confirmed with its consequence when it holds back other documents, with Undo when it does not.
- [ ] On a document page, Approve / Reject are in the header (`ApprovalDecision`) and the steps open from the status lozenge (`ApprovalStatus`), not a section of the page; "Rút lại" confirms.
- [ ] People link to their profile (`EmployeeLink`); a phone is `tel:`, an email `mailto:`.
- [ ] Every document keeps its context column, a wide table (lines, grid) scrolling sideways in the main column, except a sheet (`tabs` on `DocumentScreen`: a payroll); the approval rule editor takes the whole width; form pages rely on the 1200px cap and record and document pages take the whole width, none setting its own.
- [ ] Breadcrumb points to the record's own list.

## Tables (`tables.md`)

- [ ] Identifier first and linked, status columns last, every column has a `role`, and a `kind` unless it is text (codes and dates step back, numbers right-aligned, zero and empty as "–").
- [ ] Search and sort on identifier and date; filters as chips (`FilterChip`, `OrgUnitFilter`, `MonthFilter`, `DateFilter`, `YearFilter`, `RemoteFilter`) bound with `filterBar.bind`, and `onClearFilters={filterBar.active ? filterBar.clear : undefined}`; filters, sort, page, tab, side panel on the URL.
- [ ] Rows: one action opens on row click (`onRowClick`), two or more in the "…" menu; no buttons per row.
- [ ] Lists people reuse use `useListView` with a stable `listKey`.
- [ ] Bulk actions only with a real bulk operation: `selection` + `BulkBar`, run as a job, confirmed with the count, selection cleared on filter/sort/page change.
- [ ] Side panel only read-only, with its link to the page.
- [ ] Reconciliation tables: bands, totals, capped height, zero as "–".

## Forms (`forms.md`)

- [ ] Labels above, `*` on required, `mode: 'onTouched'`, server field errors through `errorFields`, others as the form banner.
- [ ] `FormActions` without `onCancel` on a page, with it in a modal; a create page passes `cancelTo` (its list); submit never disabled to signal errors.
- [ ] Same data, same field (`MonthField`, `IntegerField`, `MoneyField`…).
- [ ] Lines in `LinesTable` inside `FormSection wide`; totals only from the server (stored, or `LinesPreview` while a draft is typed), with their note.

## Actions (`actions.md`)

- [ ] One primary per place, the last button; at most three header buttons, the rest in `MoreActions place="page"` after it.
- [ ] Buttons come from `allowed_actions` (records) or the list's `/actions` (create, import, export); nothing derived from status or role.
- [ ] Destructive actions are red and confirm, a page's own in its "…" menu; what the server cannot take back confirms; reversible side-effect-free actions use `notifyUndo`; lifecycle actions never undo.
- [ ] Optimistic updates only for reversible, side-effect-free actions and display settings; failures roll back and show a banner.
- [ ] Only the listed shortcuts; every action reachable with Tab and Enter.

## Feedback (`feedback.md`)

- [ ] Every region has loading (skeleton), empty (and empty because of filters), error with Retry; forbidden in `routes.tsx`; not found on a detail page; read-only through `allowed_actions`.
- [ ] Every save, create and lifecycle action toasts on success; every failure is caught and shown next to its cause, never in a toast.
- [ ] Long work runs as a job with progress, not a spinner.

## Text

- [ ] Every string is an i18n key with `vi` and `en`; terms match `CONTEXT.md`.
- [ ] Buttons are specific verbs in sentence case; confirm buttons repeat the verb.
- [ ] Errors say what happened and what to do, next to their cause.
- [ ] Numbers, money and dates formatted through `@/shared/i18n`.

## Access and devices

- [ ] Everything works by keyboard; the focus ring is visible; modals trap and return focus.
- [ ] Icon-only buttons have an `aria-label` and a tooltip; decorative icons are `aria-hidden`.
- [ ] Colour is never the only signal: states carry text, errors carry text and an icon.
- [ ] Checked at 1280px and 1024px (Storybook's viewports for shared components); self-service screens also at 375px.

## Finish

- [ ] `make lint` and `make test` are green.
- [ ] A changed token or rule is updated in the kit tokens (`packages/ui/src/tokens/tokens.ts`), `docs/design-system/tokens.md` and `docs/ui.md` together.
