import { expect, it } from 'vitest'
import { formatDate } from './formatDate'

it('writes out a date from the API', () => {
  expect(formatDate('2022-02-25')).toBe('25 February 2022')
  expect(formatDate('2024-01-01')).toBe('1 January 2024')
})
