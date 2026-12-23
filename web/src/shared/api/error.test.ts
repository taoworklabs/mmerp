import { describe, expect, it } from 'vitest'
import { ApiError, isRefusal } from './error'

describe('isRefusal', () => {
  it('is a coded answer of the API', () => {
    expect(isRefusal(new ApiError(422, 'no_approver'))).toBe(true)
    expect(isRefusal(new ApiError(409, 'version_conflict'))).toBe(true)
  })
  it('is not a failure that may hide a finished write', () => {
    expect(isRefusal(new TypeError('Failed to fetch'))).toBe(false)
    expect(isRefusal(new ApiError(504, 'unexpected_error'))).toBe(false)
    expect(isRefusal(new ApiError(500, 'internal_error'))).toBe(false)
    expect(isRefusal(new ApiError(408, 'unexpected_error'))).toBe(false)
  })
})
