# Roadmap

What is built, what comes next, and what is not planned yet. Git history holds the milestone plans of finished work.

## Built

| Area | What works |
| --- | --- |
| Core | Sign-in and accounts, org tree and roles, enabled products, document lifecycle with numbering and period lock, approval flows, attachments and discussion, notifications, PDF printing, Excel import and export, audit, background jobs, data engine for lists, personal list views, code series |
| Shared master data | Partners, items, VAT, stock ledger with lots and serials, moving-average valuation |
| HRM | Employee profiles, contracts, leave (with accrual), overtime, shifts and attendance (web clock-in, time clock file import), timesheets, payroll checked against 30 samples, terminations, insurance and PIT reports |
| Sales | Customers, quotations, sales orders, deliveries, invoices, receipts |
| Purchasing | Suppliers, purchase orders, goods receipts, supplier invoices, payments |
| Stock | Warehouses, transfers, stocktakes, adjustments |
| Accounting | Chart of accounts as data, posting rules from business lines, journal entries, general ledger, trial balance, partner subledger, Circular 133 and 99 templates, closing entries, balance sheet (B01) and income statement (B02) |

## Next: AI access

The direction: any AI client can read the company's data and draft its work, under the same permissions as a person ([platform.md](./platform.md#api-and-ai-access)). In order, each step usable on its own:

1. **API descriptions.** Every operation gets its summary and description, every field its meaning, so the OpenAPI spec is enough for an agent to use the API.
2. **API keys.** Keys tied to a user, with a scope, expiry, revocation and audit per key; never sensitive fields. Agents and automations can call the API.
3. **Read-only MCP endpoint.** `/mcp` with generic tools over the record type registry: search, list, read. A chatbot answers questions from live data.
4. **Draft writes over MCP.** Agents create and edit drafts; people submit, approve and post.
5. **Outgoing webhooks.** Events (document posted, approved, rejected) reach external automations through jobs.
6. **In-app assistant.** A chat panel using the same tools, with a model provider chosen per tenant.

## In progress: payroll localisation

The foundations (1) are built, with unchanged results: the engine, Vietnam's policy bundle, pay items, and statutory changes approved by a second person. The decisions, the order of work and the open questions are in [payroll-localisation.md](./payroll-localisation.md). In order:

1. **Foundations, same results, in three pull requests released together.** A pure pay engine, a Vietnam pack, pay items instead of a field per fund, contribution and tax schemes as versioned policy data.
2. **Vietnamese rules payroll gets wrong today.** The pay date, and who contributes on what base, are built. Tax classification lacks only the policy bundle that uses it. So are several payments of a period, what a company that starts mid-year paid before, and several jobs of one person ([hrm.md](../products/hrm.md#one-person-several-jobs)). Next: a payroll calendar as the source of pay dates.
3. **Configuration without a developer.** Simulation and comparison, editing schemes and conditions, importing, comparing and approving policy bundles, company policies within the statutory limits, retroactive differences.
4. **Ready for partners**, when a second country or a partner comes: another country's payroll computed from a policy bundle alone, without source code. Statutory returns still need code.

## Way of working

- **Vertical slices.** A change cuts through from migration, service and API to the screen, and ends with something that runs, with tests from the API to the screen (Playwright included).
- **The core is proven by a product.** A core capability is done only when at least one product screen uses it.
- The rules every change must keep are in [backend.md](./backend.md#rules-for-every-change).

## Not planned yet

| Item | When to revisit |
| --- | --- |
| Custom fields | When a deployment needs something specific |
| Pay periods other than the calendar month, direct time clock connections, salary payment through banks, electronic social insurance (BHXH điện tử) | Per [products/hrm.md](../products/hrm.md#scope) |
| Accounting: VAT declarations, CIT, HTKK export, due dates and aging, multiple currencies | Per [products/accounting.md](../products/accounting.md#scope) |
| Sales: CRM pipeline, e-invoices, foreign currencies, price lists | Per [products/sales.md](../products/sales.md#scope) |
| Cloud model B | When operating cloud model A becomes overloaded ([tenancy.md](./tenancy.md#cloud-path-from-a-to-b)) |
| Product switcher in the header | When moving between products through the home page proves slow |
| Shared work page | When users need one place to gather work beyond the approval inbox |
| Timekeeping and payroll status on the HRM overview | When users ask for it; needs splitting by salary view permission |
| Org structure with effective dates and history | When a deployment needs restructuring. Blocking documents from changing legal entity when a node moves already exists |
| Approval rules per legal entity or org unit | When a deployment needs different processes across legal entities |
| Computing the `day_kind` of an overtime request from the work calendar (still entered by hand, then checked) | When manual entry causes errors or users ask for it |
