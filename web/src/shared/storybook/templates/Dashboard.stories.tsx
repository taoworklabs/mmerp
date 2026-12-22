import { Panel, Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { CountList, CountRow } from '@/shared/ui/CountList'
import { DashboardPage } from '@/shared/ui/page'
import { Section } from '@/shared/ui/Section'

const meta = {
  title: 'App/Templates/Dashboard',
  parameters: {
    layout: 'fullscreen',
    docs: {
      description: {
        component: [
          "An area's entry page: what waits first, what is good to know beside it.",
          '**Use when** an area opens on work gathered from several lists.',
          '**Avoid** for one list, or figures read across many rows.',
          '**Built from** Section, Panel, CountList.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {
  render: () => (
    <DashboardPage
      title="Tổng quan"
      side={
        <>
          <Panel plain title="Chốt kỳ 11/2026">
            <CountList label="Chốt kỳ 11/2026">
              <CountRow label="Bảng chấm công" value="Còn 9 đơn vị" to="/timesheets" />
              <CountRow label="Bảng lương" value="Đã chốt" to="/payrolls" />
            </CountList>
          </Panel>
          <Panel plain title="Vắng hôm nay">
            <Text tone="dimmed">Hôm nay không ai nghỉ phép.</Text>
          </Panel>
        </>
      }
    >
      <Section title="Cần xử lý">
        <CountList label="Cần xử lý">
          <CountRow label="Đơn nghỉ phép chờ duyệt" value={3} to="/leaves" />
          <CountRow label="Đơn tăng ca chờ duyệt" value={4} to="/overtimes" />
        </CountList>
      </Section>
    </DashboardPage>
  ),
}
