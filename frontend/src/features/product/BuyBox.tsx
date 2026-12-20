import { useNavigate } from 'react-router'
import type { Offer } from '../../api/products'
import { outlineButton, yellowButton } from '../../design/buttons'
import { EndsIn, OldPrice } from '../../design/DealInfo'
import { formatPrice } from '../../design/formatPrice'
import { Icon } from '../../design/Icon'
import { isRunning, useNow } from '../../design/useNow'
import { MAX_ITEMS } from '../cart/cart'
import { addToCart, useCart } from '../cart/cartStore'

// The panel with the cheapest offer. offers: cheapest first, as the API sends them.
export function BuyBox({ offers }: { offers: Offer[] }) {
  const available = offers.filter((offer) => offer.stock > 0)
  if (available.length === 0) {
    return (
      <p className="bg-panel p-5 font-semibold">
        {offers.length === 0 ? 'Nobody is selling this right now.' : 'Sold out'}
      </p>
    )
  }
  const [best, ...others] = available
  return (
    <div className="bg-panel p-5">
      <p className="text-meta font-extrabold text-cta uppercase">Best price</p>
      <div className="mt-4">
        <Price offer={best} />
      </div>
      <p className="mt-1 text-small text-fg-soft">Sold by {best.seller.name}</p>
      <BuyButtons offer={best} />
      {others.length > 0 && (
        <a
          href="#offers"
          className="mt-5 block border-t border-line pt-4 text-center text-small text-cta hover:underline"
        >
          +{others.length} {others.length === 1 ? 'offer' : 'offers'} from{' '}
          {formatPrice(others[0].priceCents, others[0].currency)}
        </a>
      )}
    </div>
  )
}

// The price, with the discount if the offer has one.
function Price({ offer }: { offer: Offer }) {
  const now = useNow()
  const deal = offer.deal && isRunning(offer.deal, now) ? offer.deal : undefined
  return (
    <>
      {deal && <OldPrice deal={deal} currency={offer.currency} />}
      <p className="text-heading font-extrabold">{formatPrice(offer.priceCents, offer.currency)}</p>
      {deal && <EndsIn deal={deal} now={now} />}
    </>
  )
}

function BuyButtons({ offer }: { offer: Offer }) {
  const navigate = useNavigate()
  const cart = useCart()
  const inCart = cart.some((item) => item.offerId === offer.id)
  if (!inCart && cart.length >= MAX_ITEMS) return <p className="mt-5 font-semibold">Your cart is full</p>
  return (
    <div className="mt-5 flex gap-3">
      <button
        type="button"
        onClick={() => {
          addToCart(offer.id) // does nothing if it is in the cart already
          void navigate('/cart')
        }}
        className={`${yellowButton} flex-1 justify-center`}
      >
        Buy now
      </button>
      <button
        type="button"
        onClick={() => addToCart(offer.id)}
        disabled={inCart}
        aria-label={inCart ? 'In your cart' : 'Add to cart'}
        className={`${outlineButton} gap-1 disabled:opacity-50`}
      >
        {inCart ? '✓' : '+'}
        <Icon name="cart" />
      </button>
    </div>
  )
}
