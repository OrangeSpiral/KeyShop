import { getJSON } from './client'
import type { Deal, Product } from './products'

export type Banner = {
  id: number
  title: string
  subtitle: string
  imageUrl: string
  ctaUrl: string // a path on our own site
}

export type HomepageDeal = Deal & {
  offerId: number
  product: Product
  priceCents: number
}

// The blocks this version of the frontend can draw. The API may send others.
export type HomepageBlock = { id: number; title: string } & (
  | { type: 'hero_banner'; data: { banners: Banner[] } }
  | { type: 'best_sellers'; data: { products: Product[] } }
  | { type: 'deals'; data: { deals: HomepageDeal[] } }
)

export async function fetchHomepage(signal?: AbortSignal): Promise<HomepageBlock[]> {
  return (await getJSON<{ blocks: HomepageBlock[] }>('/api/homepage', signal)).blocks
}
