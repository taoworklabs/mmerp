import { Button, FieldList, Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, userEvent, within } from 'storybook/test'
import { rows } from '@/shared/storybook/samples'
import { SidePanel } from './SidePanel'

// Peek opens the first sample row beside the page; a list keeps it on the URL with usePeek instead.
function Peek() {
  const [open, setOpen] = useState(false)
  const row = rows[0]!
  return (
    <>
      <Group>
        <Button variant="default" onClick={() => setOpen(true)}>
          Mở bảng bên
        </Button>
      </Group>
      <SidePanel title={row.name} href="/" open={open} onOpenChange={setOpen}>
        <FieldList rows={[['Mã', row.code]]} />
      </SidePanel>
    </>
  )
}

const meta = {
  title: 'App/UI/SidePanel',
  component: Peek,
  parameters: {
    docs: {
      description: {
        component:
          'A side panel previewing a row without leaving the list; on the URL.\n\n**Use when** previewing rows while going through a list.\n\n**Avoid** editing or the full view: the record has its own page.',
      },
    },
  },
} satisfies Meta<typeof Peek>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    await userEvent.click(page.getByRole('button', { name: 'Mở bảng bên' }))
    const panel = await page.findByRole('dialog', { name: 'Nguyễn Văn An' })
    await expect(within(panel).getByText('NV001')).toBeVisible()
    await expect(within(panel).getByRole('link', { name: 'Mở trang đầy đủ' })).toBeVisible()
  },
}
