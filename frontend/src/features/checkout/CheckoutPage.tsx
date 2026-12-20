import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { placeOrder } from '../../api/orders'
import { yellowButton } from '../../design/buttons'
import { LoadError } from '../../design/LoadError'
import { LoadingBox } from '../../design/LoadingBox'
import { CartLineRow } from '../cart/CartLineRow'
import { EmptyCart } from '../cart/EmptyCart'
import { OrderSummary } from '../cart/OrderSummary'
import { offersKey, useCartLines } from '../cart/useCartLines'
import { WaitingOrder } from '../cart/WaitingOrder'
import { CheckoutSteps } from './CheckoutSteps'

// The last look at the order. Placing it reserves the keys, and then the
// payment provider's page takes over.
export function CheckoutPage() {
  const { lines, waiting, isError, retry } = useCartLines(true)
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
      <CheckoutSteps current={2} />
      {waiting && <WaitingOrder order={waiting} />}
      <div className="flex flex-col gap-gutter lg:grid lg:grid-cols-with-panel lg:items-start">
        <div className="bg-row p-5">
          <div className="flex items-center justify-between gap-4">
            <h1 className="text-section font-extrabold">Review your order</h1>
            <Link to="/cart" className="text-small text-cta hover:underline">
              Change cart
            </Link>
          </div>
          <ul className="mt-5 flex flex-col gap-3">
            {lines.map((line) => (
              <CartLineRow key={line.offerId} line={line}>
                <p className="text-fg-muted">× {line.quantity}</p>
              </CartLineRow>
            ))}
          </ul>
        </div>
        <OrderSummary lines={lines}>
          <button
            type="button"
            onClick={() => {
              setPlacing(true)
              order.mutate(lines.map(({ offerId, quantity }) => ({ offerId, qty: quantity })))
            }}
            disabled={hasProblem || placing}
            className={`${yellowButton} w-full justify-center disabled:opacity-50`}
          >
            Continue to payment
          </button>
          {order.isError && (
            <p role="alert" className="mt-4 font-semibold text-region-other">
              {order.error.message}
            </p>
          )}
          <p className="mt-4 text-small text-fg-muted">
            Your keys are reserved for 15 minutes while you pay.
          </p>
        </OrderSummary>
      </div>
    </>
  )
}
