import type { Meta, StoryObj } from '@storybook/react-vite'
import { Step, StepList } from './StepList'

const meta: Meta<typeof StepList> = {
  title: 'App/UI/StepList',
  component: StepList,
  subcomponents: { Step },
  parameters: {
    docs: {
      description: {
        component: [
          'A computation read from top to bottom: what each step comes to, and the sum it stands for.',
          '**Use when** someone asks how an amount came about.',
          '**Avoid** for the values of a record: use FieldList.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof StepList>

export const Default: Story = {
  render: () => (
    <StepList label="Thuế TNCN">
      <Step label="Tổng thu nhập" amount={30000000} />
      <Step label="Bảo hiểm người lao động" amount={-3150000} how={['30.000.000 × 10,5%', 'Luật 41/2024/QH15']} />
      <Step label="Giảm trừ bản thân" amount={-15500000} />
      <Step label="Thu nhập tính thuế" amount={11350000} strong />
    </StepList>
  ),
}

// Against another month, each step is a difference.
export const Differences: Story = {
  render: () => (
    <StepList label="So với tháng 07/2026">
      <Step label="Lương theo công" amount={1304348} signed how={['Ngày công 22/23 → 21/21']} />
      <Step label="Thuế TNCN" amount={-130435} signed />
      <Step label="Thực lĩnh" amount={1173913} signed strong />
    </StepList>
  ),
}
