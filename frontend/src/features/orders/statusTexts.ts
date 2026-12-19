import type { OrderStatus } from '../../api/orders'

export const statusNames: Record<OrderStatus, string> = {
  pending: 'Waiting for payment',
  paid: 'Paid',
  failed: 'Payment declined',
  expired: 'Expired',
}

export const statusColors: Record<OrderStatus, string> = {
  pending: 'text-cta',
  paid: 'text-positive',
  failed: 'text-region-other',
  expired: 'text-fg-muted',
}
