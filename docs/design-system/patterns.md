# Screen patterns

Code recipes, one per screen type: which template, which components, in which order. Where things sit is in `layout.md`; the rules behind each part are in `tables.md`, `forms.md`, `actions.md` and `feedback.md`. Complete working screens to copy from are named under each recipe.

| The screen shows | Template | Recipe |
| --- | --- | --- |
| A list of documents or master data | `ListPage` | List page |
| One document | `DocumentScreen` (`@/shared/document`, a `DetailView` document) | Document page |
| One master-data record (an employee, a customer, a user) | `DetailView` (`@/shared/detail`) | Record page |
| A form that creates a record | `Page` + `Form` | Create page |
| A small configuration list | `ListPage` + `FormModal` | Settings list |
| What waits in an area | `DashboardPage` | Dashboard |
| Figures across many rows, read-only | `ListPage` without paging | Report |
| A queue to work through | `InboxPage` | Inbox |
| Sign-in, outside the app shell | `AuthPage` | — |

## List page

Working example: `web/src/sales/pages/CustomersPage.tsx`; with a status filter and per-row actions, `web/src/stock/pages/ItemsPage.tsx`. Before writing a new list, check the area's `pages/` for one that already lists the same records (`hrm/pages/LeavesPage.tsx` lists leave requests).

```tsx
const sorts = ['code', '-code', 'name', '-name'] as const satisfies readonly CustomerSort[]
const defaults = { filters: { q: '', active: '' }, sort: 'code', sorts: [...sorts], pageSize: 50 }

export function CustomersPage() {
  const { t } = useTranslation()
  const canCreate = useCustomerActions().data?.includes('create') ?? false
  const [params, set, filterBar] = useListParams(defaults)         // filters, sort, page on the URL
  const { q, active } = params.filters as typeof defaults.filters
  const list = useQuery({ queryKey: salesKeys.customers.list({ … }), queryFn: () => unwrap(api.GET('/sales/customers', { … })), placeholderData: keepPreviousData })
  const columns: Column<CustomerListItem>[] = [ /* identifier first, status last: tables.md */ ]
  const view = useListView('sales.customers', columns)              // saved views and columns

  return (
    <ListPage
      title={t('sales.customers.title')}
      description={t('sales.customers.description')}
      action={canCreate && <Button component={Link} to="/sales/customers/new" leftSection={<IconPlus {...icon.button} />}>{t('sales.customers.create')}</Button>}
      onClearFilters={filterBar.active ? filterBar.clear : undefined}
      filters={<>
        <SearchInput label={t('sales.customers.search')} placeholder={t('sales.customers.search_hint')} value={q} onSearch={(v) => set({ filters: { q: v } })} />
        <FilterChip label={t('sales.customer.status')} icon={IconCircleDot} data={…} {...filterBar.bind('active')} />
      </>}
      tools={view.tools}
      list={{
        query: list,                                                // loading, error, empty and the table come from ListPage
        table: { label: t('sales.customers.title'), columns: view.columns, onResize: view.onResize, rowKey: (c) => c.id,
          href: (c) => `/sales/customers/${c.id}`, sort: params.sort, onSort: (sort) => set({ sort }) },
        empty: { title: t('sales.customers.empty'), description: t('sales.customers.empty_description') },
        noResults: t('sales.common.no_results'),
        paging: { page: params.page, pageSize: params.pageSize, onPage: (page) => set({ page }), onPageSize: (pageSize) => set({ pageSize }) },
      }}
    />
  )
}
```

Adding to it, when the list needs them (`tables.md`):

