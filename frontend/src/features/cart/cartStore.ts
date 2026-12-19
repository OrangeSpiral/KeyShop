import { useSyncExternalStore } from 'react'
import { MAX_ITEMS, parseCart, type CartItem } from './cart'

// The cart lives in the browser (localStorage), so it survives a reload and
// signing in. The server only sees it at checkout.
const STORAGE_KEY = 'cart'

let items = parseCart(localStorage.getItem(STORAGE_KEY))
const listeners = new Set<() => void>()

function save(newItems: CartItem[]) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(newItems))
  show(newItems)
}

function show(newItems: CartItem[]) {
  items = newItems
  listeners.forEach((listener) => listener())
}

// The browser sends this event when another tab changes the storage.
window.addEventListener('storage', () => show(parseCart(localStorage.getItem(STORAGE_KEY))))

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

// The cart's items. A component that uses this is drawn again when they change.
export const useCart = () => useSyncExternalStore(subscribe, () => items)

export function addToCart(offerId: number) {
  if (items.length >= MAX_ITEMS || items.some((item) => item.offerId === offerId)) return
  save([...items, { offerId, quantity: 1 }])
}

export function setQuantity(offerId: number, quantity: number) {
  save(items.map((item) => (item.offerId === offerId ? { offerId, quantity } : item)))
}

export function removeFromCart(offerIds: number[]) {
  save(items.filter((item) => !offerIds.includes(item.offerId)))
}
