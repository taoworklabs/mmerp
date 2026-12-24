// Screens/Employees: the HRM employee list, record and new-employee screens as the app builds them,
// from @mmerp/ui only — proof the kit can show a real mmerp screen end to end. Routing between the
// three is local React state, as a real area would do it with the router.
import type { Meta, StoryObj } from '@storybook/react-vite'
import {
  IconAddressBook,
  IconBeach,
  IconBell,
  IconBriefcase,
  IconBuildingSkyscraper,
  IconCalendar,
  IconCash,
  IconChevronDown,
  IconCircleDot,
  IconClock,
  IconClockHour4,
  IconDownload,
  IconEye,
  IconFileExport,
  IconFileImport,
  IconFileText,
  IconHourglass,
  IconInbox,
  IconLayoutSidebarLeftCollapse,
  IconLayoutSidebarLeftExpand,
  IconLock,
  IconLogout,
  IconMail,
  IconPhone,
  IconPlus,
  IconSitemap,
  IconUserCircle,
  IconUserOff,
  IconUsers,
} from '@tabler/icons-react'
import { useRef, useState, type ReactNode } from 'react'
import { expect, waitFor, within } from 'storybook/test'
import {
  ActionIcon,
  Anchor,
  AppShell,
  Avatar,
  Lozenge,
  Burger,
  Button,
  Combobox,
  DataTable,
  DateInput,
  Divider,
  FieldCell,
  FieldGrid,
  FieldPopover,
  FieldValue,
  FilterBar,
  FilterChip,
  FormBar,
  FormColumns,
  Group,
  Indicator,
  KeyFacts,
  Menu,
  MoreActions,
  NavLink,
  Page,
  PageHeader,
  PagingBar,
  Panel,
  RecordColumns,
  RecordLink,
  SectionNav,
  SectionStack,
  Select,
  Stack,
  Tabs,
  Text,
  Textarea,
  TextInput,
  ThemeIcon,
  Tooltip,
  VisuallyHidden,
  addDays,
  breakpoint,
  icon,
  useDisclosure,
  useMediaQuery,
  type CalendarLocale,
  type Column,
  type DecorativeColor,
  type FieldSpan,
} from '../index.ts'
import { employees, jobTitles, units, type Employee } from './samples.ts'

// ---- dates: the app's own locale, parse and format, kept local since a screen imports only the
// kit, react, tabler icons and its own samples -----------------------------------------------

const viLocale: CalendarLocale = {
  weekdays: ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7'],
  months: Array.from({ length: 12 }, (_, i) => `Tháng ${i + 1}`),
  firstDayOfWeek: 1,
}

const monthLabels = { previousMonth: 'Tháng trước', nextMonth: 'Tháng sau' }

function parseDate(text: string): string | null {
  const match = /^(\d{1,2})\/(\d{1,2})\/(\d{4})$/.exec(text)
  if (!match) return null
  const [, d = '', m = '', y = ''] = match
  const iso = `${y}-${m.padStart(2, '0')}-${d.padStart(2, '0')}`
  return addDays(iso, 0) === iso ? iso : null
}

function formatDate(iso: string): string {
  const [y, m, d] = iso.split('-')
  return `${d}/${m}/${y}`
}

const dateProps = { parse: parseDate, format: formatDate, locale: viLocale, labels: monthLabels, placeholder: 'dd/mm/yyyy', leftSection: <IconCalendar {...icon.text} aria-hidden /> }

// ---- small pieces shared by the three screens -----------------------------------------------

const avatarColors: DecorativeColor[] = ['blue', 'teal', 'violet', 'orange', 'pink', 'cyan', 'grape', 'indigo']

function initials(name: string) {
  const words = name.trim().split(/\s+/).filter(Boolean)
  const first = words[0]?.[0] ?? ''
  const last = words.length > 1 ? (words.at(-1)?.[0] ?? '') : ''
  return (first + last).toUpperCase()
}

// PersonAvatar shows a person's initials on a colour derived from the name, so it stays stable.
function PersonAvatar({ name, size = 30 }: { name: string; size?: number }) {
  let h = 0
  for (const ch of name) h = (h * 31 + ch.codePointAt(0)!) >>> 0
  return (
    <Avatar alt="" size={size} accent={avatarColors[h % avatarColors.length]} aria-hidden>
      {initials(name)}
    </Avatar>
  )
}

function PersonName({ name }: { name: string }) {
  return (
    <Group gap="xs" wrap={false}>
      <PersonAvatar name={name} size={24} />
      <Text truncate>{name}</Text>
    </Group>
  )
}

function Status({ status }: { status: Employee['status'] }) {
  return status === 'active' ? <Lozenge tone="success">Đang làm việc</Lozenge> : <Lozenge tone="neutral">Đã nghỉ việc</Lozenge>
}

