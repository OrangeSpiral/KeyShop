import type { Platform, Product, Region } from '../api/products'
import { formatPrice } from './formatPrice'

const platformNames: Record<Platform, string> = {
  steam: 'Steam',
  xbox: 'Xbox',
  psn: 'PlayStation',
  nintendo: 'Nintendo',
  ea: 'EA App',
  ubisoft: 'Ubisoft',
}

const regions: Record<Region, { name: string; color: string }> = {
  global: { name: 'Global', color: 'text-fg-soft' },
  eu: { name: 'Europe', color: 'text-region-eu' },
  na: { name: 'North America', color: 'text-region-other' },
  latam: { name: 'Latin America', color: 'text-region-other' },
}

export function ProductCard({ product }: { product: Product }) {
  const region = regions[product.region]
  return (
    <article className="flex h-full flex-col bg-surface">
      {/* Cover art comes with the covers endpoint (PLAN.md §6). */}
      <div aria-hidden="true" className="aspect-square bg-violet" />
      <div className="flex flex-1 flex-col gap-3 p-4">
        <h3 className="flex-1 font-semibold">{product.title}</h3>
        <p className="text-meta font-extrabold uppercase text-fg-muted">
          {platformNames[product.platform]} · <span className={region.color}>{region.name}</span>
        </p>
        <div>
          <p className="text-small text-fg-muted">From</p>
          <p className="text-price font-extrabold">
            {formatPrice(product.minPriceCents, product.currency)}
          </p>
        </div>
        <p className="text-small text-fg-muted">
          {product.offersCount} {product.offersCount === 1 ? 'offer' : 'offers'}
        </p>
      </div>
    </article>
  )
}

// Empty box in the shape of a card, shown while products load.
export function ProductCardSkeleton() {
  return (
    <div className="animate-pulse bg-surface">
      <div className="aspect-square bg-surface-raised" />
      <div className="h-40" />
    </div>
  )
}
