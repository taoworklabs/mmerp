# Glossary

A term used by two products must have the same meaning, or the two must use different names. Each product adds its own section below the Core section.

## Core

- **Tenant** (vi: "Tenant"): an organisation (company) using the system. Each tenant has its own database.
- **User** (`iam`, vi: "Người dùng"): a sign-in account. Not synonymous with any person record in the business domain.
- **Session** (vi: "Phiên"): a still-valid sign-in of a user, stored in `iam.sessions`. Signing out or revoking ends it immediately.
- **Actor** (vi: "Người thực hiện"): the user performing an operation, carried in the request or job context; the person recorded in the audit log.
- **Authorization version** (`authz_version`, vi: "Phiên bản phân quyền"): a string that changes whenever a user's permissions change; the frontend compares it with the `X-Authz-Version` header to clear stale data.
- **Org unit** (vi: "Đơn vị tổ chức"): a node in the tenant's org tree.
- **Legal entity** (vi: "Pháp nhân"): an org unit with `kind = company`, carrying a tax code.
- **Org unit kind** (`kind`, vi: "Loại đơn vị tổ chức"): `group` (group, the root of a corporate group, above the legal entities), `company` (legal entity), `branch` (branch), `department` (department). Branches and departments always sit under exactly one legal entity.
- **Role** (vi: "Vai trò"): a set of permissions declared in code by a product (`hrm.hr`), granted to a user at an org unit or tenant-wide. A grant at a unit applies to its whole subtree. Some roles can only be granted tenant-wide (e.g. `hrm.approval_admin`).
- **Tenant administrator** (`core.admin`, vi: "Quản trị viên"): the role that administers the tenant and holds every product permission except the sensitive ones, which still need a role.
- **Locked account** (vi: "Tài khoản bị khóa"): a user an administrator has locked: sign-in is refused and every session ended. The name stays on past records, and the user still resolves into approvals, notifications and jobs. Unlocking restores sign-in.
- **Temporary lock** (vi: "Khóa tạm thời"): the automatic block of a typed login for a few minutes after too many consecutive wrong passwords. Counted per login, unknown logins included; not the same as a locked account.
- **Password policy** (vi: "Chính sách mật khẩu"): the tenant-wide rules for a new password (length, required character classes, must not contain the login or name). Checked only when a password is set.
- **API key** (vi: "Khóa API"): a secret that lets a program act as one user, with its own scope (products, read or write), expiry and revocation. Its powers never exceed the user's and never include sensitive permissions. Audit records the key as well as the user. Not built yet.
- **Agent** (vi: "Tác tử AI"): a program, usually driven by an AI model, calling mmerp with an API key. An agent is never an actor of its own: the actor is the key's user. Agents create and edit drafts; people submit, approve and post.
- **MCP endpoint** (vi: "Cổng MCP"): `/mcp`, the Model Context Protocol server in the binary, exposing tools derived from the record type registry and the API to agents. Not built yet.
- **Root account** (vi: "Tài khoản root"): the one user, login `root`, created at startup from `ROOT_PASSWORD`, holding tenant-wide `core.admin`. The UI and API cannot lock it, revoke its `core.admin` or reset its password.
- **Permission** (vi: "Quyền"): `<product>.<object>.<action>`, e.g. `hrm.employee.view`. Users get permissions through roles; individual permissions are never granted.
- **Scope** (`Scope`, vi: "Phạm vi"): the org units where a user has a permission, expanded to their subtrees, or the tenant-wide flag.
- **Sensitive field** (vi: "Trường nhạy cảm"): a field encrypted in the database; viewing it needs a dedicated permission and every view is audited.
- **Product** (`product` in code, vi: "Phân hệ"): a bundle of modules that can be enabled or disabled. `product = 'core'` marks tenant-level roles and has nothing to do with the `core/` directory.
- **Enabled products** (vi: "Phân hệ được bật"): the list of products the tenant may use. Read from configuration (`PRODUCTS`).
- **Locale** (`locale`, vi: "Ngôn ngữ"): `vi` or `en`, per user. Data entered by users is not translated.
- **Error code** (vi: "Mã lỗi"): a stable string returned by the API with parameters (e.g. `period_locked`); the frontend translates it. Part of the API interface.
- **Operation class** (vi: "Lớp hành động"): read, export or write. A product that is not enabled, or has been disabled, can still be read and exported, but not written.
- **Module**: a package in `core/`, `shared/` or `modules/`, with its own schema and tables.
- **Area** (frontend, vi: "Khu vực"): a product's part of the UI, the directory `web/src/<product>`, entered through its `index.ts` manifest.
- **Record type** (vi: "Loại bản ghi"): `<module>.<type>`, either a document or a catalog, registered with `record` to use the shared features.
- **Permission declaration** (vi: "Khai báo quyền"): what a record type states, for each action on its records (view, edit, post, cancel, export, print, view files, attach, and create and import before a record exists), about the permission that grants it, checked at the record's org unit. An action the type does not declare is not available on it (e.g. a payroll has no attachments).
- **Relation grant** (vi: "Quyền theo quan hệ"): a record type's rule that grants a declared action to a user related to the record without the permission, e.g. an employee on their own leave request, or their manager viewing it.
- **Document** (vi: "Chứng từ"): a record with a number, a date, a legal entity and a lifecycle held by `record`.
- **Catalog** (`record.Catalog`, vi: "Danh mục"): a record type that is master data, with no lifecycle (e.g. the employee profile).
- **Document status** (vi: "Trạng thái chứng từ"): `draft`, `pending_approval`, `posted`, `cancelled`, held by `record`. Says only whether the document is in effect and whether it can be edited.
- **Progress status** (vi: "Trạng thái thực hiện"): the business progress of a document (delivery, payment…), held by the module that owns the document, under its own name. Does not decide whether the document can be edited.
- **Version** (`version`, vi: "Phiên bản"): a number incremented after every write to a document, used to detect conflicts when two people edit at once.
- **Dependency**: something a module requires from another product (`deps.go`). Never a no-op.
- **Hook**: an optional reaction of another module (`hooks.go`). May be a no-op.
- **Approval field** (vi: "Trường duyệt"): a field a document type declares for use in approval conditions (e.g. `days`, `leave_type`). Its kind is number, choice, org unit or set.
- **Set field** (vi: "Trường tập hợp"): an approval field holding the distinct catalogue ids a document's lines reference, e.g. the items of a quotation; a condition tests whether it has a given id.
- **Approval instance** (vi: "Lần duyệt"): the whole approval of one submitted request for an action — `post`, `cancel`, or a module's own action — with its own id and submitted `version`. Withdrawal, rejection or completion closes the instance; resubmitting, or requesting the action again, opens a new one.
- **Approval request** (vi: "Yêu cầu duyệt"): an approval instance for an action other than `post`. It holds the document without changing its row or `version`; completing it runs the action itself, instead of a status transition.
- **Held document** (vi: "Chứng từ đang chờ duyệt yêu cầu"): a document with an open approval request. No write on it succeeds, including a dependent write from another document; `allowed_actions` keeps only `print` and `export`.
- **System job** (vi: "Job hệ thống"): a job type listed explicitly in code, run as the system actor. **User job** (vi: "Job thay người dùng"): every other job; runs with the requester's permissions, re-checked when it executes.
- **My background jobs** (vi: "Việc chạy nền của tôi"): the list of user jobs the user requested, with status, error rows and result file. Each user sees only their own jobs. Administrators can also see system jobs, without the job parameters.
- **List view** (vi: "Chế độ xem danh sách"): a named filter of a list, saved by one user on the server; the user's visible columns and widths for that list are saved beside it. Applying a view opens the list's URL with that query.
- **Import** (vi: "Lần nhập"): one load of an Excel file into a data type (`hrm.timesheet`, `hrm.leave_balance`), run as a user job. All or nothing: if one row fails, no row is written, and the import reports each failing row with its reason.
- **Export** (vi: "Lần xuất"): one write of data to an Excel file, run as a user job and audited. The result is a **temporary export file** (vi: "File xuất tạm"): only the requester can download it, and it expires after 24 hours.
- **Print template** (vi: "Mẫu in"): what a record type prints, registered by its module: versioned layouts in code and named text blocks. A print is a PDF produced as an export (`printing.<template>`), so it follows the rules of temporary export files.
- **Text block** (vi: "Đoạn văn mẫu in"): a named piece of plain text in a print template (header, footer, contract clauses) that tenant administrators edit in `vi` and `en`, with `{name}` placeholders from the block's declared list. Each save is a new version.
- **Print snapshot** (vi: "Dữ liệu in đã chốt"): the print data of a posted document, frozen in the transaction that posts it (or at the first print, for documents posted before printing existed). With the layout version, locale and text blocks pinned at the first print, every reprint of a posted document is identical.
- **Period lock** (vi: "Khóa kỳ"): the closing date of a legal entity. Documents dated on or before the lock date cannot be created, edited or cancelled.
- **Document number** (vi: "Số chứng từ"): a number issued by `numbering` when a draft is created, per type × legal entity × year, in the form `NP-2026-00001`. Deleting a draft leaves a gap.
- **Code series** (vi: "Dãy mã"): a counter of `numbering` issuing codes for one catalogue (`sales.customer`, `partner.partner`, `item.item`, `hrm.employee`) when the user leaves the code empty, in the form `<prefix><5 digits>` (`KH00001`). One per tenant; tenant administrators edit the prefix, the count goes on. Issued codes skip codes typed by hand.
- **Approval rule** (vi: "Quy trình duyệt"): the approval flow of a document type: approval steps arranged in sequence, choose-one splits and parallel splits, plus a fallback role.
- **Approval inbox** (inbox, vi: "Hộp duyệt"): the list of approval instances waiting for the user at an open step they have not voted on.
- **Approval gate** (vi: "Cổng phê duyệt"): an interface defined by `record` to ask whether a status transition needs approval; `approval` implements it.
- **Approval flow** (vi: "Luồng duyệt"): a sequence of approval steps, choose-one splits and parallel splits, run top to bottom; a branch's body is itself a flow, so splits nest, with no loops or free arrows.
- **Approval step** (vi: "Bước duyệt"): an element of an approval flow: approvers (a user, a list of users, holders of a role, or chosen by the document type) plus an approval count and a rejection count.
- **Choose-one split** (vi: "Tùy trường hợp"): an element of an approval flow with ordered branches, each with a condition; the first branch whose condition holds runs; a final "otherwise" branch always exists and may be empty.
- **Parallel split** (vi: "Cùng lúc"): an element of an approval flow whose branches each have an optional condition; every branch whose condition holds runs at the same time, and the join waits for all of them.
- **Approval count / rejection count** (vi: "Số người cần duyệt / số người từ chối"): on an approval step, the number of approvals that make it pass and the number of rejections that make it reject; 1 to 20, default 1 for both.
- **Delegation** (vi: "Ủy quyền duyệt"): a user's dated declaration that another user votes for them in approval steps while it lasts. One hop: a delegate's own delegation is not followed. A person casts at most one vote per step, whether as a member, as a delegate, or both, and never on a document they submitted or are a subject of.
- **Business line** (vi: "Dòng nghiệp vụ"): a line describing the economic meaning of a document (line type, amount, party, org unit), without an accounting account. The party, when there is one, is always a partner, never an employee; each kind declares whether its lines name one. Written to `posting.lines` exactly once when the document is posted. A payroll's lines never cover fewer than 3 paid people: a smaller unit rolls up the org tree.
- **Legal-entity setting** (vi: "Setting theo pháp nhân"): a setting with a separate value per legal entity (`setting.legal_entity_values`), e.g. the rounding mode or the minimum wage region. A missing value falls back to the default in code.
- **Rounding mode** (`setting.rounding`, vi: "Chế độ làm tròn"): `line` (each person × each item rounds on its own) or `total` (round the total of an item in the document, then distribute the difference down to the lines by largest remainder).
- **Attachment** (`attachment`, vi: "Đính kèm"): a file attached to a record (document or catalog). Viewing needs `view_files`, adding needs `attach`; the record type declares both in its permission declaration. Not available on record types that do not declare them.
- **Discussion** (`discussion`, vi: "Trao đổi"): a record's comment thread, in time order. Anyone who can view the record can read and comment.
- **Comment** (vi: "Bình luận"): one message in a discussion; plain text, never edited or deleted.
- **Mention** (vi: "Nhắc tên"): `@login` in a comment. The mentioned user gets a notification if they can view the record; otherwise the mention is ignored, without telling the author.
- **Notification** (`notification`, vi: "Thông báo"): a line telling a user about an event that concerns them (a document waiting for their approval, their document approved or rejected, being mentioned, their job finished or failed). Carries no record content; opening it re-checks view permission. May come with an email.
- **Mail server** (vi: "Máy chủ mail"): the tenant's SMTP configuration. Without it no email is sent; in-app notifications still work.
- **Journal entry mapping** (vi: "Quy tắc định khoản"): see **Mapping rule** in the Accounting section.