// ---- shell: header bar, grouped nav with a rail toggle ------------------------------------------

type Route = { page: 'list' } | { page: 'detail'; id: number } | { page: 'new' }

const nav: { group?: string; label: string; icon: typeof IconUsers; page?: Route['page'] }[] = [
  { label: 'Tổng quan', icon: IconBuildingSkyscraper },
  { group: 'Hồ sơ', label: 'Nhân viên', icon: IconUsers, page: 'list' },
  { group: 'Hồ sơ', label: 'Hợp đồng', icon: IconFileText },
  { group: 'Chấm công', label: 'Bảng công', icon: IconClock },
  { group: 'Chấm công', label: 'Nghỉ phép', icon: IconBeach },
  { group: 'Lương', label: 'Bảng lương', icon: IconCash },
]

function Shell({ children }: { children: ReactNode }) {
  const [drawer, { toggle: toggleDrawer }] = useDisclosure()
  const [collapsed, setCollapsed] = useState(false)
  const mobile = useMediaQuery(`not all and (min-width: ${breakpoint.md})`)
  const narrow = collapsed && !mobile
  const groups = [...new Set(nav.map((n) => n.group))]
  return (
    <AppShell
      navbarWidth={240}
      navbarCollapsed={collapsed}
      navbarCollapsedWidth={56}
      navbarOpen={drawer}
      header={
        <Group fill justify="space-between" wrap={false}>
          <Group gap="xs" wrap={false}>
            {/* On a phone the burger takes the product icon's place, so the header fits 375px. */}
            {mobile ? (
              <Burger open={drawer} onOpenChange={toggleDrawer} aria-label="Trình đơn" />
            ) : (
              <ThemeIcon size={28} aria-hidden>
                <IconBuildingSkyscraper {...icon.text} />
              </ThemeIcon>
            )}
            <Text weight={600} truncate>
              Nhân sự
            </Text>
          </Group>
          <Group gap="xs" wrap={false}>
            <Tooltip label="Thông báo">
              <Indicator label={3}>
                <ActionIcon variant="subtle" tone="neutral" aria-label="Thông báo, 3 chưa đọc">
                  <IconBell {...icon.button} aria-hidden />
                </ActionIcon>
              </Indicator>
            </Tooltip>
            <Tooltip label="Hộp duyệt">
              <ActionIcon variant="subtle" tone="neutral" aria-label="Hộp duyệt">
                <IconInbox {...icon.button} aria-hidden />
              </ActionIcon>
            </Tooltip>
            <Tooltip label="Tác vụ nền">
              <ActionIcon variant="subtle" tone="neutral" aria-label="Tác vụ nền">
                <IconHourglass {...icon.button} aria-hidden />
              </ActionIcon>
            </Tooltip>
            <Menu.Root>
              {/* No aria-label here: the avatar is aria-hidden, so the button's accessible name is
                  already just the "Quản trị" text, matching it exactly; on a phone that text is only
                  hidden visually, so the name stays. */}
              <Menu.Trigger
                render={<Button variant="subtle" tone="neutral" rightSection={mobile ? undefined : <IconChevronDown {...icon.text} aria-hidden />} />}
              >
                <Group gap="xs" wrap={false}>
                  <PersonAvatar name="Quản trị" size={24} />
                  {mobile ? <VisuallyHidden>Quản trị</VisuallyHidden> : 'Quản trị'}
                </Group>
              </Menu.Trigger>
              <Menu.Popup align="end">
                <Menu.Label>Ngôn ngữ</Menu.Label>
                <Menu.Item>Tiếng Việt</Menu.Item>
                <Menu.Item>English</Menu.Item>
                <Menu.Separator />
                <Menu.Item leftSection={<IconLogout {...icon.text} aria-hidden />}>Đăng xuất</Menu.Item>
              </Menu.Popup>
            </Menu.Root>
          </Group>
        </Group>
      }
      navbar={
        <Stack gap={0}>
          {groups.map((g) => (
            <Stack key={g ?? ''} gap={0} role="group" aria-label={g}>
              {g && !narrow && <NavLink.GroupLabel>{g}</NavLink.GroupLabel>}
              {nav
                .filter((n) => n.group === g)
                .map((n) => {
                  const link = (
                    <NavLink
                      key={n.label}
                      href="#"
                      compact
                      label={narrow ? '' : n.label}
                      aria-label={n.label}
                      leftSection={<n.icon {...icon.text} aria-hidden />}
                      active={n.page === 'list'}
                      onClick={(e) => e.preventDefault()}
                    />
                  )
                  return narrow ? (
                    <Tooltip key={n.label} label={n.label} side="right">
                      {link}
                    </Tooltip>
                  ) : (
                    link
                  )
                })}
            </Stack>
          ))}
        </Stack>
      }
      navbarFooter={
        <Tooltip label={collapsed ? 'Mở rộng menu' : 'Thu gọn menu'} side="right">
          <ActionIcon variant="subtle" tone="neutral" aria-label={collapsed ? 'Mở rộng menu' : 'Thu gọn menu'} onClick={() => setCollapsed(!collapsed)}>
            {collapsed ? <IconLayoutSidebarLeftExpand {...icon.button} aria-hidden /> : <IconLayoutSidebarLeftCollapse {...icon.button} aria-hidden />}
          </ActionIcon>
        </Tooltip>
      }
    >
      {children}
    </AppShell>
  )
}

