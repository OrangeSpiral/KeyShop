import { getJSON } from './client'

export type Platform = 'steam' | 'xbox' | 'psn' | 'nintendo' | 'ea' | 'ubisoft'
export type Region = 'global' | 'eu' | 'na' | 'latam'

export type Product = {
  id: number
  slug: string
  title: string
  platform: Platform
  region: Region
  type: 'game' | 'dlc' | 'gift_card' | 'subscription'
  minPriceCents: number
  currency: string
  offersCount: number
}

export type ProductList = { items: Product[]; total: number }

export function fetchProducts(signal?: AbortSignal): Promise<ProductList> {
  return getJSON<ProductList>('/api/products', signal)
}
