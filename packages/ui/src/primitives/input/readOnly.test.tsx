import { describe, expect, it } from 'vitest'
import { userEvent } from 'vitest/browser'
import { render } from 'vitest-browser-react'
import { Combobox } from './Combobox.tsx'
import { MultiSelect } from './MultiSelect.tsx'
import { NumberInput } from './NumberInput.tsx'
import { Select } from './Select.tsx'
import { Textarea } from './Textarea.tsx'
import { TextInput } from './TextInput.tsx'
import '../../styles/index.css'

const data = [
  { value: 'a', label: 'Alpha' },
  { value: 'b', label: 'Beta' },
]

const fields = {
  Select: (readOnly: boolean) => <Select label="Pick" data={data} defaultValue="a" readOnly={readOnly} />,
  Combobox: (readOnly: boolean) => <Combobox label="Pick" data={data} defaultValue="a" nothingFound="None" readOnly={readOnly} />,
  MultiSelect: (readOnly: boolean) => (
    <MultiSelect label="Pick" data={data} defaultValue={['a']} nothingFound="None" removeLabel={(l) => `Remove ${l}`} readOnly={readOnly} />
  ),
}

// Select keeps its closed list in the page, hidden, once focused: what counts is what shows.
const shownOptions = () => [...document.querySelectorAll('[role="option"]')].filter((option) => option.checkVisibility())

const settle = () => new Promise((resolve) => setTimeout(resolve, 150))

describe.each(Object.entries(fields))('%s', (_, field) => {
  it('opens its list when editable', async () => {
    const screen = await render(field(false))
    await screen.getByRole('combobox').click()
    await expect.element(screen.getByRole('option', { name: 'Beta' })).toBeVisible()
  })

  it('opens no list when read-only, by pointer or keyboard', async () => {
    const screen = await render(field(true))
    const box = screen.getByRole('combobox')
    await box.click()
    await settle()
    expect(shownOptions()).toHaveLength(0)
    for (const key of ['{ArrowDown}', '{ArrowUp}', '{Enter}', ' ']) {
      ;(box.element() as HTMLElement).focus()
      await userEvent.keyboard(key)
      await settle()
      expect(shownOptions()).toHaveLength(0)
    }
    await expect.element(box).toHaveAttribute('aria-expanded', 'false')
  })
})

const boxes = {
  ...fields,
  TextInput: (readOnly: boolean) => <TextInput label="Pick" defaultValue="a" readOnly={readOnly} />,
  NumberInput: (readOnly: boolean) => <NumberInput label="Pick" defaultValue={1} readOnly={readOnly} />,
  Textarea: (readOnly: boolean) => <Textarea label="Pick" defaultValue="a" readOnly={readOnly} />,
}

describe.each(Object.entries(boxes))('%s focus ring', (_, field) => {
  const ring = () => {
    const style = getComputedStyle(document.querySelector('[data-mmerp-control]')!)
    return style.outlineStyle === 'none' ? 'none' : style.outlineWidth
  }

  it('is full on an editable field', async () => {
    await render(field(false))
    await userEvent.tab()
    expect(ring()).toBe('2px')
  })

  it('is absent when a read-only field is clicked, thin when it is tabbed to', async () => {
    const screen = await render(
      <>
        <button>Before</button>
        {field(true)}
      </>,
    )
    const box = document.querySelector('[data-mmerp-control]')!
    await userEvent.click(box)
    expect(box.matches(':focus-within, :focus')).toBe(true)
    expect(ring()).toBe('none')
    await screen.getByRole('button', { name: 'Before' }).click()
    await userEvent.tab()
    expect(box.matches(':focus-within, :focus')).toBe(true)
    expect(ring()).toBe('1px')
  })
})
