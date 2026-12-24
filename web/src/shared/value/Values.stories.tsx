import { Anchor, FieldList, Group, Panel, Stack, Text, Title } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconBan, IconCalendarEvent } from '@tabler/icons-react'
import { Fragment, type ReactNode } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { DataTable, type Column } from '@/shared/ui/DataTable'
import type { EntityData, Maybe, MoneyData, QuantityData, Stage, StateData } from '@/shared/ui/value'
import { code, defineEntity, defineMoney, defineProgress, defineQuantity, defineState, email, phone, valueColumn } from './index'

const meta = {
  title: 'App/Values',
  parameters: {
    layout: 'padded',
    docs: {
      description: {
        component: [
          'How each kind of value looks where it is met: a few rows of a list, a few fields of a record, the line under a title. Whole screens are under App/Pages.',
          '**Use when** a table or a record names a person, a customer, a state, an amount: take its definition (`<area>/values.ts`, `shared/master`) through `valueColumn`.',
          "**Don't** pick an avatar, an icon, a colour or a lozenge in a page; change the definition.",
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta

export default meta
type Story = StoryObj<typeof meta>

// The three places a value is met in, each a piece of a page.
function InList<T extends { id: number }>({ title = 'Trong danh sách', hint, rows, columns }: { title?: string; hint?: string; rows: T[]; columns: Column<T>[] }) {
  return (
    <Panel title={title} description={hint}>
      <DataTable label={title} rows={rows} rowKey={(r) => r.id} columns={columns} />
    </Panel>
  )
}

const OnRecord = ({ hint, rows }: { hint?: string; rows: [string, ReactNode][] }) => (
  <Panel title="Trên trang chi tiết" description={hint}>
    <FieldList rows={rows} />
  </Panel>
)

const UnderTitle = ({ title, hint, parts }: { title: string; hint?: string; parts: ReactNode[] }) => (
  <Panel title="Dòng dưới tiêu đề" description={hint}>
    <Stack gap="xxs">
      <Title order={3}>{title}</Title>
      <Text tone="dimmed" render={<div />}>
        <Group gap="xs">
          {parts.map((part, i) => (
            <Fragment key={i}>
              {i > 0 && <span aria-hidden>·</span>}
              {part}
            </Fragment>
          ))}
        </Group>
      </Text>
    </Stack>
  </Panel>
)

const link = ({ children }: { children: ReactNode }) => <Anchor render={<a href="#record" />}>{children}</Anchor>
const person = defineEntity({ identity: 'name-first', nature: 'person', link })
const customer = defineEntity({ identity: 'name-first', link })
const item = defineEntity({ identity: 'code-first', link })
const unit = defineEntity({ identity: 'name-only' })
const doc = defineEntity({ identity: 'code-only', link })

type Contract = { id: number; number: string; who: EntityData; unit: Maybe<EntityData>; by: EntityData }
const contracts: Contract[] = [
  { id: 1, number: 'HD-0148', who: { id: 1, name: 'Lê Thu Hà', code: 'NV0001' }, unit: { name: 'Phòng Kinh doanh', qualifier: 'CN Hà Nội' }, by: { id: 9, name: 'Trần Thị Mỹ Duyên', code: 'NV0010' } },
  { id: 2, number: 'HD-0147', who: { id: 2, name: 'Nguyễn Minh Anh', code: 'NV0019' }, unit: { name: 'Phòng Kinh doanh', qualifier: 'CN Đà Nẵng' }, by: { id: 9, name: 'Trần Thị Mỹ Duyên', code: 'NV0010' } },
  { id: 3, number: 'HD-0146', who: { id: 3, name: 'Võ Nam', code: null }, unit: { name: 'Phòng Kế toán' }, by: { id: 8, name: 'Lý Hải Yến', code: 'NV0037' } },
  { id: 4, number: 'HD-2026-DANANG-CHINHANH-000145', who: { id: 4, name: 'Công Tằng Tôn Nữ Hoàng Thị Phương Thảo Nguyên Khánh', code: 'NV0040' }, unit: null, by: { id: 8, name: 'Lý Hải Yến', code: 'NV0037' } },
]

export const People: Story = {
  name: 'Người và đơn vị',
  render: () => (
    <Stack gap="lg">
      <InList
        hint="Người có avatar và mã. Phòng ban chỉ có tên, trùng tên thì thêm đơn vị cha. Người tạo là thông tin phụ nên chỉ là chữ xám."
        rows={contracts}
        columns={[
          valueColumn(doc.as('primary'), { key: 'number', header: 'Số hợp đồng', role: 'title', value: (c: Contract) => ({ id: c.id, code: c.number }) }),
          valueColumn(person.as('reference'), { key: 'who', header: 'Nhân viên', role: 'meta', value: (c: Contract) => c.who }),
          valueColumn(unit.as('reference'), { key: 'unit', header: 'Phòng ban', role: 'meta', value: (c: Contract) => c.unit }),
          valueColumn(person.as('metadata'), { key: 'by', header: 'Người tạo', role: 'meta', value: (c: Contract) => c.by }),
        ]}
      />
      <OnRecord
        hint="Tên bấm được để mở hồ sơ, không bao giờ bị cắt."
        rows={[
          ['Nhân viên', person.as('reference').render(contracts[3]!.who, 'detail')],
          ['Phòng ban', unit.as('reference').render(contracts[0]!.unit, 'detail')],
          ['Người tạo', person.as('metadata').render(contracts[0]!.by, 'detail')],
        ]}
      />
      <UnderTitle title="HD-0148" hint="Chỉ có tên, không avatar, không mã." parts={[person.as('reference').render(contracts[0]!.who, 'inline'), unit.as('reference').render(contracts[0]!.unit, 'inline')]} />
    </Stack>
  ),
}

type Move = { id: number; item: EntityData; customer: EntityData; doc: string }
const moves: Move[] = [
  { id: 1, item: { id: 1, code: 'SP0107', name: 'Gạo ST25 túi 5kg' }, customer: { id: 12, code: 'KH0012', name: 'Siêu thị Hòa Bình' }, doc: 'GH-0061' },
  { id: 2, item: { id: 2, code: 'SP0231', name: 'Hạt điều rang muối' }, customer: { id: 3, code: 'KH0003', name: 'Công ty TNHH MTV Thương mại và Dịch vụ Minh Phát' }, doc: 'GH-0060' },
]

export const Records: Story = {
  name: 'Mặt hàng, khách hàng, chứng từ',
  render: () => (
    <Stack gap="lg">
      <InList
        hint="Mặt hàng nhận ra bằng mã nên mã đứng trước. Khách hàng nhận ra bằng tên nên tên đứng trước. Chứng từ chỉ có số."
        rows={moves}
        columns={[
          valueColumn(item.as('primary'), { key: 'item', header: 'Mặt hàng', role: 'title', value: (m: Move) => m.item }),
          valueColumn(customer.as('reference'), { key: 'customer', header: 'Khách hàng', role: 'meta', value: (m: Move) => m.customer }),
          valueColumn(doc.as('reference'), { key: 'doc', header: 'Phiếu giao', role: 'meta', value: (m: Move) => ({ id: m.id, code: m.doc }) }),
        ]}
      />
      <OnRecord
        rows={[
          ['Mặt hàng', item.as('reference').render(moves[0]!.item, 'detail')],
          ['Khách hàng', customer.as('reference').render(moves[1]!.customer, 'detail')],
          ['Phiếu giao', doc.as('reference').render({ id: 1, code: 'GH-0061' }, 'detail')],
        ]}
      />
      <UnderTitle title="DH-0146" parts={[customer.as('reference').render(moves[0]!.customer, 'inline'), doc.as('reference').render({ id: 1, code: 'GH-0061' }, 'inline')]} />
    </Stack>
  ),
}

type Status = 'draft' | 'pending' | 'posted' | 'cancelled'
// The app's keys, so the stories read as it will.
const state = defineState<Status>({
  draft: { label: 'shared.document.status.draft', tone: 'neutral' },
  pending: { label: 'shared.document.status.pending_approval', tone: 'warning', mine: 'shared.document.status.awaiting_me' },
  posted: { label: 'shared.document.status.posted', tone: 'success' },
  cancelled: { label: 'shared.document.status.cancelled', tone: 'neutral', icon: IconBan },
})
const late = { severity: 'critical', text: 'Quá hạn 3 ngày' } as const
const soon = { severity: 'warning', text: 'Còn 5 ngày', icon: IconCalendarEvent } as const
type Order = { id: number; number: string; why: string; state: StateData<Status> }
const asOrders = (rows: [string, StateData<Status>][]): Order[] => rows.map(([why, s], i) => ({ id: i + 1, number: `DH-${String(146 - i).padStart(4, '0')}`, why, state: s }))
const stateColumns: Column<Order>[] = [
  { key: 'number', header: 'Số chứng từ', role: 'title', kind: 'code', render: (o) => o.number },
  { key: 'why', header: 'Tình huống', role: 'meta', render: (o) => o.why },
  valueColumn(state, { key: 'state', header: 'Trạng thái', role: 'status', value: (o) => o.state }),
]

export const States: Story = {
  name: 'Trạng thái',
  render: () => (
    <Stack gap="lg">
      <InList
        title="Trong danh sách"
        hint="Lozenge nền màu nhạt, viền cùng tông, giống hệt ở trang chi tiết."
        rows={asOrders([
          ['Đang soạn', { state: 'draft' }],
          ['Đã xong', { state: 'posted' }],
          ['Đã hủy', { state: 'cancelled' }],
          ['Chờ người khác duyệt', { state: 'pending', action: 'others' }],
        ])}
        columns={stateColumns}
      />
      <InList
        title="Trong danh sách: cần chú ý"
        hint="Chờ bạn thì đổi chữ. Cảnh báo có thêm icon."
        rows={asOrders([
          ['Chờ tôi duyệt', { state: 'pending', action: 'me' }],
          ['Chờ duyệt, chưa rõ ai', { state: 'pending' }],
          ['Sắp đến hạn', { state: 'posted', notice: soon }],
          ['Quá hạn', { state: 'posted', notice: late }],
          ['Chờ tôi duyệt và quá hạn', { state: 'pending', action: 'me', notice: late }],
        ])}
        columns={stateColumns}
      />
      <Panel title="Cạnh tiêu đề trang chi tiết" description="Cùng một lozenge; cảnh báo đứng cạnh chứ không thay cho trạng thái.">
        <Stack gap="md">
          <Group gap="xs">
            <Title order={3}>DH-0145</Title>
            {state.render({ state: 'posted' }, 'detail')}
          </Group>
          <Group gap="xs">
            <Title order={3}>DH-0144</Title>
            {state.render({ state: 'pending', action: 'me', notice: late }, 'detail')}
          </Group>
        </Stack>
      </Panel>
    </Stack>
  ),
}

const delivery = defineProgress({ what: 'sales.order.delivery_state.title', notApplicable: 'sales.order.delivery_state.not_needed' })
const payment = defineProgress({ what: 'sales.payment_state.title' })
type Sale = { id: number; number: string; delivery: Maybe<Stage>; payment: Maybe<Stage> }
const sold: Sale[] = [
  { id: 1, number: 'DH-0146', delivery: 'none', payment: 'none' },
  { id: 2, number: 'DH-0145', delivery: 'partial', payment: 'none' },
  { id: 3, number: 'DH-0144', delivery: 'full', payment: 'partial' },
  { id: 4, number: 'DH-0143 (chỉ có dịch vụ)', delivery: { missing: 'notApplicable' }, payment: 'full' },
  { id: 5, number: 'DH-0142 (đơn nháp)', delivery: null, payment: null },
]

export const Progress: Story = {
  name: 'Tiến độ',
  render: () => (
    <Stack gap="lg">
      <InList
        hint="Tiêu đề cột đã nói là tiến độ của việc gì, nên ô chỉ có vòng và một từ."
        rows={sold}
        columns={[
          { key: 'number', header: 'Số chứng từ', role: 'title', kind: 'code', render: (s) => s.number },
          valueColumn(delivery, { key: 'delivery', header: 'Giao hàng', role: 'meta', value: (s: Sale) => s.delivery }),
          valueColumn(payment, { key: 'payment', header: 'Thanh toán', role: 'meta', value: (s: Sale) => s.payment }),
        ]}
      />
      <OnRecord rows={[['Giao hàng', delivery.render('partial', 'detail')], ['Thanh toán', payment.render('full', 'detail')]]} />
      <UnderTitle title="DH-0145" hint="Không có tiêu đề cột nên tên của tiến độ đứng trước." parts={[delivery.render('partial', 'inline'), payment.render('none', 'inline')]} />
    </Stack>
  ),
}

const vnd = defineMoney({ unit: 'column' })
const mixed = defineMoney({ unit: 'row' })
const dong = (minor: number): MoneyData => ({ minor, currency: 'VND' })
type Bill = { id: number; number: string; total: MoneyData; foreign: MoneyData }
const bills: Bill[] = [
  { id: 1, number: 'HB-0061', total: dong(1_284_600_000), foreign: dong(48_600_000) },
  { id: 2, number: 'HB-0060', total: dong(48_600_000), foreign: { minor: 125_050, currency: 'USD' } },
  { id: 3, number: 'HB-0059 (hàng tặng)', total: dong(0), foreign: dong(0) },
  { id: 4, number: 'HB-0058 (trả lại)', total: dong(-1_500_000), foreign: { minor: -9_900, currency: 'USD' } },
]

export const Money: Story = {
  name: 'Số tiền',
  render: () => (
    <Stack gap="lg">
      <InList
        hint="Cả cột một loại tiền thì đơn vị nằm ở tiêu đề. Mỗi dòng một loại tiền thì đơn vị đi theo số. Số 0 là giá trị thật nên không thành gạch."
        rows={bills}
        columns={[
          { key: 'number', header: 'Số hóa đơn', role: 'title', kind: 'code', render: (b) => b.number },
          valueColumn(vnd, { key: 'total', header: 'Tổng (đ)', role: 'meta', value: (b: Bill) => b.total }),
          valueColumn(mixed, { key: 'foreign', header: 'Theo loại tiền', role: 'meta', value: (b: Bill) => b.foreign }),
        ]}
      />
      <OnRecord rows={[['Đã thu', vnd.render(dong(513_840_000), 'detail')], ['Còn phải thu', vnd.render(dong(0), 'detail')]]} />
    </Stack>
  ),
}

const stock = defineQuantity({ unit: 'row' })
const hours = defineQuantity({ unit: 'column', digits: 2 })
const percent = defineQuantity({ unit: 'row', digits: 2 })
type Stocked = { id: number; item: EntityData; left: QuantityData }
const stocked: Stocked[] = [
  { id: 1, item: { code: 'SP0107', name: 'Gạo ST25 túi 5kg' }, left: { value: '1200', unit: 'túi' } },
  { id: 2, item: { code: 'SP0231', name: 'Hạt điều rang muối' }, left: { value: '2.5', unit: 'tạ' } },
  { id: 3, item: { code: 'SP0310', name: 'Tiêu đen xay' }, left: { value: '0.125', unit: 'kg' } },
  { id: 4, item: { code: 'SP0402', name: 'Nước mắm Phú Quốc' }, left: { value: '0', unit: 'chai' } },
  { id: 5, item: { code: 'SP0405', name: 'Thùng giao hàng (xuất âm)' }, left: { value: '-15', unit: 'thùng' } },
]
type Worked = { id: number; name: string; hours: QuantityData; rate: QuantityData }
const worked: Worked[] = [
  { id: 1, name: 'Lê Thu Hà', hours: { value: '12.5', unit: 'giờ' }, rate: { value: '10', unit: '%' } },
  { id: 2, name: 'Võ Nam', hours: { value: '8', unit: 'giờ' }, rate: { value: '7.25', unit: '%' } },
]

export const Quantity: Story = {
  name: 'Số lượng',
  render: () => (
    <Stack gap="lg">
      <InList
        title="Trong danh sách: mỗi dòng một đơn vị"
        hint="Đơn vị đứng sau số, chữ xám, nên các chữ số vẫn thẳng hàng. Không làm tròn mất số lẻ."
        rows={stocked}
        columns={[
          valueColumn(item.as('primary'), { key: 'item', header: 'Mặt hàng', role: 'title', value: (s: Stocked) => s.item }),
          valueColumn(stock, { key: 'left', header: 'Tồn kho', role: 'meta', value: (s: Stocked) => s.left }),
        ]}
      />
      <InList
        title="Trong danh sách: cả cột một đơn vị"
        hint="Đơn vị nằm ở tiêu đề cột. Phần trăm luôn đi liền số."
        rows={worked}
        columns={[
          { key: 'name', header: 'Nhân viên', role: 'title', render: (w: Worked) => w.name },
          valueColumn(hours, { key: 'hours', header: 'Làm thêm (giờ)', role: 'meta', value: (w: Worked) => w.hours }),
          valueColumn(percent, { key: 'rate', header: 'Hoa hồng', role: 'meta', value: (w: Worked) => w.rate }),
        ]}
      />
      <OnRecord rows={[['Tồn kho', stock.render({ value: '1200', unit: 'túi' }, 'detail')], ['Làm thêm', hours.render({ value: '12.5', unit: 'giờ' }, 'detail')], ['Hoa hồng', percent.render({ value: '10', unit: '%' }, 'detail')]]} />
      <UnderTitle title="SP0107" parts={['Gạo ST25 túi 5kg', stock.render({ value: '1200', unit: 'túi' }, 'inline')]} />
    </Stack>
  ),
}

type Contact = { id: number; name: string; phone: string | null; email: string | null }
const contacts: Contact[] = [
  { id: 1, name: 'Lê Thu Hà', phone: '0905 123 456', email: 'ha.le@demo.vn' },
  { id: 2, name: 'Võ Nam', phone: '0912 345 678', email: null },
]

export const Contacts: Story = {
  name: 'Điện thoại và email',
  render: () => (
    <Stack gap="lg">
      <InList
        hint="Đọc và bôi đen được. Nút sao chép hiện khi rê chuột hoặc focus."
        rows={contacts}
        columns={[
          valueColumn(person.as('primary'), { key: 'name', header: 'Nhân viên', role: 'title', value: (c: Contact) => ({ id: c.id, name: c.name }) }),
          valueColumn(phone, { key: 'phone', header: 'Điện thoại', role: 'meta', value: (c: Contact) => c.phone }),
          valueColumn(email, { key: 'email', header: 'Email', role: 'meta', value: (c: Contact) => c.email }),
        ]}
      />
      <OnRecord hint="Bấm vào để gọi hoặc gửi thư." rows={[['Điện thoại', phone.render('0905 123 456', 'detail')], ['Email', email.render('ha.le@demo.vn', 'detail')]]} />
    </Stack>
  ),
  play: async ({ canvasElement }) => {
    const [copy] = within(canvasElement).getAllByRole('button', { name: 'Sao chép 0905 123 456' })
    copy!.focus()
    await expect(getComputedStyle(copy!.parentElement!).opacity).toBe('1')
    await userEvent.tab()
    await expect(copy).not.toHaveFocus()
    ;(document.activeElement as HTMLElement | null)?.blur()
  },
}

type Staff = { id: number; name: string; manager: Maybe<EntityData> }
const staff: Staff[] = [
  { id: 1, name: 'Lê Thu Hà', manager: { id: 2, name: 'Nguyễn Hoàng Long', code: 'NV0007' } },
  { id: 2, name: 'Võ Nam (chưa nhập)', manager: null },
  { id: 3, name: 'Đặng Quang Huy (đứng đầu công ty)', manager: { missing: 'notApplicable' } },
  { id: 4, name: 'Phan Ngọc Lan (người xem không có quyền)', manager: { missing: 'restricted' } },
]

export const Missing: Story = {
  name: 'Khi không có giá trị',
  render: () => (
    <Stack gap="lg">
      <InList
        hint="Chưa ai nhập là gạch. Không áp dụng và không có quyền thì nói rõ bằng chữ."
        rows={staff}
        columns={[
          { key: 'name', header: 'Nhân viên', role: 'title', render: (r) => r.name },
          valueColumn(person.as('reference'), { key: 'manager', header: 'Quản lý trực tiếp', role: 'meta', value: (r: Staff) => r.manager }),
        ]}
      />
      <OnRecord rows={[['Chưa nhập', phone.render(null, 'detail')], ['Không áp dụng', phone.render({ missing: 'notApplicable' }, 'detail')], ['Không có quyền', phone.render({ missing: 'restricted' }, 'detail')]]} />
    </Stack>
  ),
}

type Lot = { id: number; item: string; lot: string | null }
const lots: Lot[] = [
  { id: 1, item: 'SP0107', lot: 'LO-2612' },
  { id: 2, item: 'SP0231', lot: null },
]

// A phone's card has no headings, so a code that is not there takes no line.
export const NoCodeOnCard: Story = {
  tags: ['!dev', '!autodocs'],
  render: () => (
    <DataTable
      cards
      label="Tồn kho"
      rows={lots}
      rowKey={(l) => l.id}
      columns={[
        { key: 'item', header: 'Mặt hàng', role: 'title', render: (l) => l.item },
        valueColumn(code, { key: 'lot', header: 'Lô', role: 'meta', value: (l: Lot) => l.lot }),
      ]}
    />
  ),
  play: async ({ canvasElement }) => {
    await expect(within(canvasElement).getByText('LO-2612')).toBeVisible()
    await expect(within(canvasElement).getByText('–')).not.toBeVisible()
  },
}

type Named = { id: number; name: string; code: string }
const alike = ['Công ty TNHH MTV Thương mại và Dịch vụ Minh Phát', 'Công ty TNHH MTV Thương mại và Dịch vụ Minh Phú']

// Names that differ only at their end are whole in their own list.
export const LongNames: Story = {
  tags: ['!dev', '!autodocs'],
  render: () => (
    <DataTable
      label="Khách hàng"
      rows={alike.map((name, i) => ({ id: i + 1, name, code: `KH000${i + 1}` }))}
      rowKey={(c) => c.id}
      columns={[
        valueColumn(customer.as('primary'), { key: 'name', header: 'Tên khách hàng', role: 'title', value: (c: Named) => ({ id: c.id, name: c.name }) }),
        valueColumn(code, { key: 'code', header: 'Mã', role: 'meta', value: (c: Named) => c.code }),
      ]}
    />
  ),
  play: async ({ canvasElement }) => {
    for (const name of alike) {
      const shown = within(canvasElement).getByText(name)
      await expect(shown.scrollWidth).toBeLessThanOrEqual(shown.clientWidth)
    }
  },
}
