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

type Person = { name: string; code: string | null; level: string | null; phone: string | null; email: string | null; note: string | null; id_number?: string }

const f = defineFields<Person>()

const blank: Person = { name: '', code: null, level: null, phone: null, email: null, note: null }

// The groups a record page would show: the code asked only now, a value worked out later left out,
// and a group usually filled later behind its button.
const groups: FieldGroup<Person>[] = [
  {
    key: 'person',
    title: 'Thông tin chính',
    icon: IconUser,
    column: 'start',
    fields: [
      f.field('name', kinds.text({ maxLength: 200 }), { label: 'Họ tên', access: 'editable', required: true }),
      f.field('code', kinds.text({ maxLength: 50 }), { label: 'Mã', access: 'editable', hint: 'Để trống để hệ thống tự cấp mã.' }),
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
    column: 'end',
    fields: [
      f.field('phone', kinds.phone(), { label: 'Điện thoại', access: 'editable' }),
      f.field('email', kinds.email(), { label: 'Email', access: 'editable' }),
      f.field('note', kinds.textarea({ maxLength: 1000 }), { label: 'Ghi chú', access: 'editable', wide: true }),
    ],
  },
  {
    key: 'papers',
    title: 'Giấy tờ',
    icon: IconLock,
    column: 'end',
    later: 'Thêm giấy tờ',
    fields: [f.field('id_number', kinds.text({ maxLength: 20 }), { label: 'Số CCCD', access: 'editable' })],
  },
]

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms))

// NewPerson is a new record's page as NewRecordView draws it, with a create that answers like the
// server: a taken code comes back as an error at that field.
function NewPerson() {
  const [created, setCreated] = useState<Partial<Person> | null>(null)
  async function create(v: Partial<Person>) {
    await wait(300)
    if (v.code === 'NV001') throw new ApiError(409, 'code_taken')
    setCreated(v)
    return 7
  }
  return (
    <Page title="Tạo nhân viên" breadcrumbs={[{ label: 'Nhân viên', to: '/' }]} withBack centered="detail">
      {created && <Notice tone="success">{`Đã tạo: ${JSON.stringify(created)}`}</Notice>}
      <FieldForm groups={groups} initial={blank} create={create} onCreated={() => {}} errorFields={{ code_taken: 'code' }} submitLabel="Tạo nhân viên" cancelTo="/" />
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

// Saving with required fields empty marks them and counts them in the footer.
export const Invalid: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await userEvent.click(page.getByRole('button', { name: 'Tạo nhân viên' }))
    await expect(await page.findByText(/Còn 2 trường cần sửa/)).toBeVisible()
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
    await expect(page.getByRole('textbox', { name: /^Số CCCD/ })).toHaveFocus()
    await userEvent.click(page.getByRole('button', { name: 'Tạo nhân viên' }))
    await waitFor(() => expect(page.getByRole('textbox', { name: /^Mã/ })).toHaveAttribute('aria-invalid', 'true'))
    await expect(page.getByRole('textbox', { name: /^Họ tên/ })).toHaveValue('Nguyễn Văn An')
  },
}
