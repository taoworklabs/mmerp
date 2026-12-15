import { storybookTest } from '@storybook/addon-vitest/vitest-plugin'
import { playwright } from '@vitest/browser-playwright'
import { defineConfig, mergeConfig } from 'vitest/config'
import app from './vite.config'

// The app's stories as tests in a real browser: each renders, passes axe and runs its play function.
export default mergeConfig(
  app,
  defineConfig({
    plugins: [storybookTest({ configDir: '.storybook' })],
    test: {
      name: 'storybook',
      browser: { enabled: true, provider: playwright(), headless: true, instances: [{ browser: 'chromium' }] },
    },
  }),
)
