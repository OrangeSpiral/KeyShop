// ApiError is thrown when the API answers with an error status.
export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

export const isNotFound = (error: Error | null) => error instanceof ApiError && error.status === 404

// For useQuery's "retry": up to 3 times, but asking again won't make something exist.
export const retryUnlessNotFound = (failures: number, error: Error) =>
  !isNotFound(error) && failures < 3

// getJSON fetches an API path and returns its JSON, or throws if the request failed.
export async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  const res = await fetch(path, { signal })
  if (!res.ok) throw await toError(res)
  return (await res.json()) as T
}

// postJSON sends a body as JSON. An answer without content (204) gives undefined.
export async function postJSON<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (!res.ok) throw await toError(res)
  return (res.status === 204 ? undefined : await res.json()) as T
}

// Uses the API's own message: { "error": { "code": "…", "message": "…" } }.
// Not every error has one: a sleeping server answers with an HTML page.
async function toError(res: Response): Promise<ApiError> {
  const body = (await res.json().catch(() => null)) as { error?: { message?: string } } | null
  return new ApiError(body?.error?.message ?? 'Something went wrong. Please try again.', res.status)
}
