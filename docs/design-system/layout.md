# Layout

Where things sit on a screen. Every screen is one page template from `@/shared/ui/page`; the template owns the frame (padding, header, small-screen layout), the screen fills its slots. Code recipes per screen are in `patterns.md`.

## App shell

```
┌──────────────────────────────────────────────────────────────────────────┐
│ ▣ Area name                                    🔔 3  ⬚ 2  ⧗   (QV) Name ▾  │ header 48px
├────────────┬─────────────────────────────────────────────────────────────┤
│ Overview   │                                                             │
│ GROUP      │   page template                                             │
│   Item ◼   │                                                             │
│   Item     │                                                             │
│ ⇤          │                                                             │
└────────────┴─────────────────────────────────────────────────────────────┘
  navigation 240px (56px collapsed)
```

- **Header** (`app/AppLayout.tsx`): the logo goes home, where areas are switched; then the open area's name; on the right notifications (unread count), approval inbox (pending count), jobs, and the account menu. The icon of the page you are on is `variant="light"`.
- **Navigation**: only the open area's menu, from the manifest's `nav` (`label`, `path`, `icon`, `group`, `permission`). Ungrouped items first, then groups; a group emptied by permissions disappears. Items are 32px rows set with no gap, radius 6, the label 14px weight 500 and its 16px icon (8px apart) in `dimmed` until active; a group's heading has room above it; the current item is tinted with primary text (`AppLayout.module.css`). Collapsed and folded states are remembered per user. A screen adds a `nav` entry; it never draws navigation.
- **Home** (`/`) and the queues (inbox, notifications, jobs) have no navigation.
- Below 1024px the navigation is a drawer behind the menu button.

## Page header

Built by `Page` for every template:

```
Area › Parent                                                    breadcrumb (14px, dimmed)
Title                                       [Secondary] [⋯] [Primary]  h1 24px, one line
One-line description: what the list holds, or the record's key facts
───────────────────────────────────────────────────────────────────────  1px rule
```

- Exactly one primary button per page, the last button. Up to three buttons in total; the rest go into `MoreActions place="page"`, at the far right (`actions.md`).
- `RecordPage` and `DocumentPage` may add an avatar or icon (`leading`) left of the title; the title of a `ListPage` stands alone, its icon is in the menu; the status lozenge sits beside the title (`status`), the key facts under it as the description, joined by "·". A `RecordPage` and a `ListPage` with view `tabs` (the org tree: tree, table) set their tabs on the header's rule (`Page` `tabs`: the rule is the tab line, never a second one).
- On one record's or document's page the breadcrumb ends with the page's own title (weight 500, not a link). A `DocumentPage` (built on `DetailPage`, which passes `withBack` to `Page`) also has a round back button (←) leading the title: back in history to the list as the user left it, or to the last crumb when opened directly. A `RecordPage` has one too. Areas pass only the crumbs above.
- Below 768px the actions wrap under the title at full width.

## Sections and the text line

A page is a stack of sections: the header (with its key facts and tabs; on a list page, its filters), then a list's table with its paging, a record's parts, a form's sections, the inbox. They are flat and parted by rules; a theme may fill them, turning each into a card (`tokens.md`, "Filling cards and sections").

Rules and a section's edges sit at the page's side margin. What a section holds sits 16px in from there (`--mmerp-section-padding`), filled or not: the breadcrumb and title, the key facts, the first tab's text, a table's first column, field labels, a form's buttons. A screen adds no side padding of its own. Below 1024px a list's cards are as wide as the header.

## Widths

