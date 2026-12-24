import { Button, KeyFacts, Text } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { facts } from '@/shared/storybook/samples'
import { PersonAvatar } from '@/shared/ui/avatar'
import { Page } from '@/shared/ui/page'
import { StatusLozenge } from '@/shared/ui/StatusLozenge'

const crumbs = [
  { label: 'Nhân sự', to: '/' },
  { label: 'Nhân viên', to: '/' },
]

// Every header frames the same stand-in content, so the stories differ only in the header.
function Body() {
  return (
    <Text size="sm" tone="dimmed">
      Nội dung trang nằm ở đây.
    </Text>
  )
}

const meta = {
  title: 'App/Templates/Page',
  parameters: {
    layout: 'fullscreen',
    docs: {
      description: {
        component: [
          'The frame every other template builds on: breadcrumbs, title, status, actions.',
          '**Use when** a page fits no other template: the home page, an area overview.',
          '**Avoid** when a more specific template fits; every other template is built on Page.',
          '**Built from** Button, KeyFacts, PersonAvatar, StatusLozenge.',
        ].join('\n\n'),
      },
    },
  },
} satisfies Meta

export default meta
type Story = StoryObj<typeof meta>

// A list or an overview: breadcrumbs, title, description, one primary button.
export const ListHeader: Story = {
  render: () => (
    <Page title="Nhân viên" breadcrumbs={crumbs.slice(0, 1)} description="Hồ sơ nhân viên của mọi đơn vị bạn quản lý." actions={<Button>Thêm nhân viên</Button>}>
      <Body />
    </Page>
  ),
}

// One record: avatar, status, key facts, the breadcrumbs ending at the record.
export const RecordHeader: Story = {
  render: () => (
    <Page
      title="Nguyễn Văn An"
      breadcrumbs={crumbs}
      withBack
      leading={<PersonAvatar name="Nguyễn Văn An" size="lg" />}
      status={<StatusLozenge tone="success">Đang làm</StatusLozenge>}
      description="NV0019 · Kế toán"
      summary={<KeyFacts facts={facts} />}
      actions={<Button variant="default">Hủy</Button>}
    >
      <Body />
    </Page>
  ),
}

// One document: a back button before the title.
export const DocumentHeader: Story = {
  render: () => (
    <Page title="NP-2026-00001" breadcrumbs={crumbs} withBack actions={<Button>Gửi duyệt</Button>}>
      <Body />
    </Page>
  ),
}
