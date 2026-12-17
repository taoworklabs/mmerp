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

- Exactly one primary button per page, rightmost. Up to three buttons in total; beyond that the rest go into `MoreActions place="page"` (`actions.md`).
- `RecordPage` and `DocumentPage` may add an avatar or icon (`leading`) left of the title; the status badge sits beside the title (`status`), the key facts under it as the description, joined by "·". A `RecordPage`, a `fullWidth` `DocumentPage` and a `ListPage` with view `tabs` (the org tree: tree, table) set their tabs on the header's rule (`Page` `tabs`: the rule is the tab line, never a second one).
- On one record's or document's page the breadcrumb ends with the page's own title (weight 500, not a link). A `DocumentPage` (built on `DetailPage`, which passes `withBack` to `Page`) also has a round back button (←) leading the title: back in history to the list as the user left it, or to the last crumb when opened directly. A `RecordPage` has one too. Areas pass only the crumbs above.
- Below 768px the actions wrap under the title at full width.

## Widths

| Region | Width |
| --- | --- |
| Lists, wide documents (`fullWidth`), reports, the approval rule editor (diagram and side panel; below 1280px the panel is a drawer, its own small-screen layout) | Full width of the content area |
| Form pages (`FormSection`, `Page centered`) | At most 1200px (`--mmerp-content-width`), the header centred with the content so both share a left edge |
| A record's or document's page (`RecordPage`, `DocumentPage`) | At most 1440px (`--mmerp-detail-width`), header included; the main column beside the context column, one column below 1024px |
| A record's or document's context column | 340px (`--mmerp-context-width`), 380px once the page body is 1360px wide (`--mmerp-context-width-wide`); the main column takes the rest; one column below 1024px |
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
| Counts and entry points | Dashboard | `Page` + `TileGrid` |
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

With rows selected, the filter bar row becomes `BulkBar`: `☑ 12 selected  [Action] [Action]  ✕ Clear selection`. Clicking a row outside its link may open the side panel on the right (480px, the list stays usable). Details in `tables.md`.

### Record detail

Every record without a lifecycle (an employee, a customer, a user) is a `DetailView` (`@/shared/detail`), its overview a `FieldGroups`. ESLint refuses a page that assembles `RecordPage` or `RecordColumns` by hand.

A record divides its page by what each part is for:

