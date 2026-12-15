import { Button, Panel } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconUsersGroup } from '@tabler/icons-react'
import { useState } from 'react'
import { expect, within } from 'storybook/test'
import { DetailView, defineFields, FieldEditProvider, FieldGroups, kinds, type FieldGroup } from '@/shared/detail'
import { ActivityFeed } from '@/shared/document'
import { formatNumber } from '@/shared/i18n'
import { sample, SampleDocument } from '@/shared/storybook/document'
import { rows } from '@/shared/storybook/samples'
import { PersonAvatar } from '@/shared/ui/avatar'
import { DataTable } from '@/shared/ui/DataTable'
import { MissingValue } from '@/shared/ui/MissingValue'
import { SeeAll, TabContent } from '@/shared/ui/page'
import { StatusBadge } from '@/shared/ui/StatusBadge'

// The record's attachments and activity are the sample document's.
const doc = { docType: sample.type, id: sample.id }

type Profile = { department: string; start_date: string; email: string | null; address: string }

const f = defineFields<Profile>()

const groups: FieldGroup<Profile>[] = [
  {
    key: 'profile',
    title: 'Phần trong trang',
    icon: IconUsersGroup,
    column: 'start',
    fields: [
      f.field('department', kinds.text({ maxLength: 200 }), { label: 'Phòng ban', access: 'editable', required: true }),
      f.field('start_date', kinds.date(), { label: 'Ngày vào làm', access: 'editable' }),
      // Masked: its presence and last digits, shown on request.
      f.custom('id_number', kinds.sensitive({ label: 'Số CCCD', present: true, tail: '0123', canView: true, reveal: async () => '001088000123' }), {
        label: 'Số CCCD',
        access: 'readonly',
        value: 'Số CCCD',
        toPatch: () => ({}),
      }),
      f.field('email', kinds.email(), { label: 'Email', access: 'editable' }),
      f.field('address', kinds.textarea({ maxLength: 500 }), { label: 'Địa chỉ', access: 'editable', wide: true }),
    ],
  },
]

// Profile is a record page as an area builds one: the parts an employee's page has, on sample data.
// Its attachments and activity read from the sample document.
function ProfilePage() {
  const [p, setP] = useState<Profile>({ department: 'Kế toán', start_date: '2022-08-05', email: null, address: '4 phố số 1, Đống Đa, Hà Nội' })
  return (
    <SampleDocument>
      <FieldEditProvider model={p} save={async (patch) => setP((old) => ({ ...old, ...patch }))} reload={async () => {}}>
        <DetailView
          title="Nguyễn Văn An"
          breadcrumbs={[{ label: 'Nhân viên', to: '/' }]}
          leading={<PersonAvatar name="Nguyễn Văn An" size="lg" />}
          status={<StatusBadge tone="success">Đang làm</StatusBadge>}
          subtitle="NV0019 · Kế toán"
          // A missing fact says so, with a way to add it where the reader may.
          facts={[
            ['Quản lý trực tiếp', <MissingValue key="m" label="Quản lý trực tiếp" onAdd={() => {}} />],
            ['Thâm niên', '4 năm 2 tháng'],
            ['Loại hợp đồng', 'Không xác định thời hạn'],
            ['Phép còn lại', <MissingValue key="l" label="Phép còn lại" />],
          ]}
          actions={<Button variant="default">Hủy</Button>}
          overview={<FieldGroups groups={groups} />}
          related={
            <Panel plain title="Hoạt động" actions={<SeeAll tab="activity" />}>
              <ActivityFeed docType={sample.type} id={sample.id} recent={3} />
            </Panel>
          }
          tabs={[
            {
              value: 'list',
              label: 'Nhân viên trực thuộc (3)',
              content: (
                <TabContent actions={<Button>Thêm nhân viên</Button>}>
                  <DataTable
                    label="Bảng dữ liệu"
                    rows={rows}
                    rowKey={(r) => r.id}
                    columns={[
                      { key: 'code', header: 'Mã', role: 'title', kind: 'code', render: (r) => r.code },
                      { key: 'name', header: 'Tên', role: 'meta', render: (r) => r.name },
                      { key: 'amount', header: 'Số tiền', role: 'meta', kind: 'number', render: (r) => formatNumber(r.amount) },
                    ]}
                  />
                </TabContent>
              ),
            },
          ]}
          attachments={doc}
          activity={doc}
        />
      </FieldEditProvider>
    </SampleDocument>
  )
}

const meta = {
  title: 'App/Templates/Record',
  component: ProfilePage,
  parameters: {
    layout: 'fullscreen',
    docs: {
      description: {
        component: [
          'A record page without a lifecycle: a summary in the header, one tab per part. It is DetailView; App/Detail/DetailView shows editing its values.',
          '**Use when** one record without a lifecycle: an employee, a customer, a user; key facts in the header, each part a full-width tab, the Overview tab to read and edit each group of values.',
          '**Avoid** when the record has a number, a date and a draft, pending, posted lifecycle: use DocumentScreen.',
          '**Built from** DetailView, FieldGroups, KeyFacts, PersonAvatar, Panel, ActivityFeed.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof ProfilePage>

export default meta
type Story = StoryObj<typeof meta>

// The activity beside the values reads the sample document.
export const Default: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await expect(await page.findByRole('button', { name: 'Bổ sung Quản lý trực tiếp' })).toBeVisible()
    await expect((await page.findAllByText(/Trần Thị Bình/)).length).toBeGreaterThan(0)
  },
}
