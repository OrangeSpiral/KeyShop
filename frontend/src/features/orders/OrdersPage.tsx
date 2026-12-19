import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { fetchOrders, type Order } from '../../api/orders'
import { yellowButton } from '../../design/buttons'
import { formatDate } from '../../design/formatDate'
import { formatPrice } from '../../design/formatPrice'
import { LoadError } from '../../design/LoadError'
import { LoadingBox } from '../../design/LoadingBox'
import { ordersKey } from './orderKeys'
import { statusColors, statusNames } from './statusTexts'

export function OrdersPage() {
  const { data, isError, refetch } = useQuery({
    queryKey: [...ordersKey, 'list'],
    queryFn: ({ signal }) => fetchOrders(signal),
  })

  if (!data) {
    return isError ? (
      <LoadError text="Couldn't load your orders." onRetry={() => void refetch()} />
    ) : (
      <LoadingBox />
    )
  }
  return (
    <>
      <h1 className="text-heading font-bold">Your orders</h1>
      {data.length === 0 ? (
        <div className="mt-6 bg-surface p-5">
          <p>You haven't ordered anything yet.</p>
          <Link to="/store" className={`${yellowButton} mt-4`}>
            Go to the store
          </Link>
        </div>
      ) : (
        <ul className="mt-6 flex flex-col gap-3">
          {data.map((order) => (
            <OrderRow key={order.id} order={order} />
          ))}
        </ul>
      )}
    </>
  )
}

function OrderRow({ order }: { order: Order }) {
  return (
    <li className="flex flex-col gap-3 bg-surface p-4 sm:flex-row sm:items-center sm:gap-6">
      <div className="min-w-0 flex-1">
        <Link to={`/account/orders/${order.id}`} className="font-semibold hover:text-cta">
          Order {order.id}
        </Link>
        <p className="mt-1 text-small text-fg-muted">{formatDate(order.createdAt)}</p>
        <p className="mt-1 text-small">
          {order.items.map((item) => `${item.quantity} × ${item.title}`).join(', ')}
        </p>
      </div>
      <div>
        <p className={`font-semibold ${statusColors[order.status]}`}>{statusNames[order.status]}</p>
        {order.status === 'pending' && (
          <Link to={`/pay/${order.paymentId}`} className="text-small hover:underline">
            Continue to payment
          </Link>
        )}
      </div>
      <p className="text-price font-extrabold">{formatPrice(order.totalCents, order.currency)}</p>
    </li>
  )
}
