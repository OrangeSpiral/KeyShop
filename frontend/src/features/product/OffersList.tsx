import type { Offer } from '../../api/products'
import { OldPrice } from '../../design/DealInfo'
import { formatPrice } from '../../design/formatPrice'
import { AddToCartButton } from '../cart/AddToCartButton'

// Who sells the product and for how much. The API sorts them, cheapest first.
export function OffersList({ offers }: { offers: Offer[] }) {
  return (
    <ul className="mt-4 flex flex-col gap-2">
      {offers.map((offer) => (
        <li key={offer.id} className="flex flex-wrap items-center gap-4 bg-row p-5">
          <span
            aria-hidden="true"
            className="flex size-10 items-center justify-center rounded-full bg-violet font-extrabold"
          >
            {offer.seller.name.charAt(0)}
          </span>
          <div className="min-w-0 flex-1">
            <p className="font-semibold">{offer.seller.name}</p>
            <p className="mt-1 text-small text-fg-muted">
              <span aria-hidden="true" className="text-cta">
                ★
              </span>{' '}
              <strong className="text-fg">{offer.seller.rating.toFixed(1)}</strong> / 5 ·{' '}
              {offer.seller.salesCount.toLocaleString('en-GB')} sales
            </p>
          </div>
          {/* On a phone, these two go to a row of their own. */}
          <div className="flex w-full items-center justify-between gap-4 sm:w-auto">
            <div>
              {offer.deal && <OldPrice deal={offer.deal} currency={offer.currency} />}
              <p className="text-price font-extrabold">{formatPrice(offer.priceCents, offer.currency)}</p>
            </div>
            <AddToCartButton offer={offer} />
          </div>
        </li>
      ))}
    </ul>
  )
}
