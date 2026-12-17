import type { Meta, StoryObj } from '@storybook/react-vite'
import { KeyFacts } from './KeyFacts.tsx'

const meta: Meta<typeof KeyFacts> = {
  title: 'Blocks/KeyFacts',
  component: KeyFacts,
}

export default meta

type Story = StoryObj<typeof KeyFacts>

export const Default: Story = {
  args: {
    facts: [
      { label: 'Thâm niên', value: '2 năm 3 tháng' },
      { label: 'Phép năm 2026 còn lại', value: '8 ngày', link: <a href="#balances" /> },
    ],
  },
}

// Each figure leading to where it comes from; a tile turns darker on hover and shows a chevron.
export const Links: Story = {
  args: {
    facts: [
      { label: 'Đã thu', value: '12.000.000 ₫' },
      { label: 'Còn phải thu', value: '8.500.000 ₫', link: <a href="#invoices" /> },
    ],
  },
}

// Tone colours the value when it calls for action.
export const Tones: Story = {
  args: {
    facts: [
      { label: 'Tồn', value: '0 cái' },
      { label: 'Đang giữ cho đơn', value: '4 cái' },
      { label: 'Khả dụng', value: '-4 cái', tone: 'danger', link: <a href="#stock" /> },
      { label: 'Phép năm 2026 còn lại', value: '-1,5 ngày', tone: 'warning' },
    ],
  },
}
