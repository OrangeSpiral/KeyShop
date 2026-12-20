import { Link } from 'react-router'
import { yellowButton } from '../../design/buttons'
import { Icon } from '../../design/Icon'
import { LoadError } from '../../design/LoadError'
import { LoadingBox } from '../../design/LoadingBox'
import { CheckoutSteps } from '../checkout/CheckoutSteps'
import { MAX_QUANTITY, type CartLine } from './cart'
import { CartLineRow } from './CartLineRow'
import { removeFromCart, setQuantity } from './cartStore'
import { EmptyCart } from './EmptyCart'
import { OrderSummary } from './OrderSummary'
import { useCartLines } from './useCartLines'
import { WaitingOrder } from './WaitingOrder'

export function CartPage({ serverUp }: { serverUp: boolean }) {
  const { lines, waiting, isError, retry } = useCartLines(serverUp)

  if (!lines) {
    return isError ? <LoadError text="Couldn't load your cart." onRetry={retry} /> : <LoadingBox />
  }
  if (lines.length === 0) return <EmptyCart />

  const hasProblem = lines.some((line) => line.problem)
  const wideButton = `${yellowButton} w-full justify-center`
  return (
    <>
      <CheckoutSteps current={1} />
      {waiting && <WaitingOrder order={waiting} />}
      <div className="flex flex-col gap-gutter lg:grid lg:grid-cols-with-panel lg:items-start">
        <div className="bg-row p-5">
          <h1 className="text-section font-extrabold">My cart</h1>
          <ul className="mt-5 flex flex-col gap-3">
            {lines.map((line) => (
              <CartLineRow key={line.offerId} line={line}>
                <QuantityButtons line={line} />
                <button
                  type="button"
                  onClick={() => removeFromCart([line.offerId])}
                  aria-label={`Remove ${line.offer?.product.title ?? 'this item'}`}
                  className="p-2 text-fg-muted hover:text-fg"
                >
                  <Icon name="trash" />
                </button>
              </CartLineRow>
            ))}
          </ul>
        </div>
        <OrderSummary lines={lines}>
          {hasProblem ? (
            <>
              <button type="button" disabled className={`${wideButton} opacity-50`}>
                Proceed to checkout
              </button>
              <p role="alert" className="mt-4 font-semibold text-region-other">
                {waiting
                  ? `Pay for order ${waiting.id}, or remove the marked items.`
                  : 'Change or remove the marked items first.'}
              </p>
            </>
          ) : (
            <Link to="/checkout" className={wideButton}>
              Proceed to checkout
            </Link>
          )}
        </OrderSummary>
      </div>
    </>
  )
}

function QuantityButtons({ line }: { line: CartLine }) {
  const { offer, offerId, quantity } = line
  if (!offer || offer.stock === 0) return null
  const most = Math.min(offer.stock, MAX_QUANTITY)
  const button = 'size-8 font-extrabold hover:text-cta disabled:opacity-30'
  return (
    <div role="group" aria-label={`Quantity of ${offer.product.title}`} className="flex items-center">
      <button
        type="button"
        aria-label="One less"
        disabled={quantity === 1}
        // If there are fewer keys left than we want, this goes straight to what is left.
        onClick={() => setQuantity(offerId, Math.min(quantity - 1, most))}
        className={button}
      >
        −
      </button>
      <span aria-live="polite" className="min-w-6 text-center font-semibold">
        {quantity}
      </span>
      <button
        type="button"
        aria-label="One more"
        disabled={quantity >= most}
        onClick={() => setQuantity(offerId, quantity + 1)}
        className={button}
      >
        +
      </button>
    </div>
  )
}
