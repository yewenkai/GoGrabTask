type RequestOptions = Omit<RequestInit, 'body'> & {
  body?: unknown
}

export class APIError extends Error {
  status: number
  code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

type Translator = (key: string, variables?: Record<string, string | number>) => string

export function apiErrorMessage(error: unknown, t: Translator): string {
  if (error instanceof APIError) {
    const key = `error.${error.code}`
    const translated = t(key)
    return translated === key ? error.message : translated
  }
  return error instanceof TypeError ? t('error.network') : t('toast.error')
}

export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers = new Headers(options.headers)
  let body: BodyInit | undefined
  if (options.body instanceof FormData) {
    body = options.body
  } else if (options.body !== undefined) {
    headers.set('Content-Type', 'application/json')
    body = JSON.stringify(options.body)
  }
  const response = await fetch(`/api/v1${path}`, {
    ...options,
    headers,
    body,
    credentials: 'include',
  })
  if (!response.ok) {
    const payload = await response.json().catch(() => null)
    const error = new APIError(
      response.status,
      payload?.error?.code ?? 'request_failed',
      payload?.error?.message ?? `Request failed (${response.status})`,
    )
    if (response.status === 401 && path !== '/auth/login') {
      window.dispatchEvent(new Event('gograbtask:unauthorized'))
    }
    throw error
  }
  if (response.status === 204) {
    return undefined as T
  }
  return response.json() as Promise<T>
}
