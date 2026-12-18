import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { Button } from '../../primitives/input/Button.tsx'
import { TextInput } from '../../primitives/input/TextInput.tsx'
import { Page } from '../page/Page.tsx'
import { PageHeader } from '../page/PageHeader.tsx'
import { Panel } from '../page/Panel.tsx'
import { SectionStack } from '../page/SectionStack.tsx'
import { FieldCell, FieldGrid } from '../detail/FieldGrid.tsx'
import { FormBar } from './FormBar.tsx'
import { FormColumns } from './FormColumns.tsx'
import { SectionNav } from './SectionNav.tsx'

const sections = [
  { id: 'work', label: 'Công việc', fields: ['Họ tên', 'Mã nhân viên', 'Phòng ban'], short: ['Ngày vào làm'] },
  { id: 'contact', label: 'Liên hệ', fields: ['Email'], short: ['Điện thoại'] },
  { id: 'personal', label: 'Thông tin cá nhân', fields: [], short: ['Ngày sinh', 'Giới tính'] },
  { id: 'account', label: 'Tài khoản hệ thống', fields: ['Tài khoản đăng nhập'], short: [] },
]

const meta: Meta<typeof FormColumns> = {
  title: 'Blocks/FormColumns',
  component: FormColumns,
  // Inside a page, as the app's create page puts it, so it has the page's margins.
  decorators: [
    (Story) => (
      <Page variant="centered" header={<PageHeader title="Tạo nhân viên" />}>
        <Story />
      </Page>
    ),
  ],
  parameters: { layout: 'fullscreen' },
}

export default meta

type Story = StoryObj<typeof FormColumns>

// A new record's form at its width, two inputs to a row (a third when short), the section list
// beside it from 1280px with a count where fields are left to fix, the footer across the page.
export const NewRecord: Story = {
  render: () => (
    <FormColumns nav={<SectionNav aria-label="Các phần của biểu mẫu" items={sections.map((s, i) => ({ id: s.id, label: s.label, invalid: i === 0 ? 2 : 0, invalidLabel: '2 trường cần sửa' }))} />}>
      <SectionStack>
        {sections.map((s) => (
          <Panel key={s.id} id={s.id} tabIndex={-1} plain title={s.label}>
            <FieldGrid inputs>
              {s.fields.map((f) => (
                <FieldCell key={f}>
                  <TextInput label={f} />
                </FieldCell>
              ))}
              {s.short.map((f) => (
                <FieldCell key={f} size="short">
                  <TextInput label={f} />
                </FieldCell>
              ))}
            </FieldGrid>
          </Panel>
        ))}
      </SectionStack>
      <FormBar>
        <Button variant="subtle">Hủy</Button>
        <Button>Tạo nhân viên</Button>
      </FormBar>
    </FormColumns>
  ),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const nav = canvas.queryByRole('navigation', { name: 'Các phần của biểu mẫu' })
    // Hidden below 1280px, where the list has no room.
    if (!nav || !nav.checkVisibility()) return
    await userEvent.click(within(nav).getByRole('link', { name: /Liên hệ/ }))
    await expect(document.activeElement?.id).toBe('contact')
  },
}
