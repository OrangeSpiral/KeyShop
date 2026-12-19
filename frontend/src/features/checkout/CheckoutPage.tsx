import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { placeOrder } from '../../api/orders'
import { yellowButton } from '../../design/buttons'
import { formatPrice } from '../../design/formatPrice'
import { LoadError } from '../../design/LoadError'
import { LoadingBox } from '../../design/LoadingBox'
import { totalCents } from '../cart/cart'
import { CartLineRow } from '../cart/CartLineRow'
import { EmptyCart } from '../cart/EmptyCart'
import { offersKey, useCartLines } from '../cart/useCartLines'

// The last look at the order. Placing it reserves the keys, and then the
// payment provider's page takes over.
export function CheckoutPage() {
  const { lines, isError, retry } = useCartLines(true)
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  // Not order.isPending: that changes a moment after the click, and a fast second
  // click would place a second order.
  const [placing, setPlacing] = useState(false)
  const order = useMutation({
    mutationFn: placeOrder,
    onSuccess: ({ redirectUrl }) => navigate(redirectUrl),
    onError: () => {
      setPlacing(false)
      // Probably something sold out. With new numbers, the lines below show what.
      return queryClient.invalidateQueries({ queryKey: offersKey })
    },
  })

  if (!lines) {
    return isError ? <LoadError text="Couldn't load your order." onRetry={retry} /> : <LoadingBox />
  }
  if (lines.length === 0) return <EmptyCart />

  const hasProblem = lines.some((line) => line.problem)
  return (
    <>
      <h1 className="text-heading font-bold">Checkout</h1>
      <ul className="mt-6 flex flex-col gap-3">
        {lines.map((line) => (
          <CartLineRow key={line.offerId} line={line}>
            <p className="text-fg-muted">× {line.quantity}</p>
          </CartLineRow>
        ))}
      </ul>
      {order.isError && (
        <p role="alert" className="mt-6 font-semibold text-region-other">
          {order.error.message}
        </p>
      )}
      <div className="mt-6 flex flex-wrap items-center justify-end gap-x-6 gap-y-4">
        <Link to="/cart" className="text-cta hover:underline">
          Change cart
        </Link>
        <p>
          Total{' '}
          <span className="ml-2 text-price font-extrabold">{formatPrice(totalCents(lines), 'EUR')}</span>
        </p>
        <button
          type="button"
          onClick={() => {
            setPlacing(true)
            order.mutate(lines.map(({ offerId, quantity }) => ({ offerId, qty: quantity })))
          }}
          disabled={hasProblem || placing}
          className={`${yellowButton} disabled:opacity-50`}
        >
          Continue to payment
        </button>
      </div>
      <p className="mt-4 text-right text-small text-fg-muted">
        Your keys are reserved for 15 minutes while you pay.
      </p>
    </>
  )
}
