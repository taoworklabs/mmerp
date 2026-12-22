import { test as base } from '@playwright/test'

export * from '@playwright/test'

// Playwright closes only the context behind the page fixture. The ones a test opens itself live until
// the worker ends, each still polling the server, so close them after every test.
export const test = base.extend<{ closeContexts: void }>({
  closeContexts: [
    async ({ browser }, run) => {
      await run()
      await Promise.all(browser.contexts().map((context) => context.close()))
    },
    { auto: true },
  ],
})