// ---- list ----------------------------------------------------------------------------------

const statusOptions = [
  { value: 'active', label: 'Đang làm việc' },
  { value: 'terminated', label: 'Đã nghỉ việc' },
]

const unitOptions = units.map((u) => ({ value: u, label: u }))

const dataTableLabels = {
  actions: 'Thao tác khác',
  selectAll: 'Chọn tất cả',
  selectRow: 'Chọn dòng',
  resize: (column: string) => `Đổi độ rộng cột ${column}`,
}

const pagingLabels = { previous: 'Trang trước', next: 'Trang sau', page: (p: number) => `Trang ${p}` }

function ListScreen({ go }: { go: (route: Route) => void }) {
  const [q, setQ] = useState('')
  const [status, setStatus] = useState<string | null>(null)
  const [unit, setUnit] = useState<string | null>(null)
  const [sort, setSort] = useState('name')
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)

  const term = q.trim().toLowerCase()
  const filtered = employees.filter(
    (e) => (!term || e.name.toLowerCase().includes(term) || e.code.toLowerCase().includes(term)) && (!status || e.status === status) && (!unit || e.unit === unit),
  )
  const key = (sort.startsWith('-') ? sort.slice(1) : sort) as 'name' | 'code' | 'hire'
  const direction = sort.startsWith('-') ? -1 : 1
  const sorted = filtered.sort((a, b) => direction * a[key].localeCompare(b[key]))
  const rows = sorted.slice((page - 1) * pageSize, page * pageSize)

  const columns: Column<Employee>[] = [
    { key: 'name', header: 'Họ tên', role: 'title', kind: 'person', sortable: true, render: (e) => <PersonName name={e.name} /> },
    { key: 'code', header: 'Mã nhân viên', role: 'meta', kind: 'code', sortable: true, render: (e) => e.code },
    { key: 'unit', header: 'Phòng ban', role: 'meta', render: (e) => e.unit },
    { key: 'jobTitle', header: 'Chức danh', role: 'meta', render: (e) => e.jobTitle },
    { key: 'hire', header: 'Ngày vào làm', role: 'hidden', kind: 'date', sortable: true, render: (e) => formatDate(e.hire) },
    { key: 'status', header: 'Trạng thái', role: 'status', kind: 'status', render: (e) => <Status status={e.status} /> },
  ]

  const filter = (set: (v: string | null) => void) => (v: string | null) => {
    set(v)
    setPage(1)
  }

  return (
    <Page
      variant="list"
      header={
        <PageHeader
          title="Hồ sơ nhân viên"
          description="Hồ sơ nhân viên trong các đơn vị được phân quyền."
          actions={
            <Group gap="xs" wrap={false}>
              <Button variant="default" leftSection={<IconDownload {...icon.button} aria-hidden />}>
                Xuất Excel
              </Button>
              <MoreActions label="Thao tác khác" place="page">
                <Menu.Item leftSection={<IconFileExport {...icon.text} aria-hidden />}>Xuất kèm thông tin nhạy cảm</Menu.Item>
                <Menu.Item leftSection={<IconFileImport {...icon.text} aria-hidden />}>Nhập hồ sơ từ Excel</Menu.Item>
                <Menu.Item leftSection={<IconFileImport {...icon.text} aria-hidden />}>Nhập quỹ phép từ Excel</Menu.Item>
              </MoreActions>
              <Button leftSection={<IconPlus {...icon.button} aria-hidden />} onClick={() => go({ page: 'new' })}>
                Tạo nhân viên
              </Button>
            </Group>
          }
        />
      }
      filters={
        <FilterBar
          label="Bộ lọc nhân viên"
          filters={
            <>
              <FilterBar.Search
                aria-label="Tìm kiếm"
                placeholder="Mã, họ tên, điện thoại hoặc email, nhấn Enter"
                value={q}
                onChange={(e) => {
                  setQ(e.currentTarget.value)
                  setPage(1)
                }}
              />
              <FilterChip
                label="Trạng thái"
                icon={<IconCircleDot {...icon.button} aria-hidden />}
                data={statusOptions}
                value={status}
                onChange={filter(setStatus)}
                valueText={(label, value) => `${label}: ${value}`}
                clearLabel="Bỏ lọc trạng thái"
                nothingFound="Không có kết quả"
              />
              <FilterChip
                label="Phòng ban"
                icon={<IconSitemap {...icon.button} aria-hidden />}
                data={unitOptions}
                value={unit}
                onChange={filter(setUnit)}
                valueText={(label, value) => `${label}: ${value}`}
                clearLabel="Bỏ lọc phòng ban"
                nothingFound="Không có kết quả"
              />
              {(q || status || unit) && (
                <Button
                  variant="default"
                  onClick={() => {
                    setQ('')
                    setStatus(null)
                    setUnit(null)
                    setPage(1)
                  }}
                >
                  Xóa bộ lọc
                </Button>
              )}
            </>
          }
        />
      }
      footer={
        <PagingBar
          total={sorted.length}
          page={page}
          pageSize={pageSize}
          pageSizes={[10, 20, 50]}
          onPage={setPage}
          onPageSize={(size) => {
            setPageSize(size)
            setPage(1)
          }}
          totalText={`${sorted.length} nhân viên`}
          pageSizeText={(n) => `${n} / trang`}
          pageSizeLabel="Số dòng mỗi trang"
          labels={pagingLabels}
          navigationLabel="Phân trang nhân viên"
        />
      }
    >
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(e) => e.id}
        label="Hồ sơ nhân viên"
        labels={dataTableLabels}
        renderLink={(row, children) => (
          <a
            href="#"
            onClick={(e) => {
              e.preventDefault()
              go({ page: 'detail', id: row.id })
            }}
          >
            {children}
          </a>
        )}
        sort={sort}
        onSort={setSort}
      />
    </Page>
  )
}

