import { useEffect, useState } from 'react'
import type { ServerState } from '../api/wake'

type Props = { state: ServerState; onRetry: () => void }

// Shown only when the API is slow (sleeping free-tier server) or unreachable.
export function WakeUpBanner({ state, onRetry }: Props) {
  if (state.kind === 'waking') return <Waking startedAt={state.startedAt} />
  if (state.kind === 'down') {
    return (
      <div role="alert" className="bg-danger text-fg">
        <div className="mx-auto flex max-w-page items-center gap-4 px-gutter py-3">
          <p className="flex-1 font-semibold">
            The server didn't wake up. It may be down, or your connection dropped.
          </p>
          <button
            type="button"
            onClick={onRetry}
            className="h-button bg-cta px-button-x text-button font-extrabold text-cta-fg"
          >
            Retry
          </button>
        </div>
      </div>
    )
  }
  return null
}

function Waking({ startedAt }: { startedAt: number }) {
  const [seconds, setSeconds] = useState(() => Math.round((Date.now() - startedAt) / 1000))
  useEffect(() => {
    const id = setInterval(() => setSeconds(Math.round((Date.now() - startedAt) / 1000)), 1000)
    return () => clearInterval(id)
  }, [startedAt])

  return (
    <div role="status" aria-live="polite" className="bg-surface text-fg">
      <div className="mx-auto flex max-w-page items-center gap-3 px-gutter py-3">
        <span
          aria-hidden="true"
          className="size-4 shrink-0 animate-spin rounded-full border-2 border-cta border-t-transparent"
        />
        <p className="flex-1">
          <strong className="font-extrabold">Waking up the server…</strong>{' '}
          <span className="text-fg-muted">
            Free hosting sleeps when idle, so the first load can take up to a minute.
          </span>
        </p>
        <span className="font-extrabold tabular-nums text-cta">{seconds}s</span>
      </div>
    </div>
  )
}
