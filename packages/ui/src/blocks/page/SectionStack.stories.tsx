import type { Meta, StoryObj } from '@storybook/react-vite'
import type { CSSProperties } from 'react'
import { Text } from '../../primitives/typography/Text.tsx'
import { Panel } from './Panel.tsx'
import { SectionStack } from './SectionStack.tsx'

const meta: Meta<typeof SectionStack> = {
  title: 'Blocks/SectionStack',
  component: SectionStack,
  parameters: {
    docs: {
      description: {
        component:
          "Plain Panels one under the other, parted by a rule and no frame: the sections of a record's values, the parts of its aside, the sections of a new record. Use instead of cards on a record page.",
      },
    },
  },
}

export default meta

type Story = StoryObj<typeof SectionStack>

const sections = (
  <SectionStack>
    <Panel plain title="Công việc">
      <Text size="sm">Họ tên, mã, đơn vị, ngày vào làm</Text>
    </Panel>
    <Panel plain title="Cá nhân và liên hệ">
      <Text size="sm">Ngày sinh, giới tính, điện thoại, email, địa chỉ</Text>
    </Panel>
    <Panel plain title="Chấm công">
      <Text size="sm">Ca làm việc, mã chấm công</Text>
    </Panel>
  </SectionStack>
)

export const Sections: Story = {
  render: () => sections,
}

// Cards beside a record's values, the parts of its aside that say something of it.
export const Cards: Story = {
  render: () => (
    <SectionStack filled>
      <Panel plain title="Quan hệ">
        <Text size="sm">Quản lý trực tiếp, đơn vị</Text>
      </Panel>
      <Panel plain title="Đơn gần đây">
        <Text size="sm">Ba đơn mới nhất</Text>
      </Panel>
    </SectionStack>
  ),
}

const filled = {
  '--mmerp-color-section': 'var(--mmerp-color-elevation-surface-sunken)',
  '--mmerp-section-padding': 'var(--mmerp-space-md)',
  '--mmerp-section-gap': 'var(--mmerp-space-md)',
  '--mmerp-section-radius': 'var(--mmerp-radius-md)',
  '--mmerp-section-rule': 'none',
} as CSSProperties

// The same sections under a theme that fills them: only tokens change.
export const Filled: Story = {
  render: () => <div style={filled}>{sections}</div>,
}