## HRM

Product description: [products/hrm.md](./products/hrm.md).

- **Employee** (`hrm.employee`, vi: "Nhân viên"): a worker's profile. Not synonymous with User; an employee may have no sign-in account.
- **Employee code** (`code`, vi: "Mã nhân viên"): typed by HR or issued from the `hrm.employee` code series, unique within the tenant, case-insensitive. Never changes after creation.
- **Job title** (`hrm.job_titles`, vi: "Chức danh"): what an employee's position is called, a catalog entered by the organisation; the one held at the end of the month is what D02-LT shows in column (3). Not a role: it grants no permission.
- **Work history** (`hrm.work_history`, vi: "Quá trình công tác"): an employee's org unit, job title and direct manager over time. The unit at the end of a pay period has the employee for the whole period.
- **Employee transfer** (`hrm.transfer`, vi: "Quyết định điều chuyển"): a document changing an employee's org unit, job title or direct manager from a date, within one legal entity. `posted` means in force; the profile changes when the date comes. Not a stock transfer.
- **Previous profile** (`previous_id`, vi: "Hồ sơ trước"): the profile the same person left before being rehired or moving to another legal entity. Each profile has its own employer, code, dates, contracts, leave and pay. The linked account and the attendance code move to the newer one on its hire date. Not a transfer, which stays within one legal entity.
- **Emergency contact** (vi: "Liên hệ khẩn cấp"): who to call about an employee: name, relation and phone, on the profile. Not a dependant.
- **HRM roles** (vi: "Vai trò HRM"): `hr` (view and edit employee profiles and leave requests), `viewer` (view profiles only), `sensitive_viewer` (permission `hrm.employee.sensitive`: view and edit sensitive fields and dependants), `leave_admin` (grant and adjust leave balances and manage leave types), `payroll_viewer` (view payroll totals by department, without anyone's amounts), `payroll` (view, create, compute and finalize payrolls; `hrm.salary.view`: view the money items of contracts and payrolls; edit the work calendar; propose changes to the statutory policy when granted tenant-wide), `policy_approver` (`hrm.policy.approve`: decide on changes to the statutory policy that someone else proposed, and on new policy bundles; can only be granted tenant-wide), `approval_admin` (`hrm.approval.manage`: configure HRM approval rules; can only be granted tenant-wide). `hr` also views and edits contracts, overtime requests, timesheets, employee transfers and terminations and manages contract types and job titles; entering contract amounts also needs `payroll`.
- **Employee status** (vi: "Trạng thái nhân viên"): `active` (working) or `terminated` (left, once the termination date has passed in the tenant time zone).
- **Dependant** (vi: "Người phụ thuộc"): a person counted for an employee's family deduction (giảm trừ gia cảnh), from month `deduction_from` to month `deduction_to` (`YYYY-MM`; without `deduction_from` the deduction has not started). All their data are sensitive fields.
- **Employment contract** (`hrm.contract`, vi: "Hợp đồng lao động"): a document; `posted` means in effect. Changed through an **amendment**, which is also a contract pointing to the base contract.
- **Base contract** (vi: "Hợp đồng gốc"): a contract that points to no other contract; it carries the term. Two base contracts in effect for the same employee do not have overlapping terms.
- **Amendment** (vi: "Phụ lục"): a contract pointing to a base contract, with an effective date within the base contract's term, carrying all money items in place of the base contract from that date. Does not change the term.
- **Contract type** (vi: "Loại hợp đồng"): a catalog entered by the organisation (fixed-term, probation…); the approval field `contract_kind`. An amendment takes the type of its base contract. A **fixed-term** type (vi: "có thời hạn") requires the contract to have an end date; an indefinite type has none.
- **Expiring contract** (vi: "Hợp đồng sắp hết hạn"): a `posted` base contract whose end date falls within the next 30 days, today included.
- **Contract in effect on a date** (vi: "Hợp đồng có hiệu lực tại một ngày"): a `posted` base contract whose term covers that date, with the money items of the latest `posted` amendment whose effective date is not after that date.
- **Overtime day kind** (`day_kind`, vi: "Loại ngày tăng ca"): `weekday` (normal day), `weekly_off` (weekly day off), `holiday` (public holiday); decides the overtime multiplier. Entered by hand, and must match the work calendar for the date (a holiday wins over a weekly day off); deriving it from the calendar comes later.
- **Affected date range** (vi: "Khoảng ngày bị ảnh hưởng"): the dates on which a source document changes pay; used to check against finalized pay periods.
- **Leave request** (vi: "Đơn nghỉ phép"), **overtime request** (vi: "Đơn tăng ca"): documents; `posted` means approved.
- **Leave day allocation** (vi: "Phân bổ ngày nghỉ"): how many days of absence a leave request places on each date: its day count spread over the days of its range that are neither a weekly day off nor a holiday, in date order, at most one day per date, half a day on a first or last working date marked as a half day. The day count itself is computed from the calendar. The leave balance, the paid days and the overlap check all read the same allocation. A date holds at most one day of absence across an employee's approved requests, so a morning and an afternoon on one date are allowed and a half day plus a full day are not.
- **Leave balance** (vi: "Quỹ phép"): an employee's remaining leave days in the year, carried days included.
- **Leave accrual** (vi: "Cộng phép hằng tháng"): the system job crediting annual leave month by month under a legal entity's `hrm.leave_accrual = monthly`; each decided month is a row of the accrual ledger (`hrm.leave_accruals`), so a month is credited once.
- **Carried days** (vi: "Phép năm trước chuyển sang"): last year's unused days moved into this year's balance on 1 January, spent first by leave dated before they expire, lapsing at the end of the legal entity's carry-over month.
- **Leave type** (vi: "Loại nghỉ phép"): a catalog entered by the organisation (annual leave, sick leave…); only types with the deduct-balance flag (`deducts_balance`) deduct from the leave balance when a request is approved. A type may cap the days of one request (`max_days`) and may require an attachment before a request leaves draft (`requires_attachment`); both always refuse.
- **Paid by the company** (`paid`, vi: "Công ty trả lương"): a leave-type flag; leave days of a flagged type are paid days (annual leave yes; sick leave and unpaid leave no).
- **Leave balance grant or adjustment** (vi: "Cấp, điều chỉnh quỹ phép"): adding or subtracting days to an employee's leave balance for a year, with a mandatory reason; needs the `leave_admin` role.
- **Timesheet** (`hrm.timesheet`, vi: "Bảng chấm công"): attendance for a pay period of an org unit. `posted` means attendance is finalized. Each unit has at most one non-cancelled timesheet per period.
- **Timesheet line** (vi: "Dòng bảng công"): the days actually worked (0.5 or 1) by an employee on one day of the timesheet. An empty cell means not worked. By convention no attendance is recorded on leave days and holidays, but such lines are still accepted; payroll ignores lines falling on a holiday or weekly day off, and worked days plus paid leave days count at most 1 per day.
- **Shift type** (vi: "Ca làm việc"): a kind of shift: start and end as wall-clock times in the tenant time zone (an end not after the start ends the next day), an optional break inside it, and the minutes a clock-in may be late or a clock-out early and still count as on time. Tenant-wide.
- **Default shift** (vi: "Ca mặc định"): the shift an employee works every day unless a shift day says otherwise. Without one, attendance gives the employee no days worked.
- **Shift day** (vi: "Ca theo ngày"): one employee's shift on one date, overriding the default shift, or "no shift".
- **Punch** (vi: "Lượt chấm"): one clock-in or clock-out of an employee at an instant: the employee's own on the web, entered by HR, or imported from a time clock's file. Plain data, not a document; the timesheet is what payroll reads.
- **Attendance code** (vi: "Mã chấm công"): an employee's ID on the time clock, unique, used to match a clock's file to employees.
- **Attendance** (vi: "Chấm công"): what an employee's shift and punches give per day: days worked (0.5 or 1) and whether they were late, left early or miss a punch. A draft timesheet takes it with "Fill from attendance".
- **Payroll** (`hrm.payroll`, vi: "Bảng lương"): pay for a pay period of a legal entity. `posted` means pay is finalized. Stores all inputs used for the computation.
- **Pay date** (`pay_date`, vi: "Ngày trả lương"): the day a payroll's pay is handed over. Income tax is computed and reported by it; insurance and accounting go by the pay period.
- **Payslip** (vi: "Phiếu lương"): the print of one employee's line of a payroll (`hrm.payslip`).
- **Personal space** (vi: "Cá nhân"): the home tile where a user linked to an employee profile (`hrm.employees.user_id`) sees their own HRM data: attendance, payslips, leave and overtime, profile. It is the only HRM home of anyone without an HRM role, direct managers included.
- **Pay period** (vi: "Kỳ lương"): the date range `period_start`–`period_end`. The first version is always a calendar month.
- **Direct manager** (vi: "Quản lý trực tiếp"): the managing employee (`manager_id`), an HRM business relationship, independent of the permission-scope tree.
- **Reports** (vi: "Cấp dưới"): the employees below someone on the direct-manager chain, at any depth. A direct manager sees their reports' leave and overtime requests under "Nhóm của tôi" in the personal space.
- **Finalized pay period** (vi: "Kỳ lương đã chốt"): a pay period of a legal entity that has exactly one `posted` payroll (`posted_payroll_id`). Source documents whose affected date range overlaps that period can no longer change until the payroll is cancelled.
- **Statutory values** (legal parameters in code, vi: "Quy định & mức đóng"): insurance rates, ceiling multipliers, base salary (lương cơ sở), regional minimum wage, family deductions, personal income tax (TNCN) brackets, the tax-exempt overtime-hour limit, with effective dates. They are the params of the policy bundle, with the organisation's own values (`hrm.policy_changes`) over them. Never hard-coded. A payroll uses the version in effect in its period and refuses one that changes inside it.
- **Policy bundle** (vi: "Bộ quy định"): one country's payroll rules as data: dated params and elements, with who publishes it and how far it serves each part of payroll. Never edited in place.
- **Element** (vi: "Khoản tính"): one contribution or tax of a policy bundle: its base, and the rules saying who it applies to and by which method. Its ID never changes. Not a pay item, which is a money column of a payroll line.
- **Own value** (`hrm.policy_changes`, vi: "Giá trị riêng"): a param's value an organisation saved over the policy bundle's. It stands even where it equals the bundle's; without one the bundle's value is inherited. `legacy_unknown` marks one found at the upgrade with no trace of who set it.
- **Policy change** (`hrm.policy_changes`, vi: "Thay đổi quy định"): a proposal to set a statutory value from a date, or to drop an own value; in force once a second person approves it. Kinds: **law change** (`statutory_update`, vi: "Luật thay đổi"), **bundle correction** (`bundle_correction`, vi: "Bộ quy định ghi sai"), **return** (`return`, vi: "Bỏ giá trị riêng").
- **Deferral** (vi: "Hoãn"): a decision to send payrolls without a waiting policy change or a new bundle through a day, with a reason. After that day it holds payrolls up again.
- **Recognition** (`recognition`, vi: "Mốc ghi nhận"): the date an element goes by, which picks its version and its params': the pay period (`period_end`) or the pay date (`pay_date`).
- **Coverage** (vi: "Diện tham gia"): why an element is or is not paid for someone: `covered`, `covered_elsewhere`, `not_covered` or `suspended`.
- **Jurisdiction** (vi: "Nơi áp dụng luật"): where a rule applies, as a path from the country down (`vn`, `vn.r1` for minimum wage region I). Not a language, currency or time zone.
- **Minimum wage region** (`hrm.wage_region`, vi: "Vùng lương tối thiểu"): region I–IV of a legal entity, a legal-entity setting; decides the unemployment insurance (BHTN) ceiling.
- **Work calendar** (vi: "Lịch làm việc & ngày lễ"): the weekly days off (per **work-week version** (vi: "Phiên bản tuần làm việc") with an effective date, `hrm.work_weeks`; Saturday and Sunday by default) and the list of holidays, including compensatory days off, of a legal entity, entered by HR. The basis for standard working days and paid days, and for shading days off in the timesheet grid. The day count of a leave request is computed from it; the day kind of an overtime request (which must match the calendar) is still entered by hand.
- **Standard working days** (vi: "Công chuẩn"): the number of normal working days in the month per the legal entity's work calendar, including holidays falling on working days. The denominator when prorating pay by attendance.
- **Paid days** (vi: "Công hưởng lương"): the days paid in the month: working days, holidays, compensatory days off and leave days of a type flagged as paid by the company; never more than the standard working days.
- **Salary allowance** (contract line `allowance`, vi: "Phụ cấp lương"): an extra payment tied to the job (position, responsibility, hazard…), with a fixed amount paid every period. Counts toward insurance and the overtime hourly rate.
- **Support payment** (contract line `support`, vi: "Khoản hỗ trợ"): an extra payment not tied to the job (fuel, phone, meals, housing…). Does not count toward insurance or the overtime hourly rate; flagged taxable (`taxable`) or tax-exempt.
- **Back pay** (vi: "Truy lĩnh"), **clawback** (vi: "Truy thu"): an addition or deduction on the payroll of the open period to correct an error in a finalized period. The finalized period's payroll is not cancelled.
- **Adjustment** (vi: "Khoản điều chỉnh"): one back pay (positive) or clawback (negative) for an employee on a draft payroll, with the original period and a reason; counts toward taxable income, not toward insurance.
- **Pay item** (vi: "Khoản lương"): one amount of a payroll line, named by code and class. Earnings: `earned` (pay by attendance), `overtime`, `unused_leave` (unused leave paid out on leaving), `adjustment`, `severance` (severance or job-loss allowance). Explaining amounts: `exempt` (tax-exempt income), `insurance_base` (insurance contribution salary), `personal_deduction`, `dependent_deduction`, `taxable` (taxable income, after deductions). Contributions and taxes by the ID of their element (`vn.si`), the employer's share as its own class. They add up to `gross`, `net` (net pay) and `cost` (gross plus the employer's contributions).
- **Payroll totals by department** (`totals`, vi: "Tổng bảng lương theo phòng ban"): pay items summed by department, decrypted and summed on read, not stored. The `payroll_viewer` role sees only this.
- **Overtime-hour warning** (`overtime_month_limit`, `overtime_year_limit`, vi: "Cảnh báo giờ tăng ca"): a payroll line whose overtime hours exceed the monthly or yearly tax-exempt limit; the excess is taxable.
- **Recompute** (vi: "Tính lại"): a deliberate user action on a draft payroll: gather the current inputs again and recompute every item, run as a user job. Never runs on its own.
- **Inputs hash** (`inputs_hash`, vi: "Mã băm đầu vào"): a hash of the set of source documents with their versions, the policy in force, work calendar, settings and employee data the payroll used. **Sources changed** (vi: "Nguồn đã đổi") when the recomputed hash differs from the stored one; the payroll then cannot be submitted for approval or finalized.
- **Payroll samples** (vi: "Bộ mẫu lương"): sample payroll cases with the expected value of every item, used as the payroll acceptance test ([docs/payroll-samples](./docs/payroll-samples/README.md)).
- **Termination** (`hrm.termination`, vi: "Quyết định nghỉ việc"): a document recording that an employee leaves: date (the last day employed), reason, decision date, handover. `posted` means in force: only then is the employee's termination date set, and cancelling restores the date it replaced. An employee has at most one termination that is not cancelled.
- **Termination reason** (`reason`, vi: "Lý do nghỉ việc"): one of the fixed grounds of Article 34 of the Labour Code (stable codes such as `mutual_agreement`, `employee_resignation`, `dismissal`, `restructuring`), each deciding which allowance it pays.
- **Severance allowance** (`severance`, vi: "Trợ cấp thôi việc"): half a month's average salary per year of service not covered by unemployment insurance, for an employee who worked at least 12 months (Article 46). **Job-loss allowance** (`job_loss`, vi: "Trợ cấp mất việc làm"): one month per such year, at least two months, when let go for restructuring (Article 47). Paid by the payroll of the termination month, untaxed and uninsured.
- **Insurance enrolment list** (D02-LT, vi: "Danh sách tham gia, điều chỉnh BHXH, BHYT, BHTN"): a month's increases, decreases and salary adjustments of a legal entity's insured staff, found by comparing the insured salary on the posted payrolls of that month and the one before.
- **PIT withholding return** (05/KK-TNCN, vi: "Tờ khai khấu trừ thuế TNCN"): a quarter's totals of taxable income and tax withheld of a legal entity, from the posted payrolls paid in it.
- **PIT finalisation** (05/QTT-TNCN, vi: "Quyết toán thuế TNCN"): a year's totals and, for each **authorising employee** (vi: "Cá nhân ủy quyền quyết toán"; who HR recorded as having authorised the legal entity for the year, form 08/UQ-QTT-TNCN, among those it paid that year;), the year's tax due against the tax withheld; listed per person in 05-1/BK and with dependants in 05-3/BK. What the year deducts for them (**annual deduction**, vi: "Giảm trừ của năm") is its own figure, not the sum of the monthly deductions their payrolls took on account.

