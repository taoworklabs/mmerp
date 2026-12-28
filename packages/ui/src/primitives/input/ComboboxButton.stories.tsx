import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, fn, userEvent, waitFor, within } from 'storybook/test'
import { Button } from './Button.tsx'
import { ComboboxButton, type ComboboxButtonProps } from './ComboboxButton.tsx'
import type { SelectItem } from './Select.tsx'

const data: SelectItem[] = [
  { value: 'a', label: 'Nguyễn Văn An' },
  { value: 'b', label: 'Đặng Thị Bích' },
  { value: 'c', label: 'Trần Văn Cường' },
]

const meta: Meta<typeof ComboboxButton> = {
  title: 'Forms and inputs/ComboboxButton',
  component: ComboboxButton,
  args: { data, nothingFound: 'Không tìm thấy nhân viên', onChange: fn() },
}

export default meta

type Story = StoryObj<typeof ComboboxButton>

function Controlled(props: ComboboxButtonProps) {
  const [value, setValue] = useState(props.value)
  return (
    <ComboboxButton
      {...props}
      value={value}
      onChange={(next) => {
        setValue(next)
        props.onChange?.(next)
      }}
    />
  )
}

export const Default: Story = {
  args: { value: null, trigger: <Button aria-label="Chọn nhân viên">Chọn nhân viên</Button> },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement, args }) => {
    const trigger = within(canvasElement).getByRole('combobox', { name: 'Chọn nhân viên' })
    const body = within(canvasElement.ownerDocument.body)

    await userEvent.click(trigger)
    await waitFor(() => expect(body.getByRole('listbox')).toBeInTheDocument())

    await userEvent.keyboard('{ArrowDown}')
    await userEvent.keyboard('{Enter}')
    expect(args.onChange).toHaveBeenCalledWith('a')
    await waitFor(() => expect(body.queryByRole('listbox')).not.toBeInTheDocument())
    await waitFor(() => expect(trigger).toHaveFocus())

    await userEvent.click(trigger)
    await waitFor(() => expect(body.getByRole('listbox')).toBeInTheDocument())
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(body.queryByRole('listbox')).not.toBeInTheDocument())
    await waitFor(() => expect(trigger).toHaveFocus())
  },
}

// Pins the hidden input's accessible name: the trigger's own keydown handler moves focus onto it
// for ArrowDown/ArrowUp, so it must carry a name — left open so the a11y check covers the popup too.
export const KeyboardOpen: Story = {
  tags: ['!dev', '!autodocs'],
  args: { value: null, trigger: <Button aria-label="Chọn nhân viên">Chọn nhân viên</Button> },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    const trigger = within(canvasElement).getByRole('combobox', { name: 'Chọn nhân viên' })
    const body = within(canvasElement.ownerDocument.body)

    trigger.focus()
    await userEvent.keyboard('{ArrowDown}')
    await waitFor(() => expect(body.getByRole('listbox')).toBeInTheDocument())

    // Focus moves into the popup a frame after it opens.
    await waitFor(() => expect(document.activeElement).not.toBe(trigger))
    expect(document.activeElement).toHaveAccessibleName('Chọn nhân viên')
    // axe skips a list its combobox points at, so only this catches a missing name.
    expect(body.getByRole('listbox')).toHaveAccessibleName('Chọn nhân viên')
  },
}

export const Searchable: Story = {
  args: { value: null, trigger: <Button aria-label="Chọn nhân viên">Chọn nhân viên</Button>, searchable: true, searchLabel: 'Tìm nhân viên' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    const trigger = within(canvasElement).getByRole('combobox', { name: 'Chọn nhân viên' })
    const body = within(canvasElement.ownerDocument.body)

    await userEvent.click(trigger)
    await waitFor(() => expect(body.getByRole('listbox')).toBeInTheDocument())
    const search = body.getByRole('combobox', { name: 'Tìm nhân viên' })
    await waitFor(() => expect(search).toHaveFocus())

    await userEvent.type(search, 'nguyen')
    const options = body.getAllByRole('option')
    expect(options).toHaveLength(1)
    expect(options[0]).toHaveTextContent('Nguyễn Văn An')

    await userEvent.clear(search)
    await userEvent.type(search, 'zzz')
    expect(await body.findByText('Không tìm thấy nhân viên')).toBeInTheDocument()
  },
}

// A row built of parts (an indent, an icon, a truncating name) ends long names with an ellipsis
// inside the popup instead of running past its edge.
export const LongOptions: Story = {
  args: {
    value: null,
    popupWidth: 220,
    data: [{ value: 'a', label: 'Hành chính – Nhân sự và Tổng hợp khu vực phía Nam' }],
    renderOption: (item) => (
      <span style={{ display: 'flex', gap: 8, paddingLeft: 24 }}>
        <span aria-hidden="true">■</span>
        <span data-testid="name" style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
          {item.label}
        </span>
      </span>
    ),
    trigger: <Button aria-label="Chọn đơn vị">Chọn đơn vị</Button>,
  },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    const body = within(canvasElement.ownerDocument.body)
    await userEvent.click(within(canvasElement).getByRole('combobox', { name: 'Chọn đơn vị' }))
    const name = await body.findByTestId('name')
    const option = name.closest('[role="option"]') as HTMLElement
    expect(name.scrollWidth).toBeGreaterThan(name.clientWidth)
    expect(name.getBoundingClientRect().right).toBeLessThanOrEqual(option.getBoundingClientRect().right)
  },
}

// A long list scrolls under the search box, which stays in place, and inside the popup's rounded frame.
export const LongList: Story = {
  args: {
    value: null,
    data: Array.from({ length: 30 }, (_, i) => ({ value: String(i), label: `Phòng ban ${i + 1}` })),
    trigger: <Button aria-label="Chọn phòng ban">Chọn phòng ban</Button>,
    searchable: true,
    searchLabel: 'Tìm phòng ban',
  },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    const body = within(canvasElement.ownerDocument.body)
    await userEvent.click(within(canvasElement).getByRole('combobox', { name: 'Chọn phòng ban' }))
    const list = await body.findByRole('listbox')
    const popup = body.getByRole('dialog')
    const search = body.getByRole('combobox', { name: 'Tìm phòng ban' })
    await waitFor(() => expect(search).toHaveFocus())
    expect(list.scrollHeight).toBeGreaterThan(list.clientHeight)
    expect(popup.scrollHeight).toBe(popup.clientHeight)

    const top = search.getBoundingClientRect().top
    // Up from the search box wraps to the last option.
    await userEvent.keyboard('{ArrowUp}')
    await waitFor(() => expect(list.scrollTop).toBeGreaterThan(0))
    expect(search.getBoundingClientRect().top).toBe(top)
  },
}
