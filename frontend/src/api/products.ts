import { getJSON } from './client'

export type Platform = 'steam' | 'xbox' | 'psn' | 'nintendo' | 'ea' | 'ubisoft'
export type Region = 'global' | 'eu' | 'na' | 'latam'
export type ProductType = 'game' | 'dlc' | 'gift_card' | 'subscription'

export type Product = {
  id: number
  slug: string
  title: string
  platform: Platform
  region: Region
  type: ProductType
  coverUrl: string
  minPriceCents: number
  currency: string
  offersCount: number
}

// The discount that is already in an offer's price.
export type Deal = {
  oldPriceCents: number
  discountPct: number
  endsAt: string // a UTC time, "2026-12-21T10:00:00Z"
}

export type Offer = {
  id: number
  priceCents: number
  currency: string
  seller: { name: string; rating: number; salesCount: number }
  stock: number // keys that can be bought now
  deal?: Deal
}

// Everything the product page shows.
export type ProductDetails = {
  id: number
  slug: string
  title: string
  platform: Platform
  region: Region
  type: ProductType
  coverUrl: string
  description: string
  genres: string[]
  releaseDate: string | null // YYYY-MM-DD
  offers: Offer[] // cheapest first
  versions: Product[] // the same title on other platforms and regions
}

export type FacetValue<T> = { value: T; count: number }

export type ProductList = {
  items: Product[]
  total: number // on all pages together
  pageSize: number
  facets: { platform: FacetValue<Platform>[]; region: FacetValue<Region>[] }
  genres: string[]
  // Only there if a platform word in the search was used as a filter.
  searchedAs?: { text: string; platforms: Platform[] }
  // Only there if nothing matched the search well, so the items just look like it.
  similar?: boolean
}

// query: the filters, sort and page as a query string, see storeQuery.ts.
export function fetchProducts(query: string, signal?: AbortSignal): Promise<ProductList> {
  return getJSON<ProductList>(`/api/products?${query}`, signal)
}

export function fetchProduct(slug: string, signal?: AbortSignal): Promise<ProductDetails> {
  return getJSON<ProductDetails>(`/api/products/${encodeURIComponent(slug)}`, signal)
}

// The rows of the search dropdown, best match first.
export async function fetchSuggestions(text: string, signal?: AbortSignal): Promise<Product[]> {
  const query = new URLSearchParams({ q: text })
  return (await getJSON<{ items: Product[] }>(`/api/search/suggest?${query}`, signal)).items
}
