import { render } from 'vitest-browser-react'
import { page } from 'vitest/browser'
import { describe, expect, it } from 'vitest'
import { Combobox } from './Combobox.tsx'
import { MultiSelect } from './MultiSelect.tsx'
import { Select } from './Select.tsx'
import '../../styles/index.css'

const data = [
  { value: 'a', label: 'Alpha' },
  { value: 'b', label: 'Beta' },
]

type Name = { label?: string; 'aria-label'?: string }

const inputs = {
  Select: (name: Name) => <Select {...name} required data={data} />,
  Combobox: (name: Name) => <Combobox {...name} required data={data} nothingFound="None" />,
  MultiSelect: (name: Name) => <MultiSelect {...name} required data={data} nothingFound="None" removeLabel={(l) => `Remove ${l}`} />,
}

// axe skips a list its combobox points at, so an open list without a name passes there.
describe.each(Object.entries(inputs))('the list of %s', (_, ui) => {
  it.each<[string, Name]>([
    ['its label', { label: 'Pick' }],
    ['its aria-label', { 'aria-label': 'Pick' }],
  ])('is named by %s', async (_by, name) => {
    await render(ui(name))
    await page.getByRole('combobox', { name: 'Pick' }).click()
    await expect.element(page.getByRole('listbox')).toHaveAccessibleName('Pick')
    await expect.element(page.getByRole('combobox', { name: 'Pick' })).toBeInTheDocument()
  })
})
