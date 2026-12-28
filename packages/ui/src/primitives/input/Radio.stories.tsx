import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, userEvent, within } from 'storybook/test'
import { RadioGroup } from './Radio.tsx'

const meta: Meta<typeof RadioGroup> = {
  title: 'Forms and inputs/Radio',
  component: RadioGroup,
  parameters: {
    docs: {
      description: {
        component: [
          'One of a few choices, all in sight.',
          '**Use when** there are two to five fixed choices to read about before choosing.',
          '**Avoid** for a long or plain list (Select), a switch of view (SegmentedControl), yes or no (Checkbox).',
          '**Accessibility:** Choose nothing for the user where money, tax or access follows.',
        ].join('\n\n'),
      },
    },
  },
  args: {
    label: 'Cách xử lý',
    onChange: fn(),
    data: [
      { value: 'refund', label: 'Trả lại cùng bảng lương này', description: 'Nhân viên nhận lại tiền ngay kỳ này.' },
      { value: 'carry', label: 'Treo lại cho lần trả sau', description: 'Các lần trả sau khấu trừ ít đi.' },
      { value: 'annual', label: 'Để dành quyết toán năm', description: 'Ở đây chỉ ghi nhận.' },
    ],
  },
}

export default meta

type Story = StoryObj<typeof RadioGroup>

export const Default: Story = {}

export const Chosen: Story = { args: { defaultValue: 'carry' } }

export const WithoutDescriptions: Story = {
  args: { label: 'Loại thay đổi', data: [{ value: 'law', label: 'Luật thay đổi' }, { value: 'fix', label: 'Bộ quy định ghi sai' }] },
}

export const Required: Story = { args: { required: true, description: 'Chọn một cách.' } }

export const Error: Story = { args: { required: true, error: 'Chưa chọn.' } }

export const Disabled: Story = { args: { disabled: true, defaultValue: 'refund' } }

export const ReadOnly: Story = { args: { readOnly: true, defaultValue: 'refund' } }

export const ByKeyboard: Story = {
  tags: ['!dev', '!autodocs'],
  play: async ({ canvasElement, args }) => {
    const canvas = within(canvasElement)
    await expect(canvas.getByRole('radiogroup', { name: /^Cách xử lý/ })).toBeInTheDocument()
    await userEvent.tab()
    const first = canvas.getByRole('radio', { name: 'Trả lại cùng bảng lương này' })
    await expect(first).toHaveFocus()
    await expect(first).toHaveAccessibleDescription(/Nhân viên nhận lại tiền/)
    await expect(first).not.toBeChecked()
    await userEvent.keyboard('{ArrowDown}')
    await expect(canvas.getByRole('radio', { name: 'Treo lại cho lần trả sau' })).toBeChecked()
    await expect(args.onChange).toHaveBeenLastCalledWith('carry')
  },
}

export const ByLabel: Story = {
  tags: ['!dev', '!autodocs'],
  play: async ({ canvasElement, args }) => {
    const canvas = within(canvasElement)
    await userEvent.click(canvas.getByText('Cách xử lý'))
    await expect(args.onChange).not.toHaveBeenCalled()
    await userEvent.click(canvas.getByText('Để dành quyết toán năm'))
    await expect(args.onChange).toHaveBeenCalledTimes(1)
    await expect(args.onChange).toHaveBeenLastCalledWith('annual')
  },
}
