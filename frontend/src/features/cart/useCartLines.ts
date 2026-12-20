import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { fetchOffers, fetchOrders } from '../../api/orders'
import { useAuth } from '../auth/useAuth'
import { orderListKey } from '../orders/orderKeys'
import { cartLines, findWaitingOrder } from './cart'
import { useCart } from './cartStore'

export const offersKey = ['offers']

// The cart with the current prices and stock. lines is undefined while loading.
// waiting is an unpaid order with the same items, if there is one.
export function useCartLines(serverUp: boolean) {
  const cart = useCart()
  const ids = cart.map((item) => item.offerId)
  const { data, isError, refetch } = useQuery({
    queryKey: [...offersKey, ids],
    queryFn: ({ signal }) => fetchOffers(ids, signal),
    enabled: serverUp && ids.length > 0,
    placeholderData: keepPreviousData, // so the page doesn't blink when an item is removed
  })
  const { user } = useAuth(serverUp)
  const orders = useQuery({
    queryKey: orderListKey,
    queryFn: ({ signal }) => fetchOrders(signal),
    enabled: Boolean(user) && ids.length > 0,
  })
  const waiting = findWaitingOrder(cart, orders.data ?? [])
  const offers = cart.length === 0 ? [] : data
  return {
    lines: offers && cartLines(cart, offers, waiting),
    waiting,
    isError,
    retry: () => void refetch(),
  }
}