## Shared master data

- **Partner** (`partner.partner`, vi: "Đối tác"): a company or person known to the whole tenant; identity only (code, name, tax code, address, phone, email, contact person). Tax code is unique among partners when present. Readable and editable by anyone holding `partner.view` or `partner.edit` anywhere.
- **Partner role** (vi: "Vai trò đối tác"): a product's relation to a partner, holding that product's fields and ownership: a customer in Sales, a supplier in Purchasing. A partner's page lists its roles in the units the user may see; each product hands its roles to the partner module (`SetRoleSources`), which reads no product table.
- **Stop trading / reactivate** (vi: "Ngừng giao dịch" / "Kích hoạt lại"): turning a customer's or supplier's active flag off or on. An inactive one is put on no new document, and its documents not yet approved can be neither sent nor approved until it is reactivated.
- **Partner code** (`code`, vi: "Mã đối tác"): issued from the code series `partner.partner`, prefix `DT` (`DT00001`).
- **Partner roles and item roles** (vi: "Vai trò dữ liệu dùng chung"): `partner.viewer`, `partner.editor`, `item.viewer`, `item.admin` (`item.manage`; tenant-wide only), `tax.admin` (`tax.manage`: the VAT rate catalogue; tenant-wide only; anyone signed in reads the rates).
- **Warehouse** (`stock.warehouses`, vi: "Kho"): a place goods are kept, belonging to one legal entity. Each legal entity has a default warehouse.
- **Stock tracking** (`tracking`, vi: "Cách theo dõi tồn kho"): how an item is counted: `none` (no stock, e.g. a service), `quantity`, `lot` or `serial`.
- **Lot** (vi: "Lô hàng"): a batch of one item received together, with an optional expiry date (vi: "Hạn sử dụng").
- **Serial** (vi: "Số serial"): one unit of an item, identified individually; at most one on hand in the tenant.
- **Stock move** (vi: "Biến động kho"): a signed quantity of an item, lot or serial into or out of a warehouse, written once when a document posts and reversed when it is cancelled.
- **On hand** (vi: "Tồn kho thực tế"): the sum of stock moves for a warehouse, item and lot or serial.
- **Stock card** (vi: "Thẻ kho"): the moves of one item in one warehouse over a period, with the opening balance, a running balance per move and the closing balance.
- **Negative stock** (`allow_negative`, vi: "Cho phép xuất âm"): an item counted by `quantity` whose on hand may go below zero. Off by default; never for lots and serials.
- **Stock adjustment** (`stock.adjustment`, vi: "Phiếu điều chỉnh kho"): a document changing on hand by hand, with a reason; how opening stock is entered.
- **Lot suggestion** (vi: "Gợi ý lô"): pre-filling the lots of an outgoing line, earliest expiry first, then earliest received, skipping expired lots. Serials are never suggested.
- **Stock area** (vi: "Kho"): the frontend area holding items, warehouses, on hand, stock card and the stock documents, open to any holder of a `stock.` or `item.` permission whatever products are enabled.
- **Transfer** (`stock.transfer`, vi: "Phiếu chuyển kho"): a document moving goods from one warehouse to another of the same legal entity; both sides move on its date, with no goods in transit.
- **Stocktake** (`stock.stocktake`, vi: "Phiếu kiểm kê kho"): a document recording what was counted in one warehouse; posting moves on hand to the counts. Only the lines it lists are counted.
- **Counted quantity, book quantity, stocktake difference** (vi: "Số lượng kiểm kê, Tồn sổ sách, Chênh lệch kiểm kê"): what was found on the shelf; on hand when the stocktake posted; counted less book, written as stock moves.
- **Moving average cost** (vi: "Giá bình quân gia quyền di động"): the unit cost of an item in a legal entity, recomputed at every incoming move; outgoing moves take it at the moment they post.
- **Stock value** (vi: "Giá trị tồn kho"): the money a stock move carries in or out, signed like its quantity; the sum per legal entity and item is the value on hand.
- **Received not invoiced** (vi: "Hàng đã nhận, chưa có hóa đơn"): goods received from a supplier at the order price whose supplier invoice is not yet booked.
- **Price difference** (vi: "Chênh lệch giá mua"): a supplier invoice's net less the order price of the same quantity; added to the value on hand, or to cost of goods sold when none is left.
- **Cost of goods sold** (vi: "Giá vốn hàng bán"): the value of goods leaving stock through a sales delivery.

