import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { HomepageBlock } from '../../api/homepage'
import type { Product } from '../../api/products'
import { BlockRenderer } from './BlockRenderer'

// Turns a block into HTML text. That needs no browser, so no extra test library.
const render = (block: HomepageBlock) =>
  renderToStaticMarkup(
    <MemoryRouter>
      <BlockRenderer block={block} />
    </MemoryRouter>,
  )

const product: Product = {
  id: 1,
  slug: 'some-game',
  title: 'Some Game',
  platform: 'steam',
  region: 'global',
  type: 'game',
  coverUrl: '/c/1',
  minPriceCents: 1500,
  currency: 'EUR',
  offersCount: 2,
}

describe('BlockRenderer', () => {
  afterEach(() => vi.restoreAllMocks())

  it('draws the blocks it knows', () => {
    const banner = { id: 1, title: 'Big sale', subtitle: 'Today', imageUrl: '/c/1', ctaUrl: '/store' }
    expect(render({ id: 1, title: 'A', type: 'hero_banner', data: { banners: [banner] } })).toContain('Big sale')

    const best = render({ id: 2, title: 'Best sellers', type: 'best_sellers', data: { products: [product] } })
    expect(best).toContain('Best sellers')
    expect(best).toContain('€15.00')
  })

  it('shows the old price of a deal, and hides a deal that has ended', () => {
    const deal = { offerId: 1, product, priceCents: 1500, oldPriceCents: 2000, discountPct: 25 }
    const deals = (endsAt: string) =>
      render({ id: 3, title: 'Deals', type: 'deals', data: { deals: [{ ...deal, endsAt }] } })
    expect(deals('2999-01-01T00:00:00Z')).toContain('<s>€20.00</s>')
    expect(deals('2000-01-01T00:00:00Z')).toBe('')
  })

  it('H6: skips an unknown type with a warning', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const unknown = { id: 4, title: 'New', type: 'video_wall', data: {} } as unknown as HomepageBlock
    expect(render(unknown)).toBe('')
    expect(warn).toHaveBeenCalledOnce()
  })
})
