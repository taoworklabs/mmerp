import type { Meta, StoryObj } from '@storybook/react-vite'
import { Notice } from './Notice'

const meta = {
  title: 'App/UI/Notice',
  component: Notice,
  parameters: {
    docs: {
      description: {
        component:
          'A banner at the top of the region it is about; colour by meaning, always with an icon.\n\n**Use when** a whole-document error, a warning, or information to read before acting.\n\n**Avoid** a field error: under the field; a finished result: use notify.',
      },
    },
  },
} satisfies Meta<typeof Notice>

export default meta
type Story = StoryObj<typeof meta>

// Check before going on.
export const Warning: Story = { args: { tone: 'warning', children: 'Dữ liệu đầu vào đã đổi sau khi tính lương. Tính lại bảng lương.' } }

// A fact worth knowing.
export const Info: Story = { args: { tone: 'info', children: 'Số liệu tính đến lần chạy lương gần nhất.' } }

// Something went through.
export const Success: Story = { args: { tone: 'success', children: 'Đã chốt toàn bộ bảng công của kỳ.' } }

// An error to fix; announced at once.
export const Danger: Story = { args: { tone: 'danger', children: 'Kỳ tháng 3 đã khóa sổ. Liên hệ kế toán nếu cần sửa chứng từ này.' } }

// Something new to try.
export const Discovery: Story = { args: { tone: 'discovery', children: 'Mới: mẫu in có thể chỉnh theo từng pháp nhân.' } }
