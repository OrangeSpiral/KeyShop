import type { Deal } from '../api/products'
import { formatPrice } from './formatPrice'
import { formatTimeLeft } from './formatTimeLeft'

// The old price and the discount: "€20.00 -25%". It goes above the price.
export function OldPrice({ deal, currency }: { deal: Deal; currency: string }) {
  return (
    <p className="flex items-center gap-2 text-small text-fg-muted">
      <s>{formatPrice(deal.oldPriceCents, currency)}</s>
      <span className="font-extrabold text-positive">-{deal.discountPct}%</span>
    </p>
  )
}

// now comes from useNow, so it counts down.
export function EndsIn({ deal, now }: { deal: Deal; now: number }) {
  return (
    <p className="text-small text-fg-muted">
      Ends in{' '}
      <span className="font-semibold text-fg tabular-nums">
        {formatTimeLeft(Date.parse(deal.endsAt) - now)}
      </span>
    </p>
  )
}
