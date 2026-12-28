import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, fn, userEvent, waitFor, within } from 'storybook/test'
import { Select, type SelectItem, type SelectProps } from './Select.tsx'

const data: SelectItem[] = [
  { value: 'a', label: 'Nguyễn Văn An' },
  { value: 'b', label: 'Đặng Thị Bích' },
  { value: 'c', label: 'Trần Văn Cường' },
]

const longLabel =
  'Công ty TNHH Thương mại Dịch vụ Xuất nhập khẩu Thiết bị Điện lạnh Hoàng Phát – Chi nhánh Khu công nghiệp Sóng Thần, Dĩ An, Bình Dương'
const longData: SelectItem[] = [{ value: 'long', label: longLabel }]

const meta: Meta<typeof Select> = {
  title: 'Forms and inputs/Select',
  component: Select,
  parameters: {
    docs: {
      description: {
        component: [
          'One of a list that opens.',
          '**Use when** the choices are many, or need no explaining.',
          '**Avoid** for a few choices that need explaining (Radio), or a list searched as one types (Combobox).',
          '**Accessibility:** Always has a label, or an `aria-label` in a table cell.',
        ].join('\n\n'),
      },
    },
  },
  args: { label: 'Người phụ trách', data, onChange: fn() },
}

export default meta

type Story = StoryObj<typeof Select>

function Controlled(props: SelectProps) {
  const [value, setValue] = useState(props.value)
  return (
    <Select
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
  args: { value: null, placeholder: 'Chọn nhân viên' },
  render: (args) => <Controlled {...args} />,
}

// Without options the list says so, below the field, instead of opening as an empty box over it.
export const Empty: Story = {
  args: { value: null, data: [], placeholder: 'Chọn nhân viên', nothingFound: 'Không có lựa chọn nào.' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    const trigger = within(canvasElement).getByRole('combobox', { name: 'Người phụ trách' })
    await userEvent.click(trigger)
    const message = await within(canvasElement.ownerDocument.body).findByText('Không có lựa chọn nào.')
    await waitFor(() => expect(message).toBeVisible())
    await waitFor(() => expect(message.getBoundingClientRect().top).toBeGreaterThanOrEqual(trigger.getBoundingClientRect().bottom))
  },
}

// The box carries the same ring as a text input, open or closed, and the list opens below it.
export const FocusRing: Story = {
  tags: ['!dev', '!autodocs'],
  args: { value: 'b' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    const trigger = within(canvasElement).getByRole('combobox', { name: 'Người phụ trách' })
    const box = trigger.closest<HTMLElement>('[data-mmerp-control]')!
    const ringed = () => expect(getComputedStyle(box).outlineStyle).toBe('solid')
    await userEvent.click(trigger)
    const option = await within(canvasElement.ownerDocument.body).findByRole('option', { name: data[0]!.label })
    await waitFor(ringed)
    await waitFor(() => expect(option.getBoundingClientRect().top).toBeGreaterThanOrEqual(box.getBoundingClientRect().bottom))
    await userEvent.click(option)
    await waitFor(() => expect(trigger).toHaveFocus())
    ringed()
  },
}

export const WithValue: Story = {
  args: { value: 'a' },
  render: (args) => <Controlled {...args} />,
}

export const Disabled: Story = {
  args: { value: 'a', disabled: true, clearable: true, clearLabel: 'Bỏ chọn' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    expect(within(canvasElement).queryByRole('button', { name: 'Bỏ chọn' })).not.toBeInTheDocument()
  },
}

export const ReadOnly: Story = {
  args: { value: 'a', readOnly: true, clearable: true, clearLabel: 'Bỏ chọn' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    expect(within(canvasElement).queryByRole('button', { name: 'Bỏ chọn' })).not.toBeInTheDocument()
    // It does not open, so no chevron says it would.
    expect(within(canvasElement).getByRole('combobox').querySelector('svg')).toBeNull()
  },
}

export const Error: Story = {
  args: { value: null, error: 'Vui lòng chọn người phụ trách', placeholder: 'Chọn nhân viên' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    const trigger = within(canvasElement).getByRole('combobox', { name: 'Người phụ trách' })
    expect(trigger).toHaveAttribute('aria-invalid', 'true')
    const describedBy = trigger.getAttribute('aria-describedby')
    expect(describedBy).toBeTruthy()
    const errorText = canvasElement.querySelector(`#${describedBy}`)
    expect(errorText).toHaveTextContent('Vui lòng chọn người phụ trách')
  },
}

export const Clearable: Story = {
  args: { value: 'a', clearable: true, clearLabel: 'Bỏ chọn' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement, args }) => {
    const canvas = within(canvasElement)
    const trigger = canvas.getByRole('combobox', { name: 'Người phụ trách' })
    const clearButton = canvas.getByRole('button', { name: 'Bỏ chọn' })
    // The clear button must be a sibling of the trigger, never nested inside its <button>.
    expect(trigger.contains(clearButton)).toBe(false)

    await userEvent.click(clearButton)
    expect(args.onChange).toHaveBeenCalledWith(null)
    expect(trigger).toHaveAttribute('aria-expanded', 'false')
    // The button vanishes with the value; focus must not fall back to the page.
    expect(trigger).toHaveFocus()
  },
}

