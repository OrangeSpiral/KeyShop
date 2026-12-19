import { describe, expect, it } from 'vitest'
import { parsePriceInput, parseStoreQuery, toQueryString } from './storeQuery'

const parse = (search: string) => parseStoreQuery(new URLSearchParams(search))
const defaults = {
  platforms: [],
  regions: [],
  types: [],
  genres: [],
  priceMin: undefined,
  priceMax: undefined,
  sort: 'newest',
  page: 1,
}

describe('parseStoreQuery', () => {
  it('uses the defaults for an empty URL', () => {
    expect(parse('')).toEqual(defaults)
  })

  it('reads every parameter', () => {
    const search =
      'platform=steam&platform=xbox&region=eu&type=dlc&genre=rpg&price_min=5&price_max=20&sort=price_asc&page=3'
    expect(parse(search)).toEqual({
      platforms: ['steam', 'xbox'],
      regions: ['eu'],
      types: ['dlc'],
      genres: ['rpg'],
      priceMin: 5,
      priceMax: 20,
      sort: 'price_asc',
      page: 3,
    })
  })

  it.each([
    'platform=sega',
    'platform=toString', // exists on every object, but is not a platform
    'region=',
    'sort=popular',
    'price_min=-1',
    'price_min=9.99',
    'price_max=cheap',
    'price_max=1000000',
    'page=0',
    'page=two',
    'page=10001',
  ])('ignores %s', (search) => {
    expect(parse(search)).toEqual(defaults)
  })

  it('keeps the valid values next to an invalid one, and drops duplicates', () => {
    expect(parse('platform=sega&platform=xbox&platform=xbox').platforms).toEqual(['xbox'])
  })
})

describe('toQueryString', () => {
  it('leaves out the defaults', () => {
    expect(toQueryString(parse('sort=newest&page=1'))).toBe('')
  })

  it.each([
    'platform=steam&platform=xbox&region=eu&type=dlc&genre=rpg&price_min=5&price_max=20&sort=price_asc&page=3',
    'price_min=0',
  ])('gives back the same URL: %s', (search) => {
    expect(toQueryString(parse(search))).toBe(search)
  })
})

describe('parsePriceInput', () => {
  it.each([
    ['', undefined],
    ['20', 20],
    ['9.99', 10],
    ['0', 0],
    ['-5', undefined],
    ['abc', undefined],
  ])('reads "%s" as %s', (text, want) => {
    expect(parsePriceInput(text)).toBe(want)
  })
})
