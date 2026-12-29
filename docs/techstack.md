# Tech stack


## Constraints

Every choice below must satisfy these three constraints:

- **On-premise has only the app and Postgres.** No Redis, no message broker, no sidecar container. Sessions, jobs and caches all live in Postgres or in the app's memory.
- **One binary that migrates itself** at startup ([tenancy.md](./tenancy.md#versions-and-migrations)).
- **No Internet dependency** in business flows. No SaaS service is used while handling a request.

## Backend

| Area | Uses | Notes |
| --- | --- | --- |
| Language | Go, latest stable release | Upgrade Go with each app release |
| HTTP | [Huma v2](https://huma.rocks) on the [chi](https://go-chi.io) router | Huma generates OpenAPI 3.1 from Go types and validates requests; chi handles routing and middleware. Handlers only translate between HTTP and the service, with no logic |
| Database | Postgres, pinned to one major | At least version 15 (needs `NULLS NOT DISTINCT`). Pick the newest major that has had at least one patch release |
| DB access | [pgx v5](https://github.com/jackc/pgx) + [sqlc](https://sqlc.dev) | One `queries/` directory per module, one `.sql` file per business area; generated code lives in the module's `internal/store`. `make gen` also writes a data-engine descriptor per query (`data.gen.go`, plugin `cmd/sqlc-gen-data`); services call those ([backend.md](./backend.md#data-access)) |
| Jobs | [River](https://riverqueue.com) | Queue in the tenant database, enqueued with `platform.Enqueue` in the same transaction |
| Migration | Custom runner in `platform` | SQL files embedded with `embed`; all pending migrations run in one transaction under an advisory lock, and River's migrations run in the same transaction ([tenancy.md](./tenancy.md#versions-and-migrations)) |
| Sign-in | Cookie + session stored in the DB (`iam`) | Cookie `HttpOnly`, `Secure`, `SameSite=Lax`. Revoking a session takes effect immediately. Third-party API access uses API keys |
| Password hashing | argon2id (`golang.org/x/crypto/argon2`) | |
| Column encryption | AES-256-GCM (standard library) | Encrypted data starts with a key version, so keys can be rotated gradually. Keys live outside the database ([platform.md](./platform.md#personal-data)) |
| Decimals | [`shopspring/decimal`](https://github.com/shopspring/decimal) | For rates, multipliers, fractional quantities. Money is always `int64`/`bigint`; rounding only through the `platform` function. No `float` for money or rates |
| Excel | [excelize](https://github.com/qax-os/excelize) | Only used in `dataio` |
| File storage | Local disk | The `platform.Files` type (one directory, `FILES_DIR`), no interface. Add an S3-compatible adapter when cloud needs it |
| Configuration | Environment variables, read with the standard library | Read and validated in full at startup; on error, stop and report the variable name |
| Logging | `log/slog`, JSON to stdout | Every request log line carries the request id; never log personal data |
| PDF | [gopdf](https://github.com/signintech/gopdf) | Only used in `printing`: pure Go, embeds and subsets TrueType fonts. Headless Chrome would need a third container, violating the constraints above. Tests read PDF text with [ledongthuc/pdf](https://github.com/ledongthuc/pdf), imported only by tests |
| Print font | Noto Sans regular and bold (SIL Open Font License), embedded in the binary | Full Vietnamese coverage, no download at run time |

## Frontend

| Area | Uses | Notes |
| --- | --- | --- |
| Build | [Vite](https://vite.dev) | A single app; each product is an area in `web/src/<product>` ([frontend.md](./frontend.md)) |
| Framework | React + TypeScript (strict) | Pin TypeScript 5.x until `typescript-eslint` and `openapi-typescript` support a newer version |
| API client | [`openapi-typescript`](https://openapi-ts.dev) + `openapi-fetch` | Generated from Huma's spec by `make gen`; API types are never hand-written |
| API calls | [TanStack Query](https://tanstack.com/query) | |
| Data tables | The `@mmerp/ui` `Table`, wrapped in `DataTable` | Enough for predeclared columns. Add [TanStack Table](https://tanstack.com/table) when dynamic columns for custom fields arrive |
| Router | [React Router](https://reactrouter.com), data mode | Builds the route tree from each area's manifest, lazily loaded ([frontend.md](./frontend.md#startup-flow)) |
| Forms | [React Hook Form](https://react-hook-form.com) | |
| UI kit | `@mmerp/ui` (`packages/ui`, consumed from source), built on [Base UI](https://base-ui.com) (`@base-ui/react`) | Tokens and primitives, viewed in Storybook (`make storybook`, with the app's components). Only the kit imports Base UI. Areas do not use convention-bearing components directly; they use the wrappers in `shared/ui` ([ui.md](./ui.md#enforcement)). Dates are the kit's own `DateInput` and calendar, parsed by `parseDate` in `shared/ui/form` |
| Font | Inter, self-hosted via `@fontsource-variable/inter` | Full Vietnamese diacritics and tabular figures; not loaded from a CDN |
| Icons | [Tabler Icons](https://tabler.io/icons) (`@tabler/icons-react`) | Also a peer dependency of `@mmerp/ui`: the kit's own icons (close, chevrons, sort arrows) are Tabler too, never hand-drawn, so they match the icons areas pass in |
| i18n | [`react-i18next`](https://react.i18next.com) | See the i18n section below |
| Package manager | pnpm | |

## i18n

**Vietnamese (`vi`) and English (`en`)** are supported from the start.

- Each user's language is stored in `iam.users.locale`. It defaults to the tenant setting, which defaults to `vi`.
- **The API returns error codes, not sentences.** E.g. `{"code": "period_locked", "params": {"date": "2026-03-31"}}`. The frontend translates error codes. Error codes are part of the API interface: once released, their meaning does not change.
- **Backend-generated text** (per-row Excel import errors, notifications, emails; later print templates) uses each module's JSON translation files, embedded in the binary. Translation keys are prefixed with the module name (`hrm.leave.insufficient_balance`). Looked up through a `platform` function.
- **Data seeded by core and modules** (role names, record type names, business line type names, legal parameter names) is stored as translation keys.
- **User-entered data** (department names, employee names, notes, custom field labels) is not translated.
- Numbers, money and dates are formatted in the frontend with `Intl`, in the user's language. VND has no decimal part.
- CI checks that every translation key exists in both `vi` and `en`.

## Time

- Instants (created, updated, audit, session) are stored as `timestamptz`.
- Business dates (document date, leave date, pay period, book closing date) are stored as `date`, without time.
- The tenant time zone is stored in a setting, default `Asia/Ho_Chi_Minh`. "Today" and day boundaries follow this time zone, not the server's or the browser's.

## Testing and quality

| Area | Uses | Notes |
| --- | --- | --- |
| Backend tests | Go's `testing` + real Postgres | Each test gets a database created from a migrated template (`CREATE DATABASE … TEMPLATE`). Never mock the database. Tests in `modules/hrm`, the largest package, call `t.Parallel()` first |
| Contract tests | `recordtest` | Mandatory for every document type ([documents.md](./documents.md#guarantees)) |
| Backend lint | golangci-lint + `depguard` + `forbidigo` | Layering and isolation rules ([backend.md](./backend.md#isolation)) |
| Frontend lint | [dependency-cruiser](https://github.com/sverweij/dependency-cruiser) + ESLint (`@eslint/js`, `typescript-eslint`, `eslint-plugin-i18next`, `globals` for browser and Node globals; `style` banned with the built-in `no-restricted-syntax`) + TypeScript strict | dependency-cruiser checks area boundaries on the resolved dependency graph: it catches relative paths, aliases, re-exports and dynamic imports. Both configurations are verified by `web/lint-fixtures` ([frontend.md](./frontend.md#isolation)) |
| Frontend tests | Vitest | Logic does not live in components; no snapshot tests |
| Frontend–API end-to-end tests | Playwright, run against the real backend and Postgres | Only for flows where a bug has serious consequences: sign-in and per-unit permissions (users do not see data outside their scope); submitting, withdrawing, approving and rejecting requests; timesheet import from Excel; `version` conflicts when two tabs edit at once. Not used to test individual screens. The whole suite runs in CI on every PR; on a dev machine run only the file being debugged. Not in the image |

## Development tools

Everything goes through `make`; the `Makefile` lists every target. `make lint` covers golangci-lint (and its planted violations in `scripts/lint-fixtures/go`), `go vet -tags perf`, `tsc`, ESLint and dependency-cruiser (no errors on `web/src`; every planted violation on `web/lint-fixtures`), the colour-literal scan ([ui.md](./ui.md#enforcement)), the translation key check, the `queries/*.sql` scan and the migration check (`scripts/check-migrations.mjs`), each of the last two proven by its own fixtures. It also proves on planted tests that `make test-go` tells a run without a passed test from a green one.

CI runs on every PR into `main`, on `main` after a merge, and on demand (`gh workflow run ci.yml --ref <branch>`); a push to a branch without a PR runs nothing. It runs `make gen` and fails if the generated code differs from the committed code. Its `ui` job runs the kit's own checks in `packages/ui`.

| Command | Does |
| --- | --- |
| `make gen` | sqlc (one `sqlc.yaml` entry per module), the OpenAPI spec from Huma (`api/openapi.json`) and the TypeScript types (`web/src/shared/api/schema.gen.ts`); never edit generated files |
| `make lint` | The checks above |
| `make test` | `make test-go` and `make test-web` |
| `make test-go` | `go test ./...`; `pkg=./internal/<path>` and `run=<Name>` pick packages and tests, and then it fails when no test passed (`scripts/go-test.mjs`) |
| `make test-web` | Vitest; `file=src/<path>` runs only the files whose path matches |
| `make typecheck` | `tsc` on `web` |
| `make e2e` | Playwright (`web/e2e`) on a fresh `mmerp_e2e` database: `:8090` with `PRODUCTS=hrm,sales,accounting,purchase`, `:8091` with none (`scripts/e2e-server.sh`). `make e2e file=payroll` runs only the files whose name matches |
| `make db` | Postgres from compose on `localhost:5433` |
| `make dev` | Postgres, the backend on `:8080` and the Vite dev server |
| `make storybook` | Storybook on `:6006`: the app's components (`web/src/**/*.stories.tsx`) and the kit's primitives, with i18n, the router, a query cache and every API call answered in the browser |
| `make test-storybook` | The app's stories as browser tests: each renders, passes axe and runs its play function |
| `make migration name=<module>_<description>` | An empty `migrations/YYYYMMDDHHMMSS_<module>_<description>.sql` named after the current UTC time, or just after the newest migration when that is later. Migrations are SQL only, never edited once on `main` and never down-migrated; the schema before 2026-10-23 is one baseline |
| `make reset-db` | Drops and recreates the dev database with `root` (password `1234@Abcd`) |
| `make seed` | The demo company (HRM, then Sales, Purchasing and Accounting) through the API of a running `make dev`, on an empty database; other accounts use `Demo@2026` |
| `make image`, `make smoke` | The runtime image `mmerp:dev`, and a throwaway compose run of it that waits for `/healthz` |

`make` exports a dev `ENCRYPTION_KEYS` and `ROOT_PASSWORD`. To use a Postgres already running on the machine, set `TEST_DATABASE_URL` (and `DATABASE_URL` if it differs) in a gitignored `local.mk`; make then never starts compose.

The server reads `DATABASE_URL`, `PRODUCTS`, `ENCRYPTION_KEYS`, `HTTP_ADDR` (`:8080`), `FILES_DIR` (`data/files`), `RUN_JOBS` (`true`), `SLOW_QUERY_MS` (`500`), `LOG_LEVEL` (`info`), `TRUSTED_PROXIES` (CIDRs of reverse proxies trusted for `X-Forwarded-For`) and `ROOT_PASSWORD` (the first password of `root`, read only until it exists). `mmerp reset-password <login>` sets a user's password from stdin and clears any lock, forced change and sessions.

## Packaging and deployment

- Multi-stage image build. The runtime image is Debian slim; the frontend is prebuilt and embedded in the binary with `embed`.
- `compose.yml` has only `app` and `postgres`.

## Adding a new library

In order, stop at the first option that solves it:

1. Go's standard library, or a built-in browser API.
2. A library already in the lists above.
3. Write it yourself, if it takes only a few dozen lines.
4. Add a new library. It must be recorded in this document with the reason. Server-side libraries must not call out to the Internet and must not need an extra container.
