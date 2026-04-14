import { FetchError } from 'ofetch'
import { ApiError } from '~/utils/api-error'

type Params = Record<string, string | number | boolean | undefined>

interface FetchOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: Record<string, unknown>
  params?: Params
}

export function useApi() {
  const config = useRuntimeConfig()
  const baseURL = config.public.apiUrl

  async function request<T>(endpoint: string, options: FetchOptions = {}): Promise<T> {
    const { params, body, ...rest } = options

    const query: Record<string, string> = {}
    if (params) {
      for (const [key, value] of Object.entries(params)) {
        if (value !== undefined && value !== null && value !== '') {
          query[key] = String(value)
        }
      }
    }

    try {
      return await $fetch<T>(endpoint, {
        baseURL,
        credentials: 'include',
        ...rest,
        query: Object.keys(query).length > 0 ? query : undefined,
        body,
      })
    } catch (e) {
      if (e instanceof FetchError) throw ApiError.fromFetchError(e)
      throw e
    }
  }

  async function upload(file: File): Promise<{ url: string }> {
    const formData = new FormData()
    formData.append('file', file)
    try {
      return await $fetch<{ url: string }>('/uploads', {
        baseURL,
        method: 'POST',
        credentials: 'include',
        body: formData,
      })
    } catch (e) {
      if (e instanceof FetchError) throw ApiError.fromFetchError(e)
      throw e
    }
  }

  return {
    get: <T>(endpoint: string, params?: Params) =>
      request<T>(endpoint, { method: 'GET', params }),
    post: <T>(endpoint: string, body?: Record<string, unknown>) =>
      request<T>(endpoint, { method: 'POST', body }),
    put: <T>(endpoint: string, body?: Record<string, unknown>) =>
      request<T>(endpoint, { method: 'PUT', body }),
    del: <T>(endpoint: string) =>
      request<T>(endpoint, { method: 'DELETE' }),
    upload,
  }
}
