import type { HomepageDeal } from '../../api/homepage'
import { EndsIn, OldPrice } from '../../design/DealInfo'
import { formatPrice } from '../../design/formatPrice'
import { ProductCard } from '../../design/ProductCard'
import { isRunning, useNow } from '../../design/useNow'
import { ProductRow, rowItem } from './ProductRow'

export function Deals({ title, deals }: { title: string; deals: HomepageDeal[] }) {
  const now = useNow()
  // A deal that ends while the page is open disappears.
  const running = deals.filter((deal) => isRunning(deal, now))
  if (running.length === 0) return null
  return (
    <ProductRow title={title}>
      {running.map((deal) => (
        <li key={deal.offerId} className={rowItem}>
          <ProductCard product={deal.product}>
            <OldPrice deal={deal} currency={deal.product.currency} />
            <p className="text-price font-extrabold">
              {formatPrice(deal.priceCents, deal.product.currency)}
            </p>
            <EndsIn deal={deal} now={now} />
          </ProductCard>
        </li>
      ))}
    </ProductRow>
  )
}
