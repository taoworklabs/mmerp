import { Anchor, Group, Panel, Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconAddressBook, IconBeach, IconBriefcase, IconUser } from '@tabler/icons-react'
import { useState } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { ApiError } from '@/shared/api/error'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import type { RecordTab } from '@/shared/ui/page'
import { DetailView, type RecordSection } from './DetailView'
import { FieldEditProvider, FieldGroups } from './FieldEdit'
import { defineFields, type Access, type FieldGroup } from './fields'
import { kinds } from './kinds'

type Person = { name: string; phone: string | null; email: string | null; birth_date: string | null; title: string | null; level: string; active: boolean; note: string | null }

const sample: Person = {
  name: 'Nguyễn Văn An',
  phone: '0912 345 678',
  email: 'an.nguyen@demo.vn',
  birth_date: '1990-04-12',
  title: 'Kế toán tổng hợp',
  level: 'senior',
  active: true,
  note: null,
}

const f = defineFields<Person>()

const groups = (access: Access): FieldGroup<Person>[] => [
  {
    key: 'person',
    title: 'Thông tin cá nhân',
    icon: IconUser,
    column: 'start',
    fields: [
      f.field('name', kinds.text({ maxLength: 200 }), { label: 'Họ tên', access, required: true }),
      f.field('birth_date', kinds.date(), { label: 'Ngày sinh', access }),
      f.field('note', kinds.textarea({ maxLength: 1000 }), { label: 'Ghi chú', access, wide: true, hint: 'Chỉ người quản lý hồ sơ thấy.' }),
    ],
  },
  {
    key: 'contact',
    title: 'Liên hệ',
    icon: IconAddressBook,
    column: 'end',
    fields: [f.field('phone', kinds.phone(), { label: 'Điện thoại', access }), f.field('email', kinds.email(), { label: 'Email', access })],
  },
  {
    key: 'work',
    title: 'Công việc',
    icon: IconBriefcase,
    column: 'start',
    fields: [
      f.field('title', kinds.text({ maxLength: 200 }), { label: 'Chức danh', access }),
      f.field(
        'level',
        kinds.select([
          { value: 'junior', label: 'Nhân viên' },
          { value: 'senior', label: 'Chuyên viên' },
          { value: 'lead', label: 'Trưởng nhóm' },
        ]),
        { label: 'Cấp bậc', access, required: true },
      ),
      f.field('active', kinds.flag({ on: 'Đang làm việc', off: 'Đã nghỉ' }), { label: 'Trạng thái', access, required: true }),
    ],
  },
]

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms))

// Person is a record page as an area builds one: the model, a save that answers like the server,
// the groups, and the frame around them.
function PersonPage({ access = 'editable', conflict = false, single = false }: { access?: Access; conflict?: boolean; single?: boolean }) {
  const [p, setP] = useState(sample)
  async function save(patch: Partial<Person>) {
    await wait(300)
    // Someone else saved first: the version sent is stale.
    if (conflict) throw new ApiError(409, 'version_conflict')
    setP((old) => ({ ...old, ...patch }))
  }
  const parts: { arrangement: 'single'; sections: RecordSection[] } | { tabs: RecordTab[] } = single
    ? {
        arrangement: 'single',
        sections: [{ key: 'leaves', title: 'Nghỉ phép (2)', icon: IconBeach, to: '/', content: <Text size="sm">Hai đơn nghỉ gần nhất.</Text> }],
      }
    : { tabs: [{ value: 'leaves', label: 'Nghỉ phép', content: <Text size="sm">Danh sách đơn nghỉ.</Text> }] }
  return (
    <FieldEditProvider model={p} save={save} reload={async () => {}}>
      <DetailView
        title={p.name}
        breadcrumbs={[{ label: 'Nhân viên', to: '/' }]}
        status={<StatusBadge tone={p.active ? 'success' : 'neutral'}>{p.active ? 'Đang làm việc' : 'Đã nghỉ'}</StatusBadge>}
        subtitle={
          <Group gap="xs" render={<span />}>
            NV001 · Phòng Kế toán
            {p.email && <Anchor href={`mailto:${p.email}`}>{p.email}</Anchor>}
          </Group>
        }
        facts={[
          ['Quản lý trực tiếp', 'Trần Thị Bình'],
          ['Thâm niên', '4 năm 2 tháng'],
          ['Phép còn lại', '8,5 ngày'],
        ]}
        overview={<FieldGroups groups={groups(access)} />}
        related={
          <Panel plain title="Hợp đồng">
            <Text size="sm">HĐ-2024-015 · Không xác định thời hạn</Text>
          </Panel>
        }
        {...parts}
      />
    </FieldEditProvider>
  )
}

const meta = {
  title: 'App/Detail/DetailView',
  component: PersonPage,
  parameters: { layout: 'fullscreen' },
} satisfies Meta<typeof PersonPage>

export default meta
type Story = StoryObj<typeof meta>

// Each value has a pencil; it opens a popover under the value, and Lưu saves that value alone.
export const Editable: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Sửa Chức danh' }))
    const editor = await page.findByRole('dialog', { name: 'Sửa chức danh' })
    const input = within(editor).getByRole('textbox', { name: /^Chức danh/ })
    await userEvent.clear(input)
    await userEvent.type(input, 'Kế toán trưởng')
    await userEvent.click(within(editor).getByRole('button', { name: 'Lưu' }))
    await expect(await page.findByText('Đã lưu')).toBeVisible()
    await expect(page.getByText('Kế toán trưởng')).toBeVisible()
  },
}

// Someone may read the record but change none of it: plain values, no pencils.
export const ReadOnly: Story = { args: { access: 'readonly' } }

// The record changed since it was read: the popover keeps the draft and offers the new version.
export const Conflict: Story = {
  args: { conflict: true },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Sửa Điện thoại' }))
    const editor = await page.findByRole('dialog', { name: 'Sửa điện thoại' })
    const input = within(editor).getByRole('textbox', { name: /^Điện thoại/ })
    await userEvent.clear(input)
    await userEvent.type(input, '0987 654 321')
    await userEvent.click(within(editor).getByRole('button', { name: 'Lưu' }))
    await expect(await within(editor).findByText('Bản ghi vừa được người khác sửa. Thay đổi của bạn chưa được lưu.')).toBeVisible()
  },
}

// A record read at a glance: no tabs, its values stacked beside the side column, then each part as
// a card leading to its whole list.
export const OnePage: Story = {
  args: { single: true },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await expect(page.queryByRole('tablist')).toBeNull()
    const leaves = page.getByRole('region', { name: 'Nghỉ phép (2)' })
    await expect(within(leaves).getByRole('link', { name: 'Xem tất cả' })).toBeVisible()
    await expect(page.getByRole('region', { name: 'Thông tin cá nhân' })).toBeVisible()
  },
}
