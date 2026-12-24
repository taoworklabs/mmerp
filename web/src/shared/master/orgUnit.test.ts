import { expect, test } from 'vitest'
import type { OrgUnit } from '@/shared/api/core'
import { sharedNames } from './orgUnit'

const unit = (id: number, parent_id: number | null, name: string) => ({ id, parent_id, name, kind: 'department' }) as OrgUnit

test('only units sharing a name are told apart, by their parent', () => {
  const units = [unit(1, null, 'Công ty'), unit(2, 1, 'CN Hà Nội'), unit(3, 1, 'CN Đà Nẵng'), unit(4, 2, 'Kinh doanh'), unit(5, 3, 'kinh doanh '), unit(6, 3, 'Kế toán')]
  expect([...sharedNames(units)]).toEqual([[4, 'CN Hà Nội'], [5, 'CN Đà Nẵng']])
})

test('a parent out of sight is not guessed', () => {
  expect(sharedNames([unit(4, 2, 'Kinh doanh'), unit(5, 3, 'Kinh doanh')]).size).toBe(0)
})
