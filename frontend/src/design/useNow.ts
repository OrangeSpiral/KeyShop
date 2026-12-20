import { useEffect, useState } from 'react'
import type { Deal } from '../api/products'

// The current time, updated every second.
export function useNow(): number {
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [])
  return now
}

export const isRunning = (deal: Deal, now: number) => Date.parse(deal.endsAt) > now