| Region | Width |
| --- | --- |
| Lists, a record's or document's page (`RecordPage`, `DocumentPage`, header included), reports, the approval rule editor (diagram and side panel; below 1280px the panel is a drawer, its own small-screen layout) | Full width of the content area |
| Form pages (`FormSection`, `Page centered`) | At most 1200px (`--mmerp-content-width`), the header centred with the content so both share a left edge |
| A new master record's form (`NewRecordView`, `FormColumns`) | At most 840px (`--mmerp-form-width`) inside a `Page centered`; from 1280px its section list beside it, 200px (`--mmerp-form-nav-width`) |
| A record's or document's context column, the side column of a `ColumnsPage` or a `DashboardPage` | From 1024px it grows with the page: 30% of it, at least 340px (`--mmerp-context-width`) and at most 560px (`--mmerp-context-width-max`); the main column takes the rest; one column below 1024px |
| Inbox list | 360px (`--mmerp-side-width`) |
| Side panel (`SidePanel`), side-column content shown as a tab | 480px (`--mmerp-aside-width`, `readingWidth`) |
| Modal (`FormModal`) | 440px (`md`), 620px with `wide` (`lg`), fullscreen below 1024px |

Screens set none of these; the templates and components do.

## Screen types

Pick the type first; the template follows.

| The screen shows | Type | Template |
| --- | --- | --- |
| Many documents or master-data records | List | `ListPage` |
| One document (number, status, lifecycle) | Document detail | `DocumentScreen` (a `DetailView` document) |
| One master-data record | Record detail | `DetailView` |
| A new master-data record (an employee, a customer, a supplier, a user) | Record create | `NewRecordView` |
| A form that creates a document | Create page | `CreatePage` + `Form` |
| A short create/edit form (≤ 6 fields) | Create/edit modal | `FormModal` on its list |
| Small configuration lists | Settings | `ListPage` + `FormModal` |
| A long configuration list and a short one read with it (holidays, weekly days off) | Settings | `ColumnsPage` + `Section` + `FormModal` |
| What waits in an area, gathered from its lists | Dashboard | `DashboardPage` |
| Entry points only (the home page) | Dashboard | `Page` + `TileGrid` |
| Figures read across many rows, no editing | Report | `ListPage` (filters, no paging) + reconciliation `DataTable` |
| A queue to work through | Inbox | `InboxPage` |

### List

```
Title                                                            [Create]
Description
────────────────────────────────────────────────────────────────────────
[🔍 Search      ] [Status ▾] [Org unit ▾] [Month ▾]        [Views ▾] [Columns]
┌──┬──────────────┬───────────┬──────────┬───────────┬──────────┬───┐
│☐ │ Identifier ↕ │ Text      │ Date ↕   │  Amount ↕ │ Status   │ ⋯ │
├──┼──────────────┼───────────┼──────────┼───────────┼──────────┼───┤
│☐ │ DH-0001      │ Customer  │ 01/10    │    12.500 │ [Posted] │ ⋯ │
└──┴──────────────┴───────────┴──────────┴───────────┴──────────┴───┘
1.234 records                                  [50 / page ▾] ‹ 1 2 3 … ›
```

From 1024px the page is as tall as the window: the header, the filter bar and the paging bar stay put and only the content scrolls; a table that is the whole content scrolls inside itself under its sticky column headers (`ListPage` and `DataTable` do it). Below 1024px the page scrolls as a whole.

A `ColumnsPage` always scrolls as a whole. Its header holds only the filters of the whole page; a filter or an add button of one part sits on that part's title line. The short part is the side column from 1024px and comes first below.

With rows selected, the filter bar row becomes `BulkBar`: `☑ 12 selected  [Action] [Action]  ✕ Clear selection`. Clicking a row outside its link may open the side panel on the right (480px, the list stays usable). Details in `tables.md`.

### Record detail

Every record without a lifecycle (an employee, a customer, a user) is a `DetailView` (`@/shared/detail`), its overview a `FieldGroups`. ESLint refuses a page that assembles `RecordPage` or `RecordColumns` by hand.

A record divides its page by what each part is for:

