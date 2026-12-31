# HRM product

Human resources management: employee profiles, contracts, leave and overtime, timekeeping, payroll. HRM is the first product, and every core capability is proven by an HRM flow ([backend.md](../docs/backend.md#layers)). Terminology is in the HRM section of [CONTEXT.md](../CONTEXT.md#hrm).

## Scope

| In the first release | Not yet |
| --- | --- |
| Employee profiles, dependants | Recruitment, performance review, training |
| Employment contracts and addenda | Salary payment through banks |
| Leave requests, leave balances, overtime requests | Direct time clock connection (a clock's exported file is imported) |
| Timesheets: manual entry, Excel import, or filled from shifts and punches | Electronic social insurance (BHXH) filing |
| Payroll: salary, social insurance (BHXH), health insurance (BHYT), unemployment insurance (BHTN), personal income tax (PIT, thuế TNCN) | Pay periods other than the calendar month |

## Module

A single module `internal/modules/hrm`, schema `hrm`, belonging to the `hrm` product. It is not split into several modules: all four parts share employees and pay periods. If it were split, then, because modules in `modules/` may not import each other, payroll would have to call timekeeping through an interface. Split only when another product needs one part on its own. Then apply the "promote an entity to shared" rule ([backend.md](../docs/backend.md#data-ownership)), e.g. employees move to `shared/`. Inside it, `pay` and `localisation/vn` are packages of their own ([Payroll engine](#payroll-engine)).

### Dependencies

- **Dependency on other products:** none.
- **Used directly:** `iam` (users, org tree, `Scope`), `record`, `setting`, `audit`, `dataio`, `shared/posting`. `numbering` issues employee codes (series `hrm.employee`); `approval` and document numbers work only through `record`.
- **Hooks emitted:** none yet. The first hook may be "employee terminated", but it is added only when another module needs to react.

## Entities

| Table | Meaning |
| --- | --- |
| `hrm.persons` | Who the profiles are of (see [One person, several jobs](#one-person-several-jobs)) |
| `hrm.employees` | Employee profile, one for each job; `person_id` is whose. Optional link to `iam.users.id`: an employee with an account submits their own requests; one without has HR enter them on their behalf. `org_unit_id` is the department; `manager_id` is the direct manager |
| `hrm.job_titles` | Job titles, tenant-wide; `hrm.employees.job_title_id` is an employee's, optional. Managed with tenant-wide `hrm.job_title.manage` (role `hr`); a retired one cannot be given again, and who has it keeps it |
| `hrm.work_history` | Each employee's org unit, job title and manager over time (see [Work history](#work-history)) |
| `hrm.dependents` | Dependants for the family deduction (giảm trừ gia cảnh) |
| `hrm.employee_facts` | What an employee states for insurance and tax that no document tells: nationality, a pension, insurance paid elsewhere. Encrypted, never edited |
| `hrm.contract_types` | Contract types, with a fixed-term flag and what they are by law |
| `hrm.contracts` | Employment contracts and addenda: type, term, salary, allowances |
| `hrm.leave_types` | Leave types, with a deducts-from-balance flag, a company-paid flag, an optional cap on the days of one request and an attachment-required flag |
| `hrm.leave_requests` | Leave requests |
| `hrm.leave_balances` | Leave balances per employee and year |
| `hrm.overtime_requests` | Overtime requests |
| `hrm.timesheets`, `hrm.timesheet_lines` | Timesheets per pay period and org unit, or of one employee who leaves (`employee_id`, [Leaving payments](#leaving-payments)) |
| `hrm.shift_types` | Kinds of shift, tenant-wide; `hrm.employees.shift_type_id` is an employee's default shift and `attendance_code` their ID on the time clock |
| `hrm.shift_days` | One employee's shift on one date, overriding the default; null is no shift |
| `hrm.punches` | Clock-ins and clock-outs: source (`web`, `manual`, `import`), and for `web` the client address and user agent |
| `hrm.punch_networks` | Per legal entity, the networks web clock-ins must come from; none: anywhere |
| `hrm.pay_day_rules`, `hrm.pay_days` | When a legal entity pays each period: rules in versions, and days of their own for single periods (see [Pay calendar](#pay-calendar)) |
| `hrm.payroll_locks` | One row per legal entity, used only for locking (see [Payroll lock](#payroll-lock)) |
| `hrm.payroll_periods` | Pay periods per legal entity, with `posted_payroll_id`: the monthly payroll currently in effect for the period |
| `hrm.own_timesheets` | Who is on timesheets of their own in a month, whatever became of the one they had |
| `hrm.payroll_settlements` | Whose period a closed [leaving payment](#leaving-payments) has paid: one row per employee and period |
| `hrm.payrolls`, `hrm.payroll_lines`, `hrm.payroll_sources` | Payrolls per period and legal entity, with `kind` ([monthly, separate](#separate-payrolls) or [leaving](#leaving-payments)), `pay_date` (see [Pay date](#pay-date)), `inputs_hash` (see [Input snapshot](#input-snapshot)), `policy`, the rules it was computed with, and `headcount`, how many people it counted and what that made of the legal entity (encrypted); captured inputs; list of source documents with their versions |
| `hrm.payroll_openings`, `hrm.payroll_opening_pays`, `hrm.payroll_opening_people` | [Figures from before mmerp](#figures-from-before-mmerp) of a legal entity: its first period here; what each was paid in a month, by tax class; the insured salary and overtime hours carried over (amounts encrypted) |
| `hrm.payroll_adjustments` | Back-pay and clawback amounts on a draft payroll; amount and reason encrypted |
| `hrm.pay_components` | What the company pays beside contract and attendance (bonuses…): taxable or exempt, with the ground |
| `hrm.payroll_entries` | What an employee gets of a pay component on a payroll; amount and note encrypted |
| `hrm.policy_bundles` | The policy bundles payrolls were computed with, as shipped; never edited |
| `hrm.policy_changes` | A customer's own values of policy params, by date, over the bundle's ([Statutory policy](#statutory-policy)), with their basis, who proposed and who decided each. `hrm.legal_params`, which they replace, is no longer read |
| `hrm.legal_entity_facts` | What someone answered to a policy bundle's question about a legal entity, from a period on; never edited |
| `hrm.legal_entity_months` | What someone stated of a legal entity's month: how many people it insured, where no closed payroll tells, or that a closed payroll was put right outside; never edited, the latest row holds |
| `hrm.policy_reviews` | Decisions on policy bundles, approved or deferred; the bundle last approved is in force |
| `hrm.work_weeks`, `hrm.holidays` | Work calendar per legal entity: work-week versions; public holidays and substitute days off |
| `hrm.transfers` | Employee transfers: the whole new place (org unit, job title, manager), the one it replaces, reason; the effective date is the document's date |
| `hrm.terminations` | Terminations: employee, reason code, decision date, months in unemployment insurance and already paid, pension flag, handover; the termination date is the document's date (see [Termination](#termination-1)) |
| `hrm.pit_authorisations` | Who authorised which legal entity to finalise their PIT for a year, one per employee and year (see [Reports](#reports)) |

Departments and branches are nodes in the `iam` permission-scope tree, with `kind` `department` and `branch` respectively. Which department an employee belongs to, and who their direct manager is, are HRM business relations, independent of the permission-scope tree.

## Record types

| Type code | Kind | `posted` means | Date used for period lock | `OnTransition` | Approval fields |
| --- | --- | --- | --- | --- | --- |
| `hrm.employee` | master data | — | — | — | — |
| `hrm.contract` | document | Contract in effect | Effective date | Payroll period check | `contract_kind` |
| `hrm.leave_request` | document | Request granted | Leave start date | Deduct from leave balance (cancelling refunds it); payroll period check | `days`, `leave_type` |
| `hrm.overtime_request` | document | Overtime granted | Overtime date | Payroll period check | `hours`, `day_kind` |
| `hrm.timesheet` | document | Timesheet closed | `period_end` | Payroll period check | — |
| `hrm.payroll` | document | Payroll closed | `period_end`; a separate one: `pay_date` | Close the pay period, if monthly; `posting.Record` (cancelling runs `posting.Void` and reopens the period) | `kind` |
| `hrm.payroll_opening` | document | What was paid before mmerp is stated | The day it was entered | One in force per legal entity; refuses cancelling once a closed payroll stands on it | — |
| `hrm.transfer` | document | Transfer in force | Effective date | Payroll period check from the date on; write the work history and, once the date has come, the profile (cancelling takes it back) | — |
| `hrm.termination` | document | Termination in force | Termination date | Payroll period check from the earlier of the new and replaced dates on; set the employee's termination date (cancelling restores the one it replaced) | `reason` |

- Contracts, terminations and employee transfers print with a place for the employee and the company to sign: the place and date are left to fill in by hand, and the seal goes on the company's side. A document first printed before this existed keeps its earlier layout.
- Every document type uses approval and audit. Employee profiles use audit. Excel import/export through `dataio` currently covers: employee profile export and import (`hrm.employees`: the export's 23 columns are the import template; the employee code is the key, an empty cell keeps the current value, the job title is matched by name, ignoring case, and must already exist, a changed termination date, org unit, job title or manager on an existing employee is a row error (only a termination or a transfer changes them), sensitive columns are exported only on request and need `hrm.employee.sensitive`), timesheet import and export, payroll export, [bonuses and other pay](#bonuses-and-other-pay) import and export, [figures from before mmerp](#figures-from-before-mmerp) import and export, leave balance adjustment import, punch import from a time clock's file (`hrm.punch`).
- Discussion is available on every record type. Attachments are only on contracts, leave and overtime requests, terminations and employee transfers (any viewer of the document; it holds no amount) and employee profiles:

  | Type | View attachments | Add attachments |
  | --- | --- | --- |
  | Contract | View the contract, plus `hrm.salary.view` (scans show the salary) | Edit the contract (already includes `hrm.salary.view`), even when `posted` |
  | Leave request, overtime request | Same as viewing the request | The submitter, and HR who can edit the request |
  | Employee profile | View the profile, plus `hrm.employee.sensitive` (ID card scans contain sensitive fields) | Edit the profile, plus `hrm.employee.sensitive` |

- Numbering scope: per legal entity and year, separate for each document type. The number is assigned when the draft is created; deleting a draft leaves a gap. This is acceptable, because HRM documents do not require gap-free numbering.
- "Payroll period check" means rejecting if the document's **affected date range** overlaps a closed pay period (see [Payroll lock](#payroll-lock)).
- Only payrolls produce business lines.

## Approval

### Approval fields

| Document type | Fields |
| --- | --- |
| `hrm.leave_request` | `days` (number), `leave_type` (list: annual leave, sick leave, unpaid, statutory leave…) |
| `hrm.overtime_request` | `hours` (number), `day_kind` (list: working day, rest day, public holiday) |
| `hrm.contract` | `contract_kind` (list) |
| `hrm.termination` | `reason` (list: the termination reasons) |
| `hrm.payroll` | `kind` (list: monthly, separate, leaving) |

`day_kind` is entered by hand but must be the kind the legal entity's work calendar gives the date (a public holiday wins over a weekly day off), checked on save and again when the request goes into force; otherwise `overtime_day_kind_mismatch` names the right kind. Deriving it from the calendar comes later. Overtime requests record day-shift and night-shift hours separately; `hours` is their sum.

This lets tenants configure rules such as "leave over 3 days needs director approval" or "public-holiday overtime needs an extra approval step" ([documents.md](../docs/documents.md#shared-features)). HRM approval rules are configured inside the HRM area and need `hrm.approval.manage` (role `approval_admin`, grantable only tenant-wide) or `core.approval.manage`, both at tenant-wide scope.

### Direct manager

- The direct manager may not form a cycle: you cannot choose the employee themselves, or anyone under that employee (directly or indirectly). The manager picker does not list these people (`GET /hrm/employees?manager_of=<id>`); the backend still checks on save and returns `manager_cycle` with the name of the chosen person.
- `hrm` implements `Approvers` ([documents.md](../docs/documents.md#record-functions)) for leave requests and overtime requests (not for contracts and timesheets: approval rules for those two types go by role): `level = 1` returns the user of the direct manager, `level = 2` returns that person's manager, and so on up through `manager_id`.
- A manager without an account, or an employee without a manager: that step goes to the fallback role in the rule.
- An employee submits their own request and is themselves the manager for that step: `approval` excludes the submitter and moves up to the next level.

## Contracts

- A `posted` contract is not edited. Changing salary or terms means creating an **addendum**, which is also an `hrm.contract` pointing to the original contract.
- The contract in effect on a date is the `posted` original contract whose term contains that date; amounts come from the latest `posted` addendum whose effective date is no later than that date, or from the original contract if there is none.
- Contract amounts consist of salary, **salary allowances** (position, responsibility, hazard…: subject to insurance, included in the overtime hourly rate) and **benefits** (fuel, phone, meals, housing…: not included in the overtime hourly rate). Each benefit has a taxable or tax-exempt flag, and since December 2026 says whether insurance is due on it (`insured`): nothing is picked for the user (`contract_line_insured_required`), and one from before has none. Payrolls do not insure benefits yet, whatever it says. These are contract lines, not fixed columns, because each customer names its items differently.
- **Contract type** is master data entered by the tenant (fixed-term, indefinite-term, probation…), following the same pattern as leave types. A type has a **fixed-term** flag: an original contract of such a type must have an end date, one of an indefinite type must not. Its **category** says what it is by law, which its name does not: a labour contract (probation written in it included), a probation contract signed on its own, or a contract for services. Every type saved states it; one from before has none.
- A contract or addendum may say the work is **part-time**; none from before does.
- Category, part-time, `insured` and the statements below decide who joins which fund ([Who joins which fund](#who-joins-which-fund)), under the policy bundle that asks them.
- The company-wide contract list can filter contracts **expiring soon** (within the next 30 days), and has no money columns.
- An addendum carries **all** amounts, not just the changed ones; its effective date lies within the original contract's term, and it cannot change the end date (changing the term is a new contract). An addendum can only be approved once the original contract is `posted`; an original contract that still has a `posted` addendum cannot be cancelled.
- Two `posted` original contracts of the same employee may not have overlapping terms.
- The amounts are a single encrypted block in `hrm.contracts.terms`. Viewing needs the `payroll` role (permission `hrm.salary.view`); creating and editing contracts needs that permission too.

## Tax and insurance statements

- What decides who joins which fund and is not in a contract, a profile or a timesheet is stated by the employee and kept by HR in `hrm.employee_facts`, on the profile's tab "Thuế & bảo hiểm". The policy bundle says what to ask (its `facts` of a person or an employment), so a bundle waiting for approval can be prepared for already.
- A statement is never edited: a new one holds from its month on, the latest made winning for the same month. It never starts in a closed payroll period of the legal entity, nor before the month they were hired. It replaces the one its author read; another one since refuses it (`employee_fact_changed`).
- Until something is stated, the bundle says what counts: a plain meaning (Vietnamese, no pension), or an assumption to compute with.
- A statement keeps how it was asked. Under a bundle that asks otherwise it no longer counts and is shown as such.
- The whole statement, its note included, is sensitive: encrypted, read with `hrm.employee.sensitive`, every read audited; the audit log names the fact only inside its encrypted change, and the profile's history shows that one was made or read only to who may read them.
- A bundle may say that a statement lasts for a month, a quarter or a year (`lasts`): it holds to the end of the one its first month is in, is then shown as expired, and counts as not stated until made again.
- Rehired, someone keeps the statements about the person, not those about the job they left. With [several jobs](#one-person-several-jobs), a statement about the person holds for all of them, the latest one wherever it is written.
- For income tax the bundle asks three things: tax residence (not determined until stated), the commitment not to have 10% withheld for now (for a year), and the request to withhold from payments under the threshold too. What they change is under [Personal income tax](#personal-income-tax).

## Leave

- Leave balances are per employee and year, in `hrm.leave_balances`.
- A leave request starts and ends within the same year.
- The number of leave days is **computed** from the work calendar: the working days from the start date to the end date (neither a weekly rest day nor a public holiday, under the calendar in force for those dates), less half a day for "first day: afternoon only" (`start_half`) and for "last day: morning only" (`end_half`); a one-day request has a single "half day" flag. A range holding no working day is rejected (`leave_no_working_days`); both halves of a single working date are rejected (`leave_half_days`). A client may send the count it expects; it is refused with `leave_days_changed` (and the computed count) if it differs. Approval recomputes the count and refuses with `leave_days_changed` if the calendar has changed it since, so approved days never move. Requests saved before counts were computed keep their typed count, capped by the working days (`leave_days_exceed_working_days`).
- The day count is **allocated** across the working days of the range, in date order, at most one day per date, half a day on the first working date with `start_half` and on the last with `end_half`. Nothing is ever dropped, so the days deducted from the balance and the days paid are the same days.
- **A date holds at most one day of absence.** Approving a request is rejected with `leave_overlaps` if any of its dates would hold more than one day once the employee's other approved leave is counted; the error names the date and the other request. Only approved requests count, so two overlapping requests can both be submitted and the second one approved is rejected. Half days compose: a morning and an afternoon on the same date are allowed, a half day plus a full day are not. Detecting an overlap needs no morning/afternoon marker. The check runs in `OnTransition` with the employee row locked (`FOR UPDATE`), after the payroll period check and before the leave balance, so two simultaneous approvals cannot both pass.
- **Granting and adjusting leave balances:** HR grants or adjusts a balance when needed, per employee in the UI, or in bulk from Excel. This needs a dedicated permission, a reason is mandatory, and every adjustment is audited. An adjustment locks the same `leave_balances` row (`FOR UPDATE`) as a deduction, so it never interleaves with approving a leave request; an adjustment that would make the balance negative is rejected.
- **Accrual**: per legal entity, `hrm.leave_accrual` is `monthly` (default) or `manual` (HR grants, as before). Monthly, the system job `hrm.leave_accrual` (hourly and at start, catching up any missed month) credits each month on the 1st of the next: (12 + 1 per 5 full years since hire) / 12 per counted month (Labour Code 2019, Articles 113 and 114; Decree 145/2020, Article 66), the year's cumulative figure rounded down to a half day. A month counts when the employee is employed on at least half of its working days. Each decided month is a row of `hrm.leave_accruals` (0 days for an uncounted month), so no month is credited twice. Turning `monthly` on mid-year credits the year so far on top of any hand grant; turning it back to `manual` credits nothing more and removes nothing. After the termination date only months up to the termination month are credited.
- **Carry-over**: on 1 January last year's remaining days move into this year as **carried days**, lasting until the end of month `hrm.leave_carry_over_months` (`0`, `3` default, `6`, `12`) of the new year; `0` lapses them at once. Leave dated up to that date spends carried days first; leave dated later cannot spend them; what is left lapses when they expire. Carried days still left at the next new year lapse before the carry-over, which moves only that year's own days. A leaver's balance is neither carried past the year they left nor expired after they left; when a termination dated last year is entered after the carry-over, the next run moves the carried days back into the termination year, so its payroll pays them. The job writes nothing while HRM is disabled. Every credit, carry-over, expiry and reversal is audited on the employee.
- A `posted` leave request deducts from the leave balance in `OnTransition`; cancelling refunds it, carried days going back as carried while they last.
- Deducting locks the `leave_balances` row (`FOR UPDATE`), and the table has a non-negative constraint. Two requests approved at the same time cannot make the balance negative: the later one fails, stays pending approval, and the approver gets an "insufficient leave days" error.
- Only leave types that deduct from the balance (e.g. annual leave) touch the leave balance.
- Leave types also have a **company-paid** flag: annual leave has it; sick leave (paid by social insurance (BHXH), outside payroll) and unpaid leave do not. This flag decides whether a leave day counts as paid workdays.
- A leave type may cap the days of **one request** (`max_days`, e.g. 3 for one's own marriage under Article 115); a request over it is refused with `leave_days_exceed_type_max`, on entry and again on approval. A type may also require an attachment (e.g. a medical certificate for sick leave): a draft saves without files, but sending it, and approving it, are refused with `leave_attachment_required` while it has none.

## Work history

- `hrm.work_history` holds an employee's org unit, job title and direct manager over time. Everyone has a first entry, in force since they were hired; a later entry takes over on its `from_date`. The profile holds what is in force now. Entries made when the history was introduced start from the profile as it was then: earlier moves are not known.
- Only a transfer adds an entry or changes one (see [Employee transfer](#employee-transfer)). An entry from a transfer links to it for whoever may view that transfer.
- **The org unit at the end of a period has the employee for the whole period**: the timesheet grid, the attendance screen, fill from attendance, the overview's list of missing timesheets and the payroll all go by it, so a mid-month move never splits a month between two units.
- D02-LT shows the job title at the end of its month.
- `GET /hrm/employees/{id}/work-history` needs only the right to view the employee.

## Timekeeping

- Timesheets are per pay period and org unit; each unit has one non-cancelled timesheet per period, and someone who leaves may have [one of their own](#leaving-payments). A daily grid: each line is the actual days worked (0.5 or 1) by one employee on one day. Leave days come from leave requests, public holidays from the work calendar; the grid shades weekly rest days and public holidays.
- The timesheet warns, per cell, of entries the payroll treats differently from what they say, and refuses neither: work on a weekly day off or a holiday (`work_on_day_off`: not paid without an overtime request) and work on a day an approved leave request covers (`work_on_leave_day`: the leave takes the balance, the work earns nothing more). The payroll line carries `work_on_leave_day` too.
- Data sources are manual entry, Excel import through `dataio`, and **Fill from attendance** (below). Excel import is a job on behalf of the user: it runs with the importing user's permissions and re-checks them when it runs. The imported file replaces all lines of the draft timesheet; Excel export has the same layout, so it doubles as the template to fill in.
- A time clock is connected through its exported file (see [Shifts and attendance](#shifts-and-attendance)); a direct connection (e.g. a clock pushing over HTTP) waits for API keys and only ever writes punches.

### Shifts and attendance

Shifts and punches are plain data, not documents: payroll never reads them, so they need no approval and no payroll period check. They reach payroll only through a timesheet, when HR runs **Fill from attendance** on a draft and then submits it as usual.

- **Shift of a day**: the employee's shift day if there is one (possibly "no shift"), else their default shift.
- **Punches of a shift day**: those from 4 hours before the shift starts to 4 hours after it ends; each punch belongs to the first day whose window holds it. The first is the clock-in, the last the clock-out; a single punch is a missing punch and gives nothing. A punch no shift day claims (e.g. on a day with no shift) is still shown on the attendance screen, on its own date.
- **Days worked**: time worked is the overlap of clock-in–clock-out with the shift, less its overlap with the break. At least the shift's length less the break, the late and the early allowance gives 1; at least half of the shift less the break gives 0.5; less gives nothing. Late (clock-in after start + late allowance) and early (clock-out before end − early allowance) are shown, never deducted.
- **Fill from attendance** (`POST /hrm/timesheets/{id}/fill`, at the timesheet's version, `hrm.timesheet.edit`, audited): replaces the lines of the employees in the unit at the end of the period and employed during it with the days above, skipping weekly days off, holidays, days outside employment and days the employee has on another non-cancelled timesheet of the period. Lines of employees who left the unit by then stay.
- **Punches**: an employee clocks in and out from the personal space (`POST /hrm/me/punches`), at the server's clock, with the client address and user agent recorded; when their legal entity lists networks (`hrm.shift.manage` at the legal entity), a clock-in from outside them is refused (`punch_network_not_allowed`), and so is one after the employee's termination date (`employee_terminated`; `check_in` is then left out of the personal days' `allowed_actions`). The client address is the connection's, or, behind a proxy listed in `TRUSTED_PROXIES`, the right-most `X-Forwarded-For` entry that is not a trusted proxy. HR adds and deletes punches (`hrm.timesheet.edit` at the employee's unit, audited on the employee); punches are never edited. A time clock's file (attendance code, date and time in the tenant time zone) is imported through `dataio` (`hrm.punch`), all rows or none; a punch already there is skipped.
- **Shifts**: shift types need tenant-wide `hrm.shift.manage` (role `hr`); a retired one cannot be assigned again. Default shifts and shift days need `hrm.timesheet.edit` at the employee's unit and are audited on the employee. An employee's default shift and attendance code are set apart from the profile (`PUT /hrm/employees/{id}/attendance`, both fields sent, null clears; action `edit_attendance`); a profile edit never changes them. `PUT /hrm/employees/shift` sets or clears default shifts for several employees.
- Not built: a night-shift allowance for regular night work, late or early deductions, rotating shift patterns, shift swap requests, GPS clock-in.

## Work calendar

- Per legal entity: weekly rest days by versions with effective dates (`hrm.work_weeks`; with no version yet, Saturday and Sunday are off) and a list of public holidays, including substitute days off (`hrm.holidays`).
- Editing the calendar edits a payroll source: it is rejected if the affected range overlaps a closed pay period (holiday: that day itself; work week: from the effective date until before the next version). Needs permission `hrm.calendar.manage`; every edit is audited.
- Paid workdays for a working day: a public holiday is 1; any other day is actual days worked plus company-paid leave days, capped at 1. A whole month does not exceed the standard workdays: a month with more than 26 working days still pays only one full month's salary. A leave request is spread across its working days that are not public holidays, in date order.

## Pay periods

- The first release only supports calendar months.
- The schema stores periods as date ranges (`period_start`, `period_end`) for timesheets, payrolls and pay periods alike, not as `year, month`. First-release logic always generates periods from the 1st to the last day of the month.
- Supporting other periods later (e.g. the 26th to the 25th) only needs a per-legal-entity setting and a change to the period generator, with no data migration.

## Payroll

### Which data it takes

- A payroll covers every employee with a `posted` original contract with that legal entity that is in effect during the period and who is employed during the period; plus everyone with an adjustment or an entry on that payroll.
- A payroll can only be created once every org unit with employees on the list has a `posted` timesheet for that period, and everyone with one of their own has it posted.

### Separate payrolls

A payroll is monthly (`kind` `monthly`, "Bảng lương tháng"), separate (`separate`, "Đợt trả riêng") or a [leaving payment](#leaving-payments). A separate one pays only the [entries](#bonuses-and-other-pay) on it, such as a Tet bonus on a day of its own. What the rest of this document says of a payroll is of each, unless said here.

- It is created with a legal entity and a pay date, at most a year from today. Its period is the calendar month of its pay date and moves with it; the document date is the pay date. Without entries it has nothing to compute and cannot be sent.
- It pays no attendance, overtime, leave left over or severance, needs no timesheet and takes no [adjustments](#back-pay-and-clawback) (`invalid_payroll_adjustment`). An element owed once for the period, which insurance is, is not owed on it; income tax is, by the pay date, [added up](#payments-that-add-up) with the other payments of the month.
- **Closing** it neither locks the period nor asks whether it is locked, and any number may close in one month. The rest of closing is the same: the lock of the legal entity, the inputs hash, the business lines. So a bonus for March may close before March's attendance is in, or after March has closed.
- It is refused where the rules in force on the pay date do not add up the tax of a month (`separate_payroll_unsupported`), so for Vietnam before `2026-12.8` or a pay date before 1 July 2026: it would knowingly withhold too little.
- It is not sent or closed for fewer than three people (`separate_payroll_too_few`), or fewer than the latest closed monthly payroll of the legal entity had, where that is fewer: the ledger has its totals, and would give away what each was paid.
- The payroll names who on it left in a period not closed yet, also on an earlier profile, to who may see pay, since that period's payroll pays their severance and unused leave by itself. A last day still to come is named only to who may read terminations.
- D02-LT, the headcount and the overview do not see it. The PIT returns do, by its pay date; it never stands for a missing monthly payroll.
- Its payslip is a "Phiếu chi trả", without attendance.

### Leaving payments

The Labour Code (Article 48.1) wants someone who leaves paid all they are owed within 14 working days, which the monthly payroll of a legal entity often misses. A leaving payment (`kind` `leaving`, "Thanh toán thôi việc") is a payroll of that one person: everything the monthly payroll would pay them for the month of their last day, computed the same way, for the pay date it has. Nobody has to use it: without one, the monthly payroll pays them.

- It starts from the posted termination, which shows the day they are to be paid by (`pay_by`: the 14th working day after the last, on the legal entity's calendar), what their days are on and what pays them. Nothing is refused past that day. The list of terminations filters those not paid yet (`unpaid`), and the overview counts them.
- **Their timesheet.** Where their unit's is not posted yet, a timesheet of them alone (`employee_id`) is, with its own approval. It starts with the days other timesheets of the month have of them. From then on their unit's leaves them out, names them, and what it still says of them does not count. Only who leaves in the month gets one (`timesheet_not_leaving`), and not once the unit's is posted. From then on they stay on timesheets of their own for that month (`hrm.own_timesheets`), also when theirs is cancelled or they do not leave after all: until another is posted no payroll pays them, rather than one without their days. Another starts with the days of the one cancelled, and after those what other timesheets have of them. The termination is not cancelled while they have one (`termination_own_timesheet`), since it stops at the last day. After a move within the month, no unit's timesheet with days of theirs may still be open.
- **Its pay date** is from their last day on. Paid after it, income tax is 10% ([Personal income tax](#personal-income-tax)), so what the law leaves open there holds it up as it does a monthly payroll.
- It takes entries and adjustments of that person only. One per person and month (`leaving_payment_exists`); none for someone the same legal entity hired again within the month, whose insurance is of both profiles (`leaving_payment_rehired`), nor where the rules do not add up the tax of a month (`leaving_payment_unsupported`).
- **Closing** it writes `hrm.payroll_settlements` and locks the person's period: their contracts, leave, overtime, transfers, statements, termination and the timesheet it was computed on (`payroll_employee_settled`), while others' stay open. What everyone's pay reads, the work calendar and statutory values that go by the period, is locked for the month too. It is refused once the monthly payroll of the period has closed.
- **The monthly payroll** leaves them out, names them, and refuses an entry or adjustment for them (`payroll_entry_settled`). A draft computed before is out of date. A month whose last employee was paid this way still closes, with nobody on it.
- **The ledger** gets it with the monthly payroll of the period, in the totals of their unit: alone, it would tell one person's pay. Until then the books do not have it. So the leaving payment cannot be cancelled once the monthly payroll is closed (`leaving_payment_booked`): that one goes first.
- **Who may not see pay** reads whose it is and when it pays, no amounts, and the document carries no amount for approval rules. On the monthly payroll they read totals that include those paid this way, as the ledger does: the difference would be their pay. A last day still to come is not told without `hrm.termination.view`. Who is paid approves neither the payment nor their timesheet.
- **Reports by month worked**, D02-LT and the headcount, read it with the monthly payroll of the period, and come out as if that one had paid them. The tax returns take it by its pay date; it never stands for a missing monthly payroll.
- The employer's accident insurance rate may turn on how many people the month insures, not known yet when it closes: it takes the last month known. Where the rate turns on earlier months, those have to be known first, as for a monthly payroll. Where the month comes to another rate, the monthly payroll says so; the person is owed the same.

### Figures from before mmerp

A legal entity that starts with mmerp has paid people elsewhere in the same year, at the least December's pay in January. Its opening figures (`hrm.payroll_opening`, "Số liệu trước khi dùng mmerp") state it: the first period paid by a payroll here, and what was paid before in that year. They are no payroll: nothing is computed, no period is locked, no business line is written, since the ledger has its own opening balance.

- **Asked once.** The first payroll a legal entity sends or closes is refused until its opening figures are posted (`payroll_opening_missing`), if only to state that nobody was paid (`nothing_paid`). Otherwise the tax of a month paid partly elsewhere would come out too low, and nothing would tell. A legal entity with a closed payroll is not asked, and may still state them for its returns.
- **What was paid**: a row for each person, calendar month of payment and tax class, with taxable and exempt income, the employee's insurance, the deductions taken, how many dependants, and the tax withheld. The months go from January of the first period's year to the month after the first period, since the last month worked elsewhere may be paid that late (`payroll_opening_months`). Several payments of a month are one row.
- **By person**: the insured salary of the month before the first period, and all overtime hours of the year before the first period, those recorded in mmerp included: requests of those days then count no more. Without a row for anyone, D02-LT of the first period is refused where people worked the month before (`report_opening_people_missing`): each would look newly insured.
- Both come from Excel, a file each that replaces the table. The empty template lists who was employed; a row with only a code and a name is skipped. Everyone needs an employee profile, also who left before mmerp. Row errors name the person and column, never the amount.
- The page sums each month, to be held against the returns filed. It points out tax more than 1,000 đồng from what the policy of that month gives, and who was under contract before the first period without any pay. Neither refuses anything: what was withheld is stated as it was.
- **One in force** per legal entity (`payroll_opening_exists`). The first period is not after one closed here (`payroll_opening_late`), and no payroll is created, moved to or closed for a period before it (`payroll_before_opening`). To correct them, cancel and post others; refused while a closed payroll was added up on them or counted their overtime hours (`payroll_opening_used`, naming the payrolls). Their document date is the day they are entered, so books locked since do not keep them out.
- **What uses them**: tax [added up](#payments-that-add-up) within the month, where such a payment comes before every payment here; the overtime hours of the year; the tax returns and who may authorise; D02-LT of the first period. The reports page says so to whoever signs.
- Entering, reading and approving them needs `hrm.salary.view`; whoever only sees totals reads the legal entity, the first period and the status.
- **Entered elsewhere**, as the page lists: profiles and dependants, contracts, leave balances (where leave accrues monthly, mmerp has credited the year so far, so only the difference is adjusted), how many people were insured in earlier months ([Statutory policy](#statutory-policy)).
- Not covered: pay still owed, years before the one it starts in, amounts by insurance fund, the employer's part, and starting within a period.

### Pay date

Every payroll has a pay date (`pay_date`): the day its pay is handed over, entered when it is created and editable while it is a draft (`PUT /hrm/payrolls/{id}/pay-date`, which computes again). It is from the first day of the period to a year after its last (`invalid_pay_date`); a separate payroll has [its own limits](#separate-payrolls), and a leaving payment starts at the last day. The form starts a monthly payroll on the day the [pay calendar](#pay-calendar) says; without one, on the same day and with the same delay as the legal entity's last monthly payroll before it, or on the month's last day for the first one.

- **Income tax goes by the pay date**: the deductions and the schedule in force that day, the dependants deducted in that month, and the quarter and year it is reported in.
- **Everything else goes by the pay period**: workdays, overtime and its tax-free hours, insurance, the minimum wage region, D02-LT, closing the period, and the document date accounting books by.
- Which one an element goes by is part of the policy bundle (`recognition`: `period_end`, the default, or `pay_date`).
- **So do the facts a rule asks.** What goes by the pay period reads statements of its first day and the contract the period goes by; what goes by the pay date reads those of that day, and never falls back on the period's.
- The contract of the pay date is the one in force that day, or the last one. A rule may ask where the day stands (`contract_standing`): under a contract (`in_force`), on the last day employed (`last_day`), with every contract run out before the employment is over (`lapsed`), or after it ended (`ended`). Someone hired again by the same legal entity and under contract by then goes by the new contract and by the statements of the new profile; hired by another one, they left. Paid before their first contract starts, someone goes by that contract. It may also ask whether the period had work under a contract of another category (`mixed_relationships`).
- Such a payroll is out of date when any of that moves, though its period did not: a contract that starts, a statement made, someone leaving before the pay date. Posted, it stays as it is ([Changed after closing](#changed-after-closing)). Vietnam's bundle asks all of it for income tax, for pay dates from 1 July 2026.
- Under a policy that taxes payment by payment (Vietnam's before `2026-12.8`), two periods paid in one calendar month each take the month's full personal and dependent deductions, so too little may be withheld; until they are posted, such payrolls show a warning (`paid_same_month`). One whose rules accumulate adds them up instead ([Payments that add up](#payments-that-add-up)).
- Payrolls from before there was a pay date have the last day of their period: they were taxed and reported in it.

### Input snapshot

- On creation, the payroll reads contracts, timesheets, overtime requests (from the start of the year, to accumulate the year's tax-exempt hours), leave requests and legal parameters, then stores all inputs in `payroll_lines`.
- `inputs_hash` is a hash of every non-sensitive input: a digest of the policy in force (rules, legal parameters, minimum wage region), the engine's version, work calendar, rounding mode, the pay date, hire and termination dates, the contract and statements of the pay date where the policy asks them, dependants hash, whether an earlier profile takes the month's deductions (where the policy taxes payment by payment), source documents with their `version`, actual days worked, leave requests, overtime requests. The policy itself is kept too, readable, in `payrolls.policy` ([Policy kept with a payroll](#policy-kept-with-a-payroll)).
- The list of source documents and each one's `version` is also written to `payroll_sources`, but not used for comparison. So are the payrolls it was added up on; what they left to its lines is compared on its own.

### When sources change

Sources can change while the payroll is still `draft` or pending approval: cancelled, given a new version, or a new source document appears in the period (e.g. an overtime request that was just approved).

- On open, the payroll recomputes the input hash from current data and compares it with `inputs_hash`; if they differ it shows a "source data has changed" warning.
- Submitting for approval is refused until the user clicks **Recalculate**.
- If sources change while the payroll is pending approval, the final approval step detects it (see below) and fails to complete. The approval instance stays open; the submitter withdraws, recalculates, then resubmits.
- **Recalculate** can only be done while the payroll is `draft`, and is an explicit user action. Every recalculation is audited. Never recalculate automatically.
- Payroll calculation and recalculation run as a **job on behalf of the user**, because they must decrypt and compute for each employee. The screen tracks progress with `useJobStatus` ([frontend.md](../docs/frontend.md#refreshing-after-writes)).

### Changed after closing

Income tax goes by the pay date, so what it turns on may still change between closing a payroll and paying it: the period is closed, the month it is paid in is not. mmerp takes pay as handed over on the pay date; it knows of no payment. Vietnam's bundle turns on the pay date since `2026-12.8`; payrolls closed under an earlier one asked nothing of it.

- **A last day.** Posting a termination, or cancelling one, is refused while a closed payroll still to be paid (its pay date today or later) was taxed on another standing (`payroll_turns_on_leaving`, naming the payrolls): cancel them, post the termination, compute them again. Closed, such a payroll would knowingly withhold the wrong tax. The draft termination warns of it before (`payroll_to_recompute`).
  - Only if the rules asked where the pay date stands to the contract, and it comes to other rules: someone paid for services is taxed alike before and after leaving. For a line whose own rules did not ask, the rules in force now decide.
  - Once the pay date has passed it is let through, and the termination says which payroll was paid on another standing (`paid_on_other_standing`).
- **Anything else**, a contract or a statement, is not refused. The closed payroll keeps its amounts and lists who it was computed for on something that changed since (`paid_on_other_facts`): what changed, what was withheld, and what its own rules would withhold now, as long as those are still in force. While they are, a change that comes to the same rules is not listed.
- **The tax returns** ask for the class of such a line ("Diện tính thuế", `changed_standing`, `changed_contract`, `changed_statement`), though its rules told one.
- How tax withheld wrongly is put right after the pay date is for the accountant; mmerp does not leave it to the year's settlement by itself.
- A last day still to come is not told to who may not know of it: the payroll and the returns leave it out until it has passed. A change of a statement is told only to who may read statements.

### Payments that add up

Under a policy with a rule that accumulates (`accumulate`), a payroll stands on what the legal entity already paid the same people in the window: for Vietnam's income tax by the schedule, the calendar month of the pay date. `payrolls.adds_up_to` holds the last day of that window.

- **What counts** is the closed payrolls of the legal entity whose recognised day (`recognition`: pay date or end of the period) is in the window, by person: all their profiles are one. Each payroll line keeps, encrypted, what it leaves to the later ones; it is read back from there, never computed again.
- **Paid before mmerp.** What the [opening figures](#figures-from-before-mmerp) state for a month of the window counts too, and before every payment made here. The policy of that month reads it as it would its own payment. Under rules that tax payment by payment it only warns, as two periods paid in one month do (`paid_same_month`).
- **Order.** Payments go by their recognised day, then by a number given as they are computed. Two profiles of one person in one payroll are computed one after the other. A closed payroll paid later in the window was computed without this one, so this one is refused (`payroll_paid_later`, with the first day it may be paid on).
- **Out of date.** What the earlier payments left to a line is compared with what it was computed on. Another payroll of the window that closes or is cancelled makes a draft out of date only if someone in both has their sum, their deductions or their earlier income changed by it.
- **Closing** locks every profile of the people in it, after the payroll lock, and compares again: two legal entities closing the same person's payrolls go one after the other, and the second is refused only if the first changed what it stands on.
- **Cancelling** a payroll that a closed one was added up on is refused, naming it (`payroll_added_up`): cancel that one first.
- **Rules that changed within the window** in a way that leaves the two without a sum are refused, naming the payrolls (`policy_changes_within_window`).
- **A closed payroll whose rules kept nothing to add up** (`unadded`) lets the draft be computed but not sent (`accumulation_incomplete`): move the pay date to another window, or cancel that payroll and compute it again. This is what meets a legal entity that takes up `2026-12.8` in a month it already closed a payroll in; the preview of a new bundle ([Statutory policy](#statutory-policy)) counts who it concerns.
- **More withheld than is due**, under a rule that leaves it to a person (`manual_review`): whoever may edit the payroll and see pay chooses for each person to return it, carry it within the window or set it aside, with a note (`PUT /hrm/payrolls/{id}/over-withheld`). Choosing computes again; the payroll is not sent before (`over_withheld_open`). The choice is about that amount of that window: when it comes to another one, it is asked again. It is stored encrypted and audited as sensitive. What is set aside is shown on the payroll and, as a line of its own that is no part of what the payslip withholds, on the payslip.

**Who takes the deductions.** The personal deduction, and the dependants', are taken by one payer in a window. Each is settled on its own, by the first that applies:

1. a closed payroll of the window already took it: that legal entity goes on, the others take none;
2. the employee stated where (`personal_deduction_place`, `dependent_deduction_place`): a legal entity here, or a payer outside. A legal entity that does not pay them in the window, or closed its payrolls there without taking it, says nothing;
3. no other legal entity here has a payroll for them in the window, or a job of theirs still to pay in it: this one;
4. otherwise the one that hired them first, on trial: the payroll shows it as an open item and is not sent until it is stated (`assumptions_unconfirmed`).

Both are asked on the employee's profile once the policy in force or waiting accumulates a tax with deductions. They are read over every profile of the person, hold from a month not closed yet, and all dependants are registered with one payer. Someone who may not see the person's profile at another legal entity reads "another legal entity" in its place, without the note or the author of what was stated there. A line that takes no deduction because another payer does says so to who may read statements (`deducted_elsewhere`).

### Pay calendar

When a legal entity pays its monthly payrolls (`/hrm/pay-calendar`). A payroll keeps a pay date of its own: the calendar is where it starts, and what it is compared with.

- **A rule** (`hrm.pay_day_rules`) gives the month, 0 to 2 after the period, the day, or the month's last, and what happens on a weekly day off or a holiday: earlier, later or kept. Rules are in versions by the first period they hold for. A shorter month takes its last day.
- **A pay day never leaves its month**, since income tax goes by that: with no working day left on one side it goes to the other.
- **A day of its own** (`hrm.pay_days`), with a reason, is taken as it is for one period, within the limits of a [pay date](#pay-date).
- Days are worked out when read, from the [work calendar](#work-calendar) as it is then; none is stored. The page says when a year they fall in has no holiday entered.
- **It warns before there is a payroll**: periods paid in the same month share one month's deductions, and a month no monthly payroll is paid in may leave its own unused. Where a period has a payroll, that one's pay date counts.
- **Payrolls do not follow a change.** One not posted shows the calendar's day beside its own, to whoever approves it too, and takes it when asked. From 15 days after it, the page recalls the Labour Code, Article 97.4: late only under force majeure, 30 days at most, made up for with interest at least. mmerp does not compute that.
- `POST /hrm/payrolls` without a pay date takes the calendar's.
- Without a calendar everything is as before it; the page offers the rule the last posted payroll went by. The calendar also tells which period a tax return misses, and when the months of a [policy preview](#statutory-policy) are paid.
- The overview lists each legal entity's next pay day whose period has people to pay and no posted payroll, looking back three months but not before the [opening figures](#figures-from-before-mmerp): on the date of the payroll made for it, else the calendar's; near from 3 working days before, then late.
- [Separate payrolls](#separate-payrolls) and [leaving payments](#leaving-payments) have none.
- Viewing needs `hrm.payroll.view` at the legal entity, changing `hrm.calendar.manage`; each change is audited.

### Payroll lock

The payroll lock guarantees two things: sources cannot change between the check and the commit that closes the payroll; and each period has at most one monthly payroll in effect.

**Affected date range.** A source document can affect several pay periods, so the check is by date range rather than by document date:

| Source | Affected date range |
| --- | --- |
| Leave request | From the leave start date to the end date (a request from 30/03 to 02/04 affects both March and April) |
| Overtime request | The overtime date |
| Timesheet | The timesheet's period |
| Contract, addendum | From the effective date to the end date; with no end date, to infinity |
| Legal parameter | From the effective date to the effective date of the next version; with no next version, to infinity |

So a contract that was used to compute pay for a closed period cannot be cancelled. To change terms from an unclosed period onward, create an addendum effective from that period.

**Lock per legal entity.** Follows the same pattern as `record.period_locks`, and sits at the fourth step of the common lock order ([documents.md](../docs/documents.md#record-functions)), before any other row HRM locks. Within that step HRM's own order is `hrm.payroll_locks`, then the employee row (contracts and leave requests take it `FOR UPDATE` to serialize one employee's approvals), then leave balances:

- `hrm.payroll_locks (legal_entity_id)`: one row per legal entity, used only for locking. The lock is at legal-entity level, not period level: pay periods are created on demand, and a contract without an end date affects infinitely many periods. If locking per period row, a source transaction that started before the period row existed could not lock it.
- **Source documents** (in `OnTransition` of contracts, leave requests, overtime requests, timesheets; and when proposing or approving a statutory value; one that goes by the pay date looks for closed payrolls paid in the range instead): take `FOR SHARE` on the legal entity's row, then look in `hrm.payroll_periods` for periods with a non-null `posted_payroll_id` that overlap the affected date range, and in `hrm.payroll_settlements` for the employee's own (anyone's, for what everyone's pay reads). If any exist, reject with code `payroll_period_closed`, listing those periods.
- **Closing a payroll** (`OnTransition` to `posted`): take `FOR UPDATE` on the legal entity's row. `FOR UPDATE` waits for all running source changes of that legal entity and blocks new ones, so the set of sources cannot change until commit. Then, in the same transaction:
  1. For a monthly payroll, create the period row if missing. If the period's `posted_payroll_id` is already non-null, reject with code `payroll_already_posted`.
  2. Recompute the input hash and compare it with `inputs_hash`. Reject if they differ.
  3. Write the business lines, then, for a monthly payroll, set `posted_payroll_id` to its id. A leaving payment writes no business lines and adds its settlement instead.
- **Cancelling a payroll:** take `FOR UPDATE` on the legal entity's row and, for a monthly payroll, check that the period's `posted_payroll_id` **equals** the id of the payroll being cancelled, then reset it to null.
- DB constraint: `hrm.payroll_periods` has a unique key `(legal_entity_id, period_start)`, so each legal entity and period has only one row, and therefore only one `posted_payroll_id`.
- There can be several draft payrolls for the same period (e.g. for trial runs), but only one monthly payroll in effect.
- Moving a legal entity's lock date has to wait for all running source changes of that legal entity, and vice versa. This is acceptable, because payrolls are closed only a few times a month.

**A locked period and a closed payroll are told apart.** `posted_payroll_id` says which payroll locked the period; whether a payroll is closed is the status of its document. A monthly payroll does both; a [separate one](#separate-payrolls) is closed and locks nothing; a [leaving payment](#leaving-payments) locks the period for one person. Each reader asks the one it means:

- *Is the period locked?* Changes to source documents and to statutory values that go by the period, statements about an employee, the months still open on the overview, and what is reported by month worked: D02-LT, the headcount, December's payroll in the list of tax authorisations.
- *Was it paid by a closed payroll?* Statutory values that go by the pay date, payments that add up, terminations before the pay date, and what is reported by pay date: the tax returns and who was paid in the year. The returns still refuse while a period has no payroll that locked it.

### After closing

A `posted` payroll is immutable, and a pay period closed by its monthly payroll blocks every source change. To fix a source, cancel the payroll first.

Errors found after the period is closed do not cancel that period's payroll; they are adjusted in the open period (see [Back pay and clawback](#back-pay-and-clawback)). The one exception is an operating rule, not enforced by the system, which does not know when pay is paid out or filed: a closed payroll may be cancelled to reopen its period only while that period's pay has not been paid out and its insurance and tax have not been filed.

## Payroll calculation

How the first release calculates. Every figure below is checked by the **payroll samples** in [docs/payroll-samples](../docs/payroll-samples/README.md); the samples are M6's acceptance test. The samples were prepared by Claude from public regulations and have not been reviewed by an accountant; open points are listed at the end of this section.

### Workdays and pay by workdays

- **Standard workdays** of a month are the normal working days under the legal entity's work calendar, including public holidays that fall on working days. At most 26 (Article 54, Decree 145/2020 (Điều 54 NĐ 145/2020)).
- **Paid workdays** are working days, plus public holidays and substitute days off, plus leave days of leave types with the company-paid flag. Public holidays before the hire date or after the termination date do not count.
- Pay by workdays = (salary + salary allowances + benefits) × paid workdays / standard workdays. A mid-period salary change through an addendum splits the period into segments by effective date; each segment is computed from its own workdays, then they are summed.
- Hire and termination dates come from the employee profile (`hire_date`, `termination_date`).

### Overtime

- Hourly rate = (salary + salary allowances) / standard workdays / 8 (Article 55, Decree 145/2020).
- Multipliers: working day 150%, weekly rest day 200%, public holiday 300% (not including holiday pay, which is already in the monthly salary). Night overtime adds 30% plus 20% × the daytime rate for that day: on a working day without daytime overtime it is 200%, with daytime overtime 210% (Article 57, Decree 145/2020).
- Overtime requests therefore record hours by day kind and by day or night shift.
- The tax-free hours of the year count those from before mmerp, as [stated](#figures-from-before-mmerp).
- Overtime pay is not subject to insurance.
- An overtime request shows the employee's hours of its month and calendar year (`GET /hrm/overtimes/{id}/hours`): approved, with this request while it is undecided, and the other requests of the month still waiting, against the tax-free limits in force at the end of the month. Going past a limit warns and refuses nothing. Whoever may view the request sees these totals, not the requests behind them.

### Insurance

- Insurance salary = salary + salary allowances + the benefits marked `insured`, under the contract, not prorated by workdays. With a mid-month salary change, take the amount in effect on the last day worked in the period (the last day of the month, or the termination date if terminated during the month). Bundles before `2026-12.5` leave marked benefits out.
- Caps: social insurance (BHXH), health insurance (BHYT) and the trade union fee are 20 × the base salary (lương cơ sở); unemployment insurance (BHTN) is 20 × the legal entity's regional minimum wage (lương tối thiểu vùng).
- An employee who does not work and is not paid for 14 or more working days in a month (counting days before hire, after termination, sick leave, unpaid leave) pays no BHXH, BHYT, BHTN or trade union fee for that month.
- The employer's share (BHXH, the occupational accident and disease fund (TNLĐ-BNN), BHYT, BHTN, 2% trade union fee) is computed with the payroll, because it is needed for the `employer_insurance_expense` line. TNLĐ-BNN is a fund of its own, `vn.oa`; accounting still owes it on the social insurance account. Bundles before `2026-12.5` have both in `si_employer` (17.5%).

### Personal income tax

- **For pay dates from 1 July 2026** (Decree 253/2026, Article 50) the bundle sorts each payment into a class, `vn.tax_class`, by where the pay date stands:

  | Class | Who | Withheld |
  | --- | --- | --- |
  | Progressive | A resident under a labour contract of 3 months or more | By the schedule on the payments of the calendar month together, less insurance and the deductions; the full personal deduction even in the month of hire or termination |
  | Flat | A resident paid after leaving, under a contract for services, or under a contract of less than 3 months | 10% of the taxable pay of each payment, without deductions |
  | Non-resident | Whoever is stated a non-resident | 20% of the taxable pay of each payment, without deductions |

- **Under the flat class nothing is withheld** from a payment under 5,000,000 đồng, unless the employee asked for it, nor from who gave a commitment that holds and was paid nothing by the schedule in the year. All that is paid counts towards the threshold, exempt pay included, and someone on two profiles of a payroll gets one payment.
- **What the law leaves open** is computed on trial and the payroll not sent (`policy_unsettled`), as for [insurance](#who-joins-which-fund):
  - 10% on a payment insurance is taken from: whether insurance comes off first. Computed without taking it off.
  - Pay for untaken leave beyond the days the law gives: whether it is exempt. Computed as taxed.
  - A payment of 5,000,000 đồng or more whose taxable part is less: which of the two the threshold means. Computed as withheld.
  - Pay handed over on the last day employed. Computed by the schedule.
  - A payment for work under two contracts, one taxed at 10% and one of three months or more, or paid when the other is in force. Computed by the class of the one in force on the pay date.
  - Someone still employed whose last contract ran out and no other was entered. Computed by the schedule. Entering the contract that followed settles it.
  - A foreigner whose tax residence nobody stated. Computed as a resident; stating it settles it.
- **For pay dates before July 2026**, and under bundles before `2026-12.8`, everyone is taxed by the schedule, payment by payment, the personal deduction taken once by someone paid on two profiles (see [Rehire](#rehire-and-moving-to-another-legal-entity)).
- Tax-exempt income: overtime and night-work pay within the limit (40 hours/month, 200 hours/year, or 300 hours for permitted industries); pay for untaken annual leave paid on termination, for the days the law gives; benefits with the tax-exempt flag. Overtime beyond the limit is fully taxable, so the payroll accumulates overtime hours over the year and warns when the limit is exceeded.
- **Leave beyond the law.** The law gives 12 days a year, and one more for every five years served; the days left on leaving beyond those, less the days taken, are set apart. Until the open question is settled this errs towards holding a payroll up: someone entitled to 14 or 16 days by their work, or who still has days carried over, may be named though all their days are the law's.
- **Meals.** A tax-exempt benefit named as a meal and above 1,200,000 đồng a month gives a warning (`meal_above_exempt`): the part above is taxable. mmerp does not split it; HR enters it as two benefits.
- Taxable income is recognised on the [pay date](#pay-date).

### Termination

- Untaken annual leave is paid at the contract salary of the month before the termination month / that month's standard workdays × the days left in the leave balance, plus, under monthly accrual, the days earned up to the termination date that the job has not credited yet (the termination month itself) (clause 3, Article 113, Labour Code 2019 (khoản 3 Điều 113 BLLĐ 2019); Article 67, Decree 145/2020). Not subject to insurance; free of tax for the days the law gives ([Personal income tax](#personal-income-tax)).
- The severance or job-loss allowance of a posted termination dated in the period is paid by that period's payroll; see [Termination](#termination-1).

### Back pay and clawback

- Errors in a closed period are corrected with an addition (back pay, truy lĩnh) or a deduction (clawback, truy thu) on the payroll of the open period, with a reason and a reference to the original period. The closed period's payroll is not cancelled, and the old period's insurance and tax are not recalculated.
- An adjustment increases or decreases the taxable income of the open period.
- Because a clawback can make an aggregated line negative (e.g. a group of people whose recovered money exceeds their pay), amounts in `posting.lines` are **signed**; a negative amount is a reduction.

### Bonuses and other pay

What the company pays beside the contract and the attendance is entered on a draft payroll, monthly or [separate](#separate-payrolls), person by person, from a catalogue of **pay components**.

- **Catalogue** (`/hrm/pay-components`, permission `hrm.pay_component.manage` of the role `payroll`, tenant-wide): name, taxable or exempt, active or not. The form chooses neither; an exempt one states its ground.
- Once a payroll has a component, whether it is taxable no longer changes (`pay_component_used`): another one is added instead. Its name and ground may change; a computed payroll and its payslips keep the name they were computed with, and need no computing again.
- A retired component stays on the drafts that have it and goes on no others (`pay_component_inactive`).
- **Entries** (`PUT /hrm/payrolls/{id}/entries`) replace each other as a whole, like adjustments: `hrm.salary.view` is needed, the change is audited as sensitive, and the payroll is computed again. Each has a positive amount, since taking money back is a [clawback](#back-pay-and-clawback), one per person and component (`payroll_entry_twice`), and an optional note, which no payslip shows.
- **By Excel** (`hrm.payroll_entries`): one row per person and component (employee code, full name, pay component, amount, note), at most 5,000. The file replaces every entry of the draft, as saving the tab does, and like it is refused when someone changed the payroll since (`version_conflict`). The export has the same layout, to be changed and brought back. The code says who is paid; the name is only there to read. A component is matched by name, ignoring case, and must already be in the catalogue. An amount is a whole number without separators, since `30.000` typed as text could be thirty. A wrong row is named without its amount and nothing is written; a file without rows is refused rather than clearing the payroll. Both ways need `hrm.salary.view`.
- More than 100 entries are not edited in place, only by Excel.
- Anyone of the legal entity may get one, also someone who left: their line then has the entry only, since severance and leave left over are paid by the payroll of the period they left in.
- Someone paid without a contract in the month is not one of its staff for D02-LT.
- An entry adds to gross income and is never insured. A taxable one is taxed with the rest of the payment, by the class of the pay date.
- An amount named in the contract and paid regularly each month belongs in the contract, since it may be insured. The catalogue says so; nothing checks it.
- Each component is an item of its own (`entry.<id>`) on the payroll, the payslip and the export. The ledger has them in the salary expense.

### Rounding

Per the [Rounding](#rounding-1) section: pay by workdays, each overtime amount, each insurance type and each person's tax are rounded to the dong in `line` mode.

### Who joins which fund

Each fund (BHXH, TNLĐ-BNN, BHYT, BHTN, the trade union fee (KPCĐ)) has its own table of rules and decides on its own: no fund follows from what another decided. The first rule that holds gives the coverage: `covered`, `not_covered`, `covered_elsewhere` with who covers, or `suspended` for the month. Four things are kept apart:

- **What the engine can do** (`pay`, no country in it): read facts, sort someone into one class, pick the first rule that holds, remember what it asked and why, and say that an amount is a trial.
- **The eligibility rules** (data, in Vietnam's bundle): the class of a contract (`vn.contract_class`) and each fund's table.
- **What the law settles**, in the bundle as plain rules (`+` pays, `–` left out, `0` not this month):

  | Case | BHXH | TNLĐ-BNN | BHYT | BHTN | KPCĐ |
  | --- | --- | --- | --- | --- | --- |
  | Labour contract of a month or more, probation written in it included | + | + | + | + | + |
  | Labour contract under a month; part-time, paid below the base salary; contract for services | – | – | – | – | – |
  | Probation contract signed on its own | – | – | open | – | – |
  | Drawing a pension, a loss-of-working-capacity allowance or a retired commune cadre's allowance | – | – | the social insurance agency pays | – | – |
  | Entitled to a pension, not drawing it | + | + | + | – | + |
  | Foreigner on a fixed term under 12 months, transferred within the enterprise, of pension age when signing, or under a treaty | – | – | – | – | – |
  | Foreigner on a fixed term of 12 months or more | + | + | + | – | + |
  | Insured under another employer's earlier contract | that employer pays | + | that employer pays | that employer pays | open |
  | 14 unpaid working days or more | 0 | 0 | 0 | 0 | 0 |

- **What the law leaves open** (`unsettled` on the rule, with the question). Someone it concerns is computed, marked a trial, and their payroll cannot be sent (`policy_unsettled`) until a bundle settles it. No answer is shipped as a guess:
  - KPCĐ for someone insured elsewhere: the fee is 2% of the wages BHXH is paid on, and no text says whether pay under a second contract is part of them.
  - BHYT for a probation contract signed on its own: the exception is written in the social insurance law, not in the health insurance one.
  - A contract that changes kind within the month (from probation, or for services, to labour) with 14 days or more outside the labour contract: whether those days count towards the 14-day rule. Fewer are settled.
  - A month with a labour contract long enough to be insured and one that is not (under a month, or under 12 for a foreigner), with 14 days or more outside the long one: the same question. Fewer are settled by the long one.
  - A foreigner on an open-ended contract: the law speaks of fixed terms of 12 months or more only. BHTN is settled.
  - Someone drawing another monthly allowance, such as for a work accident: whether the exception for allowances reaches them. BHYT is settled.

The order of the rules settles combinations. A pensioner on a probation contract waits for nothing: the pension decides BHYT and the contract the rest.

**Which of several employers insures someone** is worked out, not asked, when their [jobs](#one-person-several-jobs) are all here. It goes by the contracts, so no payroll waits for another's:

- Only contracts that join BHXH count: labour contracts, or of an unstated type, of a month or more, in force in the month, and sharing days with one of the legal entity the payroll is of. Moving from one legal entity to another within a month is one job after another.
- The contract that **started first** insures them. When it ends, the next one does from the month after: the last month of the first is not insured twice. A contract renewed after a break starts at its renewal.
- HR's statement `insurance_place` (a legal entity they work for, or an employer that is not here) comes before that. It is offered on any profile of someone with several jobs, and holds until stated otherwise: an employer that is not here goes on insuring them after one of the jobs ends.
- The payroll computes on trial and waits for that statement (`assumptions_unconfirmed`) when two contracts started the same day, when the first one's type is unstated or it is part-time, or when what was stated of a single job (`insured_elsewhere`) contradicts it.
- **What is closed wins.** Another legal entity's closed payroll of the month that insured them settles it. When the one to insure them did not (14 unpaid days, or a contract the law leaves out), nobody takes over by themselves: the others wait for `insurance_place` from that month, and if they closed first, that one does. A draft whose answer this changes is out of date.
- `insured_elsewhere` stated of a job while they had another one here is asked again once that one has ended: it may be the job they meant.
- TNLĐ-BNN is paid by every employer.

What the rules ask comes from the contract the month goes by, which is the longest labour contract worked under in it, or without one the last contract: its category, its term, how many working days fall outside it. The insured pay and whether it is part-time are those of the last labour contract, with its appendices; one that does not say leaves the hours as they were. The rest comes from the employee's statements in force that month.

- **Nobody stated it**: the type of any contract worked under in the month without a category, a part-time flag the salary makes matter, a foreigner's case, or a statement made under a question that has since changed. The payroll computes with the bundle's assumption, says so with the names, and cannot be sent (`assumptions_unconfirmed`).
- **Why** is kept with each line: a payroll shows it per person, the export has a column, the payslip lists every fund that took nothing. A reason that rests on what the employee stated, and even which kind of coverage it is, needs `hrm.employee.sensitive`; without it one reads only that nothing is paid here. The printed payslip and the export never say it, whoever makes them; the employee's own page does.
- `insurance_in_lieu` warns that someone is left out of BHXH, BHYT or BHTN here, other than by another employer paying: the employer may owe them as much as it would have paid in (Labour Code, Article 168.3). The payment itself is entered by hand.

### How pay came about

A line of a payroll opens beside the table, and a payslip in the personal space has "Xem cách tính": every step from the days worked to the pay paid out, as a sum with its real numbers and, where known, the document or the company's own value behind them (`GET /hrm/payrolls/{id}/lines/{employee_id}/steps`, `GET /hrm/me/payslips/{payroll_id}/steps`).

- **It is worked out again**, not kept: from the inputs of the line and the policy the payroll keeps ([Policy kept with a payroll](#policy-kept-with-a-payroll)), by the code that computes payrolls. It is told only when it comes to the amounts kept, to the đồng. Otherwise the page says that the steps are not known and shows the results alone, as for a payroll from before its policy was kept, or computed by another `pay.EngineVersion`. Later rules, contracts or statements change nothing of it.
- **Payments that add up**: the tax is that of the month's payments together, less what the earlier ones withheld.
- **Against the month before**, for a monthly payroll: only the items that changed, each with what it did to the pay paid out, and why as far as the two payrolls show it (days, hours, monthly pay, insured pay, cap, rate, deductions). A change nothing shows is given without a reason. The month before is its closed monthly payroll.
- **Who reads it**: `hrm.salary.view` at the legal entity. How someone is taxed or insured, where it rests on what they stated, needs `hrm.employee.sensitive`; without it the amounts stay and the reason is said to be withheld. An employee reads their own on posted payrolls, with every reason and without what the employer pays on top. Every read is audited, that of the month before too.

### Still open

Needs an accountant's review before a company relies on payroll:

- **The open questions of [income tax](#personal-income-tax)**: each holds up the payrolls it concerns until a bundle answers it.
- **Someone with [several jobs](#one-person-several-jobs)**: whether the second employer starts paying the month after the first contract ends, and who pays for a month the first one is suspended in. No text was found; HR decides the second case.
- **Some pay is exempt without its limit being checked**: a benefit marked tax-exempt is, whatever its amount. Meals above the limit are warned of by the benefit's name only.
- **The insured salary has a cap but no floor**; Law 41/2024/QH15, Article 31.1 sets it at the reference level.
- Employees hired after the 15th: use the 14-day rule above, or start contributions the following month. Ask the social insurance (BHXH) office that manages the company.
- Recovering an amount from a previous tax year (e.g. in January recovering an overpayment from December): deducting it in the current year means the previous year's tax finalisation does not balance on its own. No rule yet.
- An accountant reviews all the samples and the assumptions in the "Giả định" (Assumptions) sheet.
- Annual leave accrual: Decree 145/2020, Article 66 prescribes no rounding for a partial year (we round the cumulative figure down to a half day) and Article 114 does not say whether the five-year step counts in full or pro rata in the year it falls (we pro-rate it by month); unpaid leave and long sick leave inside an employed month are not subtracted (Article 65). Both decide the termination payout.

## Employee transfer

An employee transfer (`hrm.transfer`) changes an employee's org unit, job title or direct manager, one or several at once, from a date. These three are entered when the employee is created; after that only a transfer changes them: a profile edit or an import that changes one is refused (`place_via_transfer`).

- Drafting, sending and cancelling each need, of whoever does it, `hrm.transfer.edit` at the unit the employee leaves and at the one they go to (cancelling goes back), and an actor who sees sensitive values at the unit they go to must also see them at the one they leave. An approver needs neither: the approval rule decides. A transfer is filed under the unit the employee was in when it was drafted.
- One transfer not yet posted per employee (`transfer_exists`). Its date is after the employee's last move (`transfer_before_last`) and not after their termination date (`transfer_after_termination`); it must change something (`transfer_unchanged`) and may not close a loop of managers on its date or after any later move (`manager_cycle`).
- **From the hire date**, a transfer rewrites the first entry instead of adding one: this is how a mistake made when creating the employee is corrected. The hire date itself stays before the first later move (`hire_after_transfer`).
- **Within one legal entity** (`transfer_legal_entity`). To another legal entity, the employee leaves and is taken on there (see [Rehire](#rehire-and-moving-to-another-legal-entity)).
- Posting writes the work history. The profile changes at once when the date is today or past; for a date ahead, the system job `hrm.placement` (hourly and at start) changes it when the date comes. The same job hands a rehired person's account over (see [Rehire](#rehire-and-moving-to-another-legal-entity)). Timesheets and payrolls already go by the work history, so they need not wait for it.
- Posting and cancelling check the payroll periods from the date on. Cancelling takes the entry out and is refused once the employee has moved again (`transfer_not_last`) or while another transfer of theirs is not yet posted (`transfer_exists`).
- The profile's "Điều chuyển" opens a new transfer (`create_transfer` in the employee's actions); the profile links to the one not yet posted.
- The decision prints (`hrm.transfer`): employer, employee, date, reason, the old place and the new one; its grounds, articles and footer are text blocks administrators may edit.

## One person, several jobs

A person (`hrm.persons`) stands above their profiles: a job with a legal entity is a profile, and `person_id` says whose it is. Profiles that follow one another ([Rehire](#rehire-and-moving-to-another-legal-entity)) and jobs held at the same time are one person's. Everything that counts by person goes by it: deductions, tax, insurance and the finalisation.

- **At different legal entities only.** A second job in the same days at one legal entity is refused (`person_employed`): insurance, the ledger and the reports know one job of a person at each.
- "Thêm công việc ở pháp nhân khác" on a profile (`beside_id` when creating) makes the second job, copying the papers and dependants as a rehire does. The first job must go on past the hire date (`job_left`).
- "Nối với hồ sơ có sẵn" joins two profiles entered apart. Their national ID, social insurance number and tax code are compared: one that differs refuses it (`person_differs`), and at least one must be the same (`person_unproven`). Closed payrolls stay as they are; the comparison says when both sides already took the personal deduction this month, and names those payrolls to who may view them.
- A job joined by mistake is taken apart again, unless a payroll closed since may stand on it (`person_paid`), or the two share an account (`person_account`).
- Each needs `hrm.employee.edit` and `hrm.employee.sensitive` at every unit concerned.
- **The same national ID on two profiles not joined** is warned of on both, and their payrolls are not sent while both are employed (`person_not_joined`). It is compared in memory; no print of the number is kept.
- A profile shows the person's other jobs that the reader may view, and to who may read sensitive data how many more there are.
- **One account sees every job** of its person, and of nobody else (`user_already_linked`). In the personal space someone with several chooses which one; a request is for one job.
- Leave, seniority, severance, timesheets and payslips stay by job.

## Rehire and moving to another legal entity

Two legal entities are two employers, so moving between them is a termination at the first and a new profile at the second; coming back after leaving is the same. "Tiếp nhận lại hoặc sang pháp nhân khác" on the profile left (`rehire` in the employee's actions, `previous_id` when creating) makes the new profile and links the two; each shows the other to who may view it.

- Needs `hrm.employee.edit` and `hrm.employee.sensitive` at both units: the new profile takes the sensitive values not typed in and the dependants along.
- The profile left must have a termination date (`rehire_not_left`), the new hire date is after it (`rehire_before_left`; `rehire_overlaps`, without the date, for who may not view that profile), and only one profile follows another (`employee_rehired`). A termination may not then be cancelled or end on or after the new hire date (`termination_rehired`).
- Everything counted from the hire date starts again: annual leave, seniority, severance. Unused leave is paid out by the entity left.
- The new profile has its own code. On its hire date it takes over the linked account and the time clock code, each unless it already has one of its own: at once when the date is today or past, otherwise by the job `hrm.placement`. Once a profile is followed by another, giving it an account or a time clock code needs the same right at the following profile's unit (`identity_rehired`), since it would move on there. A punch imported later but dated before that hire date still goes to the profile left.
- The employee keeps reading the payslips of the profile left, as long as the account on the new one is the account that moved (`former_user_id`); an account HR links by hand sees only the profile it is linked to.
- PIT knows the two as one person. Under a policy that taxes payment by payment, in a month an earlier profile is paid for too (employed in it under a posted contract, at any legal entity), only that profile takes the personal and dependant deductions; the later one takes none and its payroll line says so (`deducted_at_previous`). One person authorises one legal entity per year, whichever profile it is recorded on.
- The finalisation adds up the profiles one legal entity paid: one person, one row, one deduction, under the newest of them.
- Under a policy whose rules accumulate, the two profiles are one account at each legal entity and add up there; between legal entities only the deductions are shared ([Payments that add up](#payments-that-add-up)). Vietnam's bundle does since `2026-12.8`; what a former employee is paid later is taxed at 10%, on its own.
- Not built: adding up the pay of two legal entities for the finalisation.

## Termination

A termination (`hrm.termination`) records that an employee leaves. Only posting one sets the employee's `termination_date`: editing a profile or importing profiles refuses a changed date (`termination_via_document`); creating a profile may still carry one, for former employees loaded without documents, and such legacy dates stay until a termination replaces them. Cancelling restores the date a termination replaced (`previous_date`).

- One termination per employee that is not cancelled (`termination_exists`). Its legal entity and org unit are the employee's when drafted; posting or cancelling after the employee moved to another legal entity is refused (`termination_legal_entity_changed`).
- A closed payroll still to be paid may have to be computed again first ([Changed after closing](#changed-after-closing)).
- Lock order: record row → `hrm.payroll_locks` `FOR SHARE` with the payroll period check from the earlier of the new and the replaced date, to infinity → employee row `FOR NO KEY UPDATE`.
- **Late entry.** An employee leaves 31/03, March's payroll closes, then HR enters the termination: posting is refused (`payroll_period_closed`, naming March). While March's pay is not paid out and not filed, HR cancels March's payroll, posts the termination, recalculates and closes again. Once paid out, the allowance does not go through mmerp yet (Still open).
- Warnings on the termination, refusing nothing: `contract_in_force_after`, `leave_after_termination`, `overtime_after_termination`, `leave_balance_to_pay`, `payroll_to_recompute`, `paid_on_other_standing`. Posted contracts are not changed.
- The profile's "Cho nghỉ việc" opens a new termination (`create_termination` in the employee's actions); the profile links to the termination that stands.

### Reasons

Stable codes in `hrm.terminations.reason`; reports may read them.

| Code | Labour Code 2019 | Allowance |
| --- | --- | --- |
| `contract_expired` | Art 34.1 | severance |
| `work_completed` | Art 34.2 | severance |
| `mutual_agreement` | Art 34.3 | severance |
| `imprisonment` | Art 34.4 | severance |
| `foreigner_expelled` | Art 34.5 | none |
| `death` | Art 34.6 | severance |
| `employer_ceased` | Art 34.7 | severance |
| `dismissal` | Art 34.8 | none |
| `employee_resignation` | Art 34.9 (Art 35) | severance |
| `employer_unilateral` | Art 34.10 (Art 36) | severance |
| `absent_without_reason` | Art 36.1(e) | none |
| `restructuring` | Art 34.11 (Art 42, 43) | job loss |
| `work_permit_expired` | Art 34.12 | none |
| `probation_failed` | Art 34.13 | none |

An employee eligible for a pension (`pension_eligible`) gets no severance allowance; the job-loss allowance is not affected. Retirement is `contract_expired` or `mutual_agreement` with that flag.

### Allowance

- Paid only after at least 12 months worked: whole months from the hire date to the termination date, leftover days dropped.
- Months counted = months worked − months in unemployment insurance − months already paid (both entered by HR from the social insurance book); years = whole years, a remainder of 1–6 months is ½, 7–11 is 1 (clause 3, Article 8, Decree 145/2020).
- Average salary = salary + salary allowances of the contract in force at the end of each of the six months before the termination month, averaged over the months with one (clause 5, Article 8, Decree 145/2020).
- Severance = years × ½ × average; job loss = max(years, 2) × average; rounded once to the dong.
- The payroll of the termination month pays it, or before it their [leaving payment](#leaving-payments): the termination's figures go into the hashed basis (a change marks a draft payroll stale), the six monthly amounts are captured encrypted with the line. Gross and exempt income, never insured; the export and payslip show it.
- The termination previews the allowance; the average and amount need `hrm.salary.view` at the termination's unit and at every contract read, and the read is audited.

### Still open

- Leftover days in months worked are dropped; some practice rounds a part month up.
- A month without a contract in force among the six is left out of the average; whether the six months include the termination month when it ends on its last day.
- The exact PIT provision for periods from 01/07/2026 (Law 109/2025/QH15, Decree 253/2026/NĐ-CP).
- A termination entered after its period's pay is paid out: a back-pay style allowance line on the open payroll is the follow-up.
- The two payroll samples C18 and C19 need the accountant's review like the others.

## Statutory policy

- Contribution rates for BHXH, BHYT, BHTN and the trade union fee (employee and employer shares), contribution caps, base salary, regional minimum wage, family deduction amounts, the progressive PIT schedule and the tax-exempt overtime hour limit are **not hard-coded**. They are params with effective dates.
- Their values ship in Vietnam's policy bundle ([Payroll engine](#payroll-engine)). A tenant's own values are kept apart, in `hrm.policy_changes`: one of the same date takes the bundle's place, any other is a version of its own.
- **A saved value is the tenant's, even where it equals the bundle's.** No row means the bundle's value is inherited and follows later bundles; a row never does. The upgrade told the two apart in the old `hrm.legal_params` by the audit log, not by value: saved in the app is the tenant's (`user`); never saved and as seeded is inherited; anything else is `legacy_unknown` and kept.
- A payroll picks insurance parameters by pay period and tax parameters by [pay date](#pay-date), never by creation date. A value read by the period that changes between the first and the last day of the period is refused (`policy_changes_within_period`, naming the parameter and the date): the law, not the app, says which one a month takes. Vietnamese values change on the first of a month.
- A value that no longer fits the rest (a rate above 1, a schedule that falls) is refused, as is one whose range, from its effective date until before the next version, overlaps a closed pay period of any legal entity; for a tax value, the pay date of any closed payroll falling in that range. Both are checked when it is proposed and again when it is approved.
- **Two people make every change.** One with `hrm.policy.edit` proposes it, another with `hrm.policy.approve` (role `policy_approver`) approves, rejects or defers it; both permissions count only tenant-wide. Reading the policy, its proposals and history needs either of them, at any org unit. Whoever proposed a change never decides on it, even holding both; the database refuses it too, and no setting turns this off. The proposer may withdraw it while it waits. A value and date have one waiting change at most.
- A change is one of three kinds: `statutory_update` (the law changed: the document and its date of issue are required), `bundle_correction` (the bundle has it wrong: the document and what is wrong), `return` (drop the tenant's own value and inherit the bundle's again). Each approved change replaces the one before it on the same date and keeps it in the value's history; every step is audited.
- **A new bundle waits for approval.** A version of the app that brings another bundle keeps computing with the one last approved, until someone with `hrm.policy.approve` approves the new one; an installation's first bundle needs none. An installation from before bundles, with posted payrolls or values of its own, starts with the bundle of the rules it had. The tenant's own values stay. Approval is refused (`policy_update_conflicts`) while the new bundle changes a value the tenant replaced, from whatever day theirs starts, or brings a later version that would end one: each is settled first, by a value of the tenant's own on that date or by dropping the old one.
- **Whoever decides on a new bundle or a proposed value sees whom it changes first.** The latest closed payroll of each legal entity is computed again from the inputs it kept, under the rules in force and with the one thing waiting, for its own month and for each later one something in it takes effect in, as if attendance and contracts had not changed. It is a simulation on the past, no forecast, and the page says so, with the source payroll, whose month's rules apply, the day they take effect and what is left out. It shows how many people are affected; with `hrm.salary.view` at the legal entity also the difference in net pay and cost, who, which amounts, and which fund or tax starts or stops applying to them. Someone the new rules cannot price is listed with what is missing. It also says how many could only be computed on trial, whose payroll could not be sent, how many a closed payroll of the month keeps from being added up, and who comes under another tax class (non-residents only to who may read statements). A last day still to come is left out of it. The other payrolls it read for this are audited too. Given the same inputs and rules, the payroll computed after approval is the same to the đồng.
  - Without `hrm.salary.view` there is no amount at all, however many people it is made of: rates are public, and two sums, of two proposals, two months, or before and after a payroll closed, can together tell one person's pay. A count of one or two is hidden too, and every count from whoever proposed the value, since trying one cap after another would tell the highest pay.
  - Nothing is saved, and seeing it is not required to approve; the list of people is audited like reading the payroll.
- **A payroll is not sent while an undecided change would move it** (`policy_updates_waiting`). A change or a new bundle counts when it is not approved, rejected or deferred, and computing with it would use other rules for this period and region; one that only renames or cites something else does not. Computing is always allowed. Deferring needs a reason and a last day, after which the change counts again.
- **Some values turn on what no data tells about a legal entity.** The bundle asks it as a question, with its options as data (`questions`); someone with `hrm.policy.edit` tenant-wide answers for each legal entity, on `/hrm/policy`, and `hrm.legal_entity_facts` keeps the option, its date, the period it holds from, the basis, who and when. An answer is never edited: a new one holds from a period not closed yet.
  - A payroll of a period the question covers computes without an answer, saying it assumes the ordinary value, and is not sent or posted (`legal_entity_unconfirmed`). Only that legal entity waits. The rules read the answer as a fact of the legal entity, so a payroll computed before it was given, or changed since, is computed again before it is sent. In a bundle up to 2026-12.5 an answer whose own value it does not hold keeps payrolls from being sent while it lasts (`legal_entity_unserved`); no later bundle has such an answer.
  - The usual answer may be given for several legal entities at once, only for those whose closed payrolls show the date it needs (`legal_entity_history_unknown`); for any other the date is entered. Every other answer is given one legal entity at a time, with its date.
  - An answer is recorded in place of the one its author read: one given since refuses the whole request (`legal_entity_answered`), and several at once never replace an answer that stands. Answers for one legal entity go one at a time, and not while its payroll closes.
  - An answer keeps what was asked when it was given: the option and its `revision`, the date and its kind, or the closed period that stood in for the date. Under a new bundle it stands while the option is there with the same revision and kind of date, and the date is still allowed (or the closed period still shows it). Otherwise payrolls wait for it to be given again (`legal_entity_outdated`); the history shows it as it was given. What follows from an option is read from the bundle in force, never from the answer. An option that comes to mean something else under the same ID raises its `revision`.
  - The questions of a bundle waiting for approval can be answered already; payrolls go by those of the bundle in force. A waiting bundle that asks otherwise in a payroll's period holds it up like one that changes a value (`policy_updates_waiting`).
- **Occupational accident insurance from February 2027** (Decree 424/2026): everyone insured here is, at a rate that goes by what the legal entity is (`vn.oa_class`). The question `oa_case` and how many people it insured tell which:

  | The legal entity | Rate |
  | --- | --- |
  | Any not below | `oa_employer`: 0.3% from 01/02/2027, 0.5% from 01/01/2028 |
  | Holds an old 0.3% decision, to its last day (Article 7.2) | `oa_decided`: 0.3% |
  | Formed from a cooperative or a household business from 01/02/2027 to 31/12/2030, in its first twelve months, the month formed in included, with 1–10 people and never more (Article 3.1.c) | `oa_new`: 0% |
  | The same, in a month with more than ten people (Article 3.1.d) | ordinary, for the whole month |

  0% is still insured: the time counts and the person is reported. A value of the organisation's own for `oa_employer` changes the ordinary rate only. Left open, so computed at a trial rate and not sent (`policy_unsettled`), for that legal entity alone:
  - It once had more than ten people and has ten or fewer now: no text says whether 0% comes back. The ordinary rate on trial.
  - Counting its people one way gives ten or fewer and another way more, or nobody. The ordinary rate on trial.
  - Its 0.3% decision ends within the month. 0.3% on trial.
- **How many people a legal entity insures** is counted by each payroll from contracts and the social insurance table, before anyone's pay, so a payroll of the month counts the same as another. One person counts once, whatever profiles they have. The law does not say how to count, so there are two numbers: **for sure**, those insured here and still there on the last day, and **at most**, with those on unpaid leave, there for part of the month, or insured through another employer. A rate waits for the law only where the two give different ones.
  - Months before it count from the closed payroll of each month; one without is stated on `/hrm/policy`, both numbers with their basis. While one is missing the payroll is not sent (`headcount_missing`), never taken for one below the limit. Months are asked only while the rate turns on them.
  - Once closed, a month keeps its rate. When an earlier month is closed again or stated with other people, a later closed one may come to another rate: the next payrolls of that legal entity name it, with what it would cost, and are not sent (`headcount_changed`) until it is cancelled and computed again, or someone states on `/hrm/policy` that it was put right with the authority. Neither changes the closed payroll.
  - Numbers a payroll counted are shown with `hrm.employee.sensitive` only (on a payroll also `hrm.salary.view`): among few people a count tells of one.
  - A contract type given another category after a month closed does not reopen that month's count.
- Overtime multipliers are fixed law and live in code.
- Each legal entity's minimum wage region is a setting, because the BHTN cap depends on the region.
- The screen "Quy định & mức đóng" (`/hrm/policy`) lists each value with the version in force, the next one and its source (the bundle, the tenant's own, unknown origin), and what waits for a decision; a value's page has its versions and history. The HR overview counts what waits for the user. No notification is sent yet.
- Parameter names are stored as translation keys ([techstack.md](../docs/techstack.md#i18n)).

## Localisation

The general rules are in [backend.md](../docs/backend.md#localisation). In HRM:

- **Data:** the statutory values above.
- **Policy data:** who pays the three insurances, the trade union fee and PIT, on what, by which method: `localisation/vn/bundle.json`, read by the `pay` engine ([Payroll engine](#payroll-engine)).
- **Code:** pay for the days worked, overtime, unused leave and the termination allowance (`localisation/vn`); leave accrual, the statutory reports and the PIT authorisation (still in `hrm`).
- **Still tied to Vietnam:** the reports, the business line types for the funds (`fundKind`), and the names and groups of the statutory values on screen.
- **Next:** the rules Vietnamese payroll gets wrong today ([Still open](#still-open)), then a full comparison between bundles. Decisions, order of work and open questions: [payroll-localisation.md](../docs/payroll-localisation.md).

### Payroll engine

- `internal/modules/hrm/pay` computes contributions and taxes from policy data. It is pure (no database, clock or setting) and names no country; a test and the linter keep it so.
- A **policy bundle** is one country's rules as a file: dated **params** (amounts, rates, schedules) and **elements**, each a contribution or a tax with its base (what it includes, deducts, allows, its floor and cap) and an ordered list of rules saying who it applies to and by which method. The methods are Go: `rate_share`, `rate` (one rate, on the employee) and `brackets`. A rule that covers may have a base of its own, which takes the place of the element's whole. A bundle is read strictly: an unknown field, method or fact is refused.
- A param with `"use": "annual"` is read only when a year is settled, as of its last day: no payroll's policy holds it, so a new or changed one neither moves nor holds up a payroll, and an element that reads it is refused.
- A bundle may ask **questions** about each legal entity: the param an answer matters to, from which day, and options, each with the date that goes with it. A question only collects the answer. To the rules an answer is a fact of the legal entity, with whether it still holds in the period and the months since it was formed: a classification says what follows from it. How long an option lasts and from when the param is not right for it, which older bundles said on the question, is still read for those.
- **What a rule may ask.** A condition asks one fact, one amount or one **classification**. A tax, which is computed after the contributions, may also ask what the employee paid of them with this payment (`contributions`). A number is compared; a choice is one of a list. A few **facts** mean the same in every country (age, kind of contract, days unpaid); a bundle declares its own, each with whose it is: the person's, the employment's or the legal entity's. Where the pay date stands to a contract is asked only by what goes by the pay date, days of the period and what the legal entity is only by what goes by the period; a bundle that mixes them is refused. A classification is a table giving one of a few values by the first rule that holds. It asks facts and amounts, never another classification; one about a person or a contract never asks a total over people, since totals are added up from what each person is. A rule may give its method other arguments for some values of a classification (`per`): how much someone pays may turn on what the employer is without repeating who is insured.
- **Unknown is not no.** A rule is passed over only when one of its conditions is known not to hold; one that only a missing fact keeps from being decided stops the computation, naming the fact. A bundle may say what counts while nobody stated a fact: `unstated`, where silence has a plain meaning, or `trial`, a value to compute with whose amounts do not count yet. A rule the law leaves open is marked `unsettled`, likewise. A policy holds only the facts its rules ask: one a bundle declares and no rule asks for moves no payroll.
- A bundle may declare a fact answered by what a person was already paid (`earlier`: an element, a pool, a window). A closed payroll of any legal entity here that holds such a payment answers yes; without one it is no unless they state otherwise. A payroll from rules that added nothing up proves neither: the statement decides, else the trial value.
- A case holds what is stated as of the period and, when a rule asks it, as of the pay date (`stated_on_pay_date` in the line's inputs, with the statement each came from). An element or a classification reads the set of its own `recognition`, whichever element asks the classification.
- A result carries its trace: the rule, the other rules that hold too, and every fact read with where its value comes from.
- Whoever publishes a bundle reads its tables with `Tables`: rules that never apply, values never given, and pairs whose order decides. A test pins Vietnam's. It is not part of reading a bundle, so a later version of the app never refuses one already in force; for the same reason every released revision is kept as test data and has to stay readable with the same fingerprint.
- **Accumulation.** A rule computes payment by payment unless it declares a window: a month, a quarter or a year, from any day up to the 28th. It then computes everything recognised in the window, less what the earlier payments withheld. Payrolls feed it ([Payments that add up](#payments-that-add-up)); Vietnam's income tax by the schedule is such a rule.
  - What adds up is one payer's payments to one person, of one element as declared for one jurisdiction, in one window and one **pool**, the kind of income the rule names. A rule without a window is in no pool, so income taxed at one rate never enters a progressive total.
  - A payment comes before another by the day it is recognised, then by its number that day; being posted says nothing. One recognised later in the window and already computed stops the computation. So do two payments of one account computed at the same time, and a case that does not say what came before it: not said is not nothing.
  - The engine writes what a payment leaves to the later ones and reads it back: on each side what was withheld, returned and set aside. Withheld, less returned, set aside and carried, is what the window owes.
  - When more was withheld than is due, the rule says what follows: `refund`, `carry_forward` within the window, `annual_reconciliation`, or `manual_review`, which leaves the first three to a person. An excess is never dropped. When a legal entity rounds in total, a unit that allocation moves between two people is carried without a decision.
  - When the price changes within a window, the rule says whether the whole window is priced again by the law in force (`restate`) or refused (`refuse`). It is always refused when what the base is made of, the window or the pool changes while a window is open, and when the person moves to a region whose values differ within one element. A tax that deducts all contributions takes a new one in without that being a change.
- Contributions are computed first, then taxes on what they leave. Rounding is the legal entity's mode, per share.
- What the policy cannot price is an error naming it, never a value in its place: two versions of a rule within one period, a place the bundle does not name, a missing fact.
- A bundle declares how far it serves each part of payroll (supported, partial, unsupported). Vietnam's is partial everywhere but electronic filing, which it lacks.
- `localisation/vn` depends on `pay` only. The calculation it replaced is kept in its tests, and the two are compared on random payrolls until a rule is changed on purpose.
- Two countries are test data: Xland, invented, needs no Go at all; Singapore's CPF adds one method.

### Pay items

- A result is a list of **items**: code, class and amount. The class says how it counts: `earning` adds to gross; `contribution` and `tax` are withheld from it; `employer` is paid on top; `contribution_base` and `tax_base` only explain. Gross, net and cost are added up from the items in one place.
- The two sides of a fund are one code (`vn.si`) in two classes. A contribution or tax carries its name from the policy; the app names the other items itself. A payroll lists its `columns`, so screens, the export and payslips show whatever items there are, with no fund named in them.
- Payroll lines and frozen payslips stored before items keep their old form and are read as items; a payslip already printed keeps its old layout.

### Policy kept with a payroll

- `payrolls.policy` holds the rules a payroll was computed with: the resolved params and elements, which values were the tenant's and what the bundle said instead, the bundle's publisher, revision and digest, a digest of the whole, the engine's version, the calendar and the rounding. It names no person and no pay, so it is not encrypted. Payrolls computed before it was kept have none.
- It explains a payroll for as long as the payroll exists. Computing it again to the same amounts is promised only with the same `pay.EngineVersion`, which goes up when the same input may give another result; a test fails when results change and it does not.

## Rounding

The default is `line`: each employee × each item (salary, each insurance type, PIT) is rounded separately. When a legal entity chooses `total`, the difference is allocated down to each employee by the largest remainder method, so payslips, the payroll and business lines always agree.

## Business lines

Only payrolls produce business lines, on moving to `posted`:

| Line type | Party | Org unit |
| --- | --- | --- |
| `salary_expense` (salary and allowance expense) | — | The employee's department |
| `employer_insurance_expense` (employer's share of insurance) | — | Department |
| `salary_payable` (payable to employees, after deductions) | — (aggregated) | Department |
| `social_insurance_payable`, `health_insurance_payable`, `unemployment_insurance_payable` (owed per fund, both shares) | — | Legal entity |
| `union_fee_payable` (union fee, employer's share) | — | Legal entity |
| `pit_payable` (PIT withheld) | — | Legal entity |

- Every line is aggregated by department or legal entity. Business lines and the ledger are not encrypted, so they must not carry per-person amounts.
- Payables detailed per employee live in `hrm.payroll_lines` (encrypted), and are reconciled when salaries are paid.
- A unit with fewer than three paid people rolls up into its parent before posting, so the ledger never shows the pay of one or two people (see [Personal data](#personal-data)).
- Payrolls posted before the split per fund carry one `insurance_payable` line instead of the four.
- Mapping these line types to accounts is the job of `accounting`.

## Reports

Excel files of the statutory filings, one legal entity and one period each, through `dataio` exports:

| Kind | Form | Period |
| --- | --- | --- |
| `hrm.report.d02lt` | D02-LT, Quyết định 366/QĐ-BHXH (from 05/2026) | Month |
| `hrm.report.pit_05kk` | 05/KK-TNCN, Thông tư 89/2026/TT-BTC (from Q3/2026; every employer files quarterly) | Quarter |
| `hrm.report.pit_05qtt` | 05/QTT-TNCN, Thông tư 89/2026/TT-BTC (from tax year 2026) | Year |
| `hrm.report.pit_05_1bk` | 05-1/BK-QTT-TNCN, table 1 | Year |
| `hrm.report.pit_05_2bk` | 05-2/BK-QTT-TNCN | Year |
| `hrm.report.pit_05_3bk` | 05-3/BK-QTT-TNCN | Year |

- Figures come only from posted payrolls and the employee profiles; nothing is stored. D02-LT takes the pay periods of the month and the one before. The PIT forms take the payrolls whose [pay date](#pay-date) falls in the quarter or year: a March payroll paid on 5 April is in the second quarter.
- A period without a posted payroll that belongs in the report refuses it (`report_payroll_missing`, naming the months). For the PIT forms, where a missing period belongs is told by its draft's pay date, else by the [pay calendar](#pay-calendar), else by the delay of the nearest posted payroll (the next one, else the last): a company paying on the 5th of the next month needs June to August for the third quarter. Periods before the first one here are not missing once the [opening figures](#figures-from-before-mmerp) are posted: the PIT forms take what they state by month and class, D02-LT their insured salaries as the month before.
- Flat sheets: list forms have the official column headings, with their codes, as the first row; declaration forms are rows of indicator, code and value under the header fields. Each form version is its own layout in code; earlier periods are refused (`report_form_not_supported`).
- D02-LT: insured salary positive now and not before is an increase ("Đi làm lại" only for who was insured on an earlier posted payroll of the legal entity), the reverse a decrease (the termination date, a move to another legal entity, the 14-day rule, or still working and no longer in BHXH, with the reason), a changed amount an adjustment.
- **Tax classes.** The returns have each payroll line under one class: progressive (a resident's, by the schedule), flat (a resident's, 10% of the whole: Decree 253/2026, Article 50.2) or non-resident. They go by line, not by person: who was paid at 10% on trial and by the schedule later is in both.
  - 05-1/BK has the progressive lines, 05-2/BK the other two, a row for each person and class; [15] is the insurance the calculation took off, none at 10%. Someone with nothing withheld (a commitment, or under the threshold) is on 05-2/BK with no tax.
  - 05/KK and 05/QTT split amounts between residents and non-residents by line. A person is counted once, by their latest pay of the period. [16] counts residents under a labour contract at some time of the period.
  - 05-3/BK lists what the progressive lines deducted, for who the company does not finalise for.
- **Where the class comes from.** Rules that ask the classification `vn.tax_class` leave it in the line, and it holds unless what they asked has changed since the payroll closed ([Changed after closing](#changed-after-closing)). Bundles before `2026-12.8` have none, nor has a pay date before July 2026: they tax everyone by the schedule, which proves nothing of their class. Such a line is taken as progressive unless something says otherwise as of its pay date: paid after leaving or on the last day, no contract, a contract for services or under 3 months, a contract type nobody declared, two kinds of contract in the period, stated as a non-resident, or a foreigner whose residence is not stated.
  - A line with such a sign has to be confirmed under a class, with a note, on "Diện tính thuế" (`/hrm/pit-classes`); until then the PIT returns of its period refuse (`pit_class_unconfirmed`, naming the people). mmerp suggests none. A confirmation is good for the signs it was given on and is asked again when they change.
  - Confirming changes no amount: a line reported as flat shows the tax that was withheld, not 10%.
  - Needs what the returns need, and `hrm.payroll.edit` to confirm. The class, the signs and the note are encrypted (`hrm.pit_line_classes`) and audited as sensitive. A last day still to come counts as not entered.
- Finalisation: the authorising employees are those HR recorded for the legal entity and year (`hrm.pit_authorisations`, one legal entity per person per year, all their profiles counted, chosen among those on its posted payrolls paid in the year; the signed 08/UQ-QTT-TNCN is attached to the employee profile); the year's tax uses the schedule in force on 31/12 with its monthly bounds × 12; at most 50,000 đồng still due is waived.
- **What a year deducts is not what its payrolls did.** The monthly deductions only set the tax withheld on account; for who the company finalises for, the year gives its own, however many times they were paid (Decree 253/2026, Article 48):
  - their own for the months of `personal_deduction_months` (12), at the amount in force on 31/12, also when they worked part of the year or the year had eleven pays;
  - for a foreigner who first came to Vietnam in the year, from the month they arrived (`arrived_month`, [11] of 05-1/BK), which HR records with the authorisation. Being away for a while, or having been here before, takes no month off. mmerp does not know who is a foreigner: the page asks;
  - each dependant for the months of the year within their `deduction_from` and `deduction_to`, whether or not the person was paid in them; 05-3/BK lists the same months.
  No more is used than there is income after insurance. For everyone else 05-1/BK and 05-3/BK keep what the payrolls deducted.
- **Who may authorise** (Article 51.2) is judged on the day the year is finalised, `finalised_on`, which HR enters and which comes after the year. Without it nobody is judged and nothing is recorded.

  | `eligibility` | When | HR |
  | --- | --- | --- |
  | `eligible` | Employed that day, under a contract with the legal entity of at least `pit_authorisation_contract_months` (3) by its own term, and another or the same one in the year | Records what the person declared |
  | `review` | Only shorter contracts in the year (`contract_in_year`), none long enough on the day (`contract_now`), pay with 10% withheld (`flat_income`), which stays out of the finalisation (Article 51.1.b) if HR confirms it averages no more than 15 million a month, or a foreigner who arrived in the year, whose residency mmerp does not know | Records it with a note of what was checked, kept with the reasons it answers |
  | `ineligible`: the law says no | Not employed on the day (`left`), or never under a contract long enough (`short_contract`) | Cannot; the person finalises for themselves |
  | `unsupported`: the law may allow it, mmerp cannot work it out | Another legal entity paid them too in the year (`other_legal_entity`) or employs them on the day (`moved`), or part of their pay was a non-resident's or flat without 10% withheld, or none was progressive (`not_progressive`) | Cannot, from mmerp |

  - Terms of contracts that follow one another are never added up. A contract long enough counts however little of it was worked. All profiles of a person count, so who left and came back is judged on the profile they are back on.
  - `other_income` is what the person declared on 08/UQ-QTT-TNCN: `none` (51.2.a) or `withheld_10` (51.2.b: averaging no more than 15 million a month, with 10% withheld). It has no default. Anyone with other salary, or claiming the deductions of Article 49 or a reduction, finalises for themselves (51.3) and is not recorded.
  - Saving refuses with `pit_authorisation_ineligible`, `pit_authorisation_unsupported` or `pit_authorisation_review`, naming the people. The yearly reports judge again on the recorded day: a termination entered since, a reason nobody reviewed, or an authorisation from before the day was asked makes them refuse the same way.
- Settling a year needs the policy bundle with the annual rules: while it waits for approval, recording authorisations and the yearly reports of a year with any refuse (`report_policy_waiting`); payrolls go on.
- Every report needs `hrm.salary.view` at the legal entity and `hrm.employee.sensitive` at each employee's current unit, when it runs and at every download; identifiers read are audited (`hrm.employee_sensitive_exported`, `hrm.dependents_viewed`).
- Not built: withholding certificates (electronic documents with a registered series and a digital signature, Decree 123/2020, Decree 70/2025), electronic filing.

### Still open (reports)

- How D02-LT declares someone insured against work accidents only, another employer paying the rest. It leaves them out; the reports page names them (`GET /hrm/accident-only/{legal_entity}/{month}`) for HR to declare.
- Whether the BHXH office takes D02-LT as the QĐ 366 PDF layout or the eBHXH xlsx (with unit details), and the wording of its column 18.
- Someone away for a whole month, then out of the fund the next while still at work: the first month lists them as away, and no row says they left.
- Whether a termination mid-month is a decrease from that month or the next.
- Whether pay with 10% withheld by the legal entity that finalises, not by another one, stays out of the finalisation: Article 51.1.b speaks of income elsewhere. HR confirms each.
- The form of the commitment not to have tax withheld and of the year-end list of who gave one (Article 50.2): Appendix I of Thông tư 89/2026 has neither, only 05-2/BK.
- Whether [32] of 05/KK is the whole income for a line confirmed as flat that was computed by the schedule: it has what the calculation taxed.
- Whether [16] of 05-1/BK includes the personal deduction (assumed yes), and the formula of [36] of 05/KK.
- The employer's finalisation deadline for 2026 under Law 108/2025/QH15.
- The TT 89 forms were read from form files and secondary sources; the accountant checks the mapping against the official text.
- Income stated from before mmerp under the schedule counts as pay under a labour contract in [16] of 05/KK: the opening figures do not ask for the contract.
- Someone moved between legal entities by a merger, a split or within one group may authorise the new one for both (Article 51.2.a; [04] and [39] of 05/QTT). mmerp refuses it (`pit_authorisation_unsupported`) until it can add up two legal entities.
- A foreigner under 183 days in the calendar year whose first tax period is the 12 months from their arrival (Article 66.1), or who leaves Vietnam before the year ends: not supported.
- A legal entity that finalises before its year ends (dissolved, converted): not supported.
- Whether a dependant was registered with the tax office by 31/12 (Article 48.2.a) is not recorded.
- Article 51.2 is judged on the length of a contract alone, whether for services or labour.

## Personal data

| Level | Fields | Storage |
| --- | --- | --- |
| Sensitive | ID card (CCCD) or passport number, social insurance book number, personal tax code, bank account, salary and allowances, every per-person amount in `payroll_lines` (including captured inputs), `payroll_adjustments`, `payroll_entries` and the opening figures, dependant information, tax and insurance statements | Column encryption; viewing needs a dedicated permission; every read is audited |
| Ordinary personal | Full name, date of birth, gender, address, phone, email; an ID's issue date, issuer and expiry date; the bank's name; the emergency contact's name, relation and phone; punches with the client address and user agent of a web clock-in | Not encrypted; viewed per `Can(view)` (punches: `hrm.timesheet.view`, and the employee their own) |

The system does not collect health information. A leave request's `reason` is plain text, not encrypted, so it must not contain a diagnosis; the leave request form reminds users of this. A medical certificate attached to a leave request is an attachment: not encrypted, anyone who can view the request can download it, and every download is audited.

Dedicated view permissions: `hrm.employee.sensitive` (role `sensitive_viewer`) for sensitive fields of profiles, dependants and tax and insurance statements; `hrm.salary.view` (role `payroll`) for every per-person amount: contract amounts, payroll lines, adjustments and entries; calculating and exporting payrolls also need this permission. The `payroll_viewer` role only sees payroll totals by department, not anyone's amounts; what the income and the taxable income are made of is left out of them, since in a small department one item is one person's. Gross, net, cost, contributions and tax stay, so what a department of one or two people is paid can still be worked out from its totals. An employee reads their own payslips (posted payrolls only) without these permissions; every such read is audited, and amounts never enter the audit data.

Who is about to leave is known only with `hrm.termination.view` at the employee's unit. Without it, a last day still to come is left out of the employee list and profile, the work history, the profile's history (a termination since cancelled included) and the Excel export; the status stays "active" as for anyone else. [Who may authorise](#reports) a finalisation counts them as staying until that day has passed, so the authorisations page, saving and the yearly reports refuse them only then: run the yearly reports again on the day of finalisation. A last day already past shows to whoever may view the employee. An export file holding such a date downloads only while the actor may still know it.

**Copies of salary data** are protected like the original:

| Where | Protection |
| --- | --- |
| `hrm.contracts`, `hrm.payroll_lines`, `hrm.payroll_adjustments`, `hrm.payroll_entries`, `hrm.payroll_opening_pays`, `hrm.payroll_opening_people`, captured inputs | Column encryption |
| `posting.lines`, ledger | Only amounts aggregated over at least 3 paid people by org unit (a smaller unit rolls up to its parent, up to the legal entity), or by legal entity |
| `record.documents.amount` of a payroll | Only the total cost of the whole legal entity |
| Audit log | Sensitive field values are stored encrypted ([documents.md](../docs/documents.md#permissions)) |
| Export files, payslips | Need the salary view permission; temporary files expire; every export is audited |
| Contract attachments | Need the salary view permission; every download re-checks the permission and is audited |
| Logs, error reports | Never contain per-person amounts |

Because salaries are encrypted, SQL cannot sum them. Every aggregation (payroll totals by department, including department totals on a payroll, insurance reports, PIT finalisation) decrypts and computes in the service, and is not stored. At SMB scale (under a few thousand employees), this cost is acceptable.

## Frontend

The `web/src/hrm` area follows the pattern in [frontend.md](../docs/frontend.md). The manifest declares `recordTypes` for leave requests, overtime requests, contracts, timesheets, payrolls, opening figures, employee transfers and terminations. When a leave request changes, including when it is approved from the `core` approval inbox, `invalidate` refreshes the request detail, the request list and the leave balance.

- The menu is in HR's words and grouped: overview; Nhân sự (employee records, org chart, employment contracts, employee transfers (điều chuyển), terminations (nghỉ việc)); Chấm công & nghỉ phép (timesheets (bảng chấm công), attendance (chấm công), leave requests, overtime requests); Tiền lương (payrolls, opening figures (số liệu đầu kỳ), reports); Thiết lập (collapsible, folded by default: contract types, pay components, leave types, shifts (with the clock-in networks), work calendar & holidays, pay calendar (lịch trả lương), statutory policy (quy định & mức đóng), approval rules (quy trình duyệt)). The home tile is "Nhân sự".
- The overview page is the area's entry page. Its description counts the active employees. "Cần xử lý" lists, each hidden when zero or not permitted: requests waiting for the user's approval (links to the approval inbox), leave requests, overtime requests and contracts awaiting approval, and leavers not paid yet. Under it, the five contracts ending first within 30 days, in `warning` from 7 days left. Beside them: last month's closing (org units without a closed timesheet, legal entities without a closed payroll, "Đã chốt" at zero, and the next [pay days](#pay-calendar)) and who is on approved leave today. Each part follows the user's permissions and scope.
- The HRM area is for people with an HRM role; anyone else who opens it is sent home. The org chart is open to every signed-in user, inside HRM and in the personal space.
- Everyone else, direct managers included, uses the personal space (`web/src/hrm/me`, home tile "Cá nhân"): own timekeeping, payslips, leave and overtime requests, profile and org chart. A direct manager also sees "Nhóm của tôi": their reports' leave and overtime requests, past ones included (`GET /hrm/leaves?reports=true`, `GET /hrm/overtimes?reports=true`; shown when the self-service actions say `has_reports`). Their requests, and links to them from notifications and the approval inbox, open in the personal space, where the approver approves.
- The HRM approval rules screen lives in the HRM area (`/hrm/approval-rules`) and shares components with `core`.

## Proving flow

The sample flow "leave and payroll" in [documents.md](../docs/documents.md#sample-flow-leave-and-payroll) is the scenario set that proves the core with HRM.
