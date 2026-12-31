# User interface

Mandatory rules for every screen. **Agents and people must read this document before working on any screen.** How areas are composed and isolated is in [frontend.md](./frontend.md); the technology is in [techstack.md](./techstack.md#frontend).

Sources of truth in code:

- `packages/ui` (`@mmerp/ui`): the tokens (`src/tokens/tokens.ts`: every colour, font size, spacing and radius, as `--mmerp-*` CSS variables) and the primitives built on them, each shown in Storybook (`make storybook`, `:6006`, beside the app's own components). Sizes shared by several components (control heights, table row heights per density, the stacking order) are tokens too; a size specific to one component (a calendar cell, the timeline bullet) lives in that component's CSS module, in the kit or in `shared/ui`; areas set no size apart from the column widths of a lines table.
- `web/src/shared/ui/`: page templates and components. New screens are **assembled from what already exists here**.
- Storybook (`make storybook`): the kit's primitives, then under `App` the ready-made mmerp components (`shared/ui`, `shared/document`, `shared/detail`), the page templates and the patterns. Each story shows a state; its docs page says when to use the component, when not to, and its props. When unsure what to use, open it first; the written rules stay here and in the [design system](./design-system/README.md) (tokens, components, layouts, forms, tables, actions, feedback, UI text, checklist).

## Principles

1. **Consistency over creativity.** Two screens that do the same job must look and behave the same. Every component, wherever it lives, is assembled from `shared/ui` tokens and primitives (see [Where components live](#where-components-live)).
2. **Serve all-day users.** Users are HR staff, accountants and managers sitting at a desktop for many hours a day. Favour speed of operation, information density, keyboard use, and no surprises.
3. **Compact, modern, flat.** A minimalist style: plenty of white space, clear type hierarchy, thin borders instead of heavy frames. No gradients, no illustrations, no decorative shadows, no decorative animation. Colours that carry meaning (status, error) use the right token; decorative accent colours are used only for avatars and object-type icons, and never carry meaning.
4. **The backend decides, the UI displays.** Which buttons appear is decided by `allowed_actions`; error messages come from error codes. The UI never derives business rules on its own ([frontend.md](./frontend.md#permissions-the-frontend-computes-nothing)).

## Devices

| Width | Support |
| --- | --- |
| ≥ 1280px | Full. This is the design size |
| 1024–1279px | Every function usable; the navigation bar collapses automatically |
| < 1024px | Self-service flows only: submitting and viewing one's own leave requests and overtime requests; approving requests in the approval inbox. Admin screens are not optimised for this size |

### Layout on small screens

Below 1024px, page templates switch layout on their own. Areas do not write their own small-screen layout.

| Part | Below 1024px |
| --- | --- |
| Navigation bar | Hidden behind a menu button in the header, opens as a drawer |
| `ListPage` | The table becomes a list of cards. Each `DataTable` column declares its role: `title` (first line of the card), `status`, `meta` (secondary line) or `hidden` (not shown on the card). The search box takes a whole line and the filter chips wrap under it; saved views and columns are not offered |
| `DocumentPage` | One column: the context column's parts (approval, the page's sections, attachments, activity) follow the main column's sections. Action buttons become a bar fixed to the bottom of the screen. |
| `RecordPage` | Overview in one column, the context column (relations, digests, files, recent activity) under the values; key facts two to a row below 768px; the tab line scrolls sideways; actions stay in the header |
| `InboxPage` | Switches from two columns to list → detail: the list fills the screen; picking an item opens its detail full screen, with a back button. The browser's Back button also returns to the list |
| `FormModal` | Full screen |
| Success notification | Shown top centre, so it does not cover the action bar at the bottom |
| Form | Every field in one column |

No dark mode in the first release. Every colour is a role token (below), so it can be added later as a second set of values without changing screens or components.

## Tokens

All of them live in the `@mmerp/ui` tokens. Area code uses only token names or `@mmerp/ui` props, **never its own colour codes, font sizes in px, or spacing**.

### Colour

| Token | Value | Used for |
| --- | --- | --- |
| `primary` | Blue scale, main shade `#1868DB` | Primary buttons, links, focus, selected item (tint `#E9F2FE`, text `#1558BC`) |
| `text` | `#292A2E` | Main text |
| `text-secondary` (`dimmed`) | `#505258` | Secondary labels, captions, column headers |
| `placeholder` | `#6B6E76` | Placeholders only |
| `border` | `#0000001A` (translucent) | Table borders, frames, dividers, outlined buttons |
| `border-subtle` | `#0000000F` (translucent) | Rules between the rows of a list page's table |
| input border | `#00000026` (translucent) | Edges of text fields and inline edit: a step stronger than `border`; a list's search box uses `border` like the filter chips and tool buttons beside it |
| control border | `#B4B7BD` | Edges of checkboxes and radios, which are small and need the stronger edge |
| `background` | `#FFFFFF` | App background and content area |
| `surface` | `#FFFFFF` | Background of tables, forms, cards |
| `card`, `section` | the surface; the page's colour | Background of framed cards and of a page's flat sections: what a theme sets to fill them (`design-system/tokens.md`) |
| `surface-sunken` | `#F8F8F8` | Background of group and total rows, tile hover, cells that take no value |
| table header | `#F4F5F6` | Background of a table's column header row: a step deeper than the sunken rows; a list page's table sets it to its section's colour |
| `success` | Green, `#5B7F24` | Posted status, success notifications |
| `warning` | Orange, `#BD5B00` | Pending approval status, warnings |
| `danger` | Red `#C9372C` (text `#AE2E24`) | Errors, destructive actions, what failed or was refused |
| `info` | Blue, same as `primary` | Neutral information |
| `discovery` | Purple `#964AC0` | Marks something new or in beta; nothing else |

Every colour is a role, `--mmerp-color-<property>-<tone>[-<emphasis>]` (`background-danger-subtlest`, `text-danger`), never a step of a scale; what is chosen and what has the focus have roles of their own. The kit's components apply them; `design-system/tokens.md` lists them.

Body text must have a contrast ratio of at least 4.5:1 against its background. Colour is never the only signal: a status always comes with text, an error always comes with text and an icon.

### Document status

Status colours are fixed for every document type. `<DocumentState>` (or `useStatusColumn` in a list) is the only way to display a document's status.

| Status | Colour | Default label (vi / en) |
| --- | --- | --- |
| `draft` | Grey | Nháp / Draft |
| `pending_approval` | `warning` | Chờ duyệt / Pending approval |
| `posted` | `success` | Đã ghi sổ / Posted |
| `cancelled` | Grey, with a ⊘ icon | Đã hủy / Cancelled |

A document type may change the **label**, never the colour, through the translation key `<doc_type>.status.<status>` in the area's `meta` translation file. Examples: a `posted` leave request is "Đã duyệt" (Approved), a `posted` payroll is "Đã chốt" (Finalised), a `posted` contract is "Có hiệu lực" (In effect). A module's own progress (delivery, payment…) is a ring and a word (`defineProgress`), never a document status.

The verb of sending a document that needs no approval is set the same way, through `<doc_type>.action.post`.

### Type

- Font: **Inter** (variable font, with full Vietnamese diacritics), self-hosted through `@fontsource-variable/inter`. Fonts are never loaded from a CDN.
- Base font size **14px** for tables, forms and content. Minimum 12px, reserved for captions, column headers and lozenges. Lines sit on a 4px grid: 12/16, 14/20, 16/24.
- Page title 24px, weight 650. Section title 16px, sub-section 14px, weight 650. No more than three heading levels on a page.
- Field label 12px, colour `text-secondary`: weight 600 over an input, 400 over a value being read (`FieldValue`), whose value is 14px, weight 500 unless empty, so it stands out. In a side-by-side list (`FieldList`) both are weight 400 and only the label is dimmed.
- Every number, money, code and date column uses `font-variant-numeric: tabular-nums`, so digits line up.

### Spacing, radius, shadow

- 4px-based spacing scale: 4, 8, 12, 16, 24, 32 (`xxs`…`xl`), plus 2 (`xxxs`) between a line and its caption and 48 (`xxl`) for the page's side padding from 1280px and a record page's tabs. No other values.
- Radius by role: 4px for lozenges, tooltips and small icon tiles (`sm`; a file-type tile is 6px, the kind icons of notifications and empty panels are round); 6px for buttons, inputs, navigation items, cards, tiles, frames and modals (`md`, the default); 8px for menus, popovers and toasts (`lg`); avatars, page numbers, dots and pills are round (`full`, `--mmerp-radius-full`).
- **Controls in the same strip have the same height.** A strip is a row of controls placed side by side: filter bar, pagination bar, form footer, page header buttons. The `shared/ui` component that builds the strip picks the size of every control inside it; every control reads `--mmerp-control-height`, so a button next to an input is exactly as tall as the input (e.g. pagination next to the rows-per-page select). Buttons are always `sm`; other controls elsewhere keep the size that fits their place, as long as they meet the minimum touch target. Buttons inside an input (clear value, show password, hide sensitive field) are smaller than the input that holds them.
- Overlays stack in one order (`--mmerp-z-index-*`): a narrow screen's action bar, the navigation drawer, dialogs and drawers, then menus, option lists, tooltips and toasts. The kit applies it.
- No shadows, except on modals, dropdown menus, popovers and toasts (one overlay shadow).
- **A selected item only gets a light blue background and primary text**, everywhere (navigation, lists, menus, approval inbox): no accent bar on the left edge and no coloured border.

### Icons

- The [Tabler Icons](https://tabler.io/icons) set (`@tabler/icons-react`), stroke 1.5, through the `icon` constant (`@mmerp/ui`, re-exported by `shared/ui/theme.ts` for areas): `icon.text` (16px) in text, tables and inputs, `icon.button` (18px) in every button, `icon.empty` (24px) in empty states.
- No emoji as icons.
- Decorative icons (form section titles, org unit type in the org tree, empty states) are always `aria-hidden` and always come with text.
- People (employees, users) are shown with `PersonAvatar`: initials on an accent colour derived from the name, so a person always has the same colour.
- Icon-only buttons must have an `aria-label` and a tooltip. Exception: the show/hide password button inside an input needs only an `aria-label`.

## App shell

```
┌─────────────────────────────────────────────────────────────┐
│ Header 48px: logo + area name · [Notifications] [Approval inbox] [Jobs] [avatar] │
├──────────┬──────────────────────────────────────────────────┤
│ Navi-    │ Breadcrumb                                       │
│ gation   │ Page title                        [actions]       │
│ 240px    │──────────────────────────────────────────────────│
│ (collap- │ Content per page template                         │
│ sed 56px)│                                                  │
└──────────┴──────────────────────────────────────────────────┘
```

- The home page is a grid of tiles, one per area (Admin included), shown when the user has a permission in that product; a tile opens the first menu item the user can see. The home page, notifications, approval inbox and jobs have no navigation bar.
- Inside an area, the navigation bar holds only that area's menu, taken from the manifest's `nav`: ungrouped items first, then each group; a group left empty after permission filtering is hidden. Moving to another area goes through the home page (click the logo).
- The header shows the name of the open area ("Nhân sự", "Quản trị"), and the app name outside any area. **Notifications** (with the unread count, refreshed every minute), **Approval inbox** (with the number of pending items) and **Jobs** are icons in the header, present on every page. They open inside the current area (`/sales/inbox`), keeping its menu and header title, and at the root (`/inbox`) from home; opening an item goes to its record, wherever it lives, and Back returns to the list. Administration holds only their configuration (mail server, approval rules, roles). The notifications page is a `ListPage` holding a framed `InboxList` (one frame, rows ruled apart, scrolling inside itself so its edges stay in view, "older notifications" under it), grouped under day headings that stick to its top (`InboxGroup`: "Hôm nay", "Hôm qua", then the date): one row per notification with the event's icon in the colour of what it says (pending in `warning`, approved and finished jobs in `success`, rejected and failed jobs in `danger`, mentions in `info`), the event type, record type and document number · the person who caused it, then the time in relative form and a dot while unread; an unread row is also bold; clicking marks it read and then opens the record, or the jobs screen for job notifications. When the record can no longer be viewed, the row shows only the event type and record type.
- The navigation bar shares the content's background, separated by a right border. Its items are a quiet list: 32px rows set close (a group's heading sets the groups apart), the label 14px weight 500 and its 16px icon in the secondary text colour (`dimmed`), 8px apart; the selected item has a light blue background and primary text.
- The collapsed state of the navigation bar, and of collapsible groups, is remembered per user per browser.
- A disabled product that is still shown (because it has data) has a fixed banner on every page of its area: "Phân hệ đang tắt: chỉ xem và xuất được dữ liệu." (Product disabled: data can only be viewed and exported.)

## Page templates

Every screen uses one of the following templates. Templates live in `shared/ui/page`. No screen lays out the page level on its own.

| Template | Used for | Structure |
| --- | --- | --- |
| `ListPage` | A list of documents or master data | Title + primary "Tạo mới" (Create) button · view tabs, when the list has more than one way to view it (the org tree: a `TreeList`, or a table) · filter bar · table · pagination |
| `DetailView` (`shared/detail`) | One record with much to read (an employee); a document (`variant`) | Header, in a fixed order: back button, breadcrumb ending with the page, avatar, title with the status lozenge beside it, a subtitle (code, unit, contacts), a warning, at most four `KeyFacts` tiles (a value calling for action in `warning` or `danger`, a figure with somewhere to go opening it from the whole tile; an empty one "+ Bổ sung" for who may fill it, "Chưa cập nhật" otherwise; one the user may not read is left out), actions and a "…" menu (the destructive one red, confirmed) on the right · tabs on the header's rule, the whole width, on the URL: Tổng quan, the record's lists (counts in labels, full-width tables), then Hoạt động when the record has it · Tổng quan: `FieldGroups`, the groups as flat sections parted by rules, beside them a context column of relations, digests, files and recent activity (under them below 1024px), each value label over value with a pencil for who may change it, edited in a popover anchored to it (a sheet below 768px) and saved on its own with the record's version |
| `DocumentPage` | Viewing and editing one document | Built on `DetailPage`: back button, the whole width, a main column beside a context column growing with the page (340px to 560px), as on a record. Header: document number with `DocumentStatus` (and any progress lozenge) beside it, the person it is for (a link to their profile) and key facts under it (whom an open approval waits on first, then figures read from other documents: received and still to receive); the actor's approval buttons ("Từ chối", then "Duyệt" as the primary, `ApprovalDecision`) where the actor decides the current step, then `DocumentActions` ("Rút lại" asks first); the approval's steps open from the status lozenge (`ApprovalStatus`: who sent it, "gửi thay cho …" when it is for someone else, and when; every step with its approvers, who decided and when, the reason; "Thay người duyệt" only for who may reassign) · main column: the document's form, the one that created it, editable as a whole while it is a draft and saved once with its version (a contract: the contract, the salary, the allowances and supports; without access to salaries the terms say so and nothing is edited); otherwise its values as a list, label left, "—" when empty (a note nobody wrote is left out) · context column, unframed: the page's own sections, each a card on the sunken surface (`aside`: a leave's colleagues away, an overtime request's hours of the month), then, flat and parted by rules, (a `short` document of a few values: under them in the main column) attachments if the record type answers `view_files`; titles carry a count; the files in a frame (an icon in each file type's accent colour, the name as the download link, size · uploader · time, remove) with a quiet "+ Thêm file" under it; empty, an 80px dashed frame that is itself the drop zone, to click or drop files on; dropping files anywhere on the section adds them while the frame lights up), then "Hoạt động" (Activity): the `ActivityFeed`, the same as on a record page. Every document keeps the context column, those with wide tables (payroll, timesheet, quotation, journal entry) too: a table wider than the main column scrolls sideways inside itself |
| `ListPage` + `FormModal` | Configuration, small master-data lists (settings, leave types, legal parameters, work calendar) | A list of items; one item is edited in a modal. There is no separate configuration template |
| `InboxPage` | Approval inbox | Two adjacent columns, separated by a vertical line, unframed. Left: list of pending items, one flat row each (document number, type · submitter, submission time in relative form); the selected row has a light blue background. Right: `<RecordPreview>` (quick-view component the area declares in its manifest, [frontend.md](./frontend.md#opening-another-areas-document)) with fields as label left, value right, then `<ApprovalPanel>` with an Approve / Reject bar stuck to the bottom. After a decision it moves on to the next item automatically |
| `FormModal` | Quick creation of a record with at most 6 fields; editing one group of a record page's values (however many fields the group holds) | Modal 440px wide, one column of fields (`wide`, 620px, for long text or a table); a header band (title 20px, close button) and a footer band (quiet Cancel then the primary button, right-aligned) set off from the content by rules across the modal; 24px of padding at the sides, 16px above and below. More than 6 fields uses a page |
| `AuthPage` | Screens outside the app shell (sign-in) | One narrow content frame centred on the screen, no header and no navigation |
| `Page` | Pages that fit none of the templates above (home page, placeholder pages) | Title + primary button · content. The other templates are built on `Page`; the breadcrumb is an array of `Crumb` (`{ label, to }`) |
| `DashboardPage` | An area's overview page | Main column of `Section`s: what waits (`CountList`, each row opening the list it counts), then the records nearest a deadline, by name · beside it from 1024px, under it below, `Panel`s filled as cards |
| `Page` + `TileGrid` | Home page | Grid of `LinkTile` (`shared/ui/Tile`: icon + name, opens a page) |

General rules:

- **Page header** (built by `Page`, shared by every template): breadcrumb to the pages above, title, a one-line description (what the list holds, or the record's key facts), action buttons on the right, then a thin divider. On one record's or document's page (`RecordPage`, `DocumentPage`) the breadcrumb ends with the page itself (its title, weight 500, not a link), the status lozenge sits beside the title (`status`), and a round back button (←, "Quay lại") leads the title: it returns to where the user came from, the list with its filters and page, or to the page above when the page was opened directly; it is a real link, so it also opens in a new tab. A record's page may add an avatar or icon between the back button and the title (`leading`). Below 768px (breakpoint `sm`) the action buttons wrap below the title and take the full width.
- **Viewing and editing a draft document is the same page** (`DocumentPage`); there is no separate "edit" page. A document shows the form that created it, editable as a whole while `allowed_actions` contains `edit` (a draft) and saved once with its version; otherwise its values read as text, label over value, as on a record. Documents with a grid or a table of lines (payroll, timesheet, quotation, order) keep the same columns, the table scrolling sideways when wider than the main column.
- Filters, sort, page and the selected tab live in the URL. Copying the URL reopens exactly that screen; the browser's Back button behaves as expected. Switching a record's or document's tab replaces the history entry rather than adding one, so Back leaves the page instead of walking back through its tabs.
- Each page has exactly one primary button. On a document it is the next lifecycle step (Submit for approval); Delete and Cancel are red entries of its "…" menu. A page header holds at most three buttons; the rest go in a "…" menu (`MoreActions`), always last, after the primary button.
- Form pages stop at 1200px (`--mmerp-content-width`), a new master record's form at 840px (`--mmerp-form-width`) with its section list beside it from 1280px; lists, a record's or document's page (`RecordPage`, `DocumentPage`) and the approval rule editor (its diagram with the side panel beside it from 1280px; narrower, the panel opens in a drawer over the diagram, the one screen with a small-screen layout of its own) take the whole width. A `Page centered` (forms) centres its header with its content, so both share a left edge; elsewhere the header and the tab line keep the page's width.

## Data tables

Use `<DataTable>` from `shared/ui`, not the kit's `Table` directly.

- Rows are 40px tall. A table that is part of a page (a record's tab, a section, a document, a modal) sits in a frame: a 1px `border` edge with 6px corners, like a document's lines. The table that is a list page's whole content fills the page and has no frame of its own. The column header row sits on the table header tone (`#F4F5F6`, a step deeper than the sunken group and total rows), except in a list page's table, whose header takes the colour of the section it sits in (`ListPage` sets `--mmerp-color-table-header` to `--mmerp-surface`): 12px text, weight 600, in `text-secondary` over a rule. In a list page's table that rule is 2px in `border`, and the rows below are divided by 1px in the lighter `border-subtle`. From 1024px a list page is exactly as tall as the window: its header, filter bar and paging bar stay in place and only the content below the filters scrolls; a table that is the whole content scrolls inside itself, under its column headers, which stick. Scrollbars are thin (8px); a table's vertical scrollbar runs between its sticky header and footer, never behind them.
- The first column is the identifier (document number, full name with avatar), weight 500 in the main text colour, underlined on hover. The whole row is clickable; the link is a real `<a>` tag, so middle-click or Ctrl+click opens a new tab.
- Numbers and money are right-aligned and use `tabular-nums`. Text is left-aligned. Dates are left-aligned.
- The status column says a state through its definition: `useStatusColumn(docType)` for documents, `defineState` or `defineActive` for the rest (employees who are active or have left). Every state is the same lozenge as on the record's own page (dark text on a tint of its colour, a 1px edge, 4px radius, sentence case).
- Sorting and pagination run on the server. Default 50 rows per page, with choices of 20, 50 and 100. The paging bar under the table holds the total on the left, the pages in the centre (ghost buttons, the current page filled primary) and the rows-per-page choice on the right, a ghost select (no edge or fill until hovered). With one page there are no page buttons. Exception: small admin lists (users, org tree) load in full at once, without pagination.
- A list's search box is `SearchInput`: it applies on Enter or on leaving the box; `/` moves focus to it.
- No action buttons on each row. A row with a single action (a settings row's edit modal) opens it on click (`onRowClick`); two or more actions go in a "…" menu at the end of the row.
- A list whose records are often checked without being changed may open a read-only side panel on row click (`SidePanel`, 480px, not modal, `?peek=` on the URL) with a link to the full page; the identifier link still opens the page.
- Users keep their own saved views (a named filter and sort) and column choices (show/hide, width) per list, on the server (`useListView`); the identifier column always shows.
- A multi-select column exists only when the screen has bulk actions. When rows are selected, the bulk action bar (`BulkBar`) replaces the filter bar; a bulk action runs as a job and is confirmed with the count.
- **Filter bar:** the search box, then one filter chip per filter (`FilterChip`, `OrgUnitFilter`, `MonthFilter`, `DateFilter`, `YearFilter`, `RemoteFilter`), then saved views and columns at the right end. A chip not set is a quiet grey word with no edge, named after the filter, with the 18px icon of a page-level button; once set it reads "Trạng thái: Đã duyệt" (Status: Approved), tinted, with its own ✕ (with a tooltip). A filter that always holds a value (a legal entity, a year) keeps the plain look and has no ✕; an on/off filter is a button that turns tinted while on. While any filter is set, "Xóa bộ lọc" (Clear filters, as quiet as a chip not set) ends the chips and resets them all. When the bar is full the search box narrows first and the chips wrap to a second line; below 1024px the search box takes a line of its own and the chips wrap under it, with no drawer. Areas set no filter width.
- **Columns declare what they hold** (`kind`), and the table sets their look and width from it: `text` (names of things, types; the main colour; the only kind that wraps), `person` (avatar and name), `code` (document numbers, codes, logins, phones) and `date` (dates and periods, months as 08/2026) in `text-secondary` with tabular figures, `number` (right-aligned, tabular), `status` (a lozenge, or a ring and its word). All but `text` (the default, left out) stay on one line, and so does the identifier. The room a table has beyond its content goes to every column in proportion to its content, so the gaps between columns stay even rather than pooling in the text columns; when the table runs short, only `text` wraps. The identifier keeps weight 500 in the main colour whatever its kind, linked or not. A zero figure is a "0" and an empty cell a "–", both in `text-secondary`.
- A wide table scrolls horizontally inside its own scroll area, never making the whole page scroll horizontally. The identifier column sticks to the left while scrolling horizontally and does not wrap; the rule on its right edge shows only while columns slide under it.
- **Reconciliation tables** (many number columns, e.g. payroll):
  - Columns are grouped by meaning (income, insurance, tax…): two-level headers, each group starting with a vertical line. Result columns (net pay, cost) go last, in bold.
  - The column headers stick to the top of the table's scroll area and the totals row to its bottom: in a list page the page's frame bounds that area; on a document page it is at most 70% of the screen tall (`maxHeight`).
  - Zero is shown as "–" in the secondary colour, so the eye stops on cells that hold numbers.
  - A group's total row says only "Tổng" (Total); the group's name is already on the group's first row.

### Standalone UI kit table variants

`@mmerp/ui` exports a shared `TableAppearance` object for the `appearance` prop of `Table` and `DataTable`. The defaults retain the neutral header, 40px rows and horizontal separators; `DataTable` has an outer frame by default, while `Table` does not.

| Option | Values |
| --- | --- |
| `borders` | `rows` (default), `columns`, `grid`, `none` |
| `withBorder` | Show or hide the outer frame independently of cell borders |
| `borderColor` | A semantic colour name; omitted uses the standard border token |
| `borderStyle`, `borderWidth` | `solid`, `dashed`, `dotted`; 1 or 2 pixels |
| `headerColor` | `neutral` (default), `plain`, or a semantic colour name |
| `striped`, `stripeColor` | Alternate row backgrounds; neutral stripes by default |
| `hoverColor` | A semantic colour name; omitted uses the standard sunken surface |
| `density` | `compact` (32px rows, 28px header), `standard` (40px, 36px), `comfortable` (48px, 40px); `--mmerp-table-row-height-*`, `--mmerp-table-header-height-*` |

Colours use the kit's `ColorName` tokens. Semantic colours retain their meaning; the primary tint remains the selection colour regardless of stripes or hover. Sticky cells use opaque matching backgrounds, and the overlay scrollbars remain above the table. These options style the desktop table; the responsive card list keeps its existing card presentation.

Storybook includes individual variants and `Text and data/Table/Appearance playground`, whose controls combine these options against 24 sample rows. `Blocks/DataTable/Styled overlay` demonstrates stripes, a tinted header and grid borders together with two-axis scrolling and sticky content.

## Forms

Use the fields of `shared/ui/form`, already wired to React Hook Form.

- **Labels always sit above the input** and are always visible. Placeholders never replace labels: a placeholder only shows a format, `dd/mm/yyyy` in every date field (which also carries a calendar icon) or a sample starting "VD:" where the label does not make the format plain ("VD: 0912 345 678"), and never in a read-only field. Required fields have a `*`. Help text sits below the input.
- **A read-only field in a form is a grey fill without an edge**, in the input's place so rows keep their height and the layout does not move between viewing and editing: no `*`, no help text (`FormSection` applies it), and no list or calendar opens from it. Where a record's values are only read, they are label–value pairs (`FieldGroups`, `FieldList`), not read-only inputs; so is a read-only field on a document's page or a new document's page (`DocumentForms`), which shows its value as text.
- Layout: split into sections (`FormSection`) with a title (16px, weight 650, like a section heading), a one-sentence description (12px, quieter than the field labels) and an optional icon; sections are separated by thin dividers, unframed. From 1280px, the title and description sit in the left column and the fields in the right column (on a document's page and a new document's page, the title stays over the fields), on six columns: a field takes half a row, a short one (`short`: a date, a choice, a phone number) a third, long text the whole row. What identifies the record comes first, its required fields together; what is rarely known at creation (sensitive details) can stay folded behind an "Add …" button there.
- **A list's filter bar** is the only exception to the label rule: the search box's name is its placeholder, attached with `aria-label`, with an icon, and each filter is a chip that carries its own name ("Trạng thái", then "Trạng thái: Đã duyệt"). The search box looks like the `default` buttons beside it: the light `border` edge, 500 weight, the same hover tint; `ListPage` applies it. Every data-entry form still has visible labels above.
- **Validation:** validate on leaving a field and on submit. The error appears right under the field, linked to the input with `aria-describedby`, and does not repeat the field name because the label is right above ("Chưa nhập" (Not entered), not "Nhập Mã nhân viên" (Enter Employee code)). On failed submit there is no summary box at the top of the form: focus and scroll to the first invalid field; next to the submit button a `role="alert"` line "Còn N trường cần sửa · Đến trường tiếp theo" (N fields to fix · Go to next field) cycles through the invalid fields and disappears when no errors remain; the title of each `FormSection` with errors carries that section's error count. `Form`, `FormActions` and `FormSection` do this already.
- **Server errors** that name a field are attached to that field; document-level errors (e.g. `period_locked`) show as a banner at the top of the page.
- Leaving the page with unsaved changes asks for confirmation.
- **A form footer on a page sticks to the bottom of the screen** (`FormActions` without `onCancel`): a long form always shows the Save button. Everything in it is right-aligned to the form under a neutral divider; while the form runs on under it, the divider and the footer's background run the page's whole width (no shadow), and at the form's end the divider is the form's width again. Editing a record, there is no footer with no edits (except right after a failed submit, to keep the error line); once there are changes it shows "● Có thay đổi chưa lưu" (Unsaved changes), then "Bỏ thay đổi" (Discard changes, a default button that asks before discarding), then Save. Creating a record (`cancelTo`, the list to go back to), the footer shows from the start: "Hủy" (Cancel) and the create button, so the page does not jump at the first keystroke. A form footer in a modal is not sticky and has no state indicator: quiet "Hủy" (Cancel) then the submit button, in the modal's footer band under a rule (`ModalFooter`); after a failed submit the error line takes the place of the unsaved-changes note. `FormActions` tells the two places apart by `onCancel`, so a form in a modal always passes `onCancel` and a form on a page never does.
- A control next to an input (checkbox, remove-row button) goes in an `InputRow` so it lines up with the input rather than its label.
- **Document lines** (quotation, order) are edited in `LinesTable`: one row per line, Tab or Enter to the next cell, a grey remove button per line, amounts in the last columns, `*` on required headers unless every column is required, totals under it as computed by the server at the last save (never recomputed in the screen). The section holding them is `FormSection wide`, in the document page's main column beside its context column.
- Specialised fields:

| Data | Component | Notes |
| --- | --- | --- |
| Date | `DateField` | Formatted per language (below); weeks start on Monday |
| A master-data record's code | `CodeField` | Typed, or left empty to be issued at creation; read-only once the record exists |
| Whole number | `IntegerField` | No digit grouping (port, year, levels) |
| Money | `MoneyField` | Integer, with thousands separators, no decimals for VND |
| Fractional quantity | `DecimalField` | Number of decimals declared by the field (e.g. workdays: 1) |
| Pick one from a list | `SelectField` | Has a search box when there are more than 7 options. With nothing to pick, the list says so (`nothingFound`), never an empty box. Lists only valid options: what cannot be chosen is not shown. The selected option only gets a background, no check mark. The dropdown opens below the field's error message, never covering it |
| Pick one of two to five fixed choices that need explaining | `RadioField` | Every choice in sight with what it leads to under it. Nothing is chosen for the user where money, tax or access follows from it |
| Pick several from a list | `MultiSelectField` | Wired to a `string[]`; same look as `SelectField` (search past 7 options, no check mark); `max` caps the selection |
| Org unit | `OrgUnitField` | Tree; shows only the units within the user's permission scope |
| Legal entity | `LegalEntityField` | Only the legal entities within the user's permission scope; the only one is picked already |
| A business record (employee, customer, item) | The area's picker on `RemoteSelectField` | Searched on the server, a page of 20; label `code · name`; keeps its value's label when a search does not return it |
| Sensitive field | `SensitiveField` | Masked by default (`••••••`), with a "Hiện" (Show) link that underlines on hover (every reveal is audited on the backend). Once revealed and not edited, an eye-off button inside the input ("Ẩn", Hide) masks it again. Without permission it reads "Không có quyền xem" (No permission to view) |
| Sensitive value, read only (a record's card) | `SensitiveValue` | The same in a `FieldList`: masked with a "Hiện" link; once shown, the value as text with an "Ẩn" link beside it; showing it again is another audited read |

A field that picks a business object (e.g. picking an employee) belongs to the area that owns that object, not to `shared` (see below).

## Where components live

| Kind | Lives in | Examples |
| --- | --- | --- |
| Carries no business concept | `shared/ui` | Page templates, `DataTable`, basic input fields (`DateField`, `MoneyField`, `SelectField`…), loading, empty and error states `SensitiveValue` (a masked value shown on request, as text) |
| Shared document features | `shared/document` | `DocumentScreen` (a document's page), `DocumentPreview`, `CreatePage`, `DocumentStatus`, `DocumentActions`, `ApprovalPanel`, `ActivityFeed` (every record's and document's comments and history in one timeline), `AttachmentPanel` |
| Carries a product's concept | That product's area | Employee picker, contract detail section, payroll breakdown table, leave request preview |

What `shared/ui` already has (see also Storybook), to use before building your own:

- Actions and feedback: `useConfirm` (confirmation dialog), `useAction` (a region's action: confirm, error kept for the region, success toast), `notifySuccess`/`notifyError`/`notifyUndo` (`notify.tsx`).
- States (`states.tsx`): `EmptyState`, `ErrorState`, `ErrorPage`, `PageSkeleton`, `ContentSkeleton`, `ForbiddenPage`, `NotFoundPage`, `ReadOnlyBanner`; `QueryView` picks among them for a region fed by one query; `Notice` is a banner whose tone sets colour and icon.
- Menus: `MoreActions` holds `MenuAction`s (icon at text size, `danger` for an action that loses something).
- Display: `DataTable`, `StatusLozenge`, `CellGrid` (grid of inputs along two axes, like a timesheet), `DayGrid`/`PeriodNav` (calendar by day with a Month / Week switch), `TileGrid`/`LinkTile`, `CountList`/`CountRow`, `StepList`/`Step` (a computation, step by step), `OrgUnitName`, `PersonName`/`PersonAvatar`.
- Forms (`shared/ui/form`): `Form`, `FormSection`, `InputRow`, `FormActions`; fields `TextField`, `CodeField`, `PasswordField`, `CheckboxField`, `RadioField`, `DateField`, `MonthField`, `FileField`, `SelectField`, `MultiSelectField`, `DecimalField`, `MoneyField`, `IntegerField`, `SensitiveField`, `SensitiveValue`, `OrgUnitField`, `LegalEntityField`, `RemoteSelectField`; filters `SearchInput`, `FilterChip`, `OrgUnitFilter`, `LegalEntityFilter`, `MonthFilter`, `DateFilter`, `YearFilter`, `RemoteFilter`.
- From the kit (`@mmerp/ui`, on the areas' allowlist): the look-only blocks `Panel`, `FieldList` (read-only label–value pairs, label on the left), `KeyFacts`, `RecordColumns`, `ActionBar`.
- Outside `shared/ui`: `useListParams` (`shared/url`: filters, sort, page in the URL, and the `filterBar` a filter bar binds its chips to), `ExportButton`/`ImportDialog` (`shared/jobs`), `OrgTree` (`shared/org`).

- Area components are **assembled from `shared/ui` primitives** and follow exactly the rules of this document: no custom colours, no inline `style`, no page-level layout of their own.
- When an area needs a generic display pattern that `shared/ui` lacks (e.g. a new kind of input, a new state), add it to `shared/ui`, with a story, rather than building it inside the area.
- Never move a business component down into `shared`, even when a second area needs it. In that case build a generic picker in `shared/ui` on top of `core`'s search API by record type.

## Actions and feedback

- **Button hierarchy:** each view has one primary button (filled, `primary` colour). Other buttons are secondary (outlined), except the way out of a form or dialog beside its primary button ("Hủy", "Quay lại"), which is quiet (grey text, `variant="subtle" tone="neutral"`) so the primary stands alone. Red (`danger`) buttons are only for destructive or data-losing actions: delete, cancel a document, revoke a role, leave a page with unsaved changes.
- **One button size everywhere:** `sm` (30px, the default, so no `size` prop) with an 18px icon, in the page header, tabs, sections, the side column, footers and among content alike. A button never sets a smaller size; what matters less is quieter in style (`default`, `light`, `subtle`), never smaller. Within a strip all controls have the same height, so a button beside an input is exactly as tall as the input. Among a form section's fields and in a modal's body every control is 40px (a lines table and the modal footer keep 30px); the theme sets this, a screen sets nothing.
- **Button placement:** action buttons are always right-aligned: in the page header (the page template's `actions`), at the top of a `RecordPage` tab (`TabContent`'s `actions`) and in a form or modal footer (`FormActions`). Areas do not align buttons themselves.
- **Button names are specific verbs:** "Lưu" (Save), "Gửi duyệt" (Submit for approval), "Rút lại" (Withdraw), "Duyệt" (Approve), "Từ chối" (Reject), "Hủy chứng từ" (Cancel document). Never "OK" or "Đồng ý" (Agree).
- **Ask for confirmation** before deleting a draft, cancelling a posted document, rejecting an approval, and any step the server cannot take back (revoking a role, recomputing results). Rejecting requires a reason. The confirm button repeats the exact verb ("Hủy chứng từ"), not "Có" (Yes). Edits inside an unsaved form (removing a line) do not ask: Discard covers them.
- **Undo instead of confirmation** for reversible actions that write no ledger, approval or notification (mark read, retire or reactivate a catalogue record, reactivate a customer or supplier): they apply at once, optimistically, and a toast offers Undo for 5 seconds (`notifyUndo`). Undo is a new write, checked for permission and version and audited like any other. Lifecycle actions never offer undo.
- **How a change of state is handled**, by what it touches:

  | The change | Handling |
  | --- | --- |
  | A plain edit of a value | Saved at once (its popover) |
  | Reversible and low-impact (reactivate a customer, unlock a user, retire a catalogue item) | Applied at once, toast with Undo |
  | Holds back other documents or people (stop trading with a customer or supplier, lock a user out) | Confirm, naming the consequence and how many documents (`useStatusChange`) |
  | Post, lock a period, cancel a document | Confirm, the button repeating the verb |
- **In progress:** a submitting button cannot be pressed again, and shows a loading state only if the action takes longer than 300ms, to avoid flicker (`FormActions` does this). The first load uses skeletons: `PageSkeleton` replaces the whole page, with the same margins as `Page`; `ContentSkeleton` replaces a region inside a page (page body, tab, panel), with no margins of its own so it lines up with the header. Skeletons shaped like each layout are added when needed.
- **Success:** a short notification in the bottom-right corner, closing itself after 3 seconds, after every save, create and lifecycle action (not after an inline edit, whose value shows the result).
- **Errors:** place the error near what caused it (the field, or a banner at the top of the page). Corner notifications are only for job errors. A `version` conflict error always shows a "Dữ liệu đã thay đổi" (Data has changed) dialog with a "Tải lại" (Reload) button.
- **Error messages** say what happened and what the user needs to do: "Kỳ tháng 3 đã khóa sổ. Liên hệ kế toán nếu cần sửa chứng từ này." (The March period is locked. Contact accounting if this document needs changing.) Never show technical error codes, except in a collapsed details section to send to support.

## States of a data region

Every table, page and panel handles all of the following states. The `shared/ui` components already have each state.

| State | Display |
| --- | --- |
| Loading | Skeleton shaped like the layout, `aria-busy` |
| Empty | Dashed-border frame, icon, one explanatory sentence, plus a create button if the user may create and the page does not already have that button. Empty because of filters shows "Không có kết quả" (No results) and a clear-filters button |
| Error | In place of the region: icon, message by error code and a "Thử lại" (Retry) button, framed like the empty state. A whole page that fails keeps the page frame, with a title and a link back to its list. A failed action is a banner above the content instead |
| Forbidden | 403 page with an explanation; never hide silently |
| Not found | 404 page. A record that does not exist (or is out of scope) links back to the list holding it; an unknown path goes back to the home page |
| Read-only | Disabled product: banner (see App shell); write buttons disappear on their own through `allowed_actions` |

## Text and formatting

- **Every string goes through i18n.** No hard-coded text in components. Translation keys have the form `<area>.<screen>.<element>` ([techstack.md](./techstack.md#i18n)).
- **Terminology** comes exactly from [CONTEXT.md](../CONTEXT.md). The same concept uses the same word on every screen.
- **Voice:** short, neutral, no personal pronouns. Instructions use the imperative: "Chọn kỳ lương" (Choose the pay period), not "Bạn hãy chọn kỳ lương" (Please choose the pay period).
- **Capitalisation:** capitalise only the first word of a sentence and proper names, including on buttons and titles ("Gửi duyệt", not "Gửi Duyệt").

| Data | `vi` | `en` |
| --- | --- | --- |
| Number | `1.234.567,5` | `1,234,567.5` |
| VND money in a table | `1.234.567` (unit stated in the column header) | `1,234,567` |
| Standalone VND money | `1.234.567 đ` | `₫1,234,567` |
| Date | `31/03/2026` | `31/03/2026` (en-GB) |
| Date and time | `31/03/2026 14:05` | `31/03/2026 14:05` |
| Date range | `01/03/2026 – 31/03/2026` | same as `vi` |

The currency is set in one file, `shared/i18n/currency.ts`: which one amounts are in (`homeCurrency`) and the symbol a language uses where `Intl`'s is not the usual one (`đ` in `vi`). Where the symbol goes and how many decimals there are come from `Intl`. A text never writes a symbol or a currency's name itself: it says `{{currency}}` ("Tổng ({{currency}})") or `{{currency_name}}`, which every text has without being given it.

Dates and times are shown in the tenant's time zone, not the browser's ([techstack.md](./techstack.md#time)). All formatting goes through `shared/i18n` functions; areas never call `Intl` or `toLocaleString` directly.

## Keyboard and accessibility

- Every action can be done with the keyboard. Keep the kit's focus ring, never remove it. The kit itself quiets it on a read-only field: none when clicked, a thin grey one when reached by keyboard.
- Tab order follows reading order. Opening a modal moves focus into it; closing it returns focus to where it was.
- Shortcuts, and only these: `/` to go to a list's search box; `Ctrl+S` to save a form; `Esc` to close a modal or menu.
- Minimum touch target 30×30px on desktop, 44×44px on self-service screens on small devices.
- Respect `prefers-reduced-motion`.

## Motion

Only the kit's own motion (opening modals, menus, notifications), `--mmerp-motion-duration` (150ms). No page transitions, no scroll effects.

## Enforcement

The rules above are enforced by tools wherever tools can do it:

| Rule | Enforced by |
| --- | --- |
| Areas take from `@mmerp/ui` only plain layout and text primitives (`Anchor`, `Button`, `Divider`, `Group`, `InlineMessage`, `List`, `Loader`, `Skeleton`, `Stack`, `Text`, `Tooltip`) and the look-only blocks (`Panel`, `FieldList`, `KeyFacts`, `RecordColumns`, `ActionBar`); everything else comes from `shared/ui`. Only `@mmerp/ui` imports `@base-ui/react` | ESLint `no-restricted-imports` (`allowImportNames` option), with a message pointing to `shared/ui` |
| No inline `style` and no CSS files in areas | ESLint `no-restricted-syntax` blocks the `style` attribute in JSX (outside `shared/ui`); dependency-cruiser blocks `*.css` imports from areas. CSS modules exist only in `shared` (`shared/ui`, `shared/document`, `shared/jobs`) and `app`, never in areas |
| No colour codes in the app | `make lint` scans for hex codes (3, 6 and 8 digits), `rgb(` and `hsl(` in every file of `web/src`, `.css` files included; colours live only in the `@mmerp/ui` tokens |
| No hard-coded text in JSX | ESLint `i18next/no-literal-string` |
| Translation keys have both `vi` and `en` | Check in `make lint` ([techstack.md](./techstack.md#i18n)) |
| A page takes its layout from a template | ESLint `mmerp/page-template`: every `src/<area>/pages/*.tsx` imports `@/shared/ui/page` or `@/shared/document` (the import only, not that the template wraps the page) |
| Button hierarchy, button names, voice | Cannot be enforced by tools: check against the list below during review |

## Checklist before finishing a screen

- [ ] Uses a page template from `shared/ui/page`; no page-level layout of its own.
- [ ] No custom colours, font sizes or spacing; no inline `style`.
- [ ] Document status shown with `<DocumentState>`; action buttons come from `allowed_actions` through `<DocumentActions>`.
- [ ] A record's or document's comments and history are its `ActivityFeed`, a card of its own, never a tab (a `RecordPage`'s "Hoạt động" tab excepted); a record's values are `FieldGroups` (flat sections) in a `DetailView`, each value edited in its popover, a document's its form in a `DocumentScreen`, saved as a whole; an empty value the user may fill in shows "+ Bổ sung".
- [ ] All states present: loading, empty, error, forbidden, read-only.
- [ ] Filters, sort, page and tab live in the URL.
- [ ] Each view has exactly one primary button; button names are specific verbs; destructive actions ask for confirmation.
- [ ] Buttons keep the default size (`sm`, 30px; 40px among form fields and in a modal's body; footers stay 30px) everywhere, with 18px icons; no `size` on a button.
- [ ] Errors appear near their cause; `version` conflict errors use the reload dialog.
- [ ] A form on a page uses `FormActions` without `onCancel`; a form in a modal always has `onCancel`. Controls next to an input (checkbox, remove-row button) sit in an `InputRow`.
- [ ] Every string goes through i18n, with both `vi` and `en`, terminology matching `CONTEXT.md`.
- [ ] Numbers and money are right-aligned, use `tabular-nums`, formatted through `shared/i18n`.
- [ ] A selected item only gets a background, no accent bar on the left edge.
- [ ] Fully usable with the keyboard; icon-only buttons have an `aria-label`.
- [ ] The screen displays correctly at 1280px and 1024px; self-service screens display correctly at 375px.
- [ ] New components are placed per the "Where components live" table; new components in `shared/ui` have a story.
- [ ] Below 1024px, the screen uses the layout the page template switches to on its own; no separate small-screen layout.
