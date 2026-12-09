# Tenancy and deployment

A **tenant** is an organisation (company) using the system, with its own users, org units and data. **Each tenant always has its own database.** This is a settled decision.

## Two places to run, one binary

| | On-premise (primary) | Cloud |
| --- | --- | --- |
| Where it runs | The organisation's server, inside its internal network | Infrastructure of whoever runs the hosted deployment |
| Layout | One compose stack: app + Postgres | One compose stack per tenant (model A); merged into one app with many databases (model B) once there are enough tenants |
| Who operates the server | The organisation (or a contractor) | The hosting operator |
| Internet connection | Not guaranteed, may be lost for hours or blocked entirely | Always available |
| Updates | On the organisation's schedule; installations run many different versions | The hosting operator drives them |

**Single-tenant mode is the primary mode and is always kept.** The binary runs fully on its own with one database, without depending on any external service. Everything that serves only the cloud (tenant registry, tenant-selecting middleware) is an optional addition and never becomes mandatory.

## Cloud: path from A to B

1. **Use A up to a few dozen cloud tenants.** The same compose stack as the on-premise release; several tenants can share one VPS as separate compose projects. The cloud and on-premise releases run identically.
2. **Move to B when operating A in the cloud becomes too heavy.** The code still knows nothing about tenants:
   - A tenant registry (its own small database) maps subdomain → database URL, the list of enabled products and the tenant's status.
   - Middleware identifies the tenant from the `Host` header and puts the matching pool into the request context with `platform.WithDB`. Services already take the DB from the context (see [backend.md](./backend.md#transactions)), so nothing inside the services changes.
   - Sessions live in the tenant's database, so one tenant's cookie is worthless at another tenant.
   - Each tenant's connection pool is small and is created only when the tenant gets its first request. If the total number of connections hits Postgres's limit, put PgBouncer in front.
   - On deploy, migrate each tenant database before switching traffic. A tenant whose migration fails is put in the `maintenance` status (answers 503) and reported; the new binary never runs on an old schema.
   - The River queue lives in each tenant's database, so enqueuing in the same business transaction stays correct, just as in single-tenant mode. The app always runs one River client for every tenant with status `active` in the registry, even when the tenant has no requests: if clients were created only on request, retried and periodic jobs of a quiet tenant would never run. When the number of tenants exceeds what one instance can handle, split tenants across several app instances by registry. No queue shared across tenants: a queue in another database cannot be enqueued in the same transaction, and would need an outbox.
   - A tenant's list of enabled products comes from the registry and is checked per request, as on-premise (see [platform.md](./platform.md#enabled-products)). Tenants with different enabled products share one app without mounting separate routes.
   - Files are stored under a prefix of their own for each tenant.

## Versions and migrations

On-premise means many installations running many different versions, and some will upgrade across several versions at once.

- Migrations run at app startup, in order, from any older version up to the current one. A released migration is never edited or deleted. No down migrations.
- Migrations follow expand/contract, so cloud model B can deploy in a rolling fashion.
- **Migrations are written only in SQL.** Go logic changes with the version; an installation jumping from v1 to v9 runs v9's logic on v1's data. When data must be recomputed, the migration only adds columns, the recomputation runs as a job after the app is up, and the code must work correctly even before the job finishes.
- River's migrations (`rivermigrate`) run in the same procedure and the same transaction as the app's migrations.
- The runner records the migrations it has run in `public.schema_migrations` (file names). This is the runner's ledger, not a table of any module. A database with migrations the binary does not know (an old release on a newer schema) makes the app refuse to start with the error `schema_newer_than_binary`.
- The Postgres major version is pinned in `compose.yml`. Upgrading Postgres's major version is a separate procedure, not bundled with app updates.
- Versions follow semver. A number of recent releases are supported. Installations outside the support window must upgrade before they get support.

### Updating and restoring

At startup the app runs every missing migration in one transaction, under a transaction-scoped advisory lock, and only then opens HTTP and starts workers. A failing migration rolls back, the schema stays at the old version and the app stops with a clear error; running the old release again is enough. Migrations that cannot run inside a transaction (such as `CREATE INDEX CONCURRENTLY`) are forbidden.

The app does not back itself up. Whoever operates an installation backs up before every update: a `pg_dump` of the database, the file directory (`FILES_DIR`) from the same point in time, and the encryption keys (`ENCRYPTION_KEYS`), kept apart from the dump. To restore, load the dump into a new database, put back the file directory, run the image version the dump was taken with, and check that a sensitive field decrypts.

## Rules that apply from now on

- Business code is tenant-unaware: tables have no tenant column, services take no tenant parameter.
- Services take the database only from the context (rule in [backend.md](./backend.md#transactions)). In single-tenant mode, `internal/app` puts the only database into every request's context; in model B, the tenant middleware does that.
- Outside `cmd/server` and `internal/app`, nothing may assume there is only one global database. No package-level pool or DB variable.
- Jobs live in the tenant's database, so the payload needs no tenant key.
- No business operation may depend on the Internet or on external services. Every outbound call goes through a job (see [platform.md](./platform.md#integrations)).
