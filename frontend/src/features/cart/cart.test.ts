import { describe, expect, it } from 'vitest'
import type { CartOffer } from '../../api/orders'
import { cartLines, parseCart, totalCents } from './cart'

const offer = (id: number, stock: number): CartOffer => ({
  id,
  stock,
  sellerName: 'A',
  priceCents: 250,
  product: {
    id: 1,
    slug: 'game',
    title: 'Game',
    platform: 'steam',
    region: 'global',
    type: 'game',
    coverUrl: '/c/1',
    minPriceCents: 250,
    currency: 'EUR',
    offersCount: 1,
  },
})

describe('parseCart', () => {
  it('reads a stored cart', () => {
    const cart = [{ offerId: 7, quantity: 2 }]
    expect(parseCart(JSON.stringify(cart))).toEqual(cart)
  })

  it('is empty without a usable cart', () => {
    for (const text of [null, '', 'x', 'null', '{}', '5', '[null, 1, "a", {}]']) {
      expect(parseCart(text)).toEqual([])
    }
  })

  it('drops bad items and keeps the good ones', () => {
    const stored = [
      { offerId: 1, quantity: 0 },
      { offerId: 2, quantity: 11 },
      { offerId: 3, quantity: 1.5 },
      { offerId: '4', quantity: 1 },
      { offerId: 5, quantity: 10 },
      { offerId: 5, quantity: 1 }, // twice
    ]
    expect(parseCart(JSON.stringify(stored))).toEqual([{ offerId: 5, quantity: 10 }])
  })

  it('has at most 20 items', () => {
    const stored = Array.from({ length: 30 }, (_, i) => ({ offerId: i, quantity: 1 }))
    expect(parseCart(JSON.stringify(stored))).toHaveLength(20)
  })
})

describe('cartLines', () => {
  it('says what is wrong with each line', () => {
    const cart = [1, 2, 3, 4].map((offerId) => ({ offerId, quantity: 2 }))
    const lines = cartLines(cart, [offer(3, 1), offer(2, 0), offer(1, 2)])
    expect(lines.map((line) => line.problem)).toEqual([
      undefined,
      'Sold out.',
      'Only 1 left.',
      'This is no longer for sale.',
    ])
    expect(lines.map((line) => line.offer?.id)).toEqual([1, 2, 3, undefined])
  })

  it('adds up quantity × price', () => {
    const cart = [
      { offerId: 1, quantity: 3 },
      { offerId: 2, quantity: 1 },
      { offerId: 9, quantity: 5 }, // not for sale, so it has no price
    ]
    expect(totalCents(cartLines(cart, [offer(1, 5), offer(2, 5)]))).toBe(1000)
  })
})
