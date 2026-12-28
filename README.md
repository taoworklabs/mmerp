# mmerp

Open-source business-management software (ERP) for small and medium businesses, built to be self-hosted. One Go binary and one Postgres database run HR, sales, purchasing, stock and accounting on a shared core, on a company's own server or in the cloud, without depending on the Internet.

## What it does

| Product | Covers |
| --- | --- |
| HRM | Employee profiles, contracts, leave, overtime, timesheets, payroll, terminations |
| Sales | Customers, quotations, sales orders, deliveries, invoices, receipts |
| Purchasing | Suppliers, purchase orders, goods receipts, supplier invoices, payments |
| Stock | Items, warehouses, lots and serials, transfers, stocktakes, moving-average valuation |
| Accounting | Chart of accounts held as data, automatic journal entries from every product, general ledger, trial balance, partner balances, closing entries |

Every product shares the core: sign-in and roles by org unit, document numbering and period lock, configurable approval flows, attachments and discussion, notifications, PDF printing, Excel import and export, and an audit trail. Each installation enables only the products it uses (`PRODUCTS`); a disabled product's data stays readable.

## Built for AI

AI clients use mmerp the way people do: a chatbot answering from live data, an agent drafting quotations or leave requests, an automation reacting to approvals. They call the same API with an API key tied to a user, so they see and do only what that user may, every call is audited, and salaries or identity numbers never leave through a key. Agents create drafts; people approve and post. mmerp embeds no model: connect Claude, ChatGPT or a model on your own server through the API or the MCP endpoint. API keys and MCP are next on the [roadmap](./docs/roadmap.md#next-ai-access); the rules are in [platform.md](./docs/platform.md#api-and-ai-access).

## Localisation

Vietnam is the first localisation, and today the only one:

- HRM: payroll, social, health and unemployment insurance, personal income tax and the statutory reports follow Vietnamese law.
- Accounting: chart-of-accounts templates for Circular 133 and Circular 99, with the balance sheet (B01) and income statement (B02).
- The interface is in Vietnamese and English; amounts are in VND, with no foreign currencies yet.

Other countries' rules are welcome as further localisations. How a localisation is split between data and code is described in [docs/backend.md](./docs/backend.md#localisation).

## Run it

Development needs Go, Node 24+ with pnpm, and Docker.

```sh
make dev        # Postgres, backend on :8080, Vite dev server
make reset-db   # empty database with the root account (password 1234@Abcd)
make seed       # demo company, with make dev running
```

Self-hosting uses the image and `compose.yml`:

```sh
make image
ENCRYPTION_KEYS=<key> ROOT_PASSWORD=<first root password> PRODUCTS=hrm,sales,purchase,accounting docker compose up -d
```

The app migrates its database at startup. Back up the database, the file volume and the encryption keys yourself; losing the keys loses every encrypted field ([tenancy.md](./docs/tenancy.md#updating-and-restoring)).

## Documentation

| Document | Contents |
| --- | --- |
| [architecture.md](./docs/architecture.md) | The system in diagrams; start here |
| [backend.md](./docs/backend.md) | Layers, modules, data ownership, transactions, the rules every change keeps |
| [documents.md](./docs/documents.md) | Document lifecycle, approval, attachments, printing, import and export, posting |
| [frontend.md](./docs/frontend.md), [ui.md](./docs/ui.md), [design-system/](./docs/design-system/README.md) | Areas, API calls, permissions on screen; UI rules and checklist; tokens, components and screen patterns |
| [platform.md](./docs/platform.md) | Identity and permissions, enabled products, API and AI access, operations, personal data, integrations |
| [tenancy.md](./docs/tenancy.md) | One database per tenant, on-premise and cloud, migrations and updates |
| [techstack.md](./docs/techstack.md) | Stack, i18n, testing, tooling, packaging |
| [roadmap.md](./docs/roadmap.md) | What is built and what is not planned yet |
| [products/](./products/) | One document per product |
| [CONTEXT.md](./CONTEXT.md) | Glossary, in English with the Vietnamese terms |

Every `make` target is in [techstack.md](./docs/techstack.md#development-tools); the design system is in [docs/design-system](./docs/design-system/README.md). Contributors and coding agents also read [AGENTS.md](./AGENTS.md).

## Principles

- **One binary and Postgres, nothing else.** No Redis, broker or sidecar. No business operation needs the Internet; outbound calls go through background jobs.
- **One database per tenant.** Business code knows nothing about tenants, so a hosted multi-tenant deployment runs the same binary.
- **The core knows no business.** `platform` and `core/` hold no industry concept. Adding a product means adding modules; a product that needs a core change adds a general concept to the core.
- **Document features built once.** Approval, attachments, discussion, printing, import and export, and period lock come from `core/`; products declare them and never rebuild them.
- **AI is a user, not a backdoor.** Agents go through the same API, permissions, product gate and audit as people, and stop at drafts.
- **Configuration, not per-company code.** Every installation runs the same binary and customises through settings, print templates and approval rules.
- **Money is an integer** in the currency's minor unit (the đồng for VND), and every rounding goes through one function.

Not doing: microservices or an event bus, one frontend per product, runtime plugins or user scripts, user-defined tables, a general workflow engine.

## License

[Apache License 2.0](./LICENSE). Third-party material is listed in [NOTICE](./NOTICE).
