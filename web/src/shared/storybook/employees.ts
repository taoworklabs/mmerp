import type { Middleware } from 'openapi-fetch'
import type { OrgUnit } from '@/shared/api/core'
import type { EmployeeListItem } from '@/shared/api/hrm'

// A company as a list of employees meets it: 42 people, two sales departments of one name, short and
// long names, someone leaving soon, people who left, and gaps in the data.
export const units: OrgUnit[] = [
  { id: 1, kind: 'company', name: 'Công ty CP Demo', parent_id: null },
  { id: 2, kind: 'branch', name: 'CN Hà Nội', parent_id: 1 },
  { id: 3, kind: 'branch', name: 'CN Đà Nẵng', parent_id: 1 },
  { id: 4, kind: 'department', name: 'Phòng Kinh doanh', parent_id: 2 },
  { id: 5, kind: 'department', name: 'Phòng Kinh doanh', parent_id: 3 },
  { id: 6, kind: 'department', name: 'Phòng Kế toán', parent_id: 1 },
  { id: 7, kind: 'department', name: 'Phòng Nhân sự', parent_id: 1 },
  { id: 8, kind: 'department', name: 'Phòng Kho vận', parent_id: 3 },
  { id: 9, kind: 'department', name: 'Phòng Công nghệ thông tin', parent_id: 1 },
  { id: 10, kind: 'department', name: 'Xưởng sản xuất', parent_id: 3 },
]

export const jobTitles = ['Giám đốc chi nhánh', 'Trưởng phòng', 'Phó phòng', 'Kế toán trưởng', 'Kế toán viên', 'Nhân viên bán hàng', 'Giám sát bán hàng', 'Chuyên viên nhân sự', 'Thủ kho', 'Nhân viên kho', 'Lập trình viên', 'Kỹ thuật viên', 'Công nhân vận hành', 'Chuyên viên phát triển thị trường', 'Thực tập sinh'].map((name, i) => ({ id: i + 1, name, active: true }))

// Name, unit, job title (0 for none), first day, last day.
type Entry = [string, number, number, string, string?]
const entries: Entry[] = [
  ['Lê Thu Hà', 4, 2, '2017-04-03'],
  ['Phạm Quốc Bảo', 6, 4, '2017-07-15'],
  ['Nguyễn Hoàng Long', 2, 1, '2017-09-01'],
  ['Trần Thị Mỹ Duyên', 7, 2, '2018-01-08'],
  ['Trần Văn Dũng', 8, 9, '2018-03-19', '2027-01-15'],
  ['Đặng Quang Huy', 3, 1, '2018-05-02'],
  ['Nguyễn Minh Anh', 5, 6, '2018-08-20'],
  ['Bùi Khánh Linh', 6, 5, '2018-10-01'],
  ['Hoàng Đức Trí', 8, 9, '2018-11-12', '2025-08-31'],
  ['Tôn Nữ Ngọc Phương Quỳnh', 4, 14, '2019-02-11'],
  ['Võ Nam', 9, 2, '2019-04-15'],
  ['Phan Ngọc Lan', 5, 7, '2019-06-03'],
  ['Lý Hải Yến', 7, 8, '2019-08-01'],
  ['Đỗ An', 10, 13, '2019-09-16'],
  ['Huỳnh Thanh Tùng', 9, 11, '2020-01-06'],
  ['Vũ Thị Hồng Nhung', 6, 5, '2020-02-17'],
  ['Ngô Gia Khánh', 10, 12, '2020-05-04'],
  ['Mai Phương Thảo', 4, 6, '2020-07-20'],
  ['Đinh Công Thành', 10, 13, '2020-09-07', '2026-03-31'],
  ['Lương Bích Ngọc', 5, 6, '2020-11-02'],
  ['Nguyễn Trần Thị Thanh Huyền', 6, 5, '2021-01-11'],
  ['Cao Bá Quát', 8, 10, '2021-03-01'],
  ['Trịnh Xuân Phúc', 9, 11, '2021-04-19'],
  ['Hà My', 7, 8, '2021-06-14'],
  ['Phùng Đức Mạnh', 10, 13, '2021-08-02'],
  ['Dương Thùy Trang', 4, 7, '2021-10-18', '2027-01-31'],
  ['Tạ Minh Tuấn', 5, 6, '2022-01-04'],
  ['Châu Ngọc Hân', 5, 3, '2022-03-21'],
  ['Lâm Chí Khang', 8, 10, '2022-05-09'],
  ['Kiều Diễm My', 4, 6, '2022-07-04'],
  ['Hồ Sỹ Nguyên', 9, 12, '2022-09-12'],
  ['Quách Tuấn Kiệt', 10, 13, '2022-11-01'],
  ['Nguyễn Thị Kim Oanh', 6, 5, '2023-02-06'],
  ['Thái Bảo Trâm', 4, 14, '2023-04-17'],
  ['Đoàn Văn Hậu', 10, 13, '2023-08-14', '2026-10-31'],
  ['Chu Hoài Nam', 8, 10, '2024-01-15'],
  ['Từ Mỹ Linh', 5, 6, '2024-05-06'],
  ['Nguyễn Phạm Tường Vi', 7, 8, '2024-10-02'],
  ['Vương Quốc Đạt', 9, 11, '2025-03-10'],
  ['La Thành Đạt', 10, 12, '2025-08-11'],
  ['Ngô Thanh Tâm', 5, 6, '2026-06-01'],
  ['Triệu Yến Nhi', 7, 15, '2026-11-16'],
]

