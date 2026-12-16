import type { Meta, StoryObj } from '@storybook/react-vite'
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

export const Sections: Story = {
  render: () => (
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
  ),
}
