import { describe, expect, it } from 'vitest'
import { ApiError } from '@/shared/api/core'
import { canEditPartner } from './identityFields'
import { partnerOf, takenPartnerId } from './newPartner'

const typed = { partner_id: null, name: 'Ánh Dương', tax_code: '0312345678', address: null, phone: null, email: null, contact_name: null }

describe('a new role over a partner', () => {
  it('sends a typed identity as a new partner', () => {
    expect(partnerOf(typed)).toEqual({ partner: { name: 'Ánh Dương', tax_code: '0312345678', address: null, phone: null, email: null, contact_name: null } })
  })
  it('sends a picked partner by its id alone', () => {
    expect(partnerOf({ ...typed, partner_id: 7 })).toEqual({ partner_id: 7 })
  })
  it('names the partner already holding the tax code', () => {
    expect(takenPartnerId(new ApiError(409, 'partner_tax_code_taken', { partner_id: 7 }))).toBe(7)
    expect(takenPartnerId(new ApiError(409, 'customer_code_taken'))).toBeUndefined()
    expect(takenPartnerId(new Error('x'))).toBeUndefined()
  })
})

describe('identity inputs', () => {
  it('are editable only when the partner allows edit', () => {
    expect(canEditPartner({ allowed_actions: ['edit', 'attach'] })).toBe(true)
    expect(canEditPartner({ allowed_actions: [] })).toBe(false)
    expect(canEditPartner(undefined)).toBe(false)
  })
})
