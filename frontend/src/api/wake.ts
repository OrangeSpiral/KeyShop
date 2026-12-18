// Waking the API on Render's free tier (PLAN.md §3 "Cold start").
//
// The server sleeps when idle and can take close to a minute to wake. We ping
// /api/health as soon as the app loads, keep retrying with backoff, and report
// progress so the UI can show a "waking up" banner instead of an error.

export type HealthResponse = {
  status: 'ok'
  db: 'ok' | 'unavailable'
}

export type ServerState =
  | { kind: 'checking' } // first few seconds: no banner yet
  | { kind: 'waking'; startedAt: number } // slow: show the banner
  | { kind: 'up'; health: HealthResponse } // API and database answer
  | { kind: 'down' } // gave up: show an error with Retry

export type WakeOptions = {
  onChange: (state: ServerState) => void
  signal?: AbortSignal
  fetchHealth?: (signal: AbortSignal) => Promise<HealthResponse | null>
  bannerDelayMs?: number
  giveUpAfterMs?: number
  attemptTimeoutMs?: number
}

// One request to /api/health. Returns null when the server answered but isn't
// ready (502/503/504 from the proxy while it wakes, or a non-JSON page).
export async function fetchHealth(signal: AbortSignal): Promise<HealthResponse | null> {
  const res = await fetch('/api/health', { signal, cache: 'no-store' })
  if (!res.ok) return null
  return (await res.json()) as HealthResponse
}

export async function waitForServer({
  onChange,
  signal,
  fetchHealth: fetchOnce = fetchHealth,
  bannerDelayMs = 3_000,
  giveUpAfterMs = 90_000,
  attemptTimeoutMs = 20_000,
}: WakeOptions): Promise<void> {
  const startedAt = Date.now()
  let settled = false

  onChange({ kind: 'checking' })
  const bannerTimer = setTimeout(() => {
    if (!settled) onChange({ kind: 'waking', startedAt })
  }, bannerDelayMs)

  try {
    for (let attempt = 0; ; attempt++) {
      const health = await tryOnce(fetchOnce, attemptTimeoutMs, signal)
      if (signal?.aborted) return

      // "Up" needs the database too: Neon can still be resuming after the API answers.
      if (health?.status === 'ok' && health.db === 'ok') {
        settled = true
        onChange({ kind: 'up', health })
        return
      }

      const delay = Math.min(1_000 * 2 ** attempt, 8_000) // 1, 2, 4, 8, 8, 8 … seconds
      if (Date.now() - startedAt + delay > giveUpAfterMs) {
        settled = true
        onChange({ kind: 'down' })
        return
      }
      await sleep(delay, signal)
      if (signal?.aborted) return
    }
  } finally {
    settled = true
    clearTimeout(bannerTimer)
  }
}

// tryOnce runs one attempt with its own timeout (a sleeping server can hold a
// request open for a long time) and turns any failure into null.
async function tryOnce(
  fetchOnce: (signal: AbortSignal) => Promise<HealthResponse | null>,
  timeoutMs: number,
  outer?: AbortSignal,
): Promise<HealthResponse | null> {
  const ctrl = new AbortController()
  const timer = setTimeout(() => ctrl.abort(), timeoutMs)
  const forwardAbort = () => ctrl.abort()
  outer?.addEventListener('abort', forwardAbort)
  try {
    return await fetchOnce(ctrl.signal)
  } catch {
    return null // network error, timeout or bad JSON: not ready yet
  } finally {
    clearTimeout(timer)
    outer?.removeEventListener('abort', forwardAbort)
  }
}

function sleep(ms: number, signal?: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    const timer = setTimeout(resolve, ms)
    signal?.addEventListener('abort', () => {
      clearTimeout(timer)
      resolve()
    })
  })
}
