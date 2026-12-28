import type { Meta, StoryObj } from '@storybook/react-vite'
import { useRef, useState } from 'react'
import { expect, fn, userEvent, waitFor, within } from 'storybook/test'
import { Button } from '../input/Button.tsx'
import { TextInput } from '../input/TextInput.tsx'
import { Menu } from './Menu.tsx'
import { Dialog, type DialogProps } from './Dialog.tsx'

const meta: Meta<typeof Dialog> = {
  title: 'Messaging/Dialog',
  component: Dialog,
  parameters: {
    docs: {
      description: {
        component: [
          'Asks for something before the page goes on.',
          '**Use when** a confirmation or a short form.',
          '**Avoid** for reading beside the page (Drawer) or a small choice at a control (Popover).',
          '**Accessibility:** The title says what is asked; focus starts inside and goes back when it closes.',
        ].join('\n\n'),
      },
    },
  },
  args: { closeLabel: 'Đóng', onOpenChange: fn() },
  // React elements, not values to edit.
  argTypes: { children: { control: false } },
}

export default meta

type Story = StoryObj<typeof Dialog>

function Demo(props: Omit<DialogProps, 'open'>) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <Button onClick={() => setOpen(true)}>Mở hộp thoại</Button>
      <Dialog
        {...props}
        open={open}
        onOpenChange={(next) => {
          setOpen(next)
          props.onOpenChange?.(next)
        }}
      />
    </>
  )
}

export const Default: Story = {
  args: { title: 'Gửi duyệt đơn nghỉ phép', children: 'Đơn nghỉ phép sẽ được gửi tới quản lý trực tiếp để phê duyệt.' },
  render: (args) => <Demo {...args} />,
}

export const SizeSm: Story = {
  args: { title: 'Xóa nhân viên?', size: 'sm', children: 'Thao tác này không thể hoàn tác.' },
  render: (args) => <Demo {...args} />,
}

export const SizeLg: Story = {
  args: { title: 'Chi tiết đơn bán hàng', size: 'lg', children: 'Nội dung đơn bán hàng SO-0001.' },
  render: (args) => <Demo {...args} />,
}

export const SizeXl: Story = {
  args: { title: 'Bảng lương tháng 10/2026', size: 'xl', children: 'Nội dung bảng lương của toàn bộ nhân viên.' },
  render: (args) => <Demo {...args} />,
}

export const WithoutCloseButton: Story = {
  args: { title: 'Đang tính lương', withCloseButton: false, children: 'Vui lòng chờ trong giây lát, không đóng cửa sổ này.' },
  render: (args) => <Demo {...args} />,
}

export const ScrollingBody: Story = {
  args: {
    title: 'Điều khoản hợp đồng',
    children: Array.from({ length: 40 }, (_, i) => <p key={i}>Điều {i + 1}</p>),
  },
  render: (args) => <Demo {...args} />,
}

export const WithForm: Story = {
  args: {
    title: 'Sửa hồ sơ nhân viên',
    children: (
      <>
        <TextInput label="Họ và tên" placeholder="Nhập họ và tên" />
        <Dialog.Actions>
          <Button variant="subtle" tone="neutral">
            Hủy
          </Button>
          <Button type="submit">Lưu</Button>
        </Dialog.Actions>
      </>
    ),
  },
  render: (args) => <Demo {...args} />,
  play: async ({ canvasElement, args }) => {
    const canvas = within(canvasElement)
    const trigger = canvas.getByRole('button', { name: 'Mở hộp thoại' })
    await userEvent.click(trigger)

    const body = within(canvasElement.ownerDocument.body)
    const dialog = await body.findByRole('dialog', { name: 'Sửa hồ sơ nhân viên' })
    // Focus moves into the popup a frame after it opens.
    await waitFor(() => expect(dialog.contains(document.activeElement)).toBe(true))

    const input = body.getByRole('textbox', { name: 'Họ và tên' })
    expect(getComputedStyle(input.closest('[data-mmerp-control]') as Element).height).toBe('40px')

    // The actions sit together at the right edge, the primary last, below the fields.
    const save = body.getByRole('button', { name: 'Lưu' }).getBoundingClientRect()
    const cancel = body.getByRole('button', { name: 'Hủy' }).getBoundingClientRect()
    const field = input.closest('[data-mmerp-control]')!.getBoundingClientRect()
    expect(save.right).toBeCloseTo(field.right, 0)
    expect(cancel.right).toBeLessThan(save.left)
    expect(save.left - cancel.right).toBeLessThanOrEqual(16)
    expect(save.top - field.bottom).toBeGreaterThanOrEqual(16)

    await userEvent.tab()
    await userEvent.tab()
    await userEvent.tab()
    await userEvent.tab()
    // Wrapping from the last tabbable element back to the first is redirected by the focus
    // trap asynchronously, so give that a tick before asserting.
    await waitFor(() => expect(dialog.contains(document.activeElement)).toBe(true))

    await userEvent.keyboard('{Escape}')
    expect(args.onOpenChange).toHaveBeenCalledTimes(1)
    // Focus return runs after the popup's own closing transition settles.
    await waitFor(() => expect(document.activeElement).toBe(trigger))
  },
}

