import type { Meta, StoryObj } from '@storybook/react-vite'
import { lazy, Suspense } from 'react'
import { Route, Routes } from 'react-router'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { hrm } from '@/hrm'
import { MeProvider } from '@/shared/auth/me'
import { answering, me } from '@/shared/storybook/api'
import { employeesApi, people } from '@/shared/storybook/employees'
import { AppLayout } from './AppLayout'

const Hrm = lazy(hrm.routes!)
const hr = {
  ...me,
  name: 'Trần Thị Mỹ Duyên',
  products: ['hrm'],
  permissions: { hrm: ['employee.view', 'employee.edit', 'contract.view', 'transfer.view', 'termination.view', 'timesheet.view', 'job_title.manage', 'contract_type.manage', 'shift.manage'].map((p) => `hrm.${p}`) },
}

// The employee list itself, in the app's shell, for someone in HR.
function EmployeeList() {
  return (
    <MeProvider me={hr}>
      <Suspense>
        <Routes>
          <Route element={<AppLayout areas={[hrm]} />}>
            <Route path="hrm/*" element={<Hrm />} />
          </Route>
        </Routes>
      </Suspense>
    </MeProvider>
  )
}

// The first story of a run loads the whole app, longer than a query waits by default.
const loading = { timeout: 10_000 }

const meta = {
  title: 'App/Pages/Employees',
  component: EmployeeList,
  parameters: {
    layout: 'fullscreen',
    // One filter set, so what is applied shows beside what is not; those who left are in too.
    url: '/hrm/employees?org_unit_id=1&status=',
    // The shell's account button, on a phone, shows initials its name does not say.
    a11y: { config: { rules: [{ id: 'aria-hidden-focus', selector: '[aria-hidden="true"]:not([data-base-ui-focus-guard])' }, { id: 'label-content-name-mismatch', selector: 'button:not([aria-haspopup="menu"])' }] } },
    docs: { description: { component: 'The employee list as it is in the app, with 42 people. Pick 1280px, 1440px or Mobile in the toolbar.' } },
  },
  beforeEach: answering(employeesApi(people)),
} satisfies Meta<typeof EmployeeList>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {
  name: 'Danh sách nhân viên',
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    await expect(await page.findByText('42 dòng', {}, loading)).toBeVisible()
    await expect(page.queryByRole('navigation', { name: 'Phân trang' })).not.toBeInTheDocument()
    await expect(page.getAllByText('· CN Hà Nội').length).toBeGreaterThan(0)
    await expect(page.getByText('Làm đến 15/01/2027')).toBeVisible()
  },
}

// A filter asked for less often comes from the menu and takes the focus; clearing puts it back there.
export const MoreFilters: Story = {
  tags: ['!dev', '!autodocs'],
  play: async ({ canvasElement }) => {
    const page = within(canvasElement)
    const body = within(document.body)
    const more = () => page.getByRole('button', { name: 'Bộ lọc' })
    await page.findByText('42 dòng', {}, loading)
    await expect(page.queryByRole('combobox', { name: 'Chức danh' })).not.toBeInTheDocument()
    await userEvent.click(more())
    await userEvent.click(await body.findByRole('menuitem', { name: 'Chức danh' }))
    await waitFor(() => expect(page.getByRole('combobox', { name: 'Chức danh' })).toHaveFocus())
    await userEvent.click(more())
    await userEvent.click(await body.findByRole('menuitem', { name: 'Xóa bộ lọc' }))
    await waitFor(() => expect(page.queryByRole('combobox', { name: 'Chức danh' })).not.toBeInTheDocument())
    await expect(page.getByRole('combobox', { name: 'Trạng thái: Đang làm' })).toBeVisible()
  },
}

const [first, second, third] = people as [(typeof people)[0], (typeof people)[0], (typeof people)[0]]

// What the layout must survive, kept out of the everyday picture: a very long name and code, nothing
// but the required fields, a last day far away.
export const EdgeCases: Story = {
  name: 'Dữ liệu khó',
  parameters: { url: '/hrm/employees' },
  beforeEach: answering(
    employeesApi([
      { ...first, code: 'HN-KD-2022-CHINHTHUC-000014', full_name: 'Công Tằng Tôn Nữ Hoàng Thị Phương Thảo Nguyên Khánh' },
      { ...second, job_title_name: null, phone: null, email: null },
      { ...third, termination_date: '2099-12-31' },
    ]),
  ),
}
