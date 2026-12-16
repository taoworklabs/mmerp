import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconAddressBook, IconLock, IconUser } from '@tabler/icons-react'
import { useState } from 'react'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { ApiError } from '@/shared/api/error'
import { Notice } from '@/shared/ui/Notice'
import { Page } from '@/shared/ui/page'
import { FieldForm } from './FieldForm'
import { defineFields, type FieldGroup } from './fields'
import { kinds } from './kinds'

type Person = { name: string; code: string | null; team: string; level: string | null; phone: string | null; email: string | null; note: string | null; id_number?: string }

const f = defineFields<Person>()

const blank: Person = { name: '', code: null, team: 'Phòng Kế toán', level: null, phone: null, email: null, note: null }

// The groups a record page would show: the code asked only now, a value worked out later left out,
// and a group usually filled later behind its button.
const groups: FieldGroup<Person>[] = [
  {
    key: 'person',
    title: 'Thông tin chính',
    icon: IconUser,
    fields: [
      f.field('name', kinds.text({ maxLength: 200 }), { label: 'Họ tên', access: 'editable', required: true }),
      f.field('code', kinds.text({ maxLength: 50 }), { label: 'Mã', access: 'editable', hint: 'Để trống để hệ thống tự cấp mã.' }),
      // Set by where the record is made from: shown, not asked.
      f.field('team', kinds.text({ maxLength: 200 }), { label: 'Phòng ban', access: 'readonly', required: true }),
      f.field(
        'level',
        kinds.select([
          { value: 'junior', label: 'Nhân viên' },
          { value: 'senior', label: 'Chuyên viên' },
        ]),
        { label: 'Cấp bậc', access: 'editable', required: true },
      ),
      f.derived('tenure', { label: 'Thâm niên', value: '4 năm' }),
    ],
  },
  {
    key: 'contact',
    title: 'Liên hệ',
    icon: IconAddressBook,
    fields: [
      f.field('phone', kinds.phone(), { label: 'Điện thoại', access: 'editable' }),
      f.field('email', kinds.email(), { label: 'Email', access: 'editable' }),
      f.field('note', kinds.textarea({ maxLength: 1000 }), { label: 'Ghi chú', access: 'editable' }),
    ],
  },
  {
    key: 'papers',
    title: 'Giấy tờ',
    icon: IconLock,
    later: 'Thêm giấy tờ',
    fields: [f.field('id_number', kinds.text({ maxLength: 20 }), { label: 'Số CCCD', access: 'editable' })],
  },
]

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms))

// NewPerson is a new record's page as NewRecordView draws it, with a create that answers like the
// server: a taken code comes back as an error at that field; with refuseId, the ID number does.
function NewPerson({ refuseId = false, notice }: { refuseId?: boolean; notice?: string }) {
  const [created, setCreated] = useState<Partial<Person> | null>(null)
  async function create(v: Person) {
    await wait(300)
    if (v.code === 'NV001') throw new ApiError(409, 'code_taken')
    if (refuseId) throw new ApiError(422, 'id_required')
    setCreated(v)
    return 7
  }
  return (
    <Page title="Tạo nhân viên" breadcrumbs={[{ label: 'Nhân viên', to: '/' }]} withBack centered="detail">
      {created && <Notice tone="success">{`Đã tạo: ${JSON.stringify(created)}`}</Notice>}
      <FieldForm groups={groups} initial={blank} create={create} onCreated={() => {}} errorFields={{ code_taken: 'code', id_required: 'id_number' }} submitLabel="Tạo nhân viên" cancelTo="/">
        {notice && <Notice tone="warning">{notice}</Notice>}
      </FieldForm>
    </Page>
  )
}

const meta = {
  title: 'App/Detail/FieldForm',
  component: NewPerson,
  parameters: { layout: 'fullscreen' },
} satisfies Meta<typeof NewPerson>

export default meta
type Story = StoryObj<typeof meta>

// The record's cards with their fields as inputs; nothing worked out is asked.
export const Empty: Story = {}

// Saving with required fields empty marks them and counts them in the footer and on their card; a
// value shown but not asked (the team) is not checked.
export const Invalid: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await expect(page.getByRole('textbox', { name: /^Phòng ban/ })).toHaveAttribute('readonly')
    await userEvent.click(page.getByRole('button', { name: 'Tạo nhân viên' }))
    await expect(await page.findByText(/Còn 2 trường cần sửa/)).toBeVisible()
    await expect(within(page.getByRole('region', { name: 'Thông tin chính' })).getByLabelText('2 trường cần sửa')).toBeVisible()
  },
}

// A field is checked when it is left, before any save.
export const CheckedOnLeaving: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await userEvent.type(page.getByRole('textbox', { name: /^Email/ }), 'an@')
    await userEvent.tab()
    await expect(await page.findByText('Email không hợp lệ.')).toBeVisible()
  },
}

// The server refuses a value behind "Thêm giấy tờ": the group opens and the field takes the focus.
export const ErrorBehindLater: Story = {
  args: { refuseId: true },
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await userEvent.type(page.getByRole('textbox', { name: /^Họ tên/ }), 'Nguyễn Văn An')
    await userEvent.click(page.getByRole('combobox', { name: /^Cấp bậc/ }))
    await userEvent.click(await within(canvasElement.ownerDocument.body).findByRole('option', { name: 'Chuyên viên' }))
    await userEvent.click(page.getByRole('button', { name: 'Tạo nhân viên' }))
    const id = await page.findByRole('textbox', { name: /^Số CCCD/ })
    await waitFor(() => expect(id).toHaveFocus())
    await expect(id).toHaveAttribute('aria-invalid', 'true')
  },
}

// What the page has to say about the record being made shows above its cards.
export const WithNotice: Story = {
  args: { notice: 'Công ty đã có trong danh sách đối tác.' },
  play: async ({ canvasElement }) => {
    await expect(within(canvasElement).getByText('Công ty đã có trong danh sách đối tác.')).toBeVisible()
  },
}

// An error the API ties to a field shows at that field; the values typed stay.
export const CodeTaken: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await userEvent.type(page.getByRole('textbox', { name: /^Họ tên/ }), 'Nguyễn Văn An')
    await userEvent.type(page.getByRole('textbox', { name: /^Mã/ }), 'NV001')
    await userEvent.click(page.getByRole('combobox', { name: /^Cấp bậc/ }))
    await userEvent.click(await within(canvasElement.ownerDocument.body).findByRole('option', { name: 'Chuyên viên' }))
    await userEvent.click(page.getByRole('button', { name: 'Thêm giấy tờ' }))
    // The group focuses its first field on the next frame.
    await waitFor(() => expect(page.getByRole('textbox', { name: /^Số CCCD/ })).toHaveFocus())
    await userEvent.click(page.getByRole('button', { name: 'Tạo nhân viên' }))
    await waitFor(() => expect(page.getByRole('textbox', { name: /^Mã/ })).toHaveAttribute('aria-invalid', 'true'))
    await expect(page.getByRole('textbox', { name: /^Họ tên/ })).toHaveValue('Nguyễn Văn An')
  },
}