// ---- record ----------------------------------------------------------------------------------

const missing = 'Chưa cập nhật'

// Editable is one value with the pencil after it and its editor in a popover, as the app's field
// provider wires them: Lưu or Enter keeps the draft, Hủy or Esc drops it.
function Editable({
  label,
  initial,
  span,
  show = (v) => v,
  editor,
}: {
  label: string
  initial: string | null
  span?: FieldSpan
  show?: (value: string) => ReactNode
  editor: (draft: string | null, set: (v: string | null) => void) => ReactNode
}) {
  const [value, setValue] = useState(initial)
  const [draft, setDraft] = useState<string | null>(initial)
  const [open, setOpen] = useState(false)
  const field = useRef<HTMLDivElement>(null)
  const pencil = useRef<HTMLButtonElement>(null)
  const cancel = () => {
    setDraft(value)
    setOpen(false)
  }
  return (
    <>
      <FieldValue ref={field} label={label} span={span} empty={!value} active={open} editLabel={`Sửa ${label}`} editRef={pencil} onEdit={() => setOpen(true)}>
        {value ? show(value) : missing}
      </FieldValue>
      <FieldPopover
        open={open}
        anchor={field}
        finalFocus={pencil}
        title={`Sửa ${label.toLowerCase()}`}
        closeLabel="Đóng"
        onClose={(reason) => (reason === 'escape' ? cancel() : setOpen(false))}
        onSubmit={() => {
          setValue(draft)
          setOpen(false)
        }}
        actions={
          <>
            <Button variant="default" onClick={cancel}>
              Hủy
            </Button>
            <Button type="submit">Lưu</Button>
          </>
        }
      >
        {editor(draft, setDraft)}
      </FieldPopover>
    </>
  )
}

const text = (label: string) => (draft: string | null, set: (v: string | null) => void) => (
  <TextInput label={label} value={draft ?? ''} onChange={(e) => set(e.currentTarget.value || null)} autoFocus />
)

const genderOptions = [
  { value: 'Nam', label: 'Nam' },
  { value: 'Nữ', label: 'Nữ' },
  { value: 'Khác', label: 'Khác' },
]

const jobTitleOptions = jobTitles.map((v) => ({ value: v, label: v }))

const shiftOptions = [
  { value: 'Hành chính', label: 'Hành chính (08:00–17:00)' },
  { value: 'Ca sáng', label: 'Ca sáng (06:00–14:00)' },
]

