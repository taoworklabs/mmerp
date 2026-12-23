# Actions

What the user can do, where it sits, how it confirms and how it answers. Which actions exist on a record is never decided by the screen: buttons come from the record's `allowed_actions`, collection actions (create, import, export, and bulk actions such as `bulk_submit`) from the list's `/actions` endpoint.

## Hierarchy

| Level | Look | Use |
| --- | --- | --- |
| Primary | `<Button>` (filled) | The one main action of a page, modal or region: Create, Save, Submit for approval, Approve. The last button, only the "…" menu after it |
| Secondary | `variant="default"` (outlined) | Other actions of the same place: Print, Export, Discard changes (asks first; the confirm is red), Retry |
| Quiet | `variant="subtle"` | Low-emphasis action among content: Add row, Change approver, Clear selection. The way out beside a primary button (Cancel in a form footer, "Quay lại" in a confirmation) is quiet grey: `variant="subtle" tone="neutral"` (`FormActions` and `useConfirm` do it) |
| Destructive | `MenuAction danger` in the page's "…" menu, or `variant="subtle" tone="danger"` (red text) in a section | Delete a draft, Cancel a document (both in the menu), Revoke; always asks first |
| Destructive confirm | `tone="danger"` (filled red) | Only the confirm button of a confirmation dialog for a destructive step |
| More | `MoreActions` ("…") | What does not earn a button |

- **One primary per place.** A page header has at most one; a modal's footer one; a section none or one.
- **At most three buttons** in a page header; the rest go into `MoreActions place="page"`, always last, after the primary button. A table row puts every secondary action into its `menu` (`MoreActions` on the row) when it has two or more; a row with one action opens it on click.
- **One size** (`components.md`): every button is the default `sm`, 30px, wherever it sits; a lesser action is quieter in style, not smaller.
- Buttons are right-aligned in the page header, `TabContent`'s `actions`, section headers and footers.

```tsx
<Page
  title={d.number}
  actions={
    <Group gap="xs">
      <ExportButton … />                         {/* secondary */}
      <DocumentActions … />                      {/* Print · Withdraw · Submit (primary) · "…" (Delete, Cancel) */}
    </Group>
  }
>
```

## Lifecycle (status changes)

A document moves between `draft`, `pending_approval`, `posted`, `cancelled` only through `DocumentActions`, which draws a verb button, or an entry of its "…" menu, for each transition in `allowed_actions`:

| Button | Look | Confirms |
| --- | --- | --- |
| Send: "Gửi duyệt" when the draft as saved needs approval, else the type's own verb for taking effect ("Ghi sổ", "Xác nhận", "Chốt") | Primary | No |
| Withdraw ("Rút lại") | Secondary | Yes: it undoes the approvals given so far |
| Delete draft ("Xóa nháp") | Red, in the "…" menu | Yes, names the document |
| Cancel document ("Hủy chứng từ") | Red, in the "…" menu | Yes, names the document |
| Approve / Reject | In the document page's header (`ApprovalDecision`) and the inbox's sticky decision bar; Reject asks for a reason | Reject yes |

- The send button says what sending does, from `send_needs_approval` of the document's approval; the toast says what it did, from the status the transition returns (`useSendText`). A type names its verb with `<doc_type>.action.post` in its area's `meta` translations; the default is "Ghi sổ".
- A create page may offer to create and send in one press (`CreatePage send`): `primary` where sending is the usual next step (leave, overtime), `secondary` for employee transfers and sales, purchasing and stock documents, left out where a draft should be read again first (contracts, terminations, journal and closing entries). Enter and Ctrl/Cmd+S always create the draft only. A draft that cannot be sent is kept and opened with the reason. When an answer was lost, the page opens the document and says so: it never sends a draft an earlier attempt may have made, nor claims a document was not sent.
- Status changes are explicit verbs, never a status dropdown: the next step depends on approval rules and permissions the server decides.
- When no lifecycle step is left, the area's follow-up action (Create order from a posted quotation) may be the page's primary button.
- Every lifecycle action answers with a toast on success and a banner at the top of the page on failure (`onError`).
- A document with unsaved edits must be saved before Submit or Withdraw: `DocumentActions` shows "Lưu thay đổi trước khi gửi hoặc rút lại." in the page banner instead of acting, while the save bar stays on screen. It knows through `UnsavedProvider` (set up by `DocumentPage`; every `Form` inside reports to it), so screens add nothing.

## Confirm or undo

| The action | Pattern |
| --- | --- |
| Cannot be taken back by the server: delete, cancel a document, reject, revoke a role, overwrite computed results (payroll compute), discard changes | **Confirm first** with `useConfirm`: title = the action, message names the object and the consequence, confirm button repeats the verb, `danger: true` for destructive |
| Writes a ledger line, an approval decision, a notification, or anything audited as a business event | Confirm when destructive, otherwise act; **never undo** |
| Reversible, personal or catalogue state with no side effects: mark read/unread, retire/reactivate a catalogue item, reactivate a customer or supplier, hide/show something | **Act at once, then `notifyUndo`** (5 seconds) calling the inverse operation |
| Changes a master record's status so that other documents are held back: stop trading with a customer or supplier (its documents not yet approved can no longer be sent or approved) | **Confirm first**, the message naming the consequence and how many documents it holds back |
| An edit inside an unsaved form (remove a line, clear a field) | Neither: the form's Discard covers it |

