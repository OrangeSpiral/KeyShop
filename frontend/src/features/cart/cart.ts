import type { CartOffer, Order } from '../../api/orders'

export type CartItem = { offerId: number; quantity: number }

// The same limits as the API (backend/internal/checkout/http.go).
export const MAX_ITEMS = 20
export const MAX_QUANTITY = 10

// Reads the cart from the browser's storage. Anyone can change what is in there,
// so everything that isn't a valid item is dropped.
export function parseCart(text: string | null): CartItem[] {
  let stored: unknown
  try {
    stored = JSON.parse(text ?? '[]')
  } catch {
    return []
  }
  if (!Array.isArray(stored)) return []
  const items: CartItem[] = []
  for (const value of stored) {
    const isNew = isCartItem(value) && !items.some((item) => item.offerId === value.offerId)
    if (isNew && items.length < MAX_ITEMS) items.push(value)
  }
  return items
}

function isCartItem(value: unknown): value is CartItem {
  if (typeof value !== 'object' || value === null) return false
  if (!('offerId' in value) || !('quantity' in value)) return false
  const { offerId, quantity } = value
  return (
    Number.isSafeInteger(offerId) &&
    typeof quantity === 'number' &&
    Number.isInteger(quantity) &&
    quantity >= 1 &&
    quantity <= MAX_QUANTITY
  )
}

// One line of the cart page. offer is missing if it isn't for sale any more.
// problem says why this line can't be bought.
export type CartLine = CartItem & { offer?: CartOffer; problem?: string }

const hasOffer = (order: Order, offerId: number) => order.items.some((item) => item.offerId === offerId)

// The newest order that isn't paid yet and has something from the cart in it.
// orders: newest first, as the API sends them.
export function findWaitingOrder(cart: CartItem[], orders: Order[]): Order | undefined {
  return orders.find(
    (order) => order.status === 'pending' && cart.some((item) => hasOffer(order, item.offerId)),
  )
}

// Puts the cart next to what the API says about its offers now.
export function cartLines(cart: CartItem[], offers: CartOffer[], waiting?: Order): CartLine[] {
  return cart.map((item) => {
    const offer = offers.find((o) => o.id === item.offerId)
    return { ...item, offer, problem: findProblem(item.quantity, offer, waiting) }
  })
}

function findProblem(quantity: number, offer?: CartOffer, waiting?: Order): string | undefined {
  if (!offer) return 'This is no longer for sale.'
  // The missing keys may be the ones this buyer has reserved.
  if (offer.stock < quantity && waiting && hasOffer(waiting, offer.id)) {
    return `Reserved for you in order ${waiting.id}.`
  }
  if (offer.stock === 0) return 'Sold out.'
  if (offer.stock < quantity) return `Only ${offer.stock} left.`
  return undefined
}

export function totalCents(lines: CartLine[]): number {
  return lines.reduce((sum, line) => sum + line.quantity * (line.offer?.priceCents ?? 0), 0)
}
