// ApiError is thrown when the API answers with an error status.
export class ApiError extends Error {
  status: number

  constructor(path: string, status: number) {
    super(`GET ${path} failed with status ${status}`)
    this.status = status
  }
}

// getJSON fetches an API path and returns its JSON, or throws if the request failed.
export async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  const res = await fetch(path, { signal })
  if (!res.ok) throw new ApiError(path, res.status)
  return (await res.json()) as T
}
