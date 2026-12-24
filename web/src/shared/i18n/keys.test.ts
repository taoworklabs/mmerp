import { expect, test } from 'vitest'

// A missing key only shows on screen, as the key itself; these tests find it first.
type Bundle = Record<string, string>
const json = import.meta.glob<Bundle>(['/src/*/i18n/{vi,en}/{meta,main}.json', '/src/shared/i18n/locales/{vi,en}.json'], { eager: true, import: 'default' })
const sources = import.meta.glob<string>(['/src/**/*.{ts,tsx}', '!/src/**/*.{test,stories}.{ts,tsx}', '!/src/**/*.gen.ts'], { eager: true, query: '?raw', import: 'default' })
const go = import.meta.glob<string>(['../../../../internal/**/*.go', '!../../../../internal/**/*_test.go', '!../../../../internal/**/*test/*.go'], { eager: true, query: '?raw', import: 'default' })

const bundles = (locale: string) => Object.entries(json).filter(([path]) => path.includes(`/${locale}/`) || path.endsWith(`/${locale}.json`))
const keysOf = (match: (path: string) => boolean) => new Set(bundles('vi').filter(([p]) => match(p)).flatMap(([, b]) => Object.keys(b)))
const all = keysOf(() => true)
const main = keysOf((p) => p.endsWith('/main.json'))
const meta = keysOf((p) => !p.endsWith('/main.json'))
const known = (keys: Set<string>, key: string) => keys.has(key) || keys.has(`${key}_other`)
const matches = (text: string, re: RegExp) => [...text.matchAll(re)].map((m) => m[1]!)

test('vi and en have the same keys, file by file', () => {
  for (const [path, vi] of bundles('vi')) {
    const en = json[path.replace('/vi/', '/en/').replace(/vi\.json$/, 'en.json')]!
    // English has a plural form Vietnamese lacks.
    const keys = (b: Bundle) => [...new Set(Object.keys(b).map((k) => k.replace(/_(one|other)$/, '')))].sort()
    expect(keys(en), path).toEqual(keys(vi))
  }
})

// The later bundle would win, so the text would change once the area's screens load.
test('no key is in two bundles', () => {
  const keys = bundles('vi').flatMap(([, b]) => Object.keys(b))
  expect(keys.filter((k, i) => keys.indexOf(k) !== i)).toEqual([])
})

test('every key named in t() exists', () => {
  const missing = Object.entries(sources).flatMap(([path, text]) =>
    matches(text, /\bt\(\s*['"]([^'"]+)['"]/g)
      .filter((k) => !known(all, k))
      .map((k) => `${path}: ${k}`),
  )
  expect(missing).toEqual([])
})

// Menus, inbox previews and core's root pages render before an area's main bundle is loaded.
test('what shows outside an area uses no key of a main bundle', () => {
  const rootPages = matches(sources['/src/core/index.ts']!, /'\.\/(pages\/\w+)'/g).map((p) => `/src/core/${p}.tsx`)
  const early = Object.entries(sources).filter(
    ([path]) => /^\/src\/(?!shared|app)\w+\/((me\/)?index\.ts|records\.ts|components\/\w+Preview\.tsx)$/.test(path) || rootPages.includes(path),
  )
  expect(early.length).toBeGreaterThan(rootPages.length)
  const late = early.flatMap(([path, text]) =>
    matches(text, /['"]([a-z_]+(?:\.\w+)+)['"]/g)
      .filter((k) => known(main, k) && !known(meta, k))
      .map((k) => `${path}: ${k}`),
  )
  expect(late).toEqual([])
})

test('every action in a record history and every job kind has a text', () => {
  const code = Object.values(go).join('\n')
  const actions = new Set(matches(code, /\.Record(?:For|Changes)\(ctx, "([\w.]+)"[,)]/g))
  const kinds = new Set(matches(code, /Args\) Kind\(\) string\s*\{ return "([\w.]+)" \}/g))
  expect(actions.size).toBeGreaterThan(0)
  expect(kinds.size).toBeGreaterThan(0)
  // The history words a status change itself, from the status it reached.
  actions.delete('record.transitioned')
  expect([...actions].filter((a) => !known(all, `shared.history.${a}`) && !known(all, a))).toEqual([])
  expect([...kinds].filter((k) => !known(meta, `core.jobs.kind.${k}`))).toEqual([])
})

test('no text names a currency itself: shared/i18n/currency.ts does', () => {
  const named = Object.entries(json).flatMap(([path, b]) => Object.entries(b).filter(([, text]) => /[₫€£¥]|\$(?!t\()|\bVND\b|\(đ\)|\}\} đ(?!\p{L})/u.test(text)).map(([k]) => `${path}: ${k}`))
  expect(named).toEqual([])
})
