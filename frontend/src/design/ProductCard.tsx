import type { Product, Region } from '../api/products'
import { formatPrice } from './formatPrice'
import { platformNames, regionNames } from './labels'

const regionColors: Record<Region, string> = {
  global: 'text-fg-soft',
  eu: 'text-region-eu',
  na: 'text-region-other',
  latam: 'text-region-other',
}

export function ProductCard({ product }: { product: Product }) {
  return (
    <article className="flex h-full flex-col bg-surface">
      <div className="relative aspect-3/4 bg-violet">
        {/* alt is empty because the title is right below. */}
        <img src={product.coverUrl} alt="" loading="lazy" className="size-full object-cover" />
        <p className="absolute inset-x-0 bottom-0 bg-strip py-2 text-center text-meta font-extrabold">
          {platformNames[product.platform]}
        </p>
      </div>
      <div className="flex flex-1 flex-col gap-3 p-4">
        <h3 className="flex-1 font-semibold">{product.title}</h3>
        <p className={`text-meta font-extrabold uppercase ${regionColors[product.region]}`}>
          {regionNames[product.region]}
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
      <div className="aspect-3/4 bg-surface-raised" />
      <div className="h-40" />
    </div>
  )
}
