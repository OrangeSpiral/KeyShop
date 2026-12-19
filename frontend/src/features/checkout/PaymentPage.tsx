import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Navigate, useNavigate, useParams } from 'react-router'
import { isNotFound, retryUnlessNotFound } from '../../api/client'
import { confirmPayment, fetchPayment, type Payment } from '../../api/orders'
import { outlineButton, yellowButton } from '../../design/buttons'
import { formatPrice } from '../../design/formatPrice'
import { LoadError } from '../../design/LoadError'
import { LoadingBox } from '../../design/LoadingBox'
import { removeFromCart } from '../cart/cartStore'
import { orderKey, ordersKey } from '../orders/orderKeys'
import { CheckoutSteps } from './CheckoutSteps'

// Plays the part of a payment provider's website.
export function PaymentPage() {
  const { paymentId = '' } = useParams()
  const { data, error, refetch } = useQuery({
    queryKey: [...ordersKey, 'payment', paymentId],
    queryFn: ({ signal }) => fetchPayment(paymentId, signal),
    retry: retryUnlessNotFound,
  })

  if (data) return <PayOrDecline payment={data} onError={() => void refetch()} />
  if (isNotFound(error)) return <h1 className="text-heading font-bold">Payment not found</h1>
  if (error) return <LoadError text="Couldn't load this payment." onRetry={() => void refetch()} />
  return <LoadingBox />
}

function PayOrDecline({ payment, onError }: { payment: Payment; onError: () => void }) {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const orderPath = `/account/orders/${payment.orderId}`
  const confirm = useMutation({
    mutationFn: (outcome: 'success' | 'decline') => confirmPayment(payment.id, outcome),
    onSuccess: (order) => {
      // Only what was bought. After a decline, everything stays in the cart.
      if (order.status === 'paid') removeFromCart(order.items.map((item) => item.offerId))
      queryClient.setQueryData(orderKey(order.id), order)
      // replace: Back shouldn't return to a payment that is done.
      return navigate(orderPath, { replace: true })
    },
    onError, // loads the payment again, because it may have expired
  })

  // Already paid, declined or expired.
  if (payment.status !== 'pending') return <Navigate to={orderPath} replace />

  return (
    <>
      <CheckoutSteps current={3} />
      <div className="mx-auto max-w-md bg-row p-6 md:p-10">
        <h1 className="text-heading font-bold">Simulated payment</h1>
        <p className="mt-4 text-fg-muted">
          This is a demo. No money moves, and you don't have to enter anything.
        </p>
        <p className="mt-6 text-small text-fg-muted">Order {payment.orderId}</p>
        <p className="mt-2 text-price font-extrabold">
          {formatPrice(payment.amountCents, payment.currency)}
        </p>
        <p className="mt-4 text-small">Your keys are reserved until {formatTime(payment.reservedUntil)}.</p>
        <div className="mt-6 flex gap-3">
          <button
            type="button"
            onClick={() => confirm.mutate('success')}
            disabled={confirm.isPending}
            className={`${yellowButton} disabled:opacity-50`}
          >
            Pay
          </button>
          <button
            type="button"
            onClick={() => confirm.mutate('decline')}
            disabled={confirm.isPending}
            className={`${outlineButton} disabled:opacity-50`}
          >
            Decline
          </button>
        </div>
        {confirm.isError && (
          <p role="alert" className="mt-4 font-semibold text-region-other">
            {confirm.error.message}
          </p>
        )}
      </div>
    </>
  )
}

// In the visitor's own time zone: "14:05".
function formatTime(time: string): string {
  return new Date(time).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })
}
