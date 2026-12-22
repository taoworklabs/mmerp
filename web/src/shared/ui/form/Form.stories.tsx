import { Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { useForm } from 'react-hook-form'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { CheckboxField, CodeField, DateField, DecimalField, FileField, MoneyField, MonthField, MultiSelectField, PasswordField, SelectField, TextField } from './fields'
import { Form, FormActions, FormRow, FormSection, InputRow } from './Form'
import { LegalEntityField } from './LegalEntity'
import { OrgUnitField } from './OrgUnitField'
import { RemoteSelectField } from './RemoteSelectField'
import { SensitiveField } from './SensitiveField'

const meta: Meta<typeof Form> = {
  title: 'App/Form/Form',
  component: Form,
  subcomponents: { FormSection, FormActions, TextField },
  parameters: {
    docs: {
      description: {
        component: [
          'Form and its fields bound to React Hook Form: labels, required marks, server errors beside the field.',
          '**Use when** entering or editing data.',
          '**Avoid** filtering a list: use Filters; one value of a record: use FieldGroups.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof Form>

function CardFields() {
  const form = useForm({ defaultValues: { name: 'Nguyễn Văn An', code: 'NV001', date: null, salary: undefined } })
  return (
    <Form form={form} onSubmit={async () => {}}>
      <FormSection title="Thông tin chung">
        <TextField name="name" label="Tên" required />
        <TextField name="code" label="Mã" />
        <DateField name="date" label="Ngày" />
        <MoneyField name="salary" label="Số tiền" />
      </FormSection>
    </Form>
  )
}

// Fields two to a row in a section. Ctrl+S saves from any field; a required field left empty says so.
export const Fields: Story = {
  render: () => <CardFields />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const name = canvas.getByRole('textbox', { name: /^Tên/ })
    await userEvent.clear(name)
    await userEvent.keyboard('{Control>}s{/Control}')
    await expect(await canvas.findByText('Chưa nhập.')).toBeVisible()
  },
}

function RequiredFields() {
  const form = useForm({ mode: 'onTouched', defaultValues: { month: null, date: null, choice: null } })
  return (
    <Form form={form} onSubmit={async () => {}}>
      <FormSection title="Thông tin chung">
        <MonthField name="month" label="Tháng" required />
        <DateField name="date" label="Ngày" required />
        <SelectField name="choice" label="Lựa chọn" required data={[{ value: 'a', label: 'A' }, { value: 'b', label: 'B' }]} />
      </FormSection>
    </Form>
  )
}

// A required field left empty says so, and stops saying so as soon as a value is picked.
export const ErrorClearsOnPick: Story = {
  tags: ['!dev', '!autodocs'],
  render: () => <RequiredFields />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const body = within(canvasElement.ownerDocument.body)
    const month = canvas.getByRole('button', { name: /Tháng/ })
    month.focus()
    await userEvent.tab()
    await userEvent.tab()
    await userEvent.tab()
    await waitFor(() => expect(canvas.getAllByText('Chưa nhập.')).toHaveLength(3))

    await userEvent.click(month)
    await userEvent.click(await body.findByRole('gridcell', { name: 'Tháng 3' }))
    await waitFor(() => expect(canvas.getAllByText('Chưa nhập.')).toHaveLength(2))
    await userEvent.click(canvas.getByRole('textbox', { name: /Ngày/ }))
    await userEvent.click(await body.findByRole('gridcell', { name: '15' }))
    await waitFor(() => expect(canvas.getAllByText('Chưa nhập.')).toHaveLength(1))
    await userEvent.click(canvas.getByRole('combobox', { name: /Lựa chọn/ }))
    await userEvent.click(await body.findByRole('option', { name: 'B' }))
    await waitFor(() => expect(canvas.queryByText('Chưa nhập.')).not.toBeInTheDocument())
  },
}

// Searched in the browser: stories have no server.
const people = [
  { id: 1, code: 'NV001', name: 'Nguyễn Văn An' },
  { id: 2, code: 'NV002', name: 'Trần Thị Bình' },
  { id: 3, code: 'NV003', name: 'Lê Minh Châu' },
]
const searchPeople = async (q: string) => people.filter((p) => `${p.code} ${p.name}`.toLowerCase().includes(q.toLowerCase()))

const hint = 'Chú thích nằm dưới ô nhập.'

function EveryField() {
  const form = useForm({ defaultValues: { code: '', password: '', unit: null, entity: null, person: '3', date: null, month: '2026-03', file: null, choice: null, many: ['a'], masked: undefined, open: undefined, denied: undefined, days: '2.5', flag: true } })
  return (
    <Form form={form} onSubmit={async () => {}}>
      <FormSection title="Form" description={hint}>
        <TextField name="code" label="Mã" required description={hint} />
        <CodeField name="issued_code" label="Mã" existing={false} />
        <PasswordField name="password" label="Mật khẩu" />
        <OrgUnitField name="unit" label="Đơn vị" clearable />
        <LegalEntityField name="entity" label="Pháp nhân" required />
        <RemoteSelectField name="person" label="Nhân viên" queryKey={(q) => ['storybook', 'people', q]} search={searchPeople} current={people[2]} />
        <FileField name="file" label="File" accept=".xlsx" description={hint} />
        <DateField name="date" label="Ngày" clearable short />
        <MonthField name="month" label="Tháng" short />
        <SelectField
          name="choice"
          label="Lựa chọn"
          short
          data={[
            { value: 'a', label: 'A' },
            { value: 'b', label: 'B' },
          ]}
        />
        <MultiSelectField
          name="many"
          label="Nhiều lựa chọn"
          data={[
            { value: 'a', label: 'A' },
            { value: 'b', label: 'B' },
            { value: 'c', label: 'C' },
          ]}
        />
        <DecimalField name="days" label="Số có phần lẻ" scale={1} step={0.5} />
        <MoneyField name="salary" label="Số tiền" />
        <InputRow>
          <CheckboxField name="beside" label="Ô chọn" />
        </InputRow>
        <CheckboxField name="flag" label="Ô chọn" description={hint} />
        <FormRow>
          <Text size="sm" tone="dimmed">
            {hint}
          </Text>
        </FormRow>
        <SensitiveField name="masked" label="Trường nhạy cảm" present canView canEdit reveal={async () => '079123456789'} />
        <SensitiveField name="open" label="Trường nhạy cảm" present={false} canView canEdit reveal={async () => null} />
        <SensitiveField name="denied" label="Trường nhạy cảm" present canView={false} canEdit={false} reveal={async () => null} />
      </FormSection>
      <FormActions submitLabel="Lưu" />
    </Form>
  )
}

// Every kind of field, with label, hint and error. Saving with the required code empty marks it
// and counts what is left to fix.
export const Section: Story = {
  render: () => <EveryField />,
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    // An edit shows the save bar.
    await userEvent.type(page.getByLabelText('Mật khẩu'), 'x')
    await userEvent.click(await page.findByRole('button', { name: 'Lưu' }))
    await expect(await page.findByText('Chưa nhập.')).toBeVisible()
    await expect(page.getByRole('alert')).toHaveTextContent('Còn 1 trường cần sửa')
  },
}
