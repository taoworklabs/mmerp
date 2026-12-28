import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconInbox, IconSearch } from '@tabler/icons-react'
import { icon } from '../../tokens/tokens.ts'
import { Button } from '../input/Button.tsx'
import { EmptyState } from './EmptyState.tsx'

const meta: Meta<typeof EmptyState> = {
  title: 'Messaging/EmptyState',
  component: EmptyState,
  parameters: {
    docs: {
      description: {
        component: [
          'Takes the place of content there is none of.',
          '**Use when** a list or region has nothing to show, or filters hide it all.',
          '**Avoid** for content that failed to load, which needs an error and a retry.',
          '**Accessibility:** One next step at most.',
        ].join('\n\n'),
      },
    },
  },
  args: { title: 'Chưa có đơn hàng.', icon: <IconInbox {...icon.empty} /> },
  // React elements, not values to edit.
  argTypes: { icon: { control: false }, action: { control: false } },
}

export default meta

type Story = StoryObj<typeof EmptyState>

export const TitleOnly: Story = {}

export const WithNextStep: Story = {
  args: { description: 'Đơn hàng tạo từ báo giá hoặc nhập tay sẽ hiện ở đây.', action: <Button>Tạo đơn hàng</Button> },
}

export const NoResults: Story = {
  args: { title: 'Không có kết quả.', icon: <IconSearch {...icon.empty} />, action: <Button variant="default">Xóa bộ lọc</Button> },
}
