import { describe, expect, it } from 'vitest'
import {
  hasFilters,
  parsePriceInput,
  parseStoreQuery,
  storeUrl,
  toQueryString,
  withoutFilters,
} from './storeQuery'

const parse = (search: string) => parseStoreQuery(new URLSearchParams(search))
const defaults = {
  q: '',
  platforms: [],
  regions: [],
  types: [],
  genres: [],
  priceMin: undefined,
  priceMax: undefined,
  sort: 'popular',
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
      q: '',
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
    'sort=best',
    'sort=relevance', // needs a search
    'q=',
    'q=+',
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

  it('reads a search, sorted by best match unless the URL says otherwise', () => {
    expect(parse('q=+elden+ring+')).toEqual({ ...defaults, q: 'elden ring', sort: 'relevance' })
    expect(parse('q=elden&sort=newest').sort).toBe('newest')
  })

  it('cuts off a search that is longer than the API allows', () => {
    expect(parse(`q=${'a'.repeat(150)}`).q).toHaveLength(100)
  })

  it('keeps the valid values next to an invalid one, and drops duplicates', () => {
    expect(parse('platform=sega&platform=xbox&platform=xbox').platforms).toEqual(['xbox'])
  })
})

describe('toQueryString', () => {
  it('leaves out the defaults', () => {
    expect(toQueryString(parse('sort=popular&page=1'))).toBe('')
  })

  it.each([
    'platform=steam&platform=xbox&region=eu&type=dlc&genre=rpg&price_min=5&price_max=20&sort=price_asc&page=3',
    'price_min=0',
    'q=elden+ring&platform=xbox',
    'q=elden&sort=newest',
    'sort=newest',
  ])('gives back the same URL: %s', (search) => {
    expect(toQueryString(parse(search))).toBe(search)
  })
})

describe('storeUrl', () => {
  it.each([
    ['', '/store'],
    ['platform=xbox', '/store?platform=xbox'],
    ['q=witcher&sort=relevance', '/search?q=witcher'],
    ['q=witcher&platform=xbox', '/search?q=witcher&platform=xbox'],
  ])('"%s" is shown at %s', (search, want) => {
    expect(storeUrl(parse(search))).toBe(want)
  })
})

describe('filters', () => {
  it.each([
    ['', false],
    ['q=witcher', false],
    ['q=witcher&sort=newest&page=2', false],
    ['platform=xbox', true],
    ['q=witcher&price_max=20', true],
  ])('hasFilters of "%s" is %s', (search, want) => {
    expect(hasFilters(parse(search))).toBe(want)
  })

  it('clearing them keeps the search', () => {
    expect(storeUrl(withoutFilters(parse('q=witcher&platform=xbox&page=2')))).toBe('/search?q=witcher')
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