## Sales

Product description: [products/sales.md](./products/sales.md).

- **Customer** (`sales.customer`, vi: "Khách hàng"): Sales' **partner role**: a partner the organisation sells to. One per partner per org unit at most. Owns the **owning org unit** that decides who sees it, payment terms, the active flag and its `code`; identity (name, tax code, address, contact) lives on the partner. Not synonymous with User.
- **Customer code** (`code`, vi: "Mã khách hàng"): typed by the user or issued from the `sales.customer` code series, unique within the tenant, case-insensitive. Never changes after creation.
- **Item** (`item.items`, vi: "Hàng hóa, dịch vụ"): one entry of the shared catalogue, goods or a service alike: code, name, unit, default unit price, default VAT rate. Tenant-wide; a catalog record (`item.item`) with its own files and history.
- **Retired item** (`active` false, vi: "Ngừng bán"): an item no new line may take. A line already holding it keeps it: the draft still saves and posts, and an order made from a quotation keeps the quotation's items. Retiring touches no document, so it is undone at once.
- **Quotation** (`sales.quote`, vi: "Báo giá"): a document offering items to a customer at stated prices until its validity date (`valid_until`). `posted` means approved.
- **Sales order** (`sales.order`, vi: "Đơn bán hàng"): a document recording what a customer ordered. `posted` means confirmed. Created from a quotation or directly.
- **Line** (vi: "Dòng hàng"): one item on a quotation or order: description, quantity, unit price, discount, VAT rate, and the amounts computed from them.
- **Discount** (vi: "Chiết khấu"): a percentage off a line's amount, 0 to 100. There is no document-level discount.
- **VAT rate** (`vat_rate`, vi: "Thuế suất GTGT"): an entry of the tenant's catalogue `tax.vat_rates`: the percent itself (`0`, `5`, `8`, `10` as shipped) or `none` (not subject to VAT, "không chịu thuế"), with the dates a line may use it.
- **Subtotal, discount total, VAT total, total** (vi: "Cộng tiền hàng, Tổng chiết khấu, Tiền thuế GTGT, Tổng thanh toán"): sums of a document's lines; total is subtotal less discount total plus VAT total.
- **Ordered** (vi: "Đã lên đơn"): a quotation that a non-cancelled sales order comes from. Derived, not stored.
- **Expired** (vi: "Hết hiệu lực"): a quotation whose validity date is before today in the tenant time zone. Derived, not stored. An expired quotation cannot become an order.
- **Delivery** (`sales.delivery`, vi: "Phiếu giao hàng"): a document taking goods of a confirmed sales order out of one warehouse. `posted` means the goods left. An order may have several (partial delivery).
- **Delivered, committed, available** (vi: "Đã giao, Đã đặt, Khả dụng"): delivered sums an order line's posted deliveries; committed is what confirmed orders still owe; available is on hand less committed. Derived, not stored. On an item's page the three are the whole company's, open to who may view stock.
- **Delivery state** (vi: "Tình trạng giao hàng"): of an order, `none`, `partial` or `full` by delivered against ordered on its stock lines, or `not_applicable` when it has none. Derived, not stored.
- **Sales invoice** (`sales.invoice`, vi: "Hoá đơn bán hàng"): a document billing quantities of a confirmed sales order's lines, at the order line's prices, discounts and VAT rates. `posted` means billed; its date is the revenue date. An order may have several. Not an e-invoice.
- **Invoice state** (vi: "Tình trạng xuất hoá đơn"): of an order, `none`, `partial` or `full` by quantities on posted invoices against ordered, over all lines. Derived, not stored.
- **Customer receipt** (`sales.receipt`, vi: "Phiếu thu"): a document recording money from one customer, by cash or bank transfer, allocated to posted invoices of that customer in the receipt's org unit. "Receipt" alone is avoided: a goods receipt is a different document.
- **Receipt allocation** (vi: "Phân bổ thu"): the part of a customer receipt that settles one invoice. A receipt's amount is the sum of its allocations.
- **Paid, remaining, payment state** (vi: "Đã thu, Còn phải thu, Tình trạng thanh toán"): an invoice's paid amount sums the allocations of posted receipts, remaining is its total less paid, and its payment state is `unpaid`, `partial` or `paid`; an order is `paid` once fully invoiced and every invoice is paid. Derived, not stored.
- **Create sales order** (vi: "Tạo đơn bán hàng"): turning a posted, unexpired quotation into a draft order with the same customer, terms and lines. Repeating it returns the same order while that order is not cancelled.
- **Request id** (`request_id`, vi: "Mã yêu cầu"): a UUID a create form generates once; sending the same create twice returns the first document.
- **Sales roles** (vi: "Vai trò bán hàng"): `staff` and `manager` (customers, quotations and orders, view and edit; same permissions, two names for approval routing), `viewer` (view), `approval_admin` (`sales.approval.manage`; tenant-wide only). They no longer grant partner or item access: Sales users also hold `partner.viewer`/`partner.editor`, and `item.viewer`/`item.admin` to read or manage the catalogue screen (shared roles); picking items on a quotation or order needs no item role.

