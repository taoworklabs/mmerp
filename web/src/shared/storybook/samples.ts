import type { UseQueryResult } from '@tanstack/react-query'
import type { KeyFact } from '@mmerp/ui'
import { ApiError } from '@/shared/api/error'

// Sample rows and facts the stories share, so the same people show from one component to the next.
export type Row = { id: number; code: string; name: string; amount: number }

export const rows: Row[] = [
  { id: 1, code: 'NV001', name: 'Nguyễn Văn An', amount: 12500000 },
  { id: 2, code: 'NV002', name: 'Trần Thị Bình', amount: 9800000 },
  { id: 3, code: 'NV003', name: 'Lê Văn Cường', amount: 11200000 },
]

// A record's headline facts, as a record page's header shows them.
export const facts: KeyFact[] = [
  { label: 'Thâm niên', value: '4 năm 2 tháng' },
  { label: 'Phép còn lại', value: '-1,5 ngày', tone: 'warning' },
]

export const queryStates = ['loading', 'error', 'empty', 'no_results', 'not_found', 'data'] as const
export type QueryCase = (typeof queryStates)[number]

// fakeQuery stands for a query in each state QueryView tells apart, without fetching anything.
export function fakeQuery(state: QueryCase): UseQueryResult<Row[]> {
  const error = state === 'error' ? new ApiError(503, 'network_error') : state === 'not_found' ? new ApiError(404, 'not_found') : null
  const data = state === 'empty' ? [] : rows
  return { isPending: state === 'loading', isError: error !== null, error, data: error ? undefined : data, refetch: async () => undefined } as unknown as UseQueryResult<Row[]>
}

