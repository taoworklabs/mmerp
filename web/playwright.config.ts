import { defineConfig, devices } from '@playwright/test'

// These files change approval rules other files rely on, or check tenant-wide counts.
const exclusive = /\/(payroll|pay-components|leaving-payment|payroll-opening|policy-to-payroll|legal-entity-case|pit-authorisations|hrm-overview|navigation|product-disabled|personal-space|approval-flows|approval-actions|approval-lines|approval-delegation|approval-overdue|accounting|closing|sales-to-cash|purchasing)\.spec\.ts$/

// make e2e file=<name> runs only the files matching it, one at a time and without the rest first.
const picked = !!process.env.E2E_FILE

export default defineConfig({
  testDir: 'e2e',
  // Files run in parallel; each creates its own data under a unique suffix. Tests inside a
  // file share that data, so they stay in order. More workers starve the one server.
  // Off CI the browsers share the machine with whoever is working on it.
  workers: picked ? 1 : process.env.CI ? 4 : 2,
  // Some tests are a whole user journey; sharing the server, they outgrow the 30 s default.
  timeout: 60_000,
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    // E2E_BASE_URL points at another server, e.g. make dev on :8080 for make seed.
    baseURL: process.env.E2E_BASE_URL ?? 'http://localhost:8090',
    locale: 'vi-VN',
    // Recording costs CPU in every test; a whole run off CI goes without.
    trace: process.env.CI || picked ? 'retain-on-failure' : 'off',
    ...devices['Desktop Chrome'],
  },
  projects: [
    { name: 'setup', testMatch: /\.setup\.ts$/ },
    { name: 'chromium', dependencies: ['setup'], testIgnore: exclusive },
    // Files that change or count tenant-wide state run alone, after the rest.
    { name: 'exclusive', testMatch: exclusive, dependencies: [picked ? 'setup' : 'chromium'], workers: 1 },
    // Sample data for a dev database; only with E2E_SEED, so the e2e run never adds it.
    // Sales needs the org units and accounts the HRM seed creates; Purchasing reuses Sales' items and
    // partners; Accounting needs the payrolls.
    ...(process.env.E2E_SEED
      ? [
          { name: 'seed-hrm', testMatch: /demo\.seed\.ts$/, dependencies: ['setup'] },
          { name: 'seed-sales', testMatch: /sales\.seed\.ts$/, dependencies: ['seed-hrm'] },
          { name: 'seed-purchase', testMatch: /purchase\.seed\.ts$/, dependencies: ['seed-sales'] },
          { name: 'seed', testMatch: /accounting\.seed\.ts$/, dependencies: ['seed-purchase'] },
        ]
      : []),
  ],
  // E2E_EXTERNAL=1 runs against servers already up on :8090 and :8091, e.g. on the dev database.
  webServer: process.env.E2E_EXTERNAL ? undefined : {
    command: '../scripts/e2e-server.sh',
    url: 'http://localhost:8090/healthz',
    timeout: 300_000,
    reuseExistingServer: false,
    stdout: 'pipe',
  },
})