// The overview's values, in the main column: flat sections parted by rules, label over value.
function Overview({ employee: e }: { employee: Employee }) {
  const [shown, setShown] = useState(false)
  const papers: [string, string | null][] = [
    ['Số CCCD hoặc hộ chiếu', '079090001234'],
    ['Số sổ BHXH', '7912345678'],
    ['Mã số thuế cá nhân', null],
    ['Tài khoản ngân hàng', null],
  ]
  return (
    <SectionStack>
      <Panel plain title="Công việc" icon={<IconBriefcase {...icon.text} aria-hidden />}>
        <FieldGrid>
          <Editable label="Họ tên" initial={e.name} editor={text('Họ tên')} />
          <FieldValue label="Mã nhân viên">{e.code}</FieldValue>
          <Editable
            label="Phòng ban"
            initial={e.unit}
            editor={(draft, set) => <Combobox label="Phòng ban" required data={unitOptions} value={draft} onChange={set} nothingFound="Không có kết quả" />}
          />
          <Editable label="Chức danh" initial={e.jobTitle} editor={(draft, set) => <Select label="Chức danh" data={jobTitleOptions} value={draft} onChange={set} />} />
          <Editable label="Ngày vào làm" initial={e.hire} show={formatDate} editor={(draft, set) => <DateInput label="Ngày vào làm" required value={draft} onChange={set} {...dateProps} />} />
        </FieldGrid>
      </Panel>
      <Panel plain title="Cá nhân và liên hệ" icon={<IconAddressBook {...icon.text} aria-hidden />}>
        <FieldGrid>
          <Editable label="Ngày sinh" initial={null} show={formatDate} editor={(draft, set) => <DateInput label="Ngày sinh" value={draft} onChange={set} {...dateProps} />} />
          <Editable label="Giới tính" initial={null} editor={(draft, set) => <Select label="Giới tính" data={genderOptions} value={draft} onChange={set} />} />
          <Editable label="Điện thoại" initial={e.phone ?? null} show={(v) => <Anchor href={`tel:${v.replace(/\s/g, '')}`}>{v}</Anchor>} editor={text('Điện thoại')} />
          <Editable label="Email" initial={e.email ?? null} show={(v) => <Anchor href={`mailto:${v}`}>{v}</Anchor>} editor={text('Email')} />
          <Editable
            label="Địa chỉ"
            initial={null}
            span="full"
            editor={(draft, set) => <Textarea label="Địa chỉ" value={draft ?? ''} onChange={(ev) => set(ev.currentTarget.value || null)} autoFocus />}
          />
        </FieldGrid>
      </Panel>
      <Panel plain title="Chấm công" icon={<IconClockHour4 {...icon.text} aria-hidden />}>
        <FieldGrid>
          <Editable label="Ca mặc định" initial="Hành chính" editor={(draft, set) => <Select label="Ca mặc định" data={shiftOptions} value={draft} onChange={set} />} />
          <Editable label="Mã chấm công" initial={null} editor={text('Mã chấm công')} />
        </FieldGrid>
      </Panel>
      <Panel
        plain
        title="Giấy tờ và ngân hàng"
        description="Mỗi lần xem được ghi vào hoạt động."
        icon={<IconLock {...icon.text} aria-hidden />}
        actions={
          <Button variant="subtle" leftSection={<IconEye {...icon.button} aria-hidden />} onClick={() => setShown(!shown)}>
            {shown ? 'Ẩn tất cả' : 'Hiện tất cả'}
          </Button>
        }
      >
        <FieldGrid>
          {papers.map(([label, value]) => (
            <FieldValue key={label} label={label} empty={!value}>
              {!value ? missing : shown ? value : `Đã ẩn, kết thúc bằng ${value.slice(-4)}`}
            </FieldValue>
          ))}
        </FieldGrid>
      </Panel>
    </SectionStack>
  )
}

