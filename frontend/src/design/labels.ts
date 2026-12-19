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
