import { Anchor, Panel, Stack } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconCalendarEvent } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { DataTable } from '@/shared/ui/DataTable'
import type { EntityRole, Identity, Place, StateData } from '@/shared/ui/value'
import { defineEntity, defineState, email, phone } from './index'

const places: { place: Place; header: string }[] = [
  { place: 'cell', header: 'Ô trong bảng' },
  { place: 'detail', header: 'Trang chi tiết' },
  { place: 'inline', header: 'Dòng phụ' },
]

type Row = { key: string; what: string; show: (place: Place) => ReactNode }

// Matrix sets values against the places they show in.
function Matrix({ title, hint, rows }: { title: string; hint: string; rows: Row[] }) {
  return (
    <Panel title={title} description={hint}>
      <DataTable
        label={title}
        rows={rows}
        rowKey={(r) => r.key}
        columns={[
          { key: 'what', header: 'Giá trị', role: 'title', render: (r) => r.what },
          ...places.map(({ place, header }) => ({ key: place, header, role: 'meta' as const, render: (r: Row) => r.show(place) })),
        ]}
      />
    </Panel>
  )
}

const link = ({ children }: { children: ReactNode }) => <Anchor render={<a href="#record" />}>{children}</Anchor>
const person = defineEntity({ identity: 'name-first', nature: 'person', link })
const roles: { role: EntityRole; what: string }[] = [
  { role: 'primary', what: 'Đối tượng chính' },
  { role: 'reference', what: 'Được nhắc tới' },
  { role: 'metadata', what: 'Thông tin phụ' },
]
const identities: { identity: Identity; what: string; name: string; code: string }[] = [
  { identity: 'name-first', what: 'Tên trước (khách hàng, kho)', name: 'Siêu thị Hòa Bình', code: 'KH0012' },
  { identity: 'code-first', what: 'Mã trước (mặt hàng, tài khoản)', name: 'Gạo ST25 túi 5kg', code: 'SP0107' },
  { identity: 'name-only', what: 'Chỉ tên (phòng ban)', name: 'Phòng Kinh doanh', code: '' },
  { identity: 'code-only', what: 'Chỉ mã (chứng từ)', name: '', code: 'DH-0146' },
]
const long = 'Công ty Trách nhiệm hữu hạn Một thành viên Thương mại và Dịch vụ Minh Phát'
const reference = (identity: Identity) => defineEntity({ identity, link }).as('reference')

