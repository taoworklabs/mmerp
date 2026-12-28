import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, fn, userEvent, within } from 'storybook/test'
import { NumberInput, type NumberInputProps } from './NumberInput.tsx'

const meta: Meta<typeof NumberInput> = {
  title: 'Forms and inputs/NumberInput',
  component: NumberInput,
  args: { label: 'Số lượng', onChange: fn() },
}

export default meta

type Story = StoryObj<typeof NumberInput>

function Controlled(props: NumberInputProps) {
  const [value, setValue] = useState(props.value)
  return (
    <NumberInput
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
  args: { value: null },
  render: (args) => <Controlled {...args} />,
}

export const Filled: Story = {
  args: { value: 42 },
  render: (args) => <Controlled {...args} />,
}

// The unit inside the box, after the number; read out with the value.
export const WithUnit: Story = {
  args: { value: 20, rightSection: 'ram' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    await expect(within(canvasElement).getByRole('textbox', { name: 'Số lượng' })).toHaveAccessibleDescription('ram')
  },
}

export const Placeholder: Story = {
  args: { value: null, placeholder: 'Nhập số lượng' },
  render: (args) => <Controlled {...args} />,
}

export const WithDescription: Story = {
  args: { value: null, description: 'Chỉ nhập số nguyên' },
  render: (args) => <Controlled {...args} />,
}

export const Required: Story = {
  args: { value: null, required: true },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    expect(within(canvasElement).getByRole('textbox', { name: 'Số lượng' })).toHaveAttribute('aria-required', 'true')
  },
}

export const Error: Story = {
  args: { value: null, error: 'Số lượng phải lớn hơn 0' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    const input = within(canvasElement).getByRole('textbox', { name: 'Số lượng' })
    expect(input).toHaveAttribute('aria-invalid', 'true')
    const describedBy = input.getAttribute('aria-describedby')
    expect(describedBy).toBeTruthy()
    const errorText = canvasElement.querySelector(`#${describedBy}`)
    expect(errorText).toHaveTextContent('Số lượng phải lớn hơn 0')
  },
}

export const Disabled: Story = {
  args: { value: 5, disabled: true },
  render: (args) => <Controlled {...args} />,
}

export const ReadOnly: Story = {
  args: { value: 5, readOnly: true },
  render: (args) => <Controlled {...args} />,
}

export const Stepping: Story = {
  args: { value: 5 },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement, args }) => {
    const input = within(canvasElement).getByRole('textbox', { name: 'Số lượng' })
    input.focus()
    await userEvent.keyboard('{ArrowUp}')
    expect(input).toHaveValue('6')
    expect(args.onChange).toHaveBeenCalledWith(6)

    await userEvent.clear(input)
    await userEvent.keyboard('{Tab}')
    expect(args.onChange).toHaveBeenCalledWith(null)
  },
}

export const AriaLabelOnly: Story = {
  tags: ['!dev', '!autodocs'],
  args: { value: null, label: undefined, 'aria-label': 'Thành tiền' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    expect(within(canvasElement).getByRole('textbox', { name: 'Thành tiền' })).toBeInTheDocument()
  },
}
