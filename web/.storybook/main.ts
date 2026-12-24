import type { StorybookConfig } from '@storybook/react-vite'

// The kit's stories show beside the app's, so one Storybook has every component. Under Vitest only
// the app's run: the kit tests its own in packages/ui.
const kit = '../../packages/ui/src/**/*.stories.tsx'

const config: StorybookConfig = {
  framework: '@storybook/react-vite',
  stories: ['../src/**/*.stories.tsx', ...(process.env.VITEST ? [] : [kit])],
  addons: ['@storybook/addon-a11y', '@storybook/addon-docs', '@storybook/addon-vitest'],
  // Storybook puts its own server options in place of vite.config.ts's, so what lets the kit's fonts be
  // read has to be said again.
  viteFinal: (vite) => ({ ...vite, server: { ...vite.server, fs: { ...vite.server?.fs, allow: ['.', '../packages/ui'] } } }),
}

export default config