| Region | Holds |
| --- | --- |
| Header | Who the record is: title, status, a subtitle of code and identifiers only, call and email buttons after it (`contact`) |
| `KeyFacts` | 0–4 figures that lead to action or a decision, derived from the record or read from other records (tenure, leave left, stock available, still to receive), never one of its own editable values nor a count its tab label already shows; a value calling for action takes a tone (leave below zero `warning`, nothing available `danger`), and a figure opens where it comes from (its tab, a filtered list) |
| Main column | Its own values, as flat sections parted by rules |
| Context column | What it relates to (`aside`: the manager, the contract in force, the partner, the partner's other roles), digests of related records (`RecentRecords`, its latest three orders), each a card on the sunken surface; then, flat and parted by rules, its files and its activity |
| Tabs | Related datasets, each a whole paged table (contracts, leave, quotations, orders) |
| Actions | At most three buttons; status changes and destructive ones in `more` |

Its files are read, added (click or drop) and removed in the context column, never in a tab: the latest five, "Xem tất cả" listing them all in place. They are left out for who may not see them, and when there are none for who may not add any. An old `?tab=attachments` link opens the overview at them.

Its tabs come from what it has, not from a setting:

- **With tabs of its own** (an employee, a customer, a supplier, a user, an item kept in stock, for who may view stock): the tab bar reads Overview, its tabs, then Activity. The context column shows the latest five activity lines, "Xem tất cả" opening the tab.
- **Without** (a partner, a service item): no tab bar. The context column shows the activity, "Xem tất cả" opening the whole feed with its filter in place. An old `?tab=` link scrolls to its part; `?tab=activity` (or `history`, `discussion`) opens the whole feed.

```
Employees › Nguyễn Văn An
(NA) Nguyễn Văn An [Active]                                              [⋯]
     NV0001 · Kế toán   ☏ ✉
┌───────────┐ ┌─────────────────┐
│ Tenure    │ │ Leave left 2026 │
│ 4 years   │ │ 12 days       › │
└───────────┘ └─────────────────┘
Overview | Contracts (2) | Leave | Dependants | Activity
Work                                                     Relations          ✎
Name ✎            Code              Department ✎         (TB) Trần Thị B
Hire date ✎       Termination date                            NV0002
──────────────────────────────────────────────────────   (☺) an.nguyen
                                                         (▤) Open-ended
                                                             đến …
Personal and contact                                     ──────────────────
Date of birth ✎   Gender ✎          Phone ✎              Attachments (1)
Email ✎                                                  (PDF) hop-dong.pdf
Address ✎ ……………………………………………………………………………………………       + Thêm file
──────────────────────────────────────────────────────   ──────────────────
Papers and bank                              Show all    Hoạt động gần đây
Each view is recorded in the activity.                    Xem tất cả
National ID •••• 6789 Show ✎                             13:21 root edited …
```

```
Customers › Công ty ABC
(CA) Công ty ABC [Đang giao dịch]                                        [⋯]
     KH00001 · Kinh doanh HCM   ☏ ✉                  ⋯ Ngừng giao dịch
Overview | Quotations (5) | Sales orders (12) | Activity
General                                                  Relations
Name ✎            Code              Tax code ✎           Partner
──────────────────────────────────────────────────────   (▣) DT00012
Contact                                                      Shares its name…
Contact ✎         Phone ✎           Email ✎              ──────────────────
Address ✎ ……………………………………………………………………………………………       The partner's other roles
──────────────────────────────────────────────────────   (▤) NCC00003 [Active]
Sales                                                        Supplier · Mua HCM
Org unit ✎        Payment terms ✎ ……………………………………       ──────────────────
                                                         Recent sales orders
                                                         DH-2026-00012 [Posted]
                                                         15/12/2026  12.000.000 ₫
                                                         ──────────────────
                                                         Attachments (2) …
                                                         Hoạt động gần đây …
```

An item kept in stock shows, to who may view stock, on hand, held for orders and available across the company as key facts, its first three warehouses in the aside, and a Stock tab by warehouse, lot and serial, each row opening its stock card; a service, or a reader without stock, has none of them.

A partner has no tabs: its identity and contact in the main column; beside them its roles (the customers and suppliers made over it that the user may see), its files and its activity.

- Header, in this order: back button and breadcrumb ending with the page, title with the status beside it, a subtitle (code, unit; the phone and email as icon buttons after it), a warning if there is one, at most four key facts (`KeyFacts`, a tile each of label over value, two to a row below 768px), actions on the right and the rarer and destructive ones in `more` (red, confirmed).
- Tabs on the header's rule, the whole width, the open tab on `?tab=` (replaced; the first tab is the bare URL); counts in labels once known. Tables in tabs are full `DataTable`s, not cards. "Hoạt động" (the `ActivityFeed` with its filter) comes last, only when the page declares it.
- Overview: the main column's groups as flat sections parted by rules (title, optional description, actions on the title's line), in the order declared; the context column beside them from 1024px, under them below. Values sit in a grid measured on the section's own width: one column below 520px, two from 520px, three from 900px; a field may span two columns or the row (`span`, an address the row).
- A customer's or supplier's status changes from `more` ("Ngừng giao dịch" confirms, naming how many documents it holds back; "Kích hoạt lại" applies at once with Undo), never as a field; a new one trades from the start.
- Editing: each value the user may change has a pencil; only the pencil opens a popover anchored under it (the value itself stays plain text, unframed and untinted) (a sheet at the bottom below 768px) with that value's input, Hủy and Lưu. Enter saves, Esc cancels and returns focus to the pencil, a click outside closes it and keeps the draft ("Có thay đổi chưa lưu" by the label, and leaving the page asks), one popover open at a time. The error shows under the input, "Đã lưu" by the label after the save. Nothing on the page moves. A value the user may not change is plain text; one they may not see is left out. Two values that depend on each other in meaning (a department and its manager) are two fields, each saved on its own.
- Each save sends that one value with the record's version (`PATCH`); if the record changed since (another field, tab or user), the popover says so and offers "Xem bản mới" (the new values load, the draft stays to be saved on them) or "Bỏ thay đổi của tôi". Two saves of different fields never write over each other.
- Below 1024px the actions stay in the header (wrapping under the title below 768px); `KeyFacts` go two to a row below 768px; the tab line scrolls sideways.
- People link to their profile (`EmployeeLink` in HRM); a phone is a `tel:` link, an email a `mailto:` link.

