import { Link } from 'react-router'
import { yellowButton } from '../../design/buttons'
import { formatPrice } from '../../design/formatPrice'
import { LoadError } from '../../design/LoadError'
import { LoadingBox } from '../../design/LoadingBox'
import { MAX_QUANTITY, totalCents, type CartLine } from './cart'
import { CartLineRow } from './CartLineRow'
import { removeFromCart, setQuantity } from './cartStore'
import { EmptyCart } from './EmptyCart'
import { useCartLines } from './useCartLines'

export function CartPage({ serverUp }: { serverUp: boolean }) {
  const { lines, isError, retry } = useCartLines(serverUp)

  if (!lines) {
    return isError ? <LoadError text="Couldn't load your cart." onRetry={retry} /> : <LoadingBox />
  }
  if (lines.length === 0) return <EmptyCart />

  const hasProblem = lines.some((line) => line.problem)
  return (
    <>
      <h1 className="text-heading font-bold">Your cart</h1>
      <ul className="mt-6 flex flex-col gap-3">
        {lines.map((line) => (
          <CartLineRow key={line.offerId} line={line}>
            <QuantitySelect line={line} />
            <button
              type="button"
              onClick={() => removeFromCart([line.offerId])}
              aria-label={`Remove ${line.offer?.product.title ?? 'this item'}`}
              className="text-small text-fg-muted hover:text-fg hover:underline"
            >
              Remove
            </button>
          </CartLineRow>
        ))}
      </ul>
      <div className="mt-6 flex flex-wrap items-center justify-end gap-x-6 gap-y-4">
        {hasProblem && (
          <p role="alert" className="font-semibold text-region-other">
            Change or remove the marked items first.
          </p>
        )}
        <p>
          Total{' '}
          <span className="ml-2 text-price font-extrabold">{formatPrice(totalCents(lines), 'EUR')}</span>
        </p>
        {hasProblem ? (
          <button type="button" disabled className={`${yellowButton} opacity-50`}>
            Checkout
          </button>
        ) : (
          <Link to="/checkout" className={yellowButton}>
            Checkout
          </Link>
        )}
      </div>
    </>
  )
}

function QuantitySelect({ line }: { line: CartLine }) {
  if (!line.offer || line.offer.stock === 0) return null
  const most = Math.min(line.offer.stock, MAX_QUANTITY)
  // If there are fewer keys left than we want, our number must still be in the list.
  const options = Array.from({ length: Math.max(most, line.quantity) }, (_, i) => i + 1)
  return (
    <select
      aria-label={`Quantity of ${line.offer.product.title}`}
      value={line.quantity}
      onChange={(event) => setQuantity(line.offerId, Number(event.target.value))}
      className="h-control bg-surface-raised px-3 font-semibold"
    >
      {options.map((n) => (
        <option key={n} value={n} disabled={n > most}>
          {n}
        </option>
      ))}
    </select>
  )
}
