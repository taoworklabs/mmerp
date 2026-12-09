# Roadmap

What is built, and what is not planned yet. Git history holds the milestone plans of finished work.

## Built

| Area | What works |
| --- | --- |
| Core | Sign-in and accounts, org tree and roles, enabled products, document lifecycle with numbering and period lock, approval flows, attachments and discussion, notifications, PDF printing, Excel import and export, audit, background jobs, data engine for lists, personal list views, code series |
| Shared master data | Partners, items, VAT, stock ledger with lots and serials, moving-average valuation |
| HRM | Employee profiles, contracts, leave (with accrual), overtime, timesheets, payroll checked against 30 samples, terminations, insurance and PIT reports |
| Sales | Customers, quotations, sales orders, deliveries, invoices, receipts |
| Purchasing | Suppliers, purchase orders, goods receipts, supplier invoices, payments |
| Stock | Warehouses, transfers, stocktakes, adjustments |
| Accounting | Chart of accounts as data, posting rules from business lines, journal entries, general ledger, trial balance, partner subledger, Circular 133 and 99 templates, closing entries, balance sheet (B01) and income statement (B02) |

## Way of working

- **Vertical slices.** A change cuts through from migration, service and API to the screen, and ends with something that runs, with tests from the API to the screen (Playwright included).
- **The core is proven by a product.** A core capability is done only when at least one product screen uses it.
- The rules every change must keep are in [backend.md](./backend.md#rules-for-every-change).

## Not planned yet

| Item | When to revisit |
| --- | --- |
| Custom fields | When a deployment needs something specific |
| Pay periods other than the calendar month, time clocks, salary payment through banks, electronic social insurance (BHXH điện tử) | Per [products/hrm.md](../products/hrm.md#scope) |
| Accounting: VAT declarations, CIT, HTKK export, due dates and aging, multiple currencies | Per [products/accounting.md](../products/accounting.md#scope) |
| Sales: CRM pipeline, e-invoices, foreign currencies, price lists | Per [products/sales.md](../products/sales.md#scope) |
| Cloud model B | When operating cloud model A becomes overloaded ([tenancy.md](./tenancy.md#cloud-path-from-a-to-b)) |
| Product switcher in the header | When moving between products through the home page proves slow |
| Shared work page | When users need one place to gather work beyond the approval inbox |
| Timekeeping and payroll status on the HRM overview | When users ask for it; needs splitting by salary view permission |
| Org structure with effective dates and history | When a deployment needs restructuring. Blocking documents from changing legal entity when a node moves already exists |
| Approval rules per legal entity or org unit | When a deployment needs different processes across legal entities |
| Computing the `day_kind` of an overtime request from the work calendar (still entered by hand, then checked) | When manual entry causes errors or users ask for it |