### Document detail

```
Leave › NP-0012
← NP-0012 [Pending approval]                [Từ chối] [Duyệt]  [Rút lại] [⋯]
  Nguyễn Văn An · Phòng Kế toán
  Đang chờ        Quỹ phép còn
  Trần Văn B      Còn 12 ngày · Sau khi duyệt còn 10 ngày
 main column (the rest)                       context column 340–560px
 Request                                      Colleagues away
 Label     value                              name, dates, status
 Label     value
 ───────────────────────────────────────
 Attachments (2)
 ───────────────────────────────────────
 Activity (comment, timeline)
```

- `DocumentPage` builds on `DetailPage`. Header: number with `DocumentState` beside it (`status`), which after a first submission opens the approval's steps on hover or click (`ApprovalStatus`; pressed inside, the popover stays until a press outside or Esc), with "Từ chối" beside a draft sent back and "Chờ duyệt" beside a document in effect that waits for approval of another action, the person it is for (a link to their profile) and key facts under it: first, while an approval is open, whom it waits on ("Đang chờ", two names then "và n người khác", "Quá hạn" when a step is overdue), then the page's own (an order's or invoice's "Đã thu" and "Còn phải thu" once it is invoiced or posted, an order's opening its invoices; a leave's balance, `warning` below zero, opening the employee's leave tab); the actor's "Từ chối" and "Duyệt" (`ApprovalDecision`) when they decide the current step, then `DocumentActions` ("Rút lại" asks first).
- Main column: the form that created the document (a leave, a quotation, a payroll), its sections unframed and parted by rules with the title over the fields; editable as a whole while `allowed_actions` has `edit` (a draft) and saved once with its version, otherwise (`locked`) its values as one list, label left at one width so the sections line up, without the sections' icons and hints; "—" when empty, except long text nobody wrote (a note), which is left out unless having none says something (`showEmpty`: a termination's handover). A leave shows a `Section` with a `FieldList` instead of its form: values that make one fact share a row (the dates, day count and half days are one period), the rows its inbox preview shows. Choose by how values are read, not by how many there are: a list for different facts read in turn, a grid for values compared with each other, a table for repeated lines. The subtitle says who or where (the employee, the customer, the order, the warehouse) and does not repeat what the first section shows (dates, method, reason). Values the server works out (a leave's days, a termination's allowance) read as text in it. A table of lines or a grid (a quotation's lines, a timesheet) wider than the column scrolls sideways inside itself; the page gives up the context column only as a sheet (below).
- Context column, the same as a record's (340px to 560px, growing with the page), unframed: the page's own sections, each a card on the sunken surface (`aside`: a leave's colleagues away, who else in the department is over its days; a failure to load says so, never "no one"; left out for who may not see the department; an overtime request's hours of the month and year against the tax-free limits), then, flat and parted by rules, the attachments and the activity. A document of a few values (`short`: a leave, drawn above, or an overtime request) keeps only its own sections there: its attachments and activity follow the values in the main column, which they would leave empty; without a section of its own to show, they stay in the context column. The approval's steps are not here but behind the status lozenge. The inbox shows them in place, with its own sticky Approve / Reject bar.
- **Sheet** (`tabs` on `DocumentScreen`, `SheetPage`): a document whose content is one table of a whole period, a row per person, read across many columns (a payroll). It has no context column: its parts are tabs on the header's rule, the table first, then what feeds it (a payroll's adjustments), the page's sections and the activity, whose tab counts the comments. What must be read whichever tab is open (the sources changed) is the `notice` above the tabs; the key facts are the table's totals, without "Đang chờ". A document with a few columns, or lines typed in a form, is not a sheet.
- Below 1024px: one column, the context column's parts under the values, actions in a bar fixed to the bottom.
- **Activity is one standard everywhere:** documents and records show the same `ActivityFeed`, a card of its own: the comment box (one line until focused), a filter (all, comments, changes, reads), then one timeline newest first under day headings (each opens and closes its day; the day's lines indented under it), each line the time of day in a column, a 20px bullet (the person's avatar for plain doings and comments; a coloured icon for a status reached, a decision, a creation or a sensitive read) and one sentence: who in weight 600, the doing in `dimmed`, what to in weight 600. One changed field reads in the sentence (old struck out → new); a comment's text, or more fields, go in a sunken well under it. There is no separate discussion or history panel; old `?tab=discussion|history` links open the activity.

