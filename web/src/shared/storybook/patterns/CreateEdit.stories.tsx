import { Button, Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { Form, FormActions, FormSection, MoneyField, TextField } from '@/shared/ui/form'
import { FormModal } from '@/shared/ui/page'

// CreateInModal adds a small item in a dialog; a record's own values are edited one by one instead.
function CreateInModal() {
  const [open, setOpen] = useState(false)
  const create = useForm({ defaultValues: { name: '', salary: undefined } })
  return (
    <>
      <Group>
        <Button onClick={() => setOpen(true)}>Thêm</Button>
      </Group>
      <FormModal open={open} onOpenChange={setOpen} title="Thêm">
        <Form form={create} onSubmit={async () => setOpen(false)}>
          <FormSection title="Form">
            <TextField name="name" label="Tên" required />
            <MoneyField name="salary" label="Số tiền" />
          </FormSection>
          <FormActions submitLabel="Lưu" onCancel={() => setOpen(false)} cancelLabel="Hủy" />
        </Form>
      </FormModal>
    </>
  )
}

const meta = {
  title: 'App/Patterns/CreateEdit',
  component: CreateInModal,
  parameters: {
    docs: {
      description: {
        component: [
          'Creating or editing: a small item in a dialog, a record\'s values one at a time on its page.',
          '**Use when** adding or changing data.',
          '**Avoid** a separate edit page for a record that already has a page.',
          "Editing a record's values, each from its pencil in a popover under it and saved alone, is shown in App/Detail/DetailView.",
          '**Built from** Form, FormModal, FieldGroups.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta<typeof CreateInModal>

export default meta
type Story = StoryObj<typeof meta>

// Thêm opens the form in a dialog; Lưu closes it once the required name is given.
export const CreateInDialog: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Thêm' }))
    const dialog = await page.findByRole('dialog', { name: 'Thêm' })
    await userEvent.type(within(dialog).getByRole('textbox', { name: /^Tên/ }), 'Nguyễn Văn An')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Lưu' }))
    await waitFor(() => expect(page.queryByRole('dialog', { name: 'Thêm' })).not.toBeInTheDocument())
  },
}