// Beside the values: who the employee relates to, then how many files and the recent activity,
// each leading to its tab.
function Aside({ employee: e, open }: { employee: Employee; open: (tab: string) => void }) {
  const seeAll = (tab: string) => (
    <Anchor
      href={`?tab=${tab}`}
      size="sm"
      onClick={(ev) => {
        ev.preventDefault()
        open(tab)
      }}
    >
      Xem tất cả
    </Anchor>
  )
  return (
    <>
      <Panel plain title="Quan hệ" icon={<IconUsers {...icon.text} aria-hidden />}>
        <FieldGrid>
          <Editable
            label="Quản lý trực tiếp"
            initial={e.manager ?? null}
            show={(v) => <RecordLink leading={<PersonAvatar name={v} size={24} />} title={<Anchor href="#">{v}</Anchor>} meta="NV00002" />}
            editor={(draft, set) => (
              <Combobox
                label="Quản lý trực tiếp"
                data={employees.map((x) => ({ value: x.name, label: `${x.code} · ${x.name}` }))}
                value={draft}
                onChange={set}
                nothingFound="Không có kết quả"
                clearable
                clearLabel="Xóa"
              />
            )}
          />
          <Editable label="Tài khoản đăng nhập" initial={e.login ?? null} show={(v) => <RecordLink leading={<IconUserCircle {...icon.text} aria-hidden />} title={v} />} editor={text('Tài khoản đăng nhập')} />
          <FieldValue label="Hợp đồng hiện hành">
            <RecordLink leading={<IconFileText {...icon.text} aria-hidden />} title={<Anchor href="#">Hợp đồng lao động</Anchor>} meta="không thời hạn" />
          </FieldValue>
        </FieldGrid>
      </Panel>
      <Panel plain title="Đính kèm" actions={seeAll('attachments')}>
        <Text size="sm">3 file</Text>
      </Panel>
      <Panel plain title="Hoạt động gần đây" actions={seeAll('activity')}>
        <Stack gap="xs">
          <Text size="sm">Quản trị đã sửa Phòng ban</Text>
          <Text size="xs" tone="dimmed">
            Hôm qua, 14:20
          </Text>
          <Text size="sm">Quản trị đã tạo hồ sơ</Text>
          <Text size="xs" tone="dimmed">
            05/01/2026, 09:02
          </Text>
        </Stack>
      </Panel>
    </>
  )
}

function DetailScreen({ id, go }: { id: number; go: (route: Route) => void }) {
  const e = employees.find((x) => x.id === id) ?? employees[0]!
  const [tab, setTab] = useState('overview')

  const tabs = [
    { value: 'overview', label: 'Tổng quan', content: <RecordColumns main={<Overview employee={e} />} side={<Aside employee={e} open={setTab} />} /> },
    { value: 'contracts', label: 'Hợp đồng (2)', content: <Text tone="dimmed">Nội dung hợp đồng sẽ hiện ở đây.</Text> },
    { value: 'balances', label: 'Nghỉ phép', content: <Text tone="dimmed">Nội dung nghỉ phép sẽ hiện ở đây.</Text> },
    { value: 'dependents', label: 'Người phụ thuộc', content: <Text tone="dimmed">Nội dung người phụ thuộc sẽ hiện ở đây.</Text> },
    { value: 'attachments', label: 'Đính kèm', content: <Text tone="dimmed">Nội dung đính kèm sẽ hiện ở đây.</Text> },
    { value: 'activity', label: 'Hoạt động', content: <Text tone="dimmed">Nội dung hoạt động sẽ hiện ở đây.</Text> },
  ]

  return (
    <Tabs value={tab} onChange={setTab}>
      <Page
        variant="full"
        header={
          <PageHeader
            title={e.name}
            current
            breadcrumbsLabel="Đường dẫn"
            breadcrumbs={[
              {
                label: 'Hồ sơ nhân viên',
                render: (
                  <a
                    href="#"
                    onClick={(ev) => {
                      ev.preventDefault()
                      go({ page: 'list' })
                    }}
                  />
                ),
              },
            ]}
            back={<PageHeader.BackButton label="Quay lại hồ sơ nhân viên" onClick={() => go({ page: 'list' })} />}
            leading={<PersonAvatar name={e.name} size={48} />}
            status={<Status status={e.status} />}
            // Who the employee is, then a call or an email from here; the values live in the profile.
            description={
              <Group gap="xs" render={<span />}>
                {[e.code, e.unit].join(' · ')}
                {e.phone && (
                  <ActionIcon variant="subtle" tone="neutral" size="xs" aria-label={`Gọi ${e.phone}`} render={<a href={`tel:${e.phone.replace(/\s/g, '')}`} />}>
                    <IconPhone {...icon.text} aria-hidden />
                  </ActionIcon>
                )}
                {e.email && (
                  <ActionIcon variant="subtle" tone="neutral" size="xs" aria-label={`Gửi email ${e.email}`} render={<a href={`mailto:${e.email}`} />}>
                    <IconMail {...icon.text} aria-hidden />
                  </ActionIcon>
                )}
              </Group>
            }
            actions={
              <MoreActions label="Thao tác khác" place="page">
                <Menu.Item tone="danger" leftSection={<IconUserOff {...icon.text} aria-hidden />}>
                  Cho nghỉ việc
                </Menu.Item>
              </MoreActions>
            }
            summary={
              <KeyFacts
                facts={[
                  { label: 'Thâm niên', value: '3 năm 2 tháng' },
                  { label: 'Phép còn lại 2026', value: 'Còn 8,5 ngày', link: <a href="?tab=balances" onClick={(ev) => (ev.preventDefault(), setTab('balances'))} /> },
                ]}
              />
            }
            tabs={
              <Tabs.List onRule scroll>
                {tabs.map((t) => (
                  <Tabs.Tab key={t.value} value={t.value}>
                    {t.label}
                  </Tabs.Tab>
                ))}
              </Tabs.List>
            }
          />
        }
      >
        {tabs.map((t) => (
          <Tabs.Panel key={t.value} value={t.value}>
            {t.content}
          </Tabs.Panel>
        ))}
      </Page>
    </Tabs>
  )
}

