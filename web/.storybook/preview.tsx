import '@mmerp/ui/styles.css'

import type { Decorator, Preview } from '@storybook/react-vite'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import i18n from 'i18next'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { me, offline } from '@/shared/storybook/api'
import { client } from '@/shared/api/client'
import { MeProvider } from '@/shared/auth/me'
import { initI18n, type Locale } from '@/shared/i18n'
import { Toasts } from '@/shared/ui/Toasts'

// Every area's strings, so a story of any area reads as it does in the app.
const bundles = import.meta.glob<{ default: Record<string, string> }>('../src/*/i18n/{vi,en}/*.json', { eager: true })

let ready: Promise<void> | undefined
function start() {
  ready ??= (async () => {
    await initI18n('vi')
    for (const [path, b] of Object.entries(bundles)) i18n.addResourceBundle(path.includes('/en/') ? 'en' : 'vi', 'translation', b.default, true, true)
    // No backend: the API answers in the browser.
    client.use(offline)
  })()
  return ready
}

// Each story gets what the app gives a screen: the user, a fresh query cache, a router, toasts.
const app: Decorator = (Story, { globals, parameters }) => {
  const locale = (globals.locale ?? 'vi') as Locale
  if (i18n.language !== locale) void i18n.changeLanguage(locale)
  const queries = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return (
    <QueryClientProvider client={queries}>
      <MeProvider me={me}>
        <Toasts />
        {/* A data router, as in the app: a page's leave guard blocks navigation through it. */}
        <RouterProvider router={createMemoryRouter([{ path: '*', element: <Story /> }], { initialEntries: [(parameters.url as string | undefined) ?? '/'] })} />
      </MeProvider>
    </QueryClientProvider>
  )
}

const preview: Preview = {
  tags: ['autodocs'],
  loaders: [start],
  decorators: [app],
  globalTypes: {
    locale: {
      description: 'Language',
      toolbar: { icon: 'globe', items: [{ value: 'vi', title: 'Tiếng Việt' }, { value: 'en', title: 'English' }], dynamicTitle: true },
    },
  },
  initialGlobals: { locale: 'vi' },
  parameters: {
    a11y: {
      test: 'error',
      config: {
        // Base UI's focus guards are aria-hidden yet tabbable on purpose: they catch Tab at a
        // popup's edges. axe flags them only when it runs while a popup is open, so at random.
        rules: [{ id: 'aria-hidden-focus', selector: '[aria-hidden="true"]:not([data-base-ui-focus-guard])' }],
      },
    },
    viewport: {
      options: {
        desktop: { name: 'Desktop', styles: { width: '1300px', height: '800px' }, type: 'desktop' },
        w1440: { name: '1440px', styles: { width: '1440px', height: '900px' }, type: 'desktop' },
        w1280: { name: '1280px', styles: { width: '1280px', height: '760px' }, type: 'desktop' },
        tablet: { name: 'Below 1024px', styles: { width: '900px', height: '700px' }, type: 'tablet' },
        mobile: { name: 'Mobile', styles: { width: '375px', height: '740px' }, type: 'mobile' },
      },
    },
  },
}

export default preview