export const DialogWithMenu: Story = {
  tags: ['!dev', '!autodocs'],
  args: {
    title: 'Tệp đính kèm',
    children: (
      <Menu.Root>
        <Menu.Trigger render={<Button>Mở menu</Button>} />
        <Menu.Popup>
          <Menu.Item>Đổi tên</Menu.Item>
          <Menu.Item tone="danger">Xóa</Menu.Item>
        </Menu.Popup>
      </Menu.Root>
    ),
  },
  render: (args) => <Demo {...args} />,
  play: async ({ canvasElement, args }) => {
    const canvas = within(canvasElement)
    await userEvent.click(canvas.getByRole('button', { name: 'Mở hộp thoại' }))

    const body = within(canvasElement.ownerDocument.body)
    // The dialog and the menu each mount a beat after their trigger is clicked.
    await userEvent.click(await body.findByRole('button', { name: 'Mở menu' }))
    expect(await body.findByRole('menu')).toBeInTheDocument()

    await userEvent.keyboard('{Escape}')
    // The menu popup unmounts only once its own closing transition finishes.
    await waitFor(() => expect(body.queryByRole('menu')).not.toBeInTheDocument())
    expect(body.getByRole('dialog', { name: 'Tệp đính kèm' })).toBeInTheDocument()
    expect(args.onOpenChange).not.toHaveBeenCalled()
  },
}

// A confirmation opens on its confirm button, not on the close button.
export const InitialFocus: Story = {
  tags: ['!dev', '!autodocs'],
  args: { title: 'Xóa tệp?' },
  render: (args) => {
    function Confirm() {
      const confirm = useRef<HTMLButtonElement>(null)
      return (
        <Demo {...args} initialFocus={confirm}>
          <Dialog.Actions>
            <Button variant="subtle" tone="neutral">
              Quay lại
            </Button>
            <Button ref={confirm} tone="danger">
              Xóa tệp
            </Button>
          </Dialog.Actions>
        </Demo>
      )
    }
    return <Confirm />
  },
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole('button', { name: 'Mở hộp thoại' }))
    const body = within(canvasElement.ownerDocument.body)
    const button = await body.findByRole('button', { name: 'Xóa tệp' })
    await waitFor(() => expect(button).toHaveFocus())
  },
}

// By default a click outside closes the dialog.
export const OutsideClickCloses: Story = {
  tags: ['!dev', '!autodocs'],
  args: { title: 'Gửi duyệt', children: 'Nội dung.' },
  render: (args) => <Demo {...args} />,
  play: async ({ canvasElement, args }) => {
    await userEvent.click(within(canvasElement).getByRole('button', { name: 'Mở hộp thoại' }))
    const dialog = await within(canvasElement.ownerDocument.body).findByRole('dialog', { name: 'Gửi duyệt' })
    await waitFor(() => expect(dialog.contains(document.activeElement)).toBe(true))

    await userEvent.click(canvasElement.ownerDocument.body)
    await waitFor(() => expect(args.onOpenChange).toHaveBeenCalledTimes(1))
  },
}

// A form with unsaved edits stays open on a click outside; Escape and the close button still close it.
export const KeepOpenOnOutsideClick: Story = {
  tags: ['!dev', '!autodocs'],
  args: { title: 'Sửa hồ sơ nhân viên', closeOnClickOutside: false, children: 'Nội dung chưa lưu.' },
  render: (args) => <Demo {...args} />,
  play: async ({ canvasElement, args }) => {
    await userEvent.click(within(canvasElement).getByRole('button', { name: 'Mở hộp thoại' }))
    const body = within(canvasElement.ownerDocument.body)
    const dialog = await body.findByRole('dialog', { name: 'Sửa hồ sơ nhân viên' })
    await waitFor(() => expect(dialog.contains(document.activeElement)).toBe(true))

    await userEvent.click(canvasElement.ownerDocument.body)
    // Give a dismissal the chance to happen before asserting it did not.
    await new Promise((r) => setTimeout(r, 100))
    expect(args.onOpenChange).not.toHaveBeenCalled()

    await userEvent.keyboard('{Escape}')
    expect(args.onOpenChange).toHaveBeenCalledTimes(1)
  },
}

// Uncontrolled: opens from defaultOpen and its close button closes it, reporting the change.
export const Uncontrolled: Story = {
  tags: ['!dev', '!autodocs'],
  args: { title: 'Ghi chú', defaultOpen: true, children: 'Nội dung.' },
  play: async ({ canvasElement, args }) => {
    const body = within(canvasElement.ownerDocument.body)
    await body.findByRole('dialog', { name: 'Ghi chú' })
    await userEvent.click(body.getByRole('button', { name: 'Đóng' }))
    await waitFor(() => expect(body.queryByRole('dialog')).not.toBeInTheDocument())
    expect(args.onOpenChange).toHaveBeenCalledWith(false, expect.anything())
  },
}
