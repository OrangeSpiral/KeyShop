import { expect, test } from 'vitest'
import { formatPrice } from './formatPrice'

test.each([
  [3499, '€34.99'],
  [500, '€5.00'],
  [5, '€0.05'],
  [123456, '€1,234.56'],
])('formatPrice(%i) is %s', (cents, want) => {
  expect(formatPrice(cents, 'EUR')).toBe(want)
})
