import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { formatPrice } from '../../design/formatPrice'
import { platformNames, regionColors, regionNames } from '../../design/labels'
import type { CartLine } from './cart'

// One line of the cart, on the cart and checkout pages. children is what differs:
// the cart page lets you change the quantity.
export function CartLineRow({ line, children }: { line: CartLine; children: ReactNode }) {
  const { offer, quantity, problem } = line
  return (
    <li className="flex gap-4 bg-nav p-4">
      {offer ? (
        <img src={offer.product.coverUrl} alt="" className="aspect-3/4 w-20 self-start object-cover" />
      ) : (
        <div className="aspect-3/4 w-20 self-start bg-surface-raised" />
      )}
      <div className="flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-center">
        <div className="min-w-0 flex-1">
          {offer ? (
            <>
              <p className="text-small text-fg-muted">
                Sold by <span className="font-semibold text-fg">{offer.sellerName}</span>
              </p>
              <Link
                to={`/products/${offer.product.slug}`}
                className="mt-1 block font-semibold hover:text-cta"
              >
                {offer.product.title}
              </Link>
              <p className={`mt-1 text-small ${regionColors[offer.product.region]}`}>
                {platformNames[offer.product.platform]} · {regionNames[offer.product.region]}
              </p>
              {quantity > 1 && (
                <p className="mt-1 text-small text-fg-muted">
                  {formatPrice(offer.priceCents, offer.product.currency)} each
                </p>
              )}
            </>
          ) : (
            <p className="font-semibold">Unknown item</p>
          )}
          {problem && <p className="mt-1 font-semibold text-region-other">{problem}</p>}
        </div>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
          {children}
          {offer && (
            <p className="ml-auto min-w-24 text-right text-price font-extrabold">
              {formatPrice(offer.priceCents * quantity, offer.product.currency)}
            </p>
          )}
        </div>
      </div>
    </li>
  )
}