| Region | Holds |
| --- | --- |
| Header | Who the record is: title, status, a subtitle of code and identifiers only, call and email buttons after it (`contact`) |
| `KeyFacts` | 0–4 facts derived from the record or read from other records (tenure, current contract, leave left, how many orders), never one of its own editable values |
| Main column | Its own values, as flat sections parted by rules |
| Context column | What it relates to (`aside`: the manager, the partner, the partner's other roles), digests of related records (`RecentRecords`, its latest three orders), then its files and its activity |
| Tabs | Related datasets, each a whole paged table (contracts, leave, quotations, orders) |
| Actions | At most three buttons; status changes and destructive ones in `more` |

Its tabs come from what it has, not from a setting:

- **With tabs of its own** (an employee, a customer, a supplier, a user, an item kept in stock, for who may view stock): the tab bar reads Overview, its tabs, then Attachments and Activity. The context column shows how many files it has (left out at none) and the latest five activity lines, each with "Xem tất cả" opening its tab.
- **Without** (a partner, a service item): no tab bar. The context column lists the files in full (drop to attach) and shows the activity, "Xem tất cả" opening the whole feed with its filter in place. An old `?tab=` link scrolls to its part; `?tab=activity` (or `history`, `discussion`) opens the whole feed.

```
Employees › Nguyễn Văn An
(NA) Nguyễn Văn An [Active]                                              [⋯]
     NV0001 · Kế toán   ☏ ✉
Tenure      Contract type            Leave left 2026
4 years     Open-ended · đến …       12 days
Overview | Contracts (2) | Leave | Dependants | Files (1) | Activity
Work                                                     Relations          ✎
Name ✎            Code              Department ✎         (TB) Trần Thị B
Hire date ✎       Termination date                            NV0002
──────────────────────────────────────────────────────   (☺) an.nguyen
Personal and contact                                     ──────────────────
Date of birth ✎   Gender ✎          Phone ✎              Attachments
Email ✎                                                   Xem tất cả
Address ✎ ……………………………………………………………………………………………       1 file
──────────────────────────────────────────────────────   ──────────────────
Papers and bank                              Show all    Hoạt động gần đây
Each view is recorded in the activity.                    Xem tất cả
National ID •••• 6789 Show ✎                             13:21 root edited …
```

```
Customers › Công ty ABC
(CA) Công ty ABC [Đang giao dịch]                                        [⋯]
     KH00001 · Kinh doanh HCM   ☏ ✉                  ⋯ Ngừng giao dịch
Quotations   Sales orders
5            12
Overview | Quotations (5) | Sales orders (12) | Files (2) | Activity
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
                                                         Attachments · 2 files
                                                         Hoạt động gần đây …
```

An item kept in stock shows, to who may view stock, on hand, held for orders and available across the company as key facts, its first three warehouses in the aside, and a Stock tab by warehouse, lot and serial, each row opening its stock card; a service, or a reader without stock, has none of them.

A partner has no tabs: its identity and contact in the main column; beside them its roles (the customers and suppliers made over it that the user may see), its files and its activity.

- Header, in this order: back button and breadcrumb ending with the page, title with the status beside it, a subtitle (code, unit; the phone and email as icon buttons after it), a warning if there is one, at most four key facts (`KeyFacts`, a strip of label over value, two to a row below 768px), actions on the right and the rarer and destructive ones in `more` (red, confirmed).
- Tabs on the header's rule, the whole width, the open tab on `?tab=` (replaced; the first tab is the bare URL); counts in labels once known. Tables in tabs are full `DataTable`s, not cards. Attachments and "Hoạt động" (the `ActivityFeed` with its filter) come last, each only when the page declares it.
- Overview: the main column's groups as flat sections parted by rules (title, optional description, actions on the title's line), in the order declared; the context column beside them from 1024px, under them below. Values sit in a grid measured on the section's own width: one column below 520px, two from 520px, three from 900px; a field may span two columns or the row (`span`, an address the row).
- A customer's or supplier's status changes from `more` ("Ngừng giao dịch" confirms, naming how many documents it holds back; "Kích hoạt lại" applies at once with Undo), never as a field; a new one trades from the start.
- Editing: each value the user may change has a pencil; the value or the pencil opens a popover anchored under it (a sheet at the bottom below 768px) with that value's input, Hủy and Lưu. Enter saves, Esc cancels and returns focus to the pencil, a click outside closes it and keeps the draft ("Có thay đổi chưa lưu" by the label, and leaving the page asks), one popover open at a time. The error shows under the input, "Đã lưu" by the label after the save. Nothing on the page moves. A value the user may not change is plain text; one they may not see is left out. Two values that depend on each other in meaning (a department and its manager) are two fields, each saved on its own.
- Each save sends that one value with the record's version (`PATCH`); if the record changed since (another field, tab or user), the popover says so and offers "Xem bản mới" (the new values load, the draft stays to be saved on them) or "Bỏ thay đổi của tôi". Two saves of different fields never write over each other.
- Below 1024px the actions stay in the header (wrapping under the title below 768px); `KeyFacts` go two to a row below 768px; the tab line scrolls sideways.
- People link to their profile (`EmployeeLink` in HRM); a phone is a `tel:` link, an email a `mailto:` link.

### Document detail

```
Leave › NP-0012
← NP-0012 [Pending approval]                [Từ chối] [Duyệt]  [Rút lại] [⋯]
  Nguyễn Văn An · Phòng Kế toán · Annual leave
  Đang chờ        Quỹ phép còn
  Trần Văn B      Còn 12 ngày · Sau khi duyệt còn 10 ngày
 main column (the rest)                       context column 340px
 ▣ Request                                    Approval (every step)
 Label          Label                         ───────────────────────────
 value          value                         Impact (who else is away)
 Label          Label                         ───────────────────────────
 value          value                         Attachments (2)
 (a draft: the inputs, then [Lưu])            ───────────────────────────
                                              Activity (comment, timeline)
```