### Create page

```
List › New
Create quotation
───────────────────────────────────────────────────────────────────────
Section title
field                              field
───────────────────────────────────────────────────────────────────────
Lines (wide section: title on top, table full width)
▔ sticky footer from the start:                  [Cancel] [Create draft] ▔
```

A short request of a few fields uses `FormSection compact`: title on top, four fields to a row; on a document's page or a new document's page, two to a row like its other sections.

After a successful create: toast, then the new record's page. Where the page offers it, "create and send" stands beside "Create draft" ([actions.md](./actions.md#lifecycle-status-changes)).

### Record create

A new master-data record (an employee, a customer, a supplier, a user) is created on the frame of its `DetailView`, from the same `FieldGroup`s: `NewRecordView` (`@/shared/detail`).

```
Employees › New employee
← New employee
┌ form, at most 840px ─────────────────────────┐   ┌ from 1280px, sticky ┐
Work                                                ▍Work             3
Name *                    Code                       Contact
[                      ]  [                    ]     Personal details
Department *              Hire date *                System account
[                    ▾]   [dd/mm/yyyy]               Papers and bank
Manager
[                    ▾]
──────────────────────────────────────────────
More details
Not needed to create it; they can be filled in later on its page.
Contact
Phone             Email
[            ]    [                    ]
…
Papers and bank
[Add papers]
▔ sticky footer from the start, its rule across the page while pinned:  [Cancel] [Create employee] ▔
```

