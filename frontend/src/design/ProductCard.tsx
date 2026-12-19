import type { ReactNode } from 'react'
import { Link } from 'react-router'
import type { Product } from '../api/products'
import { formatPrice } from './formatPrice'
import { Icon } from './Icon'
import { platformIcons, platformNames, regionColors, regionNames } from './labels'

// children replace the lowest price, for a card with another price such as a deal.
export function ProductCard({ product, children }: { product: Product; children?: ReactNode }) {
  return (
    <article className="relative flex h-full flex-col border border-info bg-surface hover:bg-surface-raised">
      <div className="relative aspect-3/4 bg-violet">
        {/* alt is empty because the title is right below. */}
        <img src={product.coverUrl} alt="" loading="lazy" className="size-full object-cover" />
        <p className="absolute inset-x-0 bottom-0 flex items-center justify-center gap-2 bg-strip py-1 text-meta font-extrabold">
          <Icon name={platformIcons[product.platform]} className="size-5" />
          {platformNames[product.platform]}
        </p>
      </div>
      <div className="flex flex-1 flex-col gap-3 p-4">
        <h3 className="flex-1 text-small font-extrabold">
          {/* after:inset-0 stretches the link over the whole card, so all of it is clickable. */}
          <Link to={`/products/${product.slug}`} className="after:absolute after:inset-0">
            {product.title}
          </Link>
        </h3>
        <p className={`text-meta font-extrabold uppercase ${regionColors[product.region]}`}>
          {regionNames[product.region]}
        </p>
        {children ?? (
          <>
            <div>
              <p className="text-small text-fg-muted">From</p>
              <p className="text-price font-extrabold">
                {formatPrice(product.minPriceCents, product.currency)}
              </p>
            </div>
            <p className="text-small text-fg-muted">
              {product.offersCount} {product.offersCount === 1 ? 'offer' : 'offers'}
            </p>
          </>
        )}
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
