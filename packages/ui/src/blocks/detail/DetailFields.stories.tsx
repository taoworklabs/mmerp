import type { Meta, StoryObj } from '@storybook/react-vite'
import { useRef, useState } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { Button } from '../../primitives/input/Button.tsx'
import { TextInput } from '../../primitives/input/TextInput.tsx'
import { Page } from '../page/Page.tsx'
import { PageHeader } from '../page/PageHeader.tsx'
import { Panel } from '../page/Panel.tsx'
import { CardColumns } from './CardColumns.tsx'
import { FieldGrid, type FieldSpan } from './FieldGrid.tsx'
import { FieldPopover } from './FieldPopover.tsx'
import { FieldValue } from './FieldValue.tsx'

const meta: Meta<typeof CardColumns> = {
  title: 'Blocks/DetailFields',
  component: CardColumns,
  decorators: [
    (Story) => (
      <Page variant="detail" header={<PageHeader title="Nguyễn Văn An" />}>
        <Story />
      </Page>
    ),
  ],
  parameters: { layout: 'fullscreen' },
}

export default meta

type Story = StoryObj<typeof CardColumns>

// One editable value with its editor, as the app's field provider wires them.
function Editable({ label, initial, span }: { label: string; initial: string; span?: FieldSpan }) {
  const [value, setValue] = useState(initial)
  const [draft, setDraft] = useState<string | null>(null)
  const [open, setOpen] = useState(false)
  const field = useRef<HTMLDivElement>(null)
  const pencil = useRef<HTMLButtonElement>(null)
  return (
    <>
      <FieldValue
        ref={field}
        label={label}
        span={span}
        empty={!value}
        active={open}
        editLabel={`Sửa ${label}`}
        editRef={pencil}
        onEdit={() => {
          setDraft((d) => d ?? value)
          setOpen(true)
        }}
      >
        {value || 'Chưa có'}
      </FieldValue>
      <FieldPopover
        open={open}
        anchor={field}
        finalFocus={pencil}
        title={`Sửa ${label.toLowerCase()}`}
        closeLabel="Đóng"
        onClose={(reason) => {
          setOpen(false)
          if (reason === 'escape') setDraft(null)
        }}
        onSubmit={() => {
          setValue(draft ?? '')
          setDraft(null)
          setOpen(false)
        }}
        actions={
          <>
            <Button
              variant="default"
              onClick={() => {
                setDraft(null)
                setOpen(false)
              }}
            >
              Huỷ
            </Button>
            <Button type="submit">Lưu</Button>
          </>
        }
      >
        <TextInput label={label} value={draft ?? ''} onChange={(e) => setDraft(e.currentTarget.value)} autoFocus />
      </FieldPopover>
    </>
  )
}

const main = (
  <Panel title="Thông tin chính">
    <FieldGrid>
      <Editable label="Họ tên" initial="Nguyễn Văn An" />
      <FieldValue label="Mã nhân viên">NV00012</FieldValue>
      <Editable label="Phòng ban" initial="Phòng Kinh doanh" />
      <Editable label="Quản lý" initial="" />
      <Editable label="Ngày vào làm" initial="05/01/2026" />
    </FieldGrid>
  </Panel>
)

const contact = (
  <Panel title="Liên hệ">
    <FieldGrid>
      <Editable label="Điện thoại" initial="0912 345 678" />
      <Editable label="Email" initial="an@example.com" />
      <Editable label="Địa chỉ" initial="12 Lý Thường Kiệt, Hoàn Kiếm, Hà Nội" span="full" />
    </FieldGrid>
  </Panel>
)

const attendance = (
  <Panel title="Chấm công">
    <FieldGrid>
      <Editable label="Ca làm việc" initial="Hành chính" />
      <Editable label="Mã chấm công" initial="77" />
    </FieldGrid>
  </Panel>
)

const sensitive = (
  <Panel title="Thông tin nhạy cảm">
    <FieldGrid>
      <FieldValue label="Số CCCD" extra={<Button variant="subtle" size="xs">Hiện</Button>}>
        ••••••••6789
      </FieldValue>
      <FieldValue label="Mã số thuế" empty>
        Chưa có
      </FieldValue>
    </FieldGrid>
  </Panel>
)

export const Overview: Story = {
  args: {
    cards: [
      { key: 'main', column: 'start', content: main },
      { key: 'contact', column: 'end', content: contact },
      { key: 'attendance', column: 'start', content: attendance },
      { key: 'sensitive', column: 'end', content: sensitive },
    ],
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const field = canvas.getByText('0912 345 678').getBoundingClientRect()
    await userEvent.click(canvas.getByRole('button', { name: 'Sửa Điện thoại' }))
    // The field stays where it was while its editor is open.
    expect(canvas.getByText('0912 345 678').getBoundingClientRect().top).toBe(field.top)
    await userEvent.keyboard('{Escape}')
  },
}

export const OnAPhone: Story = {
  ...Overview,
  globals: { viewport: { value: 'mobile' } },
  play: undefined,
}

// The same section at the widths it meets: one column below 520px, two to 900px, three beyond; a
// span takes two columns, or the row.
export const Breakpoints: Story = {
  render: () => (
    <div style={{ display: 'grid', gap: 32 }}>
      {[480, 700, 1000].map((width) => (
        <div key={width} style={{ width }}>
          <Panel plain title={`${width}px`}>
            <FieldGrid>
              <FieldValue label="Họ tên">Nguyễn Văn An</FieldValue>
              <FieldValue label="Mã nhân viên">NV0001</FieldValue>
              <FieldValue label="Ngày vào làm">01/10/2022</FieldValue>
              <FieldValue label="Đơn vị" span={2}>
                Phòng Kế toán · Chi nhánh Hồ Chí Minh
              </FieldValue>
              <FieldValue label="Địa chỉ" span="full">
                12 Lê Lợi, P. Bến Nghé, Q.1, TP.HCM
              </FieldValue>
            </FieldGrid>
          </Panel>
        </div>
      ))}
    </div>
  ),
}