const meta = {
  title: 'App/Values',
  parameters: {
    layout: 'padded',
    docs: {
      description: {
        component: [
          'How a value looks, by what it is and where it shows.',
          '**Use when** a table or a record names a person, a customer, a unit or a state: take its definition (`<area>/values.ts`, `shared/master`) through `valueColumn`.',
          "**Don't** pick an avatar, an icon, a colour or a badge in a page; change the definition.",
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta

export default meta
type Story = StoryObj<typeof meta>

export const Entities: Story = {
  name: 'Đối tượng: vai trò và định danh',
  render: () => (
    <Stack gap="lg">
      <Matrix title="Một nhân viên, ba vai trò" hint="Vai trò quyết định avatar, link và độ nổi." rows={roles.map(({ role, what }) => ({ key: role, what, show: (p) => person.as(role).render({ id: 1, name: 'Lê Thu Hà', code: 'NV0001' }, p) }))} />
      <Matrix title="Bốn kiểu định danh" hint="Khai báo theo loại đối tượng, không theo trang." rows={identities.map(({ identity, what, name, code }) => ({ key: identity, what, show: (p) => reference(identity).render({ id: 1, name, code }, p) }))} />
      <Matrix
        title="Dữ liệu khó"
        hint="Thiếu mã thì chỉ có tên. Tên dài nhường chỗ cho mã. Mã dài cắt ở giữa. Tên trùng có thêm đơn vị cha."
        rows={[
          { key: 'no-code', what: 'Thiếu mã', show: (p) => person.as('reference').render({ id: 1, name: 'Lê Thu Hà', code: null }, p) },
          { key: 'no-name', what: 'Thiếu tên', show: (p) => person.as('reference').render({ id: 1, name: null, code: 'NV0001' }, p) },
          { key: 'long-name', what: 'Tên dài', show: (p) => reference('name-first').render({ id: 1, name: long, code: 'KH0003' }, p) },
          { key: 'long-code', what: 'Mã dài', show: (p) => reference('code-only').render({ id: 1, code: 'HD-2026-DANANG-CHINHANH-000148' }, p) },
          { key: 'same-name', what: 'Phòng trùng tên', show: (p) => reference('name-only').render({ id: 1, name: 'Phòng Kinh doanh', qualifier: 'CN Đà Nẵng' }, p) },
          { key: 'absent', what: 'Chưa có', show: (p) => reference('name-only').render(null, p) },
          { key: 'na', what: 'Không áp dụng', show: (p) => reference('name-only').render({ missing: 'notApplicable' }, p) },
          { key: 'restricted', what: 'Không có quyền', show: (p) => reference('name-only').render({ missing: 'restricted' }, p) },
        ]}
      />
    </Stack>
  ),
}

type Doc = 'draft' | 'pending' | 'posted' | 'cancelled'
// The app's keys, so the stories read as it will.
const state = defineState<Doc>({
  draft: { label: 'shared.document.status.draft', tone: 'neutral' },
  pending: { label: 'shared.document.status.pending_approval', tone: 'warning', waits: true, mine: 'Chờ bạn duyệt' },
  posted: { label: 'shared.document.status.posted', tone: 'success' },
  cancelled: { label: 'shared.document.status.cancelled', tone: 'danger' },
})
const late = { severity: 'critical', text: 'Quá hạn 3 ngày' } as const
const soon = { severity: 'warning', text: 'Còn 5 ngày', icon: IconCalendarEvent } as const
const states: (StateData<Doc> & { what: string })[] = [
  { what: 'Nháp', state: 'draft' },
  { what: 'Đã ghi sổ', state: 'posted' },
  { what: 'Đã hủy: không ai phải làm gì', state: 'cancelled' },
  { what: 'Chờ người khác duyệt', state: 'pending', action: 'others' },
  { what: 'Chờ duyệt, chưa rõ ai', state: 'pending' },
  { what: 'Chờ tôi duyệt', state: 'pending', action: 'me' },
  { what: 'Chờ tôi duyệt và quá hạn', state: 'pending', action: 'me', notice: late },
  { what: 'Chờ tôi duyệt và sắp hết hạn', state: 'pending', action: 'me', notice: soon },
  { what: 'Đã ghi sổ và quá hạn', state: 'posted', notice: late },
]

export const States: Story = {
  name: 'Trạng thái: việc phải làm và cảnh báo',
  render: () => <Matrix title="Trạng thái" hint="Chấm khi không ai phải làm gì. Việc của tôi và cảnh báo nghiêm trọng cùng hiện, không cái nào che cái nào." rows={states.map(({ what, ...value }) => ({ key: what, what, show: (p) => state.render(value, p) }))} />,
}

export const Contacts: Story = {
  name: 'Liên hệ',
  render: () => (
    <Matrix
      title="Điện thoại và email"
      hint="Đọc và chép được; nút sao chép hiện khi rê chuột hoặc focus."
      rows={[
        { key: 'phone', what: 'Điện thoại', show: (p) => phone.render('0905 123 456', p) },
        { key: 'email', what: 'Email', show: (p) => email.render('ha.le@demo.vn', p) },
        { key: 'none', what: 'Chưa có', show: (p) => phone.render(null, p) },
      ]}
    />
  ),
  play: async ({ canvasElement }) => {
    const [copy] = within(canvasElement).getAllByRole('button', { name: 'Sao chép 0905 123 456' })
    copy!.focus()
    await expect(getComputedStyle(copy!.parentElement!).opacity).toBe('1')
    await userEvent.tab()
    await expect(copy).not.toHaveFocus()
  },
}