// ---- new -------------------------------------------------------------------------------------

const sections = [
  { id: 'work', label: 'Công việc' },
  { id: 'contact', label: 'Liên hệ' },
  { id: 'personal', label: 'Thông tin cá nhân' },
  { id: 'account', label: 'Tài khoản hệ thống' },
  { id: 'papers', label: 'Giấy tờ và ngân hàng' },
]

// A section of the form: focusable, for the section list to move to.
function FormPart({ id, title, children }: { id: string; title: string; children: ReactNode }) {
  return (
    <Panel id={id} tabIndex={-1} plain title={title}>
      {children}
    </Panel>
  )
}

// The page of a new employee, the counterpart of its record: the same sections at a form's width,
// what creating needs first, the rest under a heading of its own; all saved at once.
function NewScreen({ go }: { go: (route: Route) => void }) {
  const [name, setName] = useState('')
  const [unit, setUnit] = useState<string | null>(null)
  const [manager, setManager] = useState<string | null>(null)
  const [hire, setHire] = useState<string | null>(null)
  const [birth, setBirth] = useState<string | null>(null)
  const [jobTitle, setJobTitle] = useState<string | null>(null)
  const [gender, setGender] = useState<string | null>(null)
  const [papersOpen, setPapersOpen] = useState(false)
  const [tried, setTried] = useState(false)

  const invalid = tried ? [name, unit, hire].filter((v) => !v).length : 0
  const required = 'Chưa nhập.'

  return (
    <Page
      variant="centered"
      header={
        <PageHeader
          title="Tạo nhân viên"
          current
          breadcrumbsLabel="Đường dẫn"
          breadcrumbs={[
            {
              label: 'Hồ sơ nhân viên',
              render: (
                <a
                  href="#"
                  onClick={(ev) => {
                    ev.preventDefault()
                    go({ page: 'list' })
                  }}
                />
              ),
            },
          ]}
          back={<PageHeader.BackButton label="Quay lại hồ sơ nhân viên" onClick={() => go({ page: 'list' })} />}
        />
      }
    >
      <form
        noValidate
        onSubmit={(ev) => {
          ev.preventDefault()
          setTried(true)
        }}
      >
        <FormColumns
          nav={
            <SectionNav
              aria-label="Các phần của biểu mẫu"
              items={sections.map((s) => {
                const count = s.id === 'work' ? invalid : 0
                return { ...s, invalid: count, invalidLabel: `${count} trường cần sửa` }
              })}
            />
          }
        >
          <SectionStack>
            <FormPart id="work" title="Công việc">
              <FieldGrid inputs>
                <FieldCell>
                  <TextInput label="Họ tên" required maxLength={200} value={name} onChange={(e) => setName(e.currentTarget.value)} error={tried && !name ? required : undefined} />
                </FieldCell>
                <FieldCell>
                  <TextInput label="Mã nhân viên" description="Để trống để hệ thống tự cấp mã." />
                </FieldCell>
                <FieldCell>
                  <Combobox label="Phòng ban" required data={unitOptions} value={unit} onChange={setUnit} nothingFound="Không có kết quả" error={tried && !unit ? required : undefined} />
                </FieldCell>
                <FieldCell>
                  <Select label="Chức danh" data={jobTitleOptions} value={jobTitle} onChange={setJobTitle} clearable clearLabel="Xóa" />
                </FieldCell>
                <FieldCell size="short">
                  <DateInput label="Ngày vào làm" required value={hire} onChange={setHire} {...dateProps} error={tried && !hire ? required : undefined} />
                </FieldCell>
                <FieldCell>
                  <Combobox
                    label="Quản lý trực tiếp"
                    data={employees.map((e) => ({ value: String(e.id), label: `${e.code} · ${e.name}` }))}
                    value={manager}
                    onChange={setManager}
                    nothingFound="Không có kết quả"
                    clearable
                    clearLabel="Xóa"
                  />
                </FieldCell>
              </FieldGrid>
            </FormPart>
          </SectionStack>
          {/* The sections that can wait, apart under a heading of their own. */}
          <Stack gap="lg">
            <Divider />
            <Stack gap="xxxs">
              <Text size="sm" weight={600}>
                Thông tin bổ sung
              </Text>
              <Text size="xs" tone="dimmed">
                Không bắt buộc lúc tạo, có thể điền sau trên trang của bản ghi.
              </Text>
            </Stack>
            <SectionStack>
              <FormPart id="contact" title="Liên hệ">
                <FieldGrid inputs>
                  <FieldCell size="short">
                    <TextInput label="Điện thoại" type="tel" placeholder="0903 123 456" />
                  </FieldCell>
                  <FieldCell>
                    <TextInput label="Email" type="email" />
                  </FieldCell>
                  <FieldCell span="full">
                    <Textarea label="Địa chỉ" />
                  </FieldCell>
                </FieldGrid>
              </FormPart>
              <FormPart id="personal" title="Thông tin cá nhân">
                <FieldGrid inputs>
                  <FieldCell size="short">
                    <DateInput label="Ngày sinh" value={birth} onChange={setBirth} {...dateProps} clearable clearLabel="Xóa" />
                  </FieldCell>
                  <FieldCell size="short">
                    <Select label="Giới tính" data={genderOptions} value={gender} onChange={setGender} clearable clearLabel="Xóa" />
                  </FieldCell>
                </FieldGrid>
              </FormPart>
              <FormPart id="account" title="Tài khoản hệ thống">
                <FieldGrid inputs>
                  <FieldCell>
                    <TextInput label="Tài khoản đăng nhập" description="Tên đăng nhập của người dùng đã có" />
                  </FieldCell>
                </FieldGrid>
              </FormPart>
              <FormPart id="papers" title="Giấy tờ và ngân hàng">
                {papersOpen ? (
                  <FieldGrid inputs>
                    <FieldCell>
                      <TextInput label="Số CCCD hoặc hộ chiếu" autoFocus />
                    </FieldCell>
                    <FieldCell>
                      <TextInput label="Số sổ BHXH" />
                    </FieldCell>
                    <FieldCell>
                      <TextInput label="Mã số thuế cá nhân" />
                    </FieldCell>
                    <FieldCell>
                      <TextInput label="Tài khoản ngân hàng" />
                    </FieldCell>
                  </FieldGrid>
                ) : (
                  <div>
                    <Button variant="light" leftSection={<IconPlus {...icon.button} aria-hidden />} onClick={() => setPapersOpen(true)}>
                      Thêm giấy tờ
                    </Button>
                  </div>
                )}
              </FormPart>
            </SectionStack>
          </Stack>
          <FormBar
            status={
              invalid > 0 && (
                <Text size="sm" tone="danger" role="alert">
                  {invalid} trường cần sửa
                </Text>
              )
            }
          >
            <Button variant="subtle" tone="neutral" onClick={() => go({ page: 'list' })}>
              Hủy
            </Button>
            <Button type="submit">Tạo nhân viên</Button>
          </FormBar>
        </FormColumns>
      </form>
    </Page>
  )
}

