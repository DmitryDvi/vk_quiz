import type { FetchError } from 'ofetch'

export class ApiError extends Error {
  constructor(
    public readonly status: number,
    public readonly body: { message?: string } | null,
  ) {
    super(body?.message ?? `HTTP ${status}`)
  }

  static fromFetchError(e: FetchError): ApiError {
    const status = e.response?.status ?? 0
    let body: { message?: string } | null = null
    if (e.data && typeof e.data === 'object') {
      const data = e.data as Record<string, unknown>
      if (data.error && typeof data.error === 'object' && 'message' in data.error) {
        body = data.error as { message?: string }
      } else if ('message' in data) {
        body = data as { message?: string }
      }
    }
    return new ApiError(status, body)
  }
}

export function getErrorMessage(e: unknown): string {
  if (e instanceof ApiError) return e.message
  if (e instanceof Error) return e.message
  return 'Произошла неизвестная ошибка'
}
