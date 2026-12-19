import type { Offer } from '../../api/products'
import { formatPrice } from '../../design/formatPrice'
import { AddToCartButton } from '../cart/AddToCartButton'

// Who sells the product and for how much. The API sorts them, cheapest first.
export function OffersTable({ offers }: { offers: Offer[] }) {
  return (
    <table className="mt-4 w-full bg-surface text-left">
      <thead className="text-small text-fg-muted">
        <tr className="border-b border-line">
          <th className="px-2 py-4 sm:px-4 font-semibold">Seller</th>
          <th className="hidden px-2 py-4 sm:px-4 font-semibold sm:table-cell">Rating</th>
          <th className="hidden px-2 py-4 sm:px-4 font-semibold sm:table-cell">Sales</th>
          <th className="px-2 py-4 sm:px-4 text-right font-semibold">Price</th>
          <th className="px-2 py-4 sm:px-4">
            <span className="sr-only">Buy</span>
          </th>
        </tr>
      </thead>
      <tbody className="divide-y divide-line">
        {offers.map((offer) => (
          <tr key={offer.id}>
            <td className="px-2 py-4 sm:px-4 font-semibold">{offer.seller.name}</td>
            <td className="hidden px-2 py-4 sm:px-4 whitespace-nowrap sm:table-cell">
              {offer.seller.rating.toFixed(1)} / 5
            </td>
            <td className="hidden px-2 py-4 sm:px-4 sm:table-cell">
              {offer.seller.salesCount.toLocaleString('en-GB')}
            </td>
            <td className="px-2 py-4 sm:px-4 text-right font-extrabold sm:text-price">
              {formatPrice(offer.priceCents, offer.currency)}
            </td>
            <td className="px-2 py-4 sm:px-4 text-right whitespace-nowrap">
              <AddToCartButton offer={offer} />
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
