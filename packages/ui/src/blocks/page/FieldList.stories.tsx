import type { Meta, StoryObj } from '@storybook/react-vite'
import { FieldList } from './FieldList.tsx'

const meta: Meta<typeof FieldList> = {
  title: 'Blocks/FieldList',
  component: FieldList,
}

export default meta

type Story = StoryObj<typeof FieldList>

export const SideBySide: Story = {
  args: {
    rows: [
      ['Họ và tên', 'Nguyễn Văn A'],
      ['Email', 'a@example.com'],
      ['Điện thoại', '090 123 4567'],
    ],
  },
}

// A long label wraps, a long value keeps its line breaks.
export const LongText: Story = {
  args: {
    rows: [
      ['Loại nghỉ', 'Phép năm'],
      ['Số tháng đã đóng bảo hiểm thất nghiệp tính đến ngày nghỉ việc', '36'],
      ['Lý do', 'Đám cưới bạn thân ở quê.\nĐã bàn giao việc cho đồng nghiệp cùng nhóm và báo trước với khách hàng về thời gian vắng mặt, các việc gấp xin liên hệ qua điện thoại.'],
    ],
  },
}

export const Stacked: Story = {
  args: {
    stacked: true,
    rows: [
      ['Họ và tên', 'Nguyễn Văn A'],
      ['Điện thoại', '090 123 4567'],
      ['Địa chỉ', '123 Nguyễn Thị Minh Khai, Phường Bến Thành, Quận 1, Thành phố Hồ Chí Minh', 'wide'],
    ],
  },
}