export const KeyboardSelect: Story = {
  tags: ['!dev', '!autodocs'],
  args: { value: null, placeholder: 'Chọn nhân viên' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement, args }) => {
    const trigger = within(canvasElement).getByRole('combobox', { name: 'Người phụ trách' })
    trigger.focus()
    await userEvent.keyboard('{ArrowDown}')
    const popup = within(canvasElement.ownerDocument.body)
    const first = await popup.findByRole('option', { name: data[0]!.label })
    // Opening moves focus asynchronously; wait before navigating the list.
    await waitFor(() => expect(first).toHaveFocus())
    await userEvent.keyboard('{ArrowDown}')
    await waitFor(() => expect(popup.getByRole('option', { name: data[1]!.label })).toHaveFocus())
    await userEvent.keyboard('{Enter}')
    await waitFor(() => expect(args.onChange).toHaveBeenCalledWith('b'))
    await waitFor(() => expect(trigger).toHaveAttribute('aria-expanded', 'false'))
    await waitFor(() => expect(trigger).toHaveFocus())
  },
}

export const Long: Story = {
  args: { data: longData, value: 'long' },
  // Width is constrained on an ancestor, the way a consumer's own layout would — the wrapper
  // box stretches to fill it (Field's column flex defaults to `align-items: stretch`).
  render: (args) => (
    <div style={{ width: 240 }}>
      <Controlled {...args} />
    </div>
  ),
  play: async ({ canvasElement }) => {
    const box = canvasElement.querySelector('[data-mmerp-control]') as HTMLElement
    expect(box.getBoundingClientRect().width).toBe(240)
    const value = within(canvasElement).getByText(longLabel)
    expect(getComputedStyle(value).textOverflow).toBe('ellipsis')
  },
}

export const Required: Story = {
  args: { value: null, required: true },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    expect(within(canvasElement).getByRole('combobox', { name: 'Người phụ trách' })).toHaveAttribute('aria-required', 'true')
  },
}

// Opened from a layer that stacks itself (a dialog or drawer), the list still lies on top.
export const AboveOverlay: Story = {
  tags: ['!dev', '!autodocs'],
  args: { value: null, placeholder: 'Chọn nhân viên' },
  render: (args) => (
    <div style={{ position: 'fixed', inset: 0, zIndex: 'var(--mmerp-z-index-modal)', padding: 16, background: 'var(--mmerp-color-body)' }}>
      <Controlled {...args} />
    </div>
  ),
  play: async ({ canvasElement }) => {
    const trigger = within(canvasElement).getByRole('combobox', { name: 'Người phụ trách' })
    trigger.focus()
    await userEvent.keyboard('{ArrowDown}')
    const option = await within(canvasElement.ownerDocument.body).findByRole('option', { name: data[1]!.label })
    const box = option.getBoundingClientRect()
    const hit = canvasElement.ownerDocument.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2)
    expect(option.contains(hit)).toBe(true)
  },
}

// Picking moves focus into the list and back; only leaving the field is a blur (a form checks
// required fields on blur, and would flag the field while the user is still choosing).
export const BlurOnlyOnLeave: Story = {
  tags: ['!dev', '!autodocs'],
  args: { value: null, placeholder: 'Chọn nhân viên', onBlur: fn() },
  render: (args) => (
    <>
      <Controlled {...args} />
      <button type="button">Sau</button>
    </>
  ),
  play: async ({ canvasElement, args }) => {
    const trigger = within(canvasElement).getByRole('combobox', { name: 'Người phụ trách' })
    await userEvent.click(trigger)
    await userEvent.click(await within(canvasElement.ownerDocument.body).findByRole('option', { name: data[1]!.label }))
    await waitFor(() => expect(trigger).toHaveFocus())
    expect(args.onBlur).not.toHaveBeenCalled()
    await userEvent.tab()
    expect(args.onBlur).toHaveBeenCalledTimes(1)
  },
}
