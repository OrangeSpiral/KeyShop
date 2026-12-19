import { describe, expect, it } from 'vitest'
import { moveSelection } from './moveSelection'

describe('moveSelection', () => {
  it.each([
    ['down from the text', undefined, 1, 'a'],
    ['down', 'a', 1, 'b'],
    ['down from the last', 'c', 1, undefined],
    ['up from the text', undefined, -1, 'c'],
    ['up from the first', 'a', -1, undefined],
    ['down from one that is no longer there', 'gone', 1, 'a'],
  ] as const)('%s', (_, selected, step, want) => {
    expect(moveSelection(['a', 'b', 'c'], selected, step)).toBe(want)
  })

  it('has nothing to select in an empty list', () => {
    expect(moveSelection([], undefined, 1)).toBeUndefined()
  })
})