export const people: EmployeeListItem[] = entries.map(([full_name, unit, title, hire_date, last], i) => ({
  id: i + 1,
  code: `NV${String(i * 3 + 1).padStart(4, '0')}`,
  full_name,
  org_unit_id: unit,
  org_unit_name: units.find((u) => u.id === unit)!.name,
  job_title_name: jobTitles.find((x) => x.id === title)?.name ?? null,
  hire_date,
  termination_date: last ?? null,
  // As of December 2026: the API computes it, so the samples state it.
  status: last && last < '2026-12-01' ? 'terminated' : 'active',
  // Some never gave one.
  phone: i % 13 === 12 ? null : `09${String(i % 8)}${String(1 + (i % 9))} ${String(214 + i * 17).padStart(3, '0')} ${String(308 + i * 13).padStart(3, '0')}`,
  email: i % 13 === 12 ? null : `nv${i * 3 + 1}@congtydemo.vn`,
}))

const json = (body: unknown) => new Response(JSON.stringify(body), { headers: { 'Content-Type': 'application/json' } })

// under says whether a unit is the one asked for or below it, as the API filters.
const under = (id: number | null, asked: number): boolean => id !== null && (id === asked || under(units.find((u) => u.id === id)?.parent_id ?? null, asked))

// pick is the list the API would answer: filtered, sorted, one page of it.
export function pick(all: EmployeeListItem[], query: URLSearchParams) {
  const q = (query.get('q') ?? '').toLowerCase()
  const status = query.get('status')
  const unit = Number(query.get('org_unit_id'))
  const title = jobTitles.find((x) => x.id === Number(query.get('job_title_id')))?.name
  const sort = query.get('sort') ?? 'code'
  const key = sort.replace('-', '') as 'code' | 'full_name' | 'hire_date'
  const found = all
    .filter((e) => (!q || `${e.code} ${e.full_name} ${e.phone} ${e.email}`.toLowerCase().includes(q)) && (!status || e.status === status) && (!unit || under(e.org_unit_id, unit)) && (!title || e.job_title_name === title))
    .sort((a, b) => a[key].localeCompare(b[key], 'vi') * (sort.startsWith('-') ? -1 : 1))
  const size = Number(query.get('page_size') ?? 50)
  const start = (Number(query.get('page') ?? 1) - 1) * size
  return { items: found.slice(start, start + size), total: found.length }
}

// employeesApi answers the employee list's reads, and the app shell's, from the people given.
export const employeesApi = (all: EmployeeListItem[]): Middleware => ({
  onRequest({ request, schemaPath }) {
    if (schemaPath === '/hrm/employees') return json(pick(all, new URL(request.url).searchParams))
    if (schemaPath === '/hrm/employees/actions') return json({ allowed_actions: ['create', 'import_employees'] })
    if (schemaPath === '/hrm/leaves/actions') return json({ allowed_actions: [], has_reports: false, self_employee_id: null, self_jobs: [] })
    if (schemaPath === '/hrm/job-titles') return json(jobTitles)
    if (schemaPath === '/org-units') return json(units)
    if (schemaPath === '/approvals/inbox') return json({ items: [] })
    if (schemaPath === '/notifications/unread-count') return json({ count: 3 })
    return undefined
  },
})
