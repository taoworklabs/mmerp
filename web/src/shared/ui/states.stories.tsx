import { Button } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { ContentSkeleton, EmptyState, ErrorState, ForbiddenPage, NotFoundPage, PageSkeleton, ReadOnlyBanner } from './states'

const meta = {
  title: 'App/UI/States',
  parameters: {
    docs: {
      description: {
        component:
          'Ready-made states: page and region skeletons, empty, error, read-only, not found, forbidden.\n\n**Use when** a region or page with nothing to show yet.\n\n**Avoid** building your own; a region fed by one query: let QueryView pick.',
      },
    },
  },
} satisfies Meta

export default meta
type Story = StoryObj<typeof meta>

export const Empty: Story = { render: () => <EmptyState title="Chưa có dữ liệu." description="Mô tả ngắn vì sao vùng này trống." /> }

// The whole page is loading.
export const Page: Story = { render: () => <PageSkeleton /> }

// One region is loading.
export const Content: Story = { render: () => <ContentSkeleton /> }

// The product is off but its data is still shown.
export const ReadOnly: Story = { render: () => <ReadOnlyBanner /> }

// Filters hide everything: an EmptyState with a way out.
export const NoResults: Story = { render: () => <EmptyState title="Không có kết quả." action={<Button variant="default">Xóa bộ lọc</Button>} /> }

// Could not load: an ErrorState with Thử lại.
export const Error: Story = { render: () => <ErrorState message="Không kết nối được tới máy chủ. Kiểm tra mạng rồi thử lại." onRetry={() => {}} /> }

// A link to nothing (404).
export const NotFound: Story = { render: () => <NotFoundPage back={{ to: '/', label: 'Về danh sách' }} /> }

// Not allowed (403).
export const Forbidden: Story = { render: () => <ForbiddenPage /> }