- `DocumentPage` builds on `DetailPage`. Header: number with `DocumentStatus` beside it (`status`), the person it is for (a link to their profile) and key facts under it: first, while an approval is open, whom it waits on ("Đang chờ", two names then "và n người khác", "Quá hạn" when a step is overdue), then the page's own (an order's or invoice's "Đã thu" and "Còn phải thu" once it is invoiced or posted); the actor's "Từ chối" and "Duyệt" (`ApprovalDecision`) when they decide the current step, then `DocumentActions` ("Rút lại" asks first).
- Main column: the form that created the document (leave, overtime, contract, termination), its sections unframed and parted by rules with the title over the fields; editable as a whole while `allowed_actions` has `edit` (a draft) and saved once with its version, otherwise its values as text, label over value, "—" when empty. Values the server works out (a leave's days, a termination's allowance) read as text in it.
- Context column, the same as a record's (340px, 380px on a wide page), unframed (`Panel plain`, parted by rules): `ApprovalPanel` with `decideElsewhere` (the buttons are in the header) and `subject` ("gửi thay cho …" when sent for someone else); it lists every step ("Đã duyệt", "Đang chờ", "Chưa tới", "Từ chối"). Then the page's own sections (`aside`: a leave's impact, who else in the department is away over its days), the attachments, then the activity. The inbox keeps its own sticky Approve / Reject bar.
- A document with a wide table (payroll, timesheet, quotation, order) sets `fullWidth`: no side column at any size, it shows its form (editable with `edit`; otherwise its values as text, label over value; each section's title over its fields, as on the page that creates it) and actions stay in the header; from 1024px approval, sections and activity gather in one "Activity" tab next to "Details", two columns at the content width (approval and sections on the left, unframed and parted by rules as in the context column, the activity feed on the right); below 1024px one tab per part.
- Below 1024px (not `fullWidth`): one column, the context column's parts under the values, actions in a bar fixed to the bottom.
- **Activity is one standard everywhere:** documents and records show the same `ActivityFeed`, a card of its own: the comment box (one line until focused), a filter (all, comments, changes, reads), then one timeline newest first under day headings (each opens and closes its day; the day's lines indented under it), each line the time of day in a column, a 20px bullet (the person's avatar for plain doings and comments; a coloured icon for a status reached, a decision, a creation or a sensitive read) and one sentence: who in weight 600, the doing in `dimmed`, what to in weight 600. One changed field reads in the sentence (old struck out → new); a comment's text, or more fields, go in a sunken well under it. There is no separate discussion or history panel; old `?tab=discussion|history` links open the activity.

### Create page

```
List › New
Create quotation
───────────────────────────────────────────────────────────────────────
Section title        field            field
Description          field            field
───────────────────────────────────────────────────────────────────────
Lines (wide section: title on top, table full width)
▔ sticky footer from the start:                  [Cancel] [Create draft] ▔
```

A short request of a few fields uses `FormSection compact`: title on top, four fields to a row; on a document's page or a new document's page, two to a row like its other sections.

After a successful create: toast, then the new record's page.

### Record create

A new master-data record (an employee, a customer, a supplier, a user) is created on the frame of its `DetailView`, from the same `FieldGroup`s: `NewRecordView` (`@/shared/detail`).

```
Employees › New employee
← New employee
Work
Name *              Code                Department *
[                ]  [               ]   [              ▾]
Hire date *
[dd/mm/yyyy]
──────────────────────────────────────────────────────────────────────
Relations
Manager             Login account
[              ▾]   [               ]
──────────────────────────────────────────────────────────────────────
Personal and contact
…
[Add papers]
▔ sticky footer from the start:                  [Cancel] [Create employee] ▔
```

- The header is the record page's without what needs a record: back button, breadcrumb, title. No status, facts, tabs, attachments or activity.
- The groups stand in one column, in the order declared, as flat sections parted by rules; each field it asks is its kind's input, on the same grid as the record's values (one column below 520px, two from 520px, three from 900px of the section's width), `span` taking two columns or the row. A field is asked unless it says `create: false` (one kept by another endpoint, like the attendance fields) or is `derived`; a value given only at creation (the code) is `editable` there and `readonly` after. A `readonly` field asked is shown in a read-only input and not checked (the identity of a partner picked to build on). A group with nothing to ask is left out.
- What the page has to say about the record being made (the company a tax code already belongs to, the password rules) is a notice above the sections.
- A group usually filled later (`later`, the button's label) shows only a `variant="light"` "Add …" button until asked for, then its fields, the first one focused; an error the API gives at one of its fields opens it and focuses that field.
- One save for the whole record: each field checked when left (required, then its kind's check) and all of them on submit; API errors at their field (`errorFields`, by field key), its input focused, or as the form's banner. After a failed save the footer counts what is left to fix and each section's title how many of its fields. Leaving with something typed asks first.
- Without `create` in the list's actions the page is `ForbiddenPage`. After a successful create: toast, then the new record's page (`replace`), where each value is edited on its own.

### Settings

A `ListPage` whose rows open their edit `FormModal` on click (`onRowClick`); "Create" in the header opens the same modal empty; a row's "…" menu appears only when it has two or more actions. Configuration that needs more than six fields, or tables of its own (approval rules), gets a page.

### Dashboard

`Page` + `TileGrid`: `StatTile` (a count that opens the list it counts), `LinkTile` (a destination). One column on phones, up to three on wide screens. No charts until a product needs one.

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