// ---- stories -----------------------------------------------------------------------------------

function App({ start }: { start: Route }) {
  const [route, go] = useState<Route>(start)
  return (
    <Shell>
      {route.page === 'list' && <ListScreen go={go} />}
      {route.page === 'detail' && <DetailScreen id={route.id} go={go} />}
      {route.page === 'new' && <NewScreen go={go} />}
    </Shell>
  )
}

const meta: Meta<typeof App> = {
  title: 'Screens/Employees',
  component: App,
  parameters: { layout: 'fullscreen' },
}

export default meta

type Story = StoryObj<typeof App>

export const List: Story = { args: { start: { page: 'list' } } }
export const Record: Story = { args: { start: { page: 'detail', id: 7 } } }
export const New: Story = { args: { start: { page: 'new' } } }

// Each screen fits a phone: nothing pushes the page wider than the window.
const fitsPhone: Story = {
  globals: { viewport: { value: 'mobile' } },
  play: async ({ canvasElement }) => {
    const root = canvasElement.ownerDocument.documentElement
    await waitFor(() => expect(canvasElement.querySelector('main')).not.toBeNull())
    expect(root.scrollWidth).toBeLessThanOrEqual(root.clientWidth)
    // Tab labels stay on one line; the tab row scrolls instead.
    for (const tab of within(canvasElement).queryAllByRole('tab')) {
      expect(tab.getBoundingClientRect().height).toBeLessThan(40)
    }
  },
}
export const ListOnPhone: Story = { ...fitsPhone, tags: ['!dev', '!autodocs'], args: { start: { page: 'list' } } }
export const RecordOnPhone: Story = { ...fitsPhone, tags: ['!dev', '!autodocs'], args: { start: { page: 'detail', id: 7 } } }
export const NewOnPhone: Story = { ...fitsPhone, tags: ['!dev', '!autodocs'], args: { start: { page: 'new' } } }
