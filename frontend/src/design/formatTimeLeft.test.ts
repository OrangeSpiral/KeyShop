import { describe, expect, it } from 'vitest'
import { formatTimeLeft } from './formatTimeLeft'

const [second, minute, hour, day] = [1000, 60_000, 3_600_000, 86_400_000]

describe('formatTimeLeft', () => {
  it.each([
    [0, '00:00:00'],
    [-5 * second, '00:00:00'],
    [999, '00:00:00'],
    [9 * second, '00:00:09'],
    [day - second, '23:59:59'],
    [day, '1d 00:00:00'],
    [3 * day + 4 * hour + 5 * minute + 6 * second, '3d 04:05:06'],
    [120 * day, '120d 00:00:00'],
  ])('%d ms → %s', (ms, want) => {
    expect(formatTimeLeft(ms)).toBe(want)
  })
})
