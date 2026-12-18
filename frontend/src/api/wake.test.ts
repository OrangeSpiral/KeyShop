import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { waitForServer, type HealthResponse, type ServerState } from './wake'

const healthy: HealthResponse = { status: 'ok', db: 'ok' }

// A fetch that never resolves until its signal aborts, like a sleeping server holding the request.
const hanging = (signal: AbortSignal) =>
  new Promise<HealthResponse | null>((_, reject) => {
    signal.addEventListener('abort', () => reject(new Error('aborted')))
  })

function record() {
  const states: ServerState[] = []
  return { states, onChange: (s: ServerState) => states.push(s), kinds: () => states.map((s) => s.kind) }
}

describe('waitForServer', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('goes straight to up without a banner when the server answers quickly', async () => {
    const r = record()
    const done = waitForServer({ onChange: r.onChange, fetchHealth: async () => healthy })
    await vi.runAllTimersAsync()
    await done
    expect(r.kinds()).toEqual(['checking', 'up'])
  })

  it('W1: shows the waking banner after 3 s, W2: then up without a refresh', async () => {
    const r = record()
    let calls = 0
    const fetchHealth = async () => (++calls < 4 ? null : healthy) // 3 failures, then healthy

    const done = waitForServer({ onChange: r.onChange, fetchHealth })
    await vi.advanceTimersByTimeAsync(2_999)
    expect(r.kinds()).toEqual(['checking'])
    await vi.advanceTimersByTimeAsync(1)
    expect(r.kinds()).toEqual(['checking', 'waking'])

    await vi.runAllTimersAsync()
    await done
    expect(r.kinds()).toEqual(['checking', 'waking', 'up'])
    expect(calls).toBe(4)
  })

  it('keeps waiting while the API is up but the database is not', async () => {
    const r = record()
    let calls = 0
    const fetchHealth = async (): Promise<HealthResponse> =>
      ++calls < 3 ? { status: 'ok', db: 'unavailable' } : healthy
    const done = waitForServer({ onChange: r.onChange, fetchHealth })
    await vi.runAllTimersAsync()
    await done
    expect(r.kinds().at(-1)).toBe('up')
    expect(calls).toBe(3)
  })

  it('W3: gives up with down after about 90 s, even if each request hangs', async () => {
    const r = record()
    const done = waitForServer({ onChange: r.onChange, fetchHealth: hanging })
    await vi.advanceTimersByTimeAsync(80_000)
    expect(r.kinds().at(-1)).toBe('waking')
    await vi.advanceTimersByTimeAsync(20_000)
    await done
    expect(r.kinds().at(-1)).toBe('down')
  })

  it('treats network errors as "not ready" and retries', async () => {
    const r = record()
    let calls = 0
    const fetchHealth = async () => {
      if (++calls < 3) throw new TypeError('Failed to fetch')
      return healthy
    }
    const done = waitForServer({ onChange: r.onChange, fetchHealth })
    await vi.runAllTimersAsync()
    await done
    expect(r.kinds().at(-1)).toBe('up')
  })

  it('stops quietly when aborted (component unmounted)', async () => {
    const r = record()
    const ctrl = new AbortController()
    const done = waitForServer({ onChange: r.onChange, fetchHealth: hanging, signal: ctrl.signal })
    ctrl.abort()
    await vi.runAllTimersAsync()
    await done
    expect(r.kinds()).toEqual(['checking'])
  })
})
