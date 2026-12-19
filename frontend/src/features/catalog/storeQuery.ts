import type { Platform, ProductType, Region } from '../../api/products'
import { platformNames, regionNames, typeNames } from '../../design/labels'

export type Sort = 'relevance' | 'popular' | 'newest' | 'price_asc' | 'price_desc'

export const sortNames: Record<Sort, string> = {
  relevance: 'Best match',
  popular: 'Most popular',
  newest: 'Newest first',
  price_asc: 'Price: low to high',
  price_desc: 'Price: high to low',
}

// Everything the store page can be asked to show. It lives in the URL, so a
// filtered page can be shared, reloaded and reached with the Back button.
export type StoreQuery = {
  q: string // the search text, '' for no search
  platforms: Platform[]
  regions: Region[]
  types: ProductType[]
  genres: string[]
  priceMin?: number // whole euros
  priceMax?: number
  sort: Sort
  page: number
}

// The same limits as the API (backend/internal/catalog/http.go).
const MAX_EUROS = 999_999
const MAX_PAGE = 10_000
export const MAX_SEARCH_LENGTH = 100

function defaultSort(q: string): Sort {
  return q === '' ? 'popular' : 'relevance'
}

// Reads the URL's query string. Anyone can edit a URL, so values we don't know
// are dropped instead of sent to the API, which would answer 400.
export function parseStoreQuery(params: URLSearchParams): StoreQuery {
  const q = (params.get('q') ?? '').trim().slice(0, MAX_SEARCH_LENGTH).trim()
  const sort = knownValues(params, 'sort', sortNames)[0] ?? defaultSort(q)
  return {
    q,
    platforms: knownValues(params, 'platform', platformNames),
    regions: knownValues(params, 'region', regionNames),
    types: knownValues(params, 'type', typeNames),
    genres: [...new Set(params.getAll('genre'))],
    priceMin: wholeNumber(params.get('price_min'), 0, MAX_EUROS),
    priceMax: wholeNumber(params.get('price_max'), 0, MAX_EUROS),
    // "Best match" means nothing without a search.
    sort: q === '' && sort === 'relevance' ? defaultSort(q) : sort,
    page: wholeNumber(params.get('page'), 1, MAX_PAGE) ?? 1,
  }
}

// The opposite: builds the query string for the page's URL and the API, which
// use the same names. Defaults are left out to keep URLs short.
export function toQueryString(query: StoreQuery): string {
  const params = new URLSearchParams()
  if (query.q !== '') params.set('q', query.q)
  for (const value of query.platforms) params.append('platform', value)
  for (const value of query.regions) params.append('region', value)
  for (const value of query.types) params.append('type', value)
  for (const value of query.genres) params.append('genre', value)
  if (query.priceMin !== undefined) params.set('price_min', String(query.priceMin))
  if (query.priceMax !== undefined) params.set('price_max', String(query.priceMax))
  if (query.sort !== defaultSort(query.q)) params.set('sort', query.sort)
  if (query.page !== 1) params.set('page', String(query.page))
  return params.toString()
}

// The page that shows a query. Search results are the store page with a search
// applied; only the address differs.
export function storeUrl(query: StoreQuery): string {
  const path = query.q === '' ? '/store' : '/search'
  const queryString = toQueryString(query)
  return queryString ? `${path}?${queryString}` : path
}

// The same search without any filters, sort or page.
export function withoutFilters(query: StoreQuery): StoreQuery {
  return parseStoreQuery(new URLSearchParams({ q: query.q }))
}

export function hasFilters(query: StoreQuery): boolean {
  const { sort, page } = withoutFilters(query)
  return toQueryString({ ...query, sort, page }) !== toQueryString(withoutFilters(query))
}

// Reads a price box. People may type 9.99, but we filter by whole euros.
export function parsePriceInput(text: string): number | undefined {
  if (text.trim() === '') return undefined
  return wholeNumber(String(Math.round(Number(text))), 0, MAX_EUROS)
}

// The values of one parameter that are keys of names, without duplicates.
function knownValues<T extends string>(
  params: URLSearchParams,
  name: string,
  names: Record<T, string>,
): T[] {
  const isKnown = (value: string): value is T => Object.hasOwn(names, value)
  return [...new Set(params.getAll(name).filter(isKnown))]
}

function wholeNumber(text: string | null, min: number, max: number): number | undefined {
  if (text === null || !/^\d+$/.test(text)) return undefined
  const n = Number(text)
  return n >= min && n <= max ? n : undefined
}
