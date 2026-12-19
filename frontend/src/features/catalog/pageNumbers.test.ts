import { expect, it } from 'vitest'
import { pageNumbers } from './pageNumbers'

it.each([
  [1, 1, [1]],
  [1, 3, [1, 2, 3]],
  [1, 13, [1, 2, 'gap', 13]],
  [7, 13, [1, 'gap', 6, 7, 8, 'gap', 13]],
  [13, 13, [1, 'gap', 12, 13]],
])('page %i of %i', (current, last, want) => {
  expect(pageNumbers(current, last)).toEqual(want)
})
