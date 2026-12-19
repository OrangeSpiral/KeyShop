// getJSON fetches an API path and returns its JSON, or throws if the request failed.
export async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  const res = await fetch(path, { signal })
  if (!res.ok) throw new Error(`GET ${path} failed with status ${res.status}`)
  return (await res.json()) as T
}
