import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, fn, userEvent, within } from 'storybook/test'
import { FileInput, type FileInputProps } from './FileInput.tsx'

const meta: Meta<typeof FileInput> = {
  title: 'Forms and inputs/FileInput',
  component: FileInput,
  args: { label: 'Tệp đính kèm', clearLabel: 'Xóa tệp', onChange: fn() },
}

export default meta

type Story = StoryObj<typeof FileInput>

function Controlled(props: FileInputProps) {
  const [value, setValue] = useState(props.value)
  return (
    <FileInput
      {...props}
      value={value}
      onChange={(file) => {
        setValue(file)
        props.onChange?.(file)
      }}
    />
  )
}

export const Default: Story = {
  args: { value: null },
  render: (args) => <Controlled {...args} />,
}

export const Placeholder: Story = {
  args: { value: null, placeholder: 'Chưa chọn tệp' },
  render: (args) => <Controlled {...args} />,
}

export const WithDescription: Story = {
  args: { value: null, description: 'Tệp PDF, tối đa 10 MB' },
  render: (args) => <Controlled {...args} />,
}

export const Required: Story = {
  args: { value: null, required: true },
  render: (args) => <Controlled {...args} />,
}

export const Error: Story = {
  args: { value: null, error: 'Vui lòng đính kèm hợp đồng' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    const trigger = within(canvasElement).getByRole('button', { name: 'Tệp đính kèm' })
    expect(trigger).toHaveAttribute('aria-invalid', 'true')
    const describedBy = trigger.getAttribute('aria-describedby')
    expect(describedBy).toBeTruthy()
    const errorText = canvasElement.querySelector(`#${describedBy}`)
    expect(errorText).toHaveTextContent('Vui lòng đính kèm hợp đồng')
  },
}

export const WithAriaLabel: Story = {
  tags: ['!dev', '!autodocs'],
  args: { value: null, label: undefined, 'aria-label': 'Tệp hợp đồng lao động' },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    expect(within(canvasElement).getByRole('button', { name: 'Tệp hợp đồng lao động' })).toBeInTheDocument()
  },
}

export const Disabled: Story = {
  args: { value: new File(['content'], 'Hợp đồng lao động - Nguyễn Văn An.pdf', { type: 'application/pdf' }), disabled: true },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    expect(within(canvasElement).queryByRole('button', { name: 'Xóa tệp' })).not.toBeInTheDocument()
  },
}

export const ReadOnly: Story = {
  args: { value: new File(['content'], 'Hợp đồng lao động - Nguyễn Văn An.pdf', { type: 'application/pdf' }), readOnly: true },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    expect(within(canvasElement).queryByRole('button', { name: 'Xóa tệp' })).not.toBeInTheDocument()
  },
}

export const Filled: Story = {
  args: { value: new File(['content'], 'Hợp đồng lao động - Nguyễn Văn An.pdf', { type: 'application/pdf' }) },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement }) => {
    expect(within(canvasElement).getByText('Hợp đồng lao động - Nguyễn Văn An.pdf')).toBeInTheDocument()
  },
}

export const UploadAndClear: Story = {
  tags: ['!dev', '!autodocs'],
  args: { value: null },
  render: (args) => <Controlled {...args} />,
  play: async ({ canvasElement, args }) => {
    const file = new File(['content'], 'Ảnh thẻ nhân viên.png', { type: 'image/png' })
    const input = canvasElement.querySelector<HTMLInputElement>('input[type="file"]')
    if (!input) throw new TypeError('file input not found')
    await userEvent.upload(input, file)
    expect(within(canvasElement).getByText('Ảnh thẻ nhân viên.png')).toBeInTheDocument()

    const clear = within(canvasElement).getByRole('button', { name: 'Xóa tệp' })
    await userEvent.click(clear)
    expect(within(canvasElement).queryByText('Ảnh thẻ nhân viên.png')).not.toBeInTheDocument()
    expect(within(canvasElement).getByRole('button', { name: 'Tệp đính kèm' })).toHaveFocus()

    // The same file again must still register as a change.
    await userEvent.upload(input, file)
    expect(args.onChange).toHaveBeenLastCalledWith(file)
  },
}