```tsx
const [ask, dialog] = useConfirm()
async function cancelDocument() {
  if (!(await ask({ title: t('shared.document.action.cancel'), message: t('shared.document.confirm.cancel', { number }), confirmLabel: t('shared.document.action.cancel'), danger: true }))) return
  await run(transition('cancelled'))
}
```

In an area, a region's own action (delete a row, revoke, send a test) goes through `useAction`: it confirms, keeps the failure for the region to show, and toasts.

```tsx
const action = useAction()
const remove = (d: Dependent) =>
  action.run(
    async () => {
      await unwrap(api.DELETE('/hrm/employees/{id}/dependents/{dependent}', { params: { path: { id, dependent: d.id } } }))
      await invalidate(employeeDocType, id)
    },
    { confirm: { title: t('hrm.dependent.delete_title'), message: t('hrm.dependent.delete_confirm', { name: d.full_name }), confirmLabel: t('hrm.dependent.delete'), danger: true }, success: t('hrm.dependent.deleted') },
  )
// <TabContent error={action.error}>…{action.dialog}</TabContent>
```

An undo needs an inverse the server already offers (reactivate is an edit with `active: true`); when there is none, the action confirms instead. Undo is a new write: the server checks the permission and the version again and audits it, so it is sent at the version the page shows after the first change.

A master record's status (a customer or supplier trading or not, a user locked or not, an item sold or not) is changed from the page's "…" menu, never as a field, through `useStatusChange` (`@/shared/detail`): stopping that holds back other documents or people confirms with the consequence (`ask`); stopping that touches nothing else (retiring an item) passes no `ask` and acts at once with Undo, like starting again; a failure shows as the page's warning. Each side takes an `icon` where the default circle does not fit (a lock).

```tsx
const status = useStatusChange({
  active: c.active,
  allowed: c.allowed_actions.includes('edit'),
  change: async (active) => { await unwrap(api.PATCH('/sales/customers/{id}', { params: { path: { id: c.id } }, body: { active, version: c.version } })); await invalidate(customerDocType, c.id) },
  deactivate: { label: t('sales.customer.deactivate'), ask: async () => ({ title, message: t('sales.customer.deactivate_open', { count }), confirmLabel: t('sales.customer.deactivate'), danger: true }), done },
  reactivate: { label: t('sales.customer.reactivate'), done },
})
// <DetailView more={status.item} warning={status.error && <ErrorState message={status.error} />}>{status.dialog}</DetailView>
```

## Optimistic updates

Only for the reversible, side-effect-free actions above, and for personal display settings (`useListView` does it: a failed column change simply reverts, which the user sees; saving a named view reports its error in its own dialog). Documents, money and approvals always wait for the server: it computes numbers, totals and status.

```tsx
// A list row's own state changed in place; toFields, markInactive and reactivate stand for the
// area's own helpers. A record's status on its page goes through useStatusChange instead.
const retire = useMutation({
  mutationFn: (item: Item) => unwrap(api.PUT('/items/{id}', { params: { path: { id: item.id } }, body: { ...toFields(item), active: false } })),
  onMutate: async (item) => {
    await qc.cancelQueries({ queryKey: stockKeys.items.all() })
    const before = qc.getQueriesData({ queryKey: stockKeys.items.all() })
    qc.setQueriesData({ queryKey: stockKeys.items.all() }, (old) => markInactive(old, item.id)) // the list shows it at once
    return { before }
  },
  onError: (err, _item, ctx) => {
    ctx?.before.forEach(([key, data]) => qc.setQueryData(key, data)) // put it back
    setError(errorText(t, err))                                      // banner at the top of the list
  },
  onSuccess: (_r, item) => notifyUndo(t('sales.item.retired', { name: item.name }), t('shared.undo'), () => reactivate.mutate(item)),
  onSettled: () => qc.invalidateQueries({ queryKey: stockKeys.items.all() }),
})
```

A failed optimistic action restores the previous state and shows its error as a banner on the page, like any action error; never a toast.

## Keyboard

The shortcuts, all of them:

| Key | Where | Does |
| --- | --- | --- |
| `/` | A list | Focuses its search box |
| Ctrl/Cmd+S | A form on a page | Saves |
| Esc | Modal, menu, drawer, side panel, inline edit | Closes or cancels |
| Enter | Inline edit | Saves |
| Enter | `LinesTable` cell | Next cell |
| Arrows, Enter | `CellGrid` (timesheet) | Move between cells |
| ←/→ | A focused column edge | Narrower/wider by 16px |

No other single-key or global shortcuts; approving or rejecting never has a key. Every action stays reachable by Tab and Enter, with the focus ring visible.

## Do / Don't

```tsx
// Do
<Button variant="subtle" tone="danger" onClick={() => void remove()}>{t('hrm.calendar.delete')}</Button>  // asks inside remove()
<Button>{t('shared.document.action.submit')}</Button>                                                          // the one primary

// Don't
<Button tone="teal" variant="outline">…</Button>                // invented variant
<Button tone="danger" onClick={deleteNow}>…</Button>             // filled red outside a confirm dialog, no confirmation
<Select data={['draft', 'posted']} onChange={setStatus} />        // status changed by a dropdown
notifyUndo(t('…cancelled'), t('shared.undo'), uncancel)           // undo on a lifecycle action
```
