import { Button, Group, Stack, Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { rows } from '@/shared/storybook/samples'
import { ModalFooter } from '../ModalFooter'
import { EmptyState } from '../states'
import { FormModal } from './FormModal'

const meta: Meta<typeof FormModal> = {
  title: 'App/Page/FormModal',
  component: FormModal,
  subcomponents: { ModalFooter },
  parameters: {
    docs: {
      description: {
        component: [
          'A dialog holding a short form, its primary button right in the footer.',
          '**Use when** creating or editing a small item in a settings list.',
          '**Avoid** documents or large records: use their own page; a yes/no question: use useConfirm.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof FormModal>

function Opener() {
  const [open, setOpen] = useState(false)
  return (
    <>
      <Group>
        <Button variant="default" onClick={() => setOpen(true)}>
          Mở FormModal
        </Button>
      </Group>
      <FormModal open={open} onOpenChange={setOpen} title="Mở FormModal">
        <EmptyState title="Chưa có dữ liệu." />
      </FormModal>
    </>
  )
}

export const Default: Story = {
  render: () => <Opener />,
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Mở FormModal' }))
    const dialog = await page.findByRole('dialog', { name: 'Mở FormModal' })
    await waitFor(() => expect(within(dialog).getByText('Chưa có dữ liệu.')).toBeVisible())
    await userEvent.click(within(dialog).getByRole('button', { name: 'Đóng hộp thoại' }))
    await waitFor(() => expect(page.queryByRole('dialog')).not.toBeInTheDocument())
  },
}

function WithFooter() {
  const [open, setOpen] = useState(false)
  return (
    <>
      <Group>
        <Button variant="default" onClick={() => setOpen(true)}>
          Mở FormModal
        </Button>
      </Group>
      <FormModal open={open} onOpenChange={setOpen} title="Xuất Excel">
        <Stack gap="md">
          <Text>{`${rows[0]!.code} · ${rows[0]!.name}`}</Text>
          <ModalFooter>
            <Button onClick={() => setOpen(false)}>Xuất Excel</Button>
          </ModalFooter>
        </Stack>
      </FormModal>
    </>
  )
}

// A dialog without a Form puts its own buttons in the bottom strip: ModalFooter.
export const Footer: Story = {
  render: () => <WithFooter />,
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Mở FormModal' }))
    const dialog = await page.findByRole('dialog', { name: 'Xuất Excel' })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Xuất Excel' }))
    await waitFor(() => expect(page.queryByRole('dialog')).not.toBeInTheDocument())
  },
}