- **Bulk actions**: offered when the list's `/actions` include the bulk action (e.g. `bulk_submit`); `selection` in `list.table`, `bulk={selected.size > 0 && <BulkBar …>}` on `ListPage`, and `useEffect(() => setSelected(new Set()), [params])` so a new filter, sort or page starts empty. Send every selected id: the job re-checks each document and reports the ones it skipped.
- **Document status filter**: `<DocumentStatusFilter docType={…} {...filterBar.bind('status')} />` (`@/shared/document`) offers the four statuses, labelled as the document type names them.
- **Side panel**: `usePeek()` (from `@/shared/ui/SidePanel`), `onRowClick: (r) => peek.open(r.id)` in `list.table`, and `<SidePanel>` as a child of `ListPage`, holding the area's own preview component (`import LeavePreview from '../components/LeavePreview'`, the one its manifest gives the inbox).
- **Errors of list actions** (bulk start, undo failure): an `ErrorState` as a child of `ListPage` (children come before the table).

## Create page

For a document. A new employee, customer or supplier is a record create page (below).

Working example: `web/src/sales/pages/NewReceiptPage.tsx` with `sales/components/ReceiptForm.tsx`.

`CreatePage` (the breadcrumb to the list, the create gate) → `Form` (`mode: 'onTouched'`, `errorFields` for field error codes) → `FormSection`s → `FormActions` with `cancelTo` (the list), without `onCancel`. On success the form calls the `onCreated` `CreatePage` gives it: the new record refreshed, the toast, its page opened (`replace: true`). Without the create permission `CreatePage` shows `ForbiddenPage`. Details in `forms.md`.

## Record create page

Working example: `web/src/hrm/pages/NewEmployeePage.tsx`, its adapter `useNewEmployeeFields(actions)` building the same groups as the record page's `useEmployeeFields(e)` (both from `useEmployeeGroups` in `hrm/components/employeeFields.tsx`).

```tsx
const actions = useEmployeeActions()                          // the list's actions: create, and what else they allow
const fields = useNewEmployeeFields(actions.data)             // the new record's adapter
<NewRecordView
  docType={employeeDocType}
  actions={actions}                                          // skeleton · error · ForbiddenPage without create
  title={t('hrm.employees.create')}
  breadcrumbs={[{ label: t('hrm.employees.title'), to: '/hrm/employees' }]}
  created={t('hrm.employee.created')}
  groups={fields.groups}                                     // the record page's groups
  initial={fields.initial}                                   // a blank model
  create={fields.create}                                     // POST, resolving with the new id
  errorFields={fields.errorFields}                           // API error code → field key
  submitLabel={t('hrm.employees.create')}
/>
```

One hook builds the groups for both pages, given who may change what; each page has its own adapter around it (save a field, or create). Without a record, what the new one asks is `editable`; a field set elsewhere once the record exists says `create: false`; a value given only at creation (the code) is `editable` without a record and `readonly` with one. `create` receives the blank model with the asked values normalised into it (object parts, like the sensitive values, merged key by key) and sends the API's body; a `custom` field leaves out a value not typed in by returning `{}` from `toPatch`. When fields hang on each other (a picked partner fills and locks the identity), the adapter makes the form itself with `useRecordForm(initial)`, watches it, and passes it as `form`: `useNewCustomerFields()` in `sales/components/CustomerOverview.tsx`, whose partner side (the pick, the identity filled and locked, the notice offering the partner a typed tax code belongs to) is `useNewPartnerRole` from `@/shared/master`, shared with suppliers. A notice of the adapter's own goes the same way: `useNewUserFields()` (`core/components/userFields.tsx`) answers a password the policy refuses with the rules it breaks.

## Document page

Working example: `web/src/hrm/pages/LeavePage.tsx` with `hrm/components/LeaveDetails.tsx` (values in `FieldGroups`, the side column), `web/src/sales/pages/DocPage.tsx` with `sales/components/DocForm.tsx` (lines).

