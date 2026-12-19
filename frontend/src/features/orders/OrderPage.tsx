import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'
import { isNotFound, retryUnlessNotFound } from '../../api/client'
import { fetchOrder, type Order, type OrderItem } from '../../api/orders'
import { yellowButton } from '../../design/buttons'
import { formatDate } from '../../design/formatDate'
import { formatPrice } from '../../design/formatPrice'
import { platformNames, regionColors, regionNames } from '../../design/labels'
import { LoadError } from '../../design/LoadError'
import { LoadingBox } from '../../design/LoadingBox'
import { KeyRow } from './KeyRow'
import { orderKey } from './orderKeys'
import { statusColors, statusNames } from './statusTexts'

// One order with its keys. This is also where you end up after paying.
export function OrderPage() {
  const { orderId = '' } = useParams()
  const { data, error, refetch } = useQuery({
    queryKey: orderKey(orderId),
    queryFn: ({ signal }) => fetchOrder(orderId, signal),
    retry: retryUnlessNotFound,
  })

  if (data) return <Details order={data} />
  if (isNotFound(error)) {
    return (
      <>
        <h1 className="text-heading font-bold">Order not found</h1>
        <Link to="/account/orders" className="mt-4 inline-block text-cta hover:underline">
          Your orders
        </Link>
      </>
    )
  }
  if (error) return <LoadError text="Couldn't load this order." onRetry={() => void refetch()} />
  return <LoadingBox />
}

function Details({ order }: { order: Order }) {
  return (
    <>
      <Link to="/account/orders" className="text-small text-fg-soft hover:text-fg hover:underline">
        Your orders
      </Link>
      <h1 className="mt-2 text-heading font-bold">Order {order.id}</h1>
      <p className="mt-2">
        <span className={`font-semibold ${statusColors[order.status]}`}>{statusNames[order.status]}</span>
        {' · '}
        {formatDate(order.createdAt)}
      </p>
      <NextStep order={order} />
      <ul className="mt-6 flex flex-col gap-3">
        {order.items.map((item) => (
          <ItemRow key={item.offerId} item={item} currency={order.currency} />
        ))}
      </ul>
      <p className="mt-6 text-right">
        Total{' '}
        <span className="ml-2 text-price font-extrabold">
          {formatPrice(order.totalCents, order.currency)}
        </span>
      </p>
    </>
  )
}

// What the buyer can do now.
function NextStep({ order }: { order: Order }) {
  if (order.status === 'paid') return <p className="mt-4">Thank you! Your keys are below.</p>
  if (order.status === 'pending') {
    return (
      <Link to={`/pay/${order.paymentId}`} className={`${yellowButton} mt-4`}>
        Continue to payment
      </Link>
    )
  }
  return (
    <>
      <p className="mt-4">
        {order.status === 'failed'
          ? 'The payment was declined, so nothing was charged.'
          : 'This order was not paid in time, so nothing was charged.'}
      </p>
      <Link to="/cart" className={`${yellowButton} mt-4`}>
        Back to your cart
      </Link>
    </>
  )
}

function ItemRow({ item, currency }: { item: OrderItem; currency: string }) {
  return (
    <li className="bg-surface p-4">
      <div className="flex items-start justify-between gap-4">
        <div className="min-w-0">
          <p className="font-semibold">{item.title}</p>
          <p className={`mt-1 text-small ${regionColors[item.region]}`}>
            {platformNames[item.platform]} · {regionNames[item.region]}
          </p>
        </div>
        <p className="font-semibold whitespace-nowrap">
          {item.quantity} × {formatPrice(item.unitPriceCents, currency)}
        </p>
      </div>
      {item.keys && (
        <ul className="mt-4 flex flex-col gap-2">
          {item.keys.map((code) => (
            <KeyRow key={code} code={code} />
          ))}
        </ul>
      )}
    </li>
  )
}
