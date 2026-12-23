# Documents and shared features

Customers of a business-management suite expect, by default, features such as approval, attachments, discussion, print templates, Excel import/export and custom fields on every document type. These features are provided once by modules in `core/` (`record`, `approval`, `attachment`, `discussion`, `notification`, `printing`, `dataio`; custom fields come later). Business modules only declare that they use them; they do not rebuild them.

## Record types

A module registers its record types with `record` at initialisation (see [backend.md](./backend.md#module-shape)):

- **Type code**: `<product>.<type>`, for example `sales.order`, `hrm.employee` (`record.Register` refuses any other shape, so the product gate always applies).
- **Kind**: *document* (has a number, a date and a lifecycle) or *master data* (no lifecycle).
- **Number prefix** (`NumberPrefix`), for documents: document numbers have the form `<PREFIX>-YYYY-NNNNN`, for example `NP-2026-00001`. Each type counts its own numbers, so no two types share a prefix.
- **Approval fields**, for documents: a short list (at most about 5) of fields used in approval conditions. Each field has a key, a kind (number, choice list, org unit, set (the distinct catalogue ids a document's lines reference, picked by search, e.g. the items of a quotation)) and a translation key for its label. For example, the leave request declares `days` and `leave_type`.
- **Callbacks**:
  - the **permission declaration**: the permission that grants each action (`view`, `edit`, `post`, `cancel`, `export`, `print`, `view_files`, `attach`, and `create`, `import` before a record exists). `export` and `print` default to `view`'s permission, `post`, `cancel` and `create` to `edit`'s; an undeclared `view_files`, `attach` or `import` means the type has none. `record.Can(ctx, type, id, action)` answers from it: the record's type must match, the permission must hold at the record's org unit (from `record.documents`; a catalog's **locate hook** returns it), then the product gate. Two optional hooks: a **relation grant** that grants a declared action to users related to the record (the employee's own account, their managers), and a **refine hook** that may only narrow an answer (a contract's files also need `hrm.salary.view`). There is no hand-written `Can`. Registration panics at startup on an inconsistent declaration: no `view` permission, a permission no role of the type's product grants, a document without a delete hook or with a number prefix another type uses, or a catalog with document-only fields (number prefix, approval fields, `OnTransition`, `BeforeSubmit`, `Approvers`) or without a locate hook.;
  - a delete hook (`OnDelete`), for documents: deletes the module's own rows when a draft is deleted through the core route;
  - fetch the data for printing and export;
  - `OnTransition`, for documents: the module's work when the document changes status (see below);
  - `BeforeSubmit(ctx, doc)`, optional: runs when a `draft` document is submitted, before the approval gate is asked; if it returns an error the document stays `draft` (for example, a payroll whose source data has changed);
  - `Approvers(ctx, ref, level)`, optional: returns the approvers for a step of kind "by module" (see Approval below);
  - `Subjects(ctx, id)`, optional: the users the document is about (for example, the employee requesting leave); like the submitter, they may never approve that document.

Every shared feature attaches to a record through the pair `(doc_type, doc_id)`, with no foreign key to the module's tables. Core modules do not know the business tables, and always ask `record.Can`, answered from the type's declaration, before showing attachments, discussion or history, or allowing printing and export.

Each record type belongs to the product of the module that registers it. Every core shared route that touches a record (attachments, discussion, history, export, approval actions) goes through the same product gate as the module's own routes, by action class, except that `Shared` types are never product-gated (approval and printing included) ([platform.md](./platform.md#enabled-products)). When the product is disabled: viewing history, downloading attachments and exporting still work; commenting, uploading attachments and approving do not.

### Attachments and discussion


- `attachment` and `discussion` apply to every record type, both documents and master data. If a record cannot be viewed, every route returns not found, even when the id is guessed correctly.
- **Attachments** need two separate declared actions: `view_files` (read class: list, download) and `attach` (write class: add, delete other people's files). A record type uses `view_files` to require an extra permission, for example the contract requires `hrm.salary.view`. The uploader can delete their own files. Each listing and download re-checks the current permissions.
- **Discussion** uses `view` to read, and `view` plus the write-class product gate to comment. Comments cannot be edited or deleted.
- `cancelled` documents: read-only. A locked period does not block attachments and comments, because they do not change figures; they also do not increase `version`.
- Deleting a draft: `record`'s `Deleted` hook deletes the attachments and discussion in the same transaction; files on disk are deleted later by `attachment`'s cleanup pass.
- Every attachment add, delete and download, and every comment, writes audit on the record.

### Permissions

- `record`'s `Create`, `Edit`, `Delete` and `Transition` check permission themselves (below), so the module does not re-check them in the service. `Create` checks the declared `create` permission at the header's org unit, or the relation grant when the module names the new document's subject and the actor is that subject (an employee creating their own leave request).
- **Every API that returns one document (a detail response) includes `allowed_actions`**; list rows carry none until a row action needs it. It is computed by one `record` call from the permission declaration, the status, the period lock, the submitter and the product gate: `edit`, `delete`, `submit` when `draft`; `withdraw` when `pending_approval` (submitter only); `cancel` when `posted`; `print` when the type has a print template, `export` when it has an export; plus the extras the module passes in for actions only it knows (the quotation's `create_order`). A document dated in a locked period, or belonging to a disabled product, has no write actions. A held document (below) keeps only `print` and `export`. The frontend only renders buttons from this list and never derives it itself ([frontend.md](./frontend.md#permissions-the-frontend-computes-nothing)).
- Approval permission is decided by `approval`'s rules; the approver must still have `view`.
- **Sensitive fields** have their own view permission ([platform.md](./platform.md#personal-data)). Permission to view a document does not mean being able to see the values of its sensitive fields, including old values: the audit log stores sensitive field values encrypted, and the timeline always masks sensitive field values, for every user.
- **Reads using cross-schema joins**: the reading module is responsible for filtering by the user's permission scope, and must not select another module's sensitive columns. Sensitive columns are read only through the owning module's service.
- **Exporting data** with sensitive columns requires the permission to view that field. The export file is a temporary file with an expiry, and every export writes audit.

### Jobs: moving to the background does not raise permissions

- **System jobs** are the job kinds listed explicitly in code (registered with `platform.AddWorker` as system jobs): for example posting reconciliation, leave accrual, overdue approvals, notification email, temporary file cleanup, River maintenance. These jobs run as the system actor and skip `Can`.
- **Jobs on behalf of a user** are the default for every other job: import/export, bulk operations, and anything a user clicks that then runs in the background. The payload carries the requester's id. The worker runs with that same user as actor, and at run time re-checks `Can`, `Scope`, the sensitive-field view permission and the product gate for the job's class (export still runs when the product is disabled, import does not), instead of reusing the checks made when the job was created. If a permission is revoked while the job is waiting, the job fails with a permission error and reports back to the requester.

## Document lifecycle


### `record` status: in effect and editable

`record` keeps a table `record.documents (id, doc_type, number, status, version, date, legal_entity_id, org_unit_id, amount, fields, approval_ticket, submitted_by)`. The module's table reuses this `id` as the primary key of the document row. This is the source of truth for a document's status, date and legal entity. The status here only answers two questions: is the document in effect yet, and can it still be edited.

| Status | In effect | Editable |
| --- | --- | --- |
| `draft` | Not yet | Yes |
| `pending_approval` | Not yet | No |
| `posted` | Yes | No |
| `cancelled` | No longer | No |

Valid transitions, fixed for every document type:

```
draft ──► posted ──► cancelled
  │ ▲        ▲
  ▼ │        │
pending_approval   (approved → posted; rejected or withdrawn → draft)
```

A `draft` can be deleted, not cancelled. To change a `posted` document, cancel it or issue an adjusting document. Modules do not add statuses to this table.

### Progress status: owned by the module

Business progress (partly delivered, fully paid, in production…) is kept by the module that owns the document, in its own table, with its own names and meanings: for example `sales.orders.delivery_status`, `sales.orders.payment_status`. These statuses may change after the document is `posted`, because they are usually caused by other documents (goods issues, receipts). Two limits:

- Do not use the names `draft`, `posted`, `cancelled` or `pending_approval`.
- They do not decide whether the document is editable; only `record` decides that.

### `record` functions

Modules call the following functions **inside the service's transaction, before writing their own tables**.

**Lock order, the same for every operation:**

1. The legal entity's row in `record.period_locks (legal_entity_id, locked_until)`: every document write takes `FOR SHARE`; only the operation that moves the lock date takes `FOR UPDATE`.
2. The document's row in `record.documents`: `FOR UPDATE`. `Create` has no document row yet: it locks the `numbering` counter row (`FOR UPDATE`), then inserts the document row.
3. When the transition moves stock: the `item.items` rows of the moved items (`FOR SHARE`, sorted by id, so tracking cannot change under the moves), then `stock.serials` rows (`FOR UPDATE`, sorted by id), then `stock.balances` rows (`FOR UPDATE`, sorted by warehouse, item, lot, serial), then the legal entity's `stock.costs` rows of those items (`FOR UPDATE`, sorted by item), where moves are valued. New lots and serials are created in (item, code) order before the `stock.serials` locks.
4. Only then the other rows the module locks in `OnTransition` (for example, the leave balance).

The lock date is always read from the row just locked in step 1, never earlier. Document writes for the same legal entity do not block each other (both are `FOR SHARE`). Thanks to the lock in step 2, operations on the same document run one after another.

`Create` with a `request_id` first takes a transaction advisory lock on that key, before every lock above and before `iam.ShareTree`, so a retried twin waits for the first to commit and then finds its document. This adds no cycle: a transaction takes it once, as its first lock (no caller locks anything before `Create`; one that does, like making an order from a quotation, passes no `request_id`), so a transaction waiting for it holds nothing another one waits for.

`Create` and `Edit` read the legal entity of the org unit only after `iam.ShareTree` (a `SHARE` lock on `iam.org_units`, which tree writes conflict with), so a concurrent move of the unit to another legal entity either finishes first or waits. Tree writes take no document or period lock, so this lock adds no cycle to the order above.

A document's legal entity cannot change after `Create`, so each operation locks exactly one row in step 1.

A module (core or product) whose write depends on a document's state, without changing that document, calls `record.Lock(ctx, ref)`: this function takes the step 1 and step 2 locks and returns the document, with no further checks, so the caller first checks the actor may view it. For example, `approval` calls it before locking its row in `approval.instances`, and Sales locks a quotation before returning its live order or making one. A change to a document's header goes through `Edit`; a change to a draft's child rows only goes through `Touch`, which takes the same locks, checks as `Edit` and increases `version`. A write that depends on another document and must not proceed while that document awaits approval calls `record.LockToDepend(ctx, ref)` instead: the same locks as `Lock`, but refused with `awaiting_approval` while `ref` is held (for example, creating an order from a quotation that waits for `cancel`).

**Each transaction writes exactly one document.** Bulk operations (approving many requests, importing many documents) are jobs that process one document at a time, one transaction per document. As a result, a transaction never locks two rows at the same step, and no lock-ordering convention between documents is needed.

**The document number** is assigned in `Create`, from the `numbering` counter for the fixed scope `(doc_type, legal_entity_id, year of the document date)`, in the form `<PREFIX>-YYYY-NNNNN`. The counter increases in the same transaction, so a rollback does not lose a number; only deleting a draft leaves a gap. A document type that requires gapless numbers (for example, invoices) settles its own numbering in the owning module.

| Function | Checks | Effect |
| --- | --- | --- |
| `Create(ctx, type, header)` | Declared `create` permission, product gate, period lock on the date | Assigns the number, inserts a `draft` row, `version = 1`, returns the id. With a `request_id` already used by the same user, returns that document instead |
| `Edit(ctx, ref, version, header)` | `Can(edit)`; status `draft`; `version` matches; period lock on **both the old and the new date**; legal entity unchanged (if changed: error `legal_entity_changed`) | Updates the header, increases `version` |
| `Delete(ctx, ref, version)` | as `Edit` | Deletes the row |
| `Transition(ctx, ref, version, to)` | `Can(post/cancel)`; valid transition; `version` matches; period lock | See below |

Before sending, the frontend asks what it will do, so its buttons never promise an approval nobody gives: `GET /documents/{type}/{id}/approval` answers `send_needs_approval` for a draft, by resolving the rule on the saved values, and `GET /documents/{type}/submission` answers for a type before a document exists: whether the actor may send one, and whether that is approved `never`, `sometimes` or `always`. Both only inform; `Transition` decides, and its response carries the status reached.

`header` holds the date, org unit, amount and the values of the declared approval fields. The module does not pass the legal entity: `record` derives it from the org unit (`iam.LegalEntityOf`). `record` checks that values have the right kind, rejects undeclared fields, then stores them in the `fields` column (jsonb). `version` is sent by the client and is the version the user is looking at. If it does not match, a conflict error is returned and the user must reload the document.

`Transition` runs in this order:

1. The checks in the table above, based on data read from `record.documents`, not on data passed in by the module. When submitting a `draft` document, it also calls `BeforeSubmit` if the type declares it; on error the document stays `draft`.
2. Ask the approval gate. If approval is needed, move to `pending_approval` and stop.
3. Write the new status, increase `version`, write the audit log.
4. Call the document type's `OnTransition`, in the same transaction. The module does its work here (deducting stock, writing business lines…). An error in `OnTransition` rolls back the whole transition; this is intended.

Step 2 only moves the document to `pending_approval` for `post`: submitting is the sole action that changes status while approval is pending. Any other gated action — `cancel`, or a module's own document action — does not change status or `version` at all; instead it **holds** the document (below).

Because of the row lock and the `version` check, if two requests post the same document, only one of them runs `OnTransition`. The other gets a conflict error.

**The approval gate** is an interface defined by `record` in its `hooks.go`; `approval` is the adapter, and `internal/app` wires them. `record` does not import `approval`.

Each submission is a separate **approval instance**, with an id:

- When the gate answers "approval needed", `approval` creates an approval instance (`approval.instances`), records the submitted `version`, and returns the id. `record` stores this id in `record.documents.approval_ticket`.
- **Withdrawn** (by the submitter, needs `Can(post)`, the right that sent it) or **rejected**: the document returns to `draft`, `approval_ticket` is cleared, `version` increases, and that approval instance is closed. On rejection, `approval` calls `record.Reject(ctx, ref, ticket, version)`, with the same checks as `CompleteApproval` below.
- **Completed**: when the last approval step is approved, `approval` calls `record.CompleteApproval(ctx, ref, ticket, version)` (`version` is the version at submission), in the same transaction that writes the approval decision. `record` locks in the order above and checks, then runs steps 3 and 4 of `Transition`. This step does not call `Can(post)`, because approval permission is decided by `approval`'s rules. On failure, handling depends on the kind of error:

  | Kind of error | Example | Handling |
  | --- | --- | --- |
  | The approval instance is stale | The document is no longer `pending_approval`; `ticket` does not match; `version` differs from the submitted `version` | Reject and **close** that approval instance |
  | Any other error | Period lock; an error in `OnTransition` (not enough leave days, payroll sources changed); a DB error | **Full rollback**: the last-step approval decision is not written, the approval instance stays open at the last step, the document stays `pending_approval`. The approver gets the error code |

  After an error of the second kind, the approver can approve again once the conditions are met, or reject; the submitter can withdraw to edit.
- Each step-level approval action in `approval` also checks that the approval instance is still open. A late approval action on an old submission is rejected, even when the document is waiting for approval on a new submission.

**Holding a document for an action other than `post`.** A module calls `record.Request(ctx, ref, action, params)` inside its own transaction, after its own checks and before running the action. The gate's `Hold` method resolves the rule for `(doc_type, action)` and, if one applies, opens an approval instance recording the action, its params and the document's current `version`, the same way `Submit` does for `post`; `Request` then returns `held = true` and the caller stops without writing its own tables. At most one request is open per document at a time, backed by a partial unique index on `approval.instances`, so a second request on an already-held document fails with `awaiting_approval`.

While a document is held, every write refuses with `awaiting_approval`: `Edit`, `Touch`, `Delete`, `Transition`, `Request` itself, and `LockToDepend` for a dependent write from another document. `Lock` and `LockOpen` (used by attachments and discussion) still work, so a held document stays readable and discussable, like a `pending_approval` one. `allowed_actions` on a held document keeps only `print` and `export`.

Completion runs the action instead of a status transition. When the last step of a held request is approved, `approval` calls `record.CompleteAction(ctx, ref, ticket)`, in the same transaction as the decision. `record` locks in the usual order, asks the gate's `HeldBy` to confirm the ticket and the document's current `version` still match the hold, checks the period lock, then runs the action as the submitter: `cancel` re-checks `Can(cancel)` and applies the transition; a module action calls the document type's `ModuleActions[name]`, which re-runs its own checks. A failing re-check is handled exactly like a failing `CompleteApproval`: full rollback, the request stays open, and the approver can reject or the submitter can withdraw.

Rejecting or withdrawing such a request closes the instance only, writing no document. The submitter withdraws through `POST /approvals/{id}/withdraw`. Rules for actions other than `post` are keyed by `(doc_type, action)`, the same as `post`; the HTTP API for configuring and listing them takes `?action=`, defaulting to `post`.

**Period lock:** each legal entity has a lock date. Documents dated on or before the lock date cannot be created, edited, deleted or transitioned. The period lock applies even when the tenant does not use the accounting product.

Moving the lock date: `record` takes `FOR UPDATE` on the legal entity's row, checks for documents pending approval (below), then writes the new date, all in one transaction. `FOR UPDATE` must wait for every transaction holding `FOR SHARE` on that row, and blocks new transactions until it commits. Consequences:

- A document operation that started earlier commits first; the period lock checks see its result.
- A document operation that starts later waits for the period lock to commit, then reads the new lock date and is rejected if the document falls in the newly locked period.

`record` calls `BeforeLock(legal_entity, date)` so other modules can refuse a period lock; `accounting` implements it, and only while the accounting product is enabled (see Posting).

**No period lock while documents are pending approval, or held by a request.** `record` itself refuses to move the lock date if the part of the period about to be locked still contains `pending_approval` documents, or documents held by an open request for any other action (the gate's `HeldInPeriod`), and lists them. If the lock were allowed, these documents would be stuck: the request could never complete, since completion itself checks the period. This check runs while holding `FOR UPDATE` on the legal entity's row, so no document can move to `pending_approval`, or become held, in that period between the check and the commit.

**Approvers by module** (`Approvers`):

- `approval` defines the interface; record types that need it implement it. `approval` knows nothing about "direct manager" or any other business relationship.
- Signature: `Approvers(ctx, ref, level) ([]int64, error)`. `level = 1` is the nearest level (for example, the direct manager), `level = 2` is the level above that, and so on. The result depends only on the parameters, not on how many times it is called. A step passes when its approval count is reached.
- **Approvers are fixed when the step starts** and stored in the approval instance. A manager changing midway does not change the approvers of the open step.
- **No self-approval:** `approval` removes the submitter, the people in `Subjects` and people without `view` permission on the document from the result. If the list is still empty it calls again with `level + 1`, up to the number of levels declared in the rule (default 3).
- **No approver found:** the step goes to the fallback role declared in the rule (filtered the same way). If still nobody is left, the step cannot start and the operation (submitting, or approving the previous step) fails with the error `no_approver` (`ErrNoApprover`). Never auto-approve.
- **Reassigning the approver:** a person with the rule's fallback role can reassign the approver of the open step, for example when the approver has left the company. Each reassignment writes audit. The submitter can also withdraw and resubmit so the approvers are recomputed.

### Guarantees

No tool can statically check whether a module calls `record` before writing its own tables. Instead, `record` provides the `recordtest` contract suite, and every document type must pass it in CI. The suite checks that:

- editing a `posted` or `pending_approval` document through the service is rejected;
- editing a document dated in a locked period, or moving its date into a locked period, is rejected;
- two concurrent `post` calls run `OnTransition` only once;
- a stale `version` is rejected;
- an approval action on a withdrawn submission is rejected;
- a completed approval that fails because of an error in `OnTransition` leaves the document `pending_approval` and the approval instance open;
- the lock date cannot be moved while the period still has `pending_approval` documents;
- the lock date cannot be moved later while a product's `BeforeLock` hook (accounting: documents not yet in the ledger) lists documents in the period;
- document writes running concurrently with a period lock never leave a new document in the locked period.

## Shared features

| Feature | Scope | Deliberate limits |
| --- | --- | --- |
| **Approval** | A rule is an approval flow: approval steps in sequence, choose-one splits (amount tiers) and parallel splits (independent reasons), nested, each step with approvers and an approval and rejection count. Approvers are by role at an org unit, by a specific user, or **by module** (returned by the module through `Approvers`, for example the direct manager). Customers configure it themselves. A user may declare a **delegation**: for a range of dates another user votes for them at any step they are an approver of; one hop, one vote per person per step, and the delegate must still have `view` and must not be the submitter or a subject. Whoever records a delegation for someone else cannot name themself as the delegate. Any user may read the list of users to pick a delegate from. | No loops, scripts or free-form BPMN |
| **Attachments** | Files attached to a record. Metadata is stored in the DB; file contents are stored on disk, in `attachment`'s own directory | The file directory must be within backup scope. Write the file before writing the metadata. Files are deleted only by the cleanup job, when no longer referenced and older than the backup cycle, so a DB backup never points to a lost file |
| **Discussion and history** | Comments, mentions, a timeline of status changes and field changes (taken from the audit log, filtered by field view permission); a type's **history hook** adds the history of records it shows as its own (a customer's partner), each entry tagged with its `doc_type` and `doc_id` and shown only to who may view that record | No real-time chat |
| **Notifications** | In-app notifications (approval needed, mentioned). Email goes through the `notification.email` job; other channels (Zalo) are not built | — |
| **Print templates** | Each record type that prints has a template shipped with the module: versioned layouts in code, and named text blocks customers can edit, stored in the DB. A posted document's print data is frozen when it is posted and its template is pinned at the first print | Templates only display data, they do not run code; customers cannot change the layout |
| **Excel import/export** | The module declares the columns. `dataio` handles reading, writing, validating data and reporting errors per row. Imported data is always written through the owning module's service | — |
| **Custom fields** (not built) | Planned: field definitions (record type, key, kind, label, required, choice list) are stored by `customfield`. Values are stored in a `custom jsonb` column on the module's table (the module adds this column if it wants to support them). Custom fields appear on forms, lists, filters, print templates and import/export | Customers cannot create new tables or record types |

Each feature is only built when the first module needs it. But once built, it must be built for every record type to share, not just for one module.

## Posting

Accounting is an **optional product**. Tenants that do not enable accounting can still use every other product in full.

- Business modules never write to the general ledger and know nothing about accounting accounts. For each document, a module only describes **business lines**: line kind (revenue, cost of goods sold, tax, payment…), amount, counterparty, org unit.
- **Business lines are data, captured exactly once.** The `internal/shared/posting` module owns the `posting.lines` table and the line kinds. In `OnTransition` to `posted`, the module calls `posting.Record(ctx, ref, lines)` with the figures at that moment (cost of goods sold, tax rate…); the lines take the legal entity and date from the document. A document has at most one unvoided recording (a unique index on `posting.recordings`), so a second `Record` before `Void` fails with `posting_already_recorded` and lines are never doubled. On moving to `cancelled`, the module calls `posting.Void(ctx, ref)`: this marks the lines as voided, without deleting them. Both run in the status transition's transaction, so for document types that produce business lines, a `posted` document always has business lines. The record type does not declare this to `record`; the owning module calls `posting` itself. Document types that produce no business lines (leave requests, contracts…) do not call `posting`. Stock moves follow the same pattern: `stock.Record(ctx, ref, moves)` in `OnTransition` to `posted`, `stock.Void(ctx, ref)` on `cancelled`, both in the transition's transaction.
- **Business lines contain no sensitive data tied to an individual.** `posting.lines` and the general ledger are not encrypted, and accounting reads them with SQL. The module must aggregate such lines, for example salaries payable aggregated by department. Per-person detail stays in the owning module's tables, encrypted.
- Business lines are written even when the tenant has no accounting. `record` knows nothing about posting.
- `posting` exposes the hook `posting.Hooks{OnChanged func(ctx, ref) error}`, which runs in the transaction that wrote or voided the lines; a `nil` hook is a no-op. `accounting` (in `modules/`, only running when the accounting product is enabled) implements the hook by enqueueing a `(doc_type, doc_id)` job in the same transaction. The hook is always wired and does nothing while the accounting product is disabled.
- **Account mapping** (from line kind to account and side) is done by `accounting` using configurable rules. The generic core ships no defaults; defaults following Circular 133 and Circular 99 come from chart templates applied once to a tenant.

### Posting jobs: reconcile, do not replay

A job carries no change content, only `(doc_type, doc_id)`. The worker always brings the general ledger in line with the **current state** of `posting.lines`:

1. Take `FOR SHARE` on the legal entity's period-lock row (the same lock order as `record`), then the source document's row in `record.documents` (`FOR UPDATE`), the legal entity's start row (`FOR SHARE`), the document's row in `accounting`'s tracking table (`FOR UPDATE`) and the accounts the entry uses (`FOR SHARE`, sorted by id). Never write journal entries into a locked period, except entries the ledger lacks for a document (its first posting, or the reversal of a document cancelled) when the period was locked while accounting was off.
2. Read the current `posting.lines`. If they are in effect, ensure exactly the matching journal entries exist; if voided, ensure a reversing entry exists (dated with the original document, linked to the entry it reverses; the original is never removed). If already in line, do nothing.

So job order does not matter. If the cancellation's job runs before the posting's job, the cancellation job has already brought the ledger to the "cancelled" state (nothing is written for a document that never reached the ledger), and the posting job that runs later finds the ledger already in line and does nothing. A failed job retries; running it any number of times gives the same result.

### Period lock and re-posting

- **No period lock while documents are not yet posted to the ledger.** `accounting` implements `BeforeLock` (added to `record` at the same time), and refuses to move the lock date if the period still has documents whose `posting.lines` do not match the general ledger (a job waiting or failing). An admin screen lists those documents.
- **A locked period is never re-posted.** Changing account mapping rules does not affect existing journal entries. Re-posting a date range is not built; the accountant corrects the ledger with manual journal entries.
- **Tenants that enable accounting later:** each legal entity has an accounting start date, which can be set or changed only while it has no ledger entry. A start date on or before the legal entity's lock date is refused (`start_date_in_locked_period`) while a document with business lines is dated between it and the lock date, since those documents would become pending inside the locked period. Tenants enabling accounting on locked history set the start date after the lock date and enter opening balances as a manual journal entry. Documents dated on or after the start date with no ledger record count as pending and enter through "post pending", without calling the business modules again. So the only way a first posting or a reversal lands in a locked period is a period locked while accounting was off.
- The general ledger is kept separately per legal entity (see [backend.md](./backend.md#org-units)).

## Sample flow: leave and payroll

This flow validates the core with the first product. Every step must be covered by `recordtest`, `hrm`'s tests and the frontend–API end-to-end tests ([techstack.md](./techstack.md#testing-and-quality)).

Setting: legal entity C, department P, employee E with a leave balance of 12 days. Approval rule: every leave request needs approval by the head of department P.

| # | Action | What happens |
| --- | --- | --- |
| 1 | E creates a 2-day leave request from 10/03 | `hrm` opens a transaction → `record.Create`: `FOR SHARE` on C's period-lock row, checks the date 10/03 → writes `hrm.leave_requests`. `draft`, `version = 1` |
| 2 | E edits it to 3 days; another tab of E also edits it, sending `version = 1` | The first succeeds, `version = 2`. The second waits for the row lock, sees `version = 2` → conflict error |
| 3 | E submits for approval | `Transition(→posted)` → the gate creates approval instance I1 with `version = 2` → `pending_approval`, `approval_ticket = I1`. From here on every edit is rejected |
| 4 | E withdraws, edits it to 5 days, resubmits | Back to `draft`, I1 closed, `version = 3` → edit, `version = 4` → submit: approval instance I2 with `version = 4` |
| 5 | The head of department clicks approve on an old screen for I1 | `approval` sees I1 is closed → rejected. Even if it slipped through, `record.CompleteApproval` sees the ticket does not match I2 → rejected |
| 6 | The head and deputy head of department both approve I2 | The first: `posted`, `OnTransition` locks the leave balance row, 12 → 7. The second waits for the row lock, sees `posted` → error. The leave balance is deducted only once |
| 7 | Another 8-day leave request of E is approved at the same time | `OnTransition` waits for the leave balance row lock, sees 7 left → non-negative constraint → rollback. The request stays pending approval; the approver gets the error "Không đủ ngày phép" ("not enough leave days") |
| 8 | HR imports P's March timesheet from Excel | Job on behalf of a user: runs with HR as actor, re-checks permissions at run time. Timesheet `draft` → approved → `posted` |
| 9 | Prepare C's March payroll | Needs a `posted` timesheet for every org unit with employees in the payroll. Captures the inputs together with the version of each source document. `draft` |
| 10 | A March overtime request is approved afterwards | Opening the payroll: warning "Dữ liệu nguồn đã thay đổi" ("source data has changed"). Submitting is rejected until the user clicks "Tính lại" ("Recalculate") |
| 11 | Recalculate, submit, approve | `posted` → `OnTransition`: `posting.Record` with lines aggregated by department, with no per-person amounts → posting reconciliation job |
| 11' | After the payroll is `posted`, the head of department approves another March overtime request | The overtime request's `OnTransition` sees the March pay period is closed → rollback. The request stays pending approval, the approval instance stays open; the approver gets the error `payroll_period_closed` |
| 12 | Accounting locks March at the same moment HR cancels a March leave request | If the cancellation gets the lock first: the period lock waits for the cancellation to commit, then checks and writes the lock date. If the period lock gets the lock first: the cancellation waits, then reads the new lock date → rejected |
| 12' | Accounting locks March while the overtime request from step 11' is still pending approval | Rejected, with the list of documents pending approval in the period. The submitter withdraws or the approver rejects first, then the lock goes through |
| 13 | HR tries to cancel the March timesheet | Rejected: the period is locked, and the timesheet is referenced by a `posted` payroll |

## Adding a document type

The rules above, in the order to apply them. Each step ends on what makes it done.

1. **Specify.** From this document and the product doc, state for the type: what `posted` means, the date used for the period lock, any date range for module-level locks, its approval fields (at most about five, typed), its `OnTransition` effects, and whether it posts.
2. **Register.** Register the type with `record` ([Record types](#record-types)): kind, product, `NumberPrefix`, approval fields, `Perms` (at least `View`; `Edit` covers `post`, `cancel` and `create` unless declared apart), `OnDelete` (deletes the module's rows of a deleted draft) and `OnTransition`; when needed `Grant` (users related to the record; `SubjectCreates` lets the subject named in `Create`'s header create), `Refine` (only narrows), `HistoryFrom` (records whose history shows in its own), `BeforeSubmit`, `Approvers` and `Subjects`. A type that takes attachments declares `ViewFiles` and `Attach` ([Attachments and discussion](#attachments-and-discussion)). Registration panics on a declaration without `View`, a permission no role of the product grants, or a missing `OnDelete`. Done when the type appears in `record`'s registry at startup.
3. **Write path.** Every service write calls `record.Create`, `Edit` or `Transition` first, inside the same `platform.InTx`, then writes the module's tables, taking module rows after the `record` rows in the [lock order](#record-functions). Drafts are deleted only through `DELETE /documents/{type}/{id}`, which calls `OnDelete`; the module has no delete route. `record.Create` checks `create`, so the module does not check it again. A module-owned progress status changes only through one transition function and has a `CHECK` ([Progress status](#progress-status-owned-by-the-module)). Done when every write has a preceding `record` call in the same transaction and tests cover each forbidden progress transition.
4. **Posting.** A type that produces business lines calls `posting.Record` on `posted` and `posting.Void` on `cancelled` inside `OnTransition`, with per-person sensitive amounts aggregated first ([Posting](#posting)).
5. **API.** Every response returning the document includes `allowed_actions` from `record.Actions` (with the module's own extra actions); the list is a `data.List` over a `-- data:base` query, scoped by the document's `org_unit_id` through `iam.DataScope`, with `create` and `import` from `record.TypeActions`; document lines are written in one `unnest` statement; failures return stable error codes with parameters. Done when handler tests assert `allowed_actions` for each status.
6. **Prove it.** Run `recordtest` for the type ([Guarantees](#guarantees)) and test the module's own concurrent cases (two approvals racing on the same balance row). Done when `make test` is green.
7. **Frontend.** Add the type to the area manifest's `recordTypes` with `path`, `invalidate` and, when it goes through approval, `preview`; status label overrides go under `<doc_type>.status.*` in the area's `meta` translations. The page is a `DocumentPage` ([frontend.md](./frontend.md#adding-a-screen)). Done when the document opens from the approval inbox and approving it refreshes every query in `invalidate`.
8. **Name it.** Add the type and any new status meaning to [CONTEXT.md](../CONTEXT.md).
