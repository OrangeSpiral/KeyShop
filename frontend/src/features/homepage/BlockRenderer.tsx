import type { HomepageBlock } from '../../api/homepage'
import { BestSellers } from './BestSellers'
import { Deals } from './Deals'
import { HeroBanner } from './HeroBanner'

// Picks the component for a block by its type. A type we don't know is skipped:
// the API may already send a block that this version of the page can't draw.
export function BlockRenderer({ block }: { block: HomepageBlock }) {
  switch (block.type) {
    case 'hero_banner':
      return <HeroBanner title={block.title} banners={block.data.banners} />
    case 'best_sellers':
      return <BestSellers title={block.title} products={block.data.products} />
    case 'deals':
      return <Deals title={block.title} deals={block.data.deals} />
    default:
      console.warn('Skipped an unknown homepage block:', block)
      return null
  }
}
