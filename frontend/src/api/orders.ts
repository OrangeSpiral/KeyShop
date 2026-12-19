import { getJSON, postJSON } from './client'
import type { Platform, Product, Region } from './products'

// An offer in the cart, as it is now.
export type CartOffer = {
  id: number
  product: Product
  sellerName: string
  priceCents: number
  stock: number // keys that can be bought now
}

export type OrderStatus = 'pending' | 'paid' | 'failed' | 'expired'

export type OrderItem = {
  offerId: number
  title: string
  platform: Platform
  region: Region
  unitPriceCents: number
  quantity: number
  keys?: string[] // only in a single paid order, not in the list
}

export type Order = {
  id: number
  status: OrderStatus
  totalCents: number
  currency: string
  createdAt: string
  reservedUntil: string // pay before this
  paymentId: number
  items: OrderItem[]
}

export type Payment = {
  id: number
  orderId: number
  status: OrderStatus
  amountCents: number
  currency: string
  reservedUntil: string
}

// Offers that aren't for sale any more are missing from the answer.
export async function fetchOffers(ids: number[], signal?: AbortSignal): Promise<CartOffer[]> {
  return (await getJSON<{ items: CartOffer[] }>(`/api/offers?ids=${ids.join(',')}`, signal)).items
}

// Sends no prices: the API uses its own.
export const placeOrder = (items: { offerId: number; qty: number }[]) =>
  postJSON<{ paymentId: number; redirectUrl: string }>('/api/checkout', { items })

export const fetchPayment = (id: string, signal?: AbortSignal) =>
  getJSON<Payment>(`/api/payments/${encodeURIComponent(id)}`, signal)

export const confirmPayment = (id: number, outcome: 'success' | 'decline') =>
  postJSON<Order>(`/api/payments/fake/${id}/confirm`, { outcome })

export const fetchOrders = async (signal?: AbortSignal) =>
  (await getJSON<{ items: Order[] }>('/api/orders', signal)).items

export const fetchOrder = (id: string, signal?: AbortSignal) =>
  getJSON<Order>(`/api/orders/${encodeURIComponent(id)}`, signal)
