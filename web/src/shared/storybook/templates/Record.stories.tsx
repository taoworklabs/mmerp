import { Button, RecordLink } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconAddressBook, IconBriefcase, IconLock, IconUsers } from '@tabler/icons-react'
import { useState } from 'react'
import { expect, within } from 'storybook/test'
import { DetailView, defineFields, FieldEditProvider, FieldGroups, kinds, type FieldGroup } from '@/shared/detail'
import { formatNumber } from '@/shared/i18n'
import { sample, SampleDocument } from '@/shared/storybook/document'
import { rows } from '@/shared/storybook/samples'
import { PersonAvatar } from '@/shared/ui/avatar'
import { DataTable } from '@/shared/ui/DataTable'
import { MissingValue } from '@/shared/ui/MissingValue'
import { TabContent } from '@/shared/ui/page'
import { StatusBadge } from '@/shared/ui/StatusBadge'

// The record's attachments and activity are the sample document's.
const doc = { docType: sample.type, id: sample.id }

type Profile = { name: string; department: string; start_date: string; manager: string | null; phone: string | null; email: string | null; address: string }

const f = defineFields<Profile>()

// In the order a new record asks them; the page shows the relations in its aside.
const groups: FieldGroup<Profile>[] = [
  {
    key: 'work',
    title: 'Công việc',
    icon: IconBriefcase,
    fields: [
      f.field('name', kinds.text({ maxLength: 200 }), { label: 'Họ tên', access: 'editable', required: true }),
      f.field('department', kinds.text({ maxLength: 200 }), { label: 'Phòng ban', access: 'editable', required: true }),
      f.field('start_date', kinds.date(), { label: 'Ngày vào làm', access: 'editable' }),
    ],
  },
  {
    key: 'relations',
    title: 'Quan hệ',
    icon: IconUsers,
    fields: [
      f.field('manager', kinds.text({ maxLength: 200 }), {
        label: 'Quản lý trực tiếp',
        access: 'editable',
        display: (v) => <RecordLink leading={<PersonAvatar name={v} />} title={v} meta="NV0002" />,
      }),
    ],
  },
  {
    key: 'personal',
    title: 'Cá nhân và liên hệ',
    icon: IconAddressBook,
    fields: [
      f.field('phone', kinds.phone(), { label: 'Điện thoại', access: 'editable' }),
      f.field('email', kinds.email(), { label: 'Email', access: 'editable' }),
      // Long text: the whole row, by its kind.
      f.field('address', kinds.textarea({ maxLength: 500 }), { label: 'Địa chỉ', access: 'editable' }),
    ],
  },
  {
    key: 'papers',
    title: 'Giấy tờ và ngân hàng',
    description: 'Mỗi lần xem được ghi vào hoạt động.',
    icon: IconLock,
    fields: [
      // Masked: its presence and last digits, shown on request.
      f.custom('id_number', kinds.sensitive({ label: 'Số CCCD', present: true, tail: '0123', canView: true, reveal: async () => '001088000123' }), {
        label: 'Số CCCD',
        access: 'readonly',
        value: 'Số CCCD',
        toPatch: () => ({}),
      }),
    ],
  },
]

// Profile is a record page as an area builds one: the parts an employee's page has, on sample data.
// Its attachments and activity read from the sample document.
function ProfilePage() {
  const [p, setP] = useState<Profile>({
    name: 'Nguyễn Văn An',
    department: 'Kế toán',
    start_date: '2022-08-05',
    manager: 'Trần Thị Bình',
    phone: '0912 345 678',
    email: null,
    address: '4 phố số 1, Đống Đa, Hà Nội',
  })
  return (
    <SampleDocument>
      <FieldEditProvider model={p} save={async (patch) => setP((old) => ({ ...old, ...patch }))} reload={async () => {}}>
        <DetailView
          title="Nguyễn Văn An"
          breadcrumbs={[{ label: 'Nhân viên', to: '/' }]}
          leading={<PersonAvatar name="Nguyễn Văn An" size="lg" />}
          status={<StatusBadge tone="success">Đang làm</StatusBadge>}
          subtitle="NV0019 · Kế toán"
          contact={{ phone: p.phone, email: p.email }}
          // What the record's situation is, none of its own values; a missing one says so, with a
          // way to add it where the reader may.
          facts={[
            ['Thâm niên', '4 năm 2 tháng'],
            ['Hợp đồng hiện tại', 'Không xác định thời hạn'],
            ['Phép còn lại', <MissingValue key="l" label="Phép còn lại" onAdd={() => {}} />],
          ]}
          actions={<Button variant="default">Tạo hợp đồng</Button>}
          layout="context"
          overview={<FieldGroups groups={groups} keys={['work', 'personal', 'papers']} />}
          aside={<FieldGroups groups={groups} keys={['relations']} />}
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
          'A record page without a lifecycle on the record layout: who it is in the header, what to know at once in the key facts, its own values as sections in the main column, who and what it relates to in the aside with its files and recent activity, its large related sets as tabs. It is DetailView with layout="context"; App/Detail/DetailView shows editing its values.',
          '**Use when** one record without a lifecycle: an employee, a customer, a user.',
          '**Avoid** when the record has a number, a date and a draft, pending, posted lifecycle: use DocumentScreen.',
          '**Built from** DetailView, FieldGroups, KeyFacts, ContactActions, RecordLink, SectionStack, RecordColumns, ActivityFeed.',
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
    await expect(await page.findByRole('button', { name: 'Bổ sung Phép còn lại' })).toBeVisible()
    // The relations are edited where they are read, in the aside.
    const relations = await page.findByRole('region', { name: 'Quan hệ' })
    await expect(within(relations).getByRole('button', { name: 'Sửa Quản lý trực tiếp' })).toBeVisible()
    await expect(page.getByRole('link', { name: 'Gọi 0912 345 678' })).toHaveAttribute('href', 'tel:0912345678')
    await expect(await page.findByRole('region', { name: 'Hoạt động gần đây' })).toBeVisible()
  },
}
