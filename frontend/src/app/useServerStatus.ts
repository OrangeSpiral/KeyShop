import { useEffect, useState } from 'react'
import { waitForServer, type ServerState } from '../api/wake'

// Starts waking the API as soon as the app mounts. retry() starts over.
export function useServerStatus() {
  const [state, setState] = useState<ServerState>({ kind: 'checking' })
  const [run, setRun] = useState(0)

  useEffect(() => {
    const ctrl = new AbortController()
    void waitForServer({ onChange: setState, signal: ctrl.signal })
    return () => ctrl.abort()
  }, [run])

  return { state, retry: () => setRun((n) => n + 1) }
}
