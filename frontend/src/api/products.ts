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

export type FacetValue<T> = { value: T; count: number }

export type ProductList = {
  items: Product[]
  total: number // on all pages together
  pageSize: number
  facets: { platform: FacetValue<Platform>[]; region: FacetValue<Region>[] }
  genres: string[]
}

// query: the filters, sort and page as a query string, see storeQuery.ts.
export function fetchProducts(query: string, signal?: AbortSignal): Promise<ProductList> {
  return getJSON<ProductList>(`/api/products?${query}`, signal)
}
