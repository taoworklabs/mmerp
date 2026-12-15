import { Button, FieldList } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconDownload, IconPlus } from '@tabler/icons-react'
import { rows } from '@/shared/storybook/samples'
import { formatNumber } from '@/shared/i18n'
import { DataTable } from './DataTable'
import { MenuAction } from './MenuAction'
import { MoreActions } from './MoreActions'
import { Section } from './Section'
import { icon } from './theme'

const meta: Meta<typeof Section> = {
  title: 'App/UI/Section',
  component: Section,
  parameters: {
    docs: {
      description: {
        component: [
          'A titled region with a description and actions on a page that is not a form.',
          '**Use when** splitting an overview or settings page into parts.',
          '**Avoid** inside a form: use FormSection; on a record page: use Panel.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof Section>

function StaffTable() {
  return (
    <DataTable
      label="Nhân viên"
      rows={rows}
      rowKey={(r) => r.id}
      columns={[
        { key: 'code', header: 'Mã', role: 'title', kind: 'code', render: (r) => r.code },
        { key: 'name', header: 'Tên', role: 'meta', render: (r) => r.name },
        { key: 'amount', header: 'Số tiền', role: 'meta', kind: 'number', render: (r) => formatNumber(r.amount) },
      ]}
    />
  )
}

// Title, description and the section's own buttons.
export const Default: Story = {
  render: () => (
    <Section
      title="Nhân viên"
      description="Tiêu đề, mô tả và nút cấp phần."
      actions={
        <>
          <Button variant="default" leftSection={<IconPlus {...icon.button} />}>
            Thêm
          </Button>
          <MoreActions place="page">
            <MenuAction icon={IconDownload} onClick={() => {}}>
              Xuất Excel
            </MenuAction>
          </MoreActions>
        </>
      }
    >
      <StaffTable />
    </Section>
  ),
}

// Only a title.
export const TitleOnly: Story = {
  render: () => (
    <Section title="Nhân viên">
      <StaffTable />
    </Section>
  ),
}

// Sections one after another: a rule sets each off from the one before.
export const Stacked: Story = {
  render: () => (
    <>
      <Section title="Công ty">
        <FieldList rows={[['Tên', 'Công ty CP Demo']]} />
      </Section>
      <Section title="Nhân viên">
        <StaffTable />
      </Section>
    </>
  ),
}
