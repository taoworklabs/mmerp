import { Button, Group, Stack, Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { ApiError } from '@/shared/api/error'
import { Notice } from './Notice'
import { useAction } from './useAction'

// Region has two actions: one that succeeds with a toast, one that asks first and then fails.
function Region() {
  const { run, error, dialog } = useAction()
  return (
    <Stack gap="md">
      <Group justify="end">
        <Button variant="default" onClick={() => void run(async () => undefined, { success: 'Đã gửi thư thử.' })}>
          Gửi thử
        </Button>
        <Button
          variant="subtle"
          tone="danger"
          onClick={() =>
            void run(
              async () => {
                throw new ApiError(503, 'network_error')
              },
              { confirm: { title: 'Hỏi xác nhận', message: 'Xóa bản ghi mẫu này?', confirmLabel: 'Xóa', danger: true } },
            )
          }
        >
          Xóa
        </Button>
      </Group>
      {error && <Notice tone="danger">{error}</Notice>}
      <Text size="sm" tone="dimmed">
        Danh sách hoặc nội dung của vùng nằm ở đây.
      </Text>
      {dialog}
    </Stack>
  )
}

const meta = {
  title: 'App/UI/useAction',
  component: Region,
  parameters: {
    docs: {
      description: {
        component:
          'Runs a region\'s action: asks first when it cannot be undone, keeps the error by the region, toasts success.\n\n**Use when** a button that does something on the server outside a form.\n\n**Avoid** submitting a form: Form handles errors and state.',
      },
    },
  },
} satisfies Meta<typeof Region>

export default meta
type Story = StoryObj<typeof meta>

// Success is a toast; the failure stays above the region it is about.
export const Default: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Gửi thử' }))
    await waitFor(() => expect(page.getByText('Đã gửi thư thử.')).toBeVisible())
    await userEvent.click(page.getByRole('button', { name: 'Xóa' }))
    const dialog = await page.findByRole('dialog', { name: 'Hỏi xác nhận' })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Xóa' }))
    await expect(await page.findByRole('alert')).toHaveTextContent('Không kết nối được tới máy chủ. Kiểm tra mạng rồi thử lại.')
  },
}