```tsx
const doc = useDoc(kind, id)                                                       // the area's query hook
const state = loaded(doc, { to: list, label: t('sales.quotes.back') })         // skeleton · not found with a link back · error
if (!state.ok) return state.fallback
const d = state.data
return (
  <DocumentScreen
    docType={docType}
    doc={d}                                                                        // number, status, version, allowed_actions
    list={{ label: t('sales.quotes.title'), to: '/sales/quotes' }}                 // the breadcrumb; where a deleted draft leaves for
    subtitle={[d.customer.name, d.org_unit_name]}                                  // joined by "·", falsy parts left out
    badges={<DocProgress doc={d} />}                                               // after the status
    attachments                                                                    // the record type takes files
    extraActions={(onError) => <CreateOrderButton quote={d} onError={onError} />}  // the document's own buttons, before the lifecycle ones
    printLabel={t('sales.quote.print')}
  >
    <DocForm key={d.version} kind={kind} doc={d} />                                // view = edit; remounts on a new version
  </DocumentScreen>
)
```

`DocumentScreen` is a `DetailView` document with the lifecycle drawn from `allowed_actions`: "Từ chối" and "Duyệt" (`ApprovalDecision`) for the actor at the current step, then `DocumentActions` (print, withdraw or submit; last, in its "…" menu, cancel, and delete through the core route, then back to the list); the approval steps open from the status lozenge (`ApprovalStatus`, `subject` naming whom it is for); attachments and activity in the side column, or in tabs on a sheet (`tabs`, `notice`: `hrm/pages/PayrollPage.tsx`). A failed action shows in the page's banner. The children are the form that created the document, given the document (`doc`) and keyed by its id and version: editable while `allowed_actions` has `edit` (a draft), saved once with the version through `useDocumentMutation`, so the server counts derived values (a leave's days) again; read-only otherwise, its values as text (`DocumentForms`) in a list, label left, set by `DocumentScreen`: a form does nothing for it but pass `readOnly`. Where several values make one fact (`LeavePage`: the period), the page shows its form only while it can be edited, then a `Section` with a `FieldList` of the rows its inbox preview shares (`hrm/leaveRows.ts`, `previewRows`). Figures read from other records (a leave's balance) are key facts, not fields. Lines: `LinesTable` in a `FormSection wide`, scrolling sideways when wider than the main column (`forms.md`). The person a document is for is an `EmployeeLink` in the subtitle.

## Record page

Working example: `web/src/hrm/pages/EmployeePage.tsx` with `hrm/components/EmployeeOverview.tsx` (the adapter: model, access, save, groups) and `EmployeeSummary.tsx` (key facts). A record whose values are saved in two places, each with its own version and permission, routes each field in its adapter: `sales/components/CustomerOverview.tsx` saves the identity on the partner and the rest on the customer (its identity fields come from `useIdentityFields` in `@/shared/master`, shared with the partner and supplier pages). A value with an endpoint of its own and no version (a user's name and email, `core/pages/UserPage.tsx`) is saved there by its patch key. ESLint refuses a page assembled by hand.

```tsx
const f = defineFields<EmployeeEdit>()                      // the model the page edits, not the read DTO
const groups: FieldGroup<EmployeeEdit>[] = [
  {
    key: 'work', title: t('hrm.employee.section.work'), icon: IconBriefcase,
    fields: [
      f.field('full_name', kinds.text({ maxLength: 200 }), { label: …, access: canEdit ? 'editable' : 'readonly', required: true }),
      f.derived('code', { label: …, value: e.code }),                       // shown, never edited
      f.field('org_unit_id', kinds.orgUnit({ … }), { label: …, access, display: () => e.org_unit_name }),
    ],
  },
  { key: 'relations', title: t('hrm.employee.section.relations'), icon: IconUsers, fields: [/* manager, login, termination as RecordLink */] },
  …
]

<FieldEditProvider model={editModel(e)} save={save /* PATCH with e.version, then refresh */} reload={refresh}>
  <DetailView
    title={e.full_name}
    breadcrumbs={[{ label: t('hrm.employees.title'), to: '/hrm/employees' }]}
    leading={<PersonAvatar name={e.full_name} size="lg" />}
    status={<EmployeeStatus status={e.status} />}
    subtitle={[e.code, e.org_unit_name].join(' · ')}         // code and identifiers only
    contact={{ phone: e.phone, email: e.email }}            // icon buttons after the subtitle
    facts={useEmployeeFacts(e)}                             // 0–4, derived or from other records
    more={/* MenuAction children; the destructive one `danger`, confirmed */}
    overview={<FieldGroups groups={groups} keys={['work', 'personal', 'attendance', 'papers']} />}
    aside={<FieldGroups groups={groups} keys={['relations']} />}   // then files and recent activity
    tabs={[{ value: 'contracts', label: …, content: <ContractsTab … /> }, …]}   // full-width DataTables
    attachments={{ docType: employeeDocType, id: e.id }}
    activity={{ docType: employeeDocType, id: e.id }}
    aliases={{ history: 'activity', discussion: 'activity' }}                  // old ?tab= links
  />
</FieldEditProvider>
```

A customer (`sales/pages/CustomerPage.tsx`) adds what a master record of trade needs: `tabs` of whole paged tables (`TabTable`), an aside of its relations, the partner's other roles (`PartnerRoles`) and its latest orders (`RecentRecords`), and its status in `more` (`useStatusChange`, `actions.md`). A partner (`sales/pages/PartnerPage.tsx`) passes no `tabs`, so it has no tab bar. A user (`core/pages/UserPage.tsx`) has one section of its account, its first roles in the aside leading to its roles tab, and locking in `more`. The adapter owns everything the frame does not: the data, each field's `access` from `allowed_actions`, the mutation (a field with its own endpoint, like the attendance fields, is routed there by the patch's keys), what to refresh after a save. A lookup of the module's own records (an employee) is a kind it defines with `defineKind`. A sensitive value is a `custom` field with `kinds.sensitive`: its presence and tail, "Hiện" an audited read, a new value typed into an empty input.

## Settings list

Working example: `web/src/stock/pages/ItemsPage.tsx` (row click edits; the menu holds Edit and Retire, with Undo).

`ListPage` with "Create" in the header; `DataTable` with `onRowClick={(r) => setEditing(r)}` (no `href`: the first cell becomes the keyboard's button) and a `menu` only when rows have two or more actions; one `FormModal` for create and edit with `FormActions onCancel`; success toast, list invalidated. More than six fields or tables of its own: a page instead.

## Dashboard

Working example: `web/src/hrm/pages/OverviewPage.tsx`.

`DashboardPage` with `Section`s, and `side` for `Panel`s (`plain`). Counts are `CountRow`s in a `CountList` (label, value, link to the list it counts; no value while loading; `onRetry` when it failed). Each part has its own query, checks its own permission and shows its own failure, so one never blocks another; "nothing" is said only once known.

## Report

`ListPage` without `paging`: `filters` (period, legal entity, org unit, on the URL), the export as its `action`; one `DataTable` with `band`ed columns, `group` totals, a `footer` grand total, no `maxHeight` (the list page's frame keeps the header and totals in view); zero as "–". Read-only, loaded whole (`tables.md`). The payroll table (`web/src/hrm/components/PayrollTable.tsx`) is the model for the columns, bands and totals; it sits on a document page, so it caps itself with `maxHeight="70dvh"` instead.

## Inbox

Working example: `web/src/core/pages/InboxPage.tsx`.

`InboxPage` with an `InboxList` of `InboxRow`s (number, type · submitter, relative time; unread bold) and the selected item's detail: the area's record preview, then `ApprovalPanel` with its decision bar. The selection is on the URL; after a decision the next item opens.

## Feed

Working example: `web/src/core/pages/NotificationsPage.tsx`.

`ListPage` with a framed `InboxList` that scrolls inside itself, newest first, under sticky day headings (`InboxGroup`: "Hôm nay", "Hôm qua", then the date in the tenant's time zone). Each `InboxRow` leads with the event's round icon in the colour of what it says (pending `warning`, done `success`, refused or failed `danger`, a mention `info`) and ends with the relative time (exact time in a tooltip) and the unread dot. Opening a row marks it read, then goes to its record. "Đánh dấu tất cả đã đọc" is the header action; older items load under the frame.