## Purchasing

Product description: [products/purchasing.md](./products/purchasing.md).

- **Supplier** (`purchase.supplier`, vi: "Nhà cung cấp"): Purchasing's **partner role**: a partner the organisation buys from. One per partner per org unit at most, with an owning org unit, `code`, payment terms and active flag; identity lives on the partner. A company that is both customer and supplier is one partner with two roles.
- **Purchase order** (`purchase.order`, vi: "Đơn mua hàng"): a document recording what the organisation orders from a supplier. `posted` means confirmed. Lines and amounts follow Sales' rules.
- **Goods receipt** (`purchase.goods_receipt`, vi: "Phiếu nhập kho"): a document bringing goods of a confirmed purchase order into one warehouse, naming lots and serials. `posted` means the goods came in. An order may have several.
- **Received, receipt state** (vi: "Đã nhận, Tình trạng nhận hàng"): received sums an order line's posted goods receipts; the order's receipt state is `none`, `partial`, `full`, or `not_applicable` without stock lines. Derived, not stored.
- **Supplier invoice** (`purchase.invoice`, vi: "Hoá đơn mua hàng"): a document booking the supplier's bill for quantities of a confirmed purchase order's lines; price, discount and VAT rate follow the supplier's paper. Records the supplier's invoice symbol (vi: "Ký hiệu"), number and date. `posted` means booked.
- **Supplier payment** (`purchase.payment`, vi: "Phiếu chi"): a document recording money paid to one supplier, by cash or bank transfer, allocated to posted supplier invoices of that supplier in the payment's org unit.
- **Payment allocation** (vi: "Phân bổ chi"): the part of a supplier payment that settles one supplier invoice.
- Invoice state, paid, remaining and payment state mean on purchase documents what they mean in Sales (vi for paid and remaining: "Đã trả, Còn phải trả"). "Receipt" alone is avoided: Sales' customer receipt is money, a goods receipt is goods.
- **Purchasing roles** (vi: "Vai trò mua hàng"): `staff` and `manager` (suppliers and purchase orders, view and edit), `viewer`, `approval_admin` (`purchase.approval.manage`; tenant-wide only).

