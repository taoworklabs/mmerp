import js from '@eslint/js'
import i18next from 'eslint-plugin-i18next'
import globals from 'globals'
import tseslint from 'typescript-eslint'

// Areas are every top-level folder of src except app and shared.
const areaFiles = ['src/*/**/*.{ts,tsx}']
const nonAreas = ['src/app/**', 'src/shared/**']

// A screen's layout comes from a page template: shared/ui/page, or shared/document, which
// builds its screens on them. This checks the import, not that the template wraps the page.
const pageTemplate = {
  meta: { type: 'problem', messages: { missing: 'A page takes its layout from a template in @/shared/ui/page or @/shared/document.' } },
  create(context) {
    let found = false
    return {
      ImportDeclaration(node) {
        if (/^@\/shared\/(ui\/page|document)(\/|$)/.test(node.source.value)) found = true
      },
      'Program:exit'(node) {
        if (!found) context.report({ node, messageId: 'missing' })
      },
    }
  },
}

// Only the kit touches Base UI.
const baseUi = { group: ['@base-ui/react', '@base-ui/react/*'], message: 'Import from @mmerp/ui; only the kit uses Base UI.' }

export default tseslint.config(
  { ignores: ['dist', 'lint-fixtures', 'src/shared/api/*.gen.ts'] },
  js.configs.recommended,
  tseslint.configs.recommended,
  {
    files: ['**/*.{ts,tsx}'],
    languageOptions: { globals: globals.browser },
  },
  {
    files: ['scripts/**', '*.cjs'],
    languageOptions: { globals: globals.node },
  },
  {
    files: ['src/**/*.tsx'],
    ...i18next.configs['flat/recommended'],
  },
  {
    files: ['src/**/*.tsx'],
    ignores: ['src/shared/ui/**'],
    rules: {
      'no-restricted-syntax': [
        'error',
        { selector: "JSXAttribute[name.name='style']", message: 'No inline style: use theme tokens and shared/ui components.' },
      ],
    },
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [baseUi],
        },
      ],
    },
  },
  {
    files: ['src/*/pages/**/*.tsx'],
    ignores: [...nonAreas, '**/*.test.tsx'],
    plugins: { mmerp: { rules: { 'page-template': pageTemplate } } },
    rules: { 'mmerp/page-template': 'error' },
  },
  {
    files: areaFiles,
    ignores: nonAreas,
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [baseUi],
          paths: [
            {
              // Areas compose screens from shared/ui; only these layout and text primitives and look-only blocks come from the kit directly.
              name: '@mmerp/ui',
              allowImportNames: ['Anchor', 'Button', 'Divider', 'Group', 'List', 'Loader', 'Skeleton', 'Stack', 'Text', 'Tooltip', 'Panel', 'FieldList', 'KeyFacts', 'RecordColumns', 'ActionBar'],
              message:
                'Use the shared/ui component (DataTable, FormModal, Notice, MenuAction, QueryView, StatusBadge, the form fields…); add one there if none fits.',
            },
          ],
        },
      ],
    },
  },
)
