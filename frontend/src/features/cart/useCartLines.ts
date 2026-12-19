import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { fetchOffers } from '../../api/orders'
import { cartLines } from './cart'
import { useCart } from './cartStore'

export const offersKey = ['offers']

// The cart with the current prices and stock. lines is undefined while loading.
export function useCartLines(serverUp: boolean) {
  const cart = useCart()
  const ids = cart.map((item) => item.offerId)
  const { data, isError, refetch } = useQuery({
    queryKey: [...offersKey, ids],
    queryFn: ({ signal }) => fetchOffers(ids, signal),
    enabled: serverUp && ids.length > 0,
    placeholderData: keepPreviousData, // so the page doesn't blink when an item is removed
  })
  const offers = cart.length === 0 ? [] : data
  return {
    lines: offers && cartLines(cart, offers),
    isError,
    retry: () => void refetch(),
  }
}