- The header is the record page's without what needs a record: back button, breadcrumb, title. No status, facts, tabs, attachments or activity.
- The form stops at 840px (`FormColumns` in a `Page centered`), so its fields read two to a row on any screen. From 1280px, with four sections or more, the sections are listed beside it (`SectionNav`), staying in view: the one being read is marked, a link scrolls its section up and moves the focus to it, and after a failed save each one counts its fields to fix. Below 1280px the list is hidden.
- The groups stand in one column, in the order declared, as flat sections parted by rules, their titles without icons. An adapter may lay the same fields out otherwise for creating (`arrange`): the order a new record is filled in, not the record page's; every field asked must be placed exactly once. The first group marked `optional`, and those after it, stand apart under "Thông tin bổ sung" (they can wait for the record's page).
- Each field it asks is its kind's input on six columns from 520px of the section's width (one below): half a row, a third for a kind that is short whatever it holds (a date, a choice, a phone number, a number), the row for `span` 2 or `'full'`. A field is asked unless it says `create: false` (one kept by another endpoint, like the attendance fields) or is `derived`; a value given only at creation (the code) is `editable` there and `readonly` after. A `readonly` field asked is shown in a read-only input and not checked (the identity of a partner picked to build on). A group with nothing to ask is left out.
- What the page has to say about the record being made (the company a tax code already belongs to, the password rules) is a notice above the sections.
- A group usually filled later (`later`, the button's label) shows only a `variant="light"` "Add …" button until asked for, then its fields, the first one focused; an error the API gives at one of its fields opens it and focuses that field.
- One save for the whole record: each field checked when left (required, then its kind's check) and all of them on submit; API errors at their field (`errorFields`, by field key), its input focused, or as the form's banner. After a failed save the footer counts what is left to fix and each section's title how many of its fields. Leaving with something typed asks first.
- Without `create` in the list's actions the page is `ForbiddenPage`. After a successful create: toast, then the new record's page (`replace`), where each value is edited on its own.

### Settings

A `ListPage` whose rows open their edit `FormModal` on click (`onRowClick`); "Create" in the header opens the same modal empty; a row's "…" menu appears only when it has two or more actions. Configuration that needs more than six fields, or tables of its own (approval rules), gets a page.

### Dashboard

`DashboardPage`: the main column holds `Section`s, what waits first (`CountList`: a row per count, opening the list it counts, left out at zero), then the few records nearest a deadline by name, with "Xem tất cả"; an empty section says so in one line. The side column holds what is good to know (last month's closing, who is away today) as `Panel`s filled as cards, under the main column below 1024px. A total nobody acts on goes in the description, not in a block. No charts until a product needs one.

The home page is `Page` + `TileGrid` of `LinkTile` (a destination): one column on phones, up to three on wide screens.

### Report

```
Report title                                              [Export]
Description
[Period ▾] [Legal entity ▾] [Org unit ▾]
┌ fills the page below the filters; header and totals stick ────────┐
│ Name │ Income ───────────│ Deductions ─────│ Net                    │
│      │ Base │ Allow │ OT │ Ins. │ Tax      │                        │
│ ▸ Group                                                             │
│ …                                                                   │
│ Group total                                                         │
│ Grand total (sticky)                                                │
└─────────────────────────────────────────────────────────────────────┘
```

Read-only; filters on the URL; a large export is a job. Columns grouped with `band`, totals per group and overall, zero as "–" (`tables.md`).

### Inbox

```
┌ list 360px ─────────────┐│┌ detail ─────────────────────────────────┐
│ ◼ BG-0012 Quotation     │││ BG-0012 · Customer        [Open]         │
│   Nguyễn A · 2h ago     │││ label        value                        │
│   DH-0007 Order         │││ Approval: level 1 of 2                   │
│                         │││ ▔ sticky: [Reject]            [Approve]  │
└─────────────────────────┘│└───────────────────────────────────────────┘
```

Selection in the URL (`?item=`); after a decision the next item opens. Below 1024px: list, then detail full screen with Back.

## Small screens

Below 1024px the templates switch on their own: navigation drawer, tables as cards (each column's `role`), filter chips wrapping under a full-width search box, document tabs and bottom action bar, fullscreen modals, top-centre toasts, lines as cards, 44px touch targets. Only self-service flows (own leave and overtime requests, approving) are designed for this size. A screen writes no small-screen layout of its own.
