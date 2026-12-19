import { useEffect, useState } from 'react'
import type { Deal } from '../../api/homepage'
import { formatPrice } from '../../design/formatPrice'
import { ProductCard } from '../../design/ProductCard'
import { cardGrid } from './cardGrid'
import { formatTimeLeft } from './formatTimeLeft'

export function Deals({ title, deals }: { title: string; deals: Deal[] }) {
  const now = useNow()
  // A deal that ends while the page is open disappears.
  const running = deals.filter((deal) => Date.parse(deal.endsAt) > now)
  if (running.length === 0) return null
  return (
    <section aria-label={title}>
      <h2 className="text-heading font-bold">{title}</h2>
      <ul className={cardGrid}>
        {running.map((deal) => (
          <li key={deal.offerId}>
            <ProductCard product={deal.product}>
              <p className="flex items-center gap-2 text-small text-fg-muted">
                <s>{formatPrice(deal.oldPriceCents, deal.product.currency)}</s>
                <span className="font-extrabold text-positive">-{deal.discountPct}%</span>
              </p>
              <p className="text-price font-extrabold">
                {formatPrice(deal.priceCents, deal.product.currency)}
              </p>
              <p className="text-small text-fg-muted">
                Ends in{' '}
                <span className="font-semibold text-fg tabular-nums">
                  {formatTimeLeft(Date.parse(deal.endsAt) - now)}
                </span>
              </p>
            </ProductCard>
          </li>
        ))}
      </ul>
    </section>
  )
}

// The current time, updated every second.
function useNow(): number {
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [])
  return now
}
