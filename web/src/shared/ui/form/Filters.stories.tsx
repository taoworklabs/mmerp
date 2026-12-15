import { Group } from '@mmerp/ui'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { IconCircleDot, IconUser } from '@tabler/icons-react'
import { useState } from 'react'
import { expect, fn, userEvent, waitFor, within } from 'storybook/test'
import { DocumentStatusFilter } from '@/shared/document'
import { DateFilter } from './DateFilter'
import { FilterChip } from './FilterChip'
import { LegalEntityFilter, useLegalEntities } from './LegalEntity'
import { MonthFilter } from './MonthFilter'
import { OrgUnitFilter } from './OrgUnitField'
import { RemoteFilter } from './RemoteSelectField'
import { SearchInput } from './SearchInput'
import { YearFilter } from './YearFilter'

const meta: Meta<typeof FilterChip> = {
  title: 'App/Form/Filters',
  component: FilterChip,
  subcomponents: { SearchInput, OrgUnitFilter, LegalEntityFilter, MonthFilter, DateFilter, YearFilter, RemoteFilter, DocumentStatusFilter },
  parameters: {
    docs: {
      description: {
        component: [
          'The filter bar family: search, choice chip, org unit, legal entity, month, year and status filters.',
          '**Use when** narrowing a list; values live on the URL (`useListParams` from `@/shared/url/listParams`).',
          '**Avoid** entering data in a form: use the Form fields.',
        ].join('\n\n'),
      },
    },
  },
}

export default meta
type Story = StoryObj<typeof FilterChip>

const choices = [
  { value: 'positive', label: 'Đang làm' },
  { value: 'neutral', label: 'Đã nghỉ' },
  { value: 'long', label: 'Công ty TNHH Thương mại và Dịch vụ Kỹ thuật Minh Phát' },
]

const searched = fn()

function SearchBox() {
  const [q, setQ] = useState('')
  return (
    <SearchInput
      label="Tên"
      value={q}
      onSearch={(v) => {
        setQ(v)
        searched(v)
      }}
    />
  )
}

// The search applies on Enter or on leaving the box, not on every key.
export const Search: Story = {
  render: () => <SearchBox />,
  play: async ({ canvasElement }) => {
    const box = within(canvasElement).getByRole('searchbox', { name: 'Tên' })
    await userEvent.type(box, 'Bình')
    await expect(searched).not.toHaveBeenCalled()
    await userEvent.keyboard('{Enter}')
    await expect(searched).toHaveBeenCalledWith('Bình')
  },
}

function Chips() {
  const [choice, setChoice] = useState<string | null>('positive')
  return (
    <Group gap="xs">
      <FilterChip label="Lựa chọn" icon={IconCircleDot} data={choices} value={null} onChange={() => {}} searchable />
      <FilterChip label="Lựa chọn" icon={IconCircleDot} data={choices} value={choice} onChange={setChoice} />
      <FilterChip label="Lựa chọn" icon={IconCircleDot} data={choices} value="long" onChange={() => {}} />
    </Group>
  )
}

// Unset, set, and a value too long for the chip.
export const Chip: Story = {
  render: () => <Chips />,
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    const chip = within(canvasElement).getAllByRole('combobox')[1]!
    await userEvent.click(chip)
    await userEvent.click(await page.findByRole('option', { name: 'Đã nghỉ' }))
    await waitFor(() => expect(chip).toHaveTextContent('Đã nghỉ'))
  },
}

function Status() {
  const [status, setStatus] = useState<string | null>(null)
  return <DocumentStatusFilter docType="shared" value={status} onChange={setStatus} />
}

// A document list's status, named as the document type names its statuses.
export const DocumentStatus: Story = { render: () => <Status /> }

function Org() {
  const [unit, setUnit] = useState<string | null>(null)
  const [entity, setEntity] = useState('')
  const entities = useLegalEntities({}, entity)
  return (
    <Group gap="xs">
      <OrgUnitFilter label="Đơn vị" value={unit} onChange={setUnit} />
      <LegalEntityFilter label="Pháp nhân" options={entities.options} value={entities.chosen} onChange={setEntity} />
    </Group>
  )
}

// Units come as a tree; the legal entity always holds one, the first by default.
export const OrgUnitAndLegalEntity: Story = {
  render: () => <Org />,
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    const canvas = within(canvasElement)
    await expect(await canvas.findByText(/Công ty CP Demo/)).toBeVisible()
    const unit = canvas.getByRole('combobox', { name: 'Đơn vị' })
    await userEvent.click(unit)
    await userEvent.click(await page.findByRole('option', { name: /Kế toán/ }))
    await waitFor(() => expect(unit).toHaveTextContent('Kế toán'))
  },
}

function PeriodChips() {
  const [year, setYear] = useState(2026)
  const [month, setMonth] = useState<string | null>('2026-08')
  const [day, setDay] = useState<string | null>(null)
  return (
    <Group gap="xs">
      <YearFilter label="Năm" value={year} years={[2025, 2026, 2027]} onChange={setYear} />
      <MonthFilter label="Tháng" value={month} onChange={setMonth} />
      <DateFilter label="Ngày" value={day} onChange={setDay} />
    </Group>
  )
}

// A year and a month always hold a value; a day may be empty.
export const Period: Story = { render: () => <PeriodChips /> }

// Searched in the browser: stories have no server.
const people = [
  { id: 1, code: 'NV001', name: 'Nguyễn Văn An' },
  { id: 2, code: 'NV002', name: 'Trần Thị Bình' },
  { id: 3, code: 'NV003', name: 'Lê Minh Châu' },
]
const searchPeople = async (q: string) => people.filter((p) => `${p.code} ${p.name}`.toLowerCase().includes(q.toLowerCase()))

function RemoteChip() {
  const [person, setPerson] = useState<string | null>(null)
  return <RemoteFilter label="Nhân viên" icon={IconUser} queryKey={(q) => ['storybook', 'people', q]} search={searchPeople} value={person} onChange={setPerson} />
}

// A chip whose options are searched on the server, for lists too long to load whole.
export const Remote: Story = {
  render: () => <RemoteChip />,
  play: async ({ canvasElement }) => {
    const page = within(canvasElement.ownerDocument.body)
    const chip = within(canvasElement).getByRole('combobox', { name: 'Nhân viên' })
    await userEvent.click(chip)
    // The search box in the popup has the chip's name too; it takes the focus once open.
    await waitFor(() => expect(page.getAllByRole('combobox', { name: 'Nhân viên' }).at(-1)).toHaveFocus())
    await userEvent.keyboard('Bình')
    await userEvent.click(await page.findByRole('option', { name: 'NV002 · Trần Thị Bình' }))
    await waitFor(() => expect(chip).toHaveTextContent('Trần Thị Bình'))
  },
}
