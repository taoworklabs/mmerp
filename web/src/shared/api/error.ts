// What every failed API call throws: the stable code and parameters from the server.
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly params: Record<string, unknown>

  constructor(status: number, code: string, params: Record<string, unknown> = {}) {
    super(code)
    this.status = status
    this.code = code
    this.params = params
  }
}

// isRefusal says the server answered no, so nothing was written. After any other failure (no
// answer, a proxy's error page, a server error) the write may have gone through.
export const isRefusal = (err: unknown) => err instanceof ApiError && err.status < 500 && err.code !== 'unexpected_error'
