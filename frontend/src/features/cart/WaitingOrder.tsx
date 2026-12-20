import { Link } from 'react-router'
import type { Order } from '../../api/orders'
import { yellowButton } from '../../design/buttons'
import { formatTime } from '../../design/formatDate'

// Shown above the cart if its items are also in an order that isn't paid yet: for
// example, after pressing Back on the payment page.
export function WaitingOrder({ order }: { order: Order }) {
  return (
    <div role="status" className="mb-gutter flex flex-wrap items-center gap-4 bg-panel p-5">
      <div className="min-w-0 flex-1">
        <p className="font-semibold">Order {order.id} is waiting for your payment</p>
        <p className="mt-1 text-small text-fg-soft">
          Its keys are reserved for you until {formatTime(order.reservedUntil)}.
        </p>
      </div>
      <Link to={`/pay/${order.paymentId}`} className={yellowButton}>
        Pay for order {order.id}
      </Link>
    </div>
  )
}