## Accounting

Product description: [products/accounting.md](./products/accounting.md).

- **Account** (vi: "Tài khoản"): one entry of the chart of accounts: unique code, name, type (`asset`, `liability`, `equity`, `revenue`, `expense`), optional parent, active flag.
- **Chart of accounts** (vi: "Hệ thống tài khoản"): the tree of accounts, one per tenant, shared by every legal entity. Data, never code.
- **Postable account** (vi: "Tài khoản chi tiết"): an account without children; only these take journal lines. Parents roll up balances.
- **Tracked by partner** (`by_partner`, vi: "Theo dõi theo đối tác"): a postable account whose every journal line names a partner (e.g. receivables, payables); no line on any other account names one. Fixed once the account has lines.
- **Mapping rule** (vi: "Quy tắc định khoản"): turns one business line kind into an account and a side (debit or credit). A negative amount goes on the opposite side. Changing a rule never changes existing entries.
- **Journal entry** (vi: "Bút toán"): a balanced set of debit and credit lines on one date for one legal entity, written once to the ledger and never edited. Automatic entries come from business lines and take the source document's number.
- **Reversing entry** (vi: "Bút toán đảo"): the entry that cancels an earlier one, dated with the original, linked to it. Written when business lines are voided or a manual entry is cancelled; the original stays.
- **Manual journal entry** (`accounting.journal_entry`, vi: "Phiếu kế toán"): a document (prefix `PK`) in which an accountant enters a journal entry by hand. `posted` means written to the ledger.
- **Accounting start date** (vi: "Ngày bắt đầu dùng kế toán"): per legal entity; documents dated before it never reach the ledger, and with none set accounting is not in use there. Fixed once the legal entity has a ledger entry; never set on or before the lock date while business lines are dated in the locked part.
- **Pending document** (vi: "Chứng từ chờ ghi sổ"): a document with business lines that has not reached the ledger: no tracking row, awaiting mapping (a kind has no rule) or unbalanced, or too large; it also covers a document voided while its entry is still in the ledger (its reversal is pending). Listed under awaiting posting; blocks the period lock.
- **Chart template** (vi: "Mẫu hệ thống tài khoản"): a chart of accounts with its default mapping rules, closing accounts and statement forms, shipped with the product for one accounting regime (Circular 133, Circular 99). Applied once to a tenant without accounts, then ordinary data with no link back.
- **Closing entry** (`accounting.closing`, vi: "Kết chuyển"): a document (prefix `KC`) per legal entity, dated the end of the period it closes; posting moves every revenue and expense balance to the result account (911) and the result to retained earnings (4212). A later closing of the same date moves only what is left.
- **Statement form** (vi: "Mẫu báo cáo tài chính"): the rows of a financial statement (B01 balance sheet, B02 income statement), each with its official code and a formula over account balances or turnovers, or over other rows. Data, never code.
- **General ledger** (vi: "Sổ cái"): the journal lines of one account over a date range, with opening balance, running balance and closing balance.
- **Trial balance** (vi: "Bảng cân đối số phát sinh"): per account over a date range: opening balance, debit, credit, closing balance; total debits equal total credits.
- **Partner balances** (vi: "Công nợ theo đối tác"): per partner on tracked accounts over a date range: opening balance, debit, credit, closing balance; the totals equal the accounts' rows in the trial balance.
- **Partner ledger** (vi: "Sổ chi tiết công nợ"): the journal lines of one partner on tracked accounts over a date range, with opening, running and closing balance.
