import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router'
import { isNotFound, retryUnlessNotFound } from '../../api/client'
import { fetchProduct, type Product, type ProductDetails, type ProductType } from '../../api/products'
import { yellowButton } from '../../design/buttons'
import { formatDate } from '../../design/formatDate'
import { formatPrice } from '../../design/formatPrice'
import { Icon, type IconName } from '../../design/Icon'
import { genreLabel, platformIcons, platformNames, regionColors, regionNames } from '../../design/labels'
import { BuyBox } from './BuyBox'
import { OffersList } from './OffersList'

export function ProductPage({ serverUp }: { serverUp: boolean }) {
  const { slug = '' } = useParams()
  const { data, error, refetch } = useQuery({
    queryKey: ['product', slug],
    queryFn: ({ signal }) => fetchProduct(slug, signal),
    enabled: serverUp,
    retry: retryUnlessNotFound,
  })

  if (data) return <Details product={data} />
  if (isNotFound(error)) {
    return (
      <>
        <h1 className="text-heading font-bold">Product not found</h1>
        <Link to="/store" className="mt-4 inline-block text-cta hover:underline">
          Go to the store
        </Link>
      </>
    )
  }
  if (error) {
    return (
      <div role="alert" className="bg-surface p-5">
        <p className="font-semibold">Couldn't load this product.</p>
        <button type="button" onClick={() => void refetch()} className={`${yellowButton} mt-4`}>
          Try again
        </button>
      </div>
    )
  }
  return (
    <div
      aria-busy="true"
      aria-label="Loading product"
      className="flex animate-pulse flex-col gap-gutter sm:flex-row"
    >
      <div className="aspect-3/4 w-sidebar shrink-0 bg-surface" />
      <div className="h-80 flex-1 bg-surface" />
    </div>
  )
}

function Details({ product }: { product: ProductDetails }) {
  return (
    // On a phone the parts stand below each other, so the price comes before the
    // description. On a wide screen the price panel gets its own column.
    <div className="flex flex-col gap-gutter lg:grid lg:grid-cols-with-panel lg:items-start">
      <ProductHeader product={product} />
      <aside aria-label="Best price" className="lg:col-start-2 lg:row-span-2 lg:row-start-1">
        <BuyBox offers={product.offers} />
      </aside>

      <div className="flex min-w-0 flex-col gap-10 pt-gutter">
        <section aria-labelledby="about-heading">
          <h2 id="about-heading" className="text-section font-extrabold">
            About
          </h2>
          <p className="mt-4 bg-row p-5">{product.description}</p>
        </section>

        {product.offers.length > 0 && (
          <section id="offers" aria-labelledby="offers-heading">
            <h2 id="offers-heading" className="text-section font-extrabold">
              <span className="text-region-eu">{product.offers.length}</span>{' '}
              {product.offers.length === 1 ? 'offer' : 'offers'}
            </h2>
            <OffersList offers={product.offers} />
          </section>
        )}

        {product.versions.length > 0 && (
          <section aria-labelledby="versions-heading">
            <h2 id="versions-heading" className="text-section font-extrabold">
              Other platforms and regions
            </h2>
            <ul className="mt-4 grid gap-gutter sm:grid-cols-2 xl:grid-cols-3">
              {product.versions.map((version) => (
                <li key={version.id}>
                  <VersionLink version={version} />
                </li>
              ))}
            </ul>
          </section>
        )}
      </div>
    </div>
  )
}

// What the buyer gets for each type of product.
const codeNames: Record<ProductType, string> = {
  game: 'Game key',
  dlc: 'DLC key',
  gift_card: 'Gift card code',
  subscription: 'Subscription code',
}

function ProductHeader({ product }: { product: ProductDetails }) {
  const { platform, region, releaseDate } = product
  const genres = product.genres.map(genreLabel).join(', ')
  return (
    <div className="flex gap-gutter">
      <img
        src={product.coverUrl}
        alt=""
        className="aspect-3/4 w-28 self-start bg-violet object-cover sm:w-sidebar"
      />
      <div className="min-w-0 flex-1">
        <h1 className="text-heading font-bold break-words">{product.title}</h1>
        <ul className="mt-6 grid gap-x-gutter gap-y-6 md:grid-cols-2">
          <Fact icon="check" title={regionNames[region]}>
            {region === 'global' ? 'Works in every region' : `Only works in ${regionNames[region]}`}
          </Fact>
          <Fact icon={platformIcons[platform]} title={platformNames[platform]}>
            Redeem the code on {platformNames[platform]}
          </Fact>
          <Fact icon="key" title={codeNames[product.type]}>
            Digital, yours right after payment
          </Fact>
          {(genres || releaseDate) && (
            <Fact icon="tag" title={genres || 'Release date'}>
              {releaseDate && `Released ${formatDate(releaseDate)}`}
            </Fact>
          )}
        </ul>
      </div>
    </div>
  )
}

type FactProps = { icon: IconName; title: string; children: ReactNode }

function Fact({ icon, title, children }: FactProps) {
  return (
    <li className="flex gap-3">
      <Icon name={icon} className="size-8 text-region-eu" />
      <div className="min-w-0">
        <p className="font-semibold">{title}</p>
        <p className="mt-1 text-small text-fg-muted">{children}</p>
      </div>
    </li>
  )
}

function VersionLink({ version }: { version: Product }) {
  return (
    <Link
      to={`/products/${version.slug}`}
      className="flex items-center justify-between gap-3 bg-row p-4 hover:bg-surface-raised"
    >
      <span>
        <span className="block font-semibold">{platformNames[version.platform]}</span>
        <span className={`text-small ${regionColors[version.region]}`}>
          {regionNames[version.region]}
        </span>
      </span>
      <span className="font-extrabold">{formatPrice(version.minPriceCents, version.currency)}</span>
    </Link>
  )
}
