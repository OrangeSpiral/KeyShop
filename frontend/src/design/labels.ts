import type { Platform, ProductType, Region } from '../api/products'

// What the API's codes are called on screen. The order here is also the order
// of the filter options.
export const platformNames: Record<Platform, string> = {
  steam: 'Steam',
  xbox: 'Xbox',
  psn: 'PlayStation',
  nintendo: 'Nintendo',
  ea: 'EA App',
  ubisoft: 'Ubisoft',
}

export const regionNames: Record<Region, string> = {
  global: 'Global',
  eu: 'Europe',
  na: 'North America',
  latam: 'Latin America',
}

export const typeNames: Record<ProductType, string> = {
  game: 'Games',
  dlc: 'DLC',
  gift_card: 'Gift cards',
  subscription: 'Subscriptions',
}

// One colour per kind of region, so a region-locked key stands out.
export const regionColors: Record<Region, string> = {
  global: 'text-fg-soft',
  eu: 'text-region-eu',
  na: 'text-region-other',
  latam: 'text-region-other',
}

// The API sends genres in lower case: "rpg", "action".
export function genreLabel(genre: string): string {
  return genre === 'rpg' ? 'RPG' : genre.charAt(0).toUpperCase() + genre.slice(1)
}
