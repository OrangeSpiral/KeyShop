import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router'
import { isNotFound, retryUnlessNotFound } from '../../api/client'
import { fetchProduct, type Product, type ProductDetails } from '../../api/products'
import { yellowButton } from '../../design/buttons'
import { formatDate } from '../../design/formatDate'
import { formatPrice } from '../../design/formatPrice'
import { genreLabel, platformNames, regionColors, regionNames, typeNames } from '../../design/labels'
import { AddToCartButton } from '../cart/AddToCartButton'
import { OffersTable } from './OffersTable'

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
  // Sorted by price, so the first one with a key is the cheapest you can buy.
  const cheapest = product.offers.find((offer) => offer.stock > 0)
  return (
    <>
      <div className="flex flex-col gap-gutter sm:flex-row sm:items-start">
        <img
          src={product.coverUrl}
          alt=""
          className="aspect-3/4 w-sidebar shrink-0 bg-violet object-cover"
        />
        <div className="min-w-0 flex-1 bg-surface p-5">
          <h1 className="text-heading font-bold">{product.title}</h1>
          <p className="mt-4 max-w-prose">{product.description}</p>

          <dl className="mt-5 space-y-2 text-small">
            <Fact name="Platform">{platformNames[product.platform]}</Fact>
            <Fact name="Region">
              <span className={regionColors[product.region]}>{regionNames[product.region]}</span>
            </Fact>
            <Fact name="Category">{typeNames[product.type]}</Fact>
            {product.genres.length > 0 && (
              <Fact name="Genres">{product.genres.map(genreLabel).join(', ')}</Fact>
            )}
            {product.releaseDate && (
              <Fact name="Released">{formatDate(product.releaseDate)}</Fact>
            )}
          </dl>

          {cheapest && (
            <div className="mt-6">
              <p className="text-small text-fg-muted">From</p>
              <p className="text-price font-extrabold">
                {formatPrice(cheapest.priceCents, cheapest.currency)}
              </p>
              <div className="mt-4">
                <AddToCartButton offer={cheapest} />
              </div>
            </div>
          )}
          {!cheapest && product.offers.length > 0 && <p className="mt-6 font-semibold">Sold out</p>}
        </div>
      </div>

      <section aria-labelledby="offers-heading" className="mt-10">
        <h2 id="offers-heading" className="text-heading font-bold">
          Offers
        </h2>
        {product.offers.length > 0 ? (
          <OffersTable offers={product.offers} />
        ) : (
          <p className="mt-4 bg-surface p-5">Nobody is selling this right now.</p>
        )}
      </section>

      {product.versions.length > 0 && (
        <section aria-labelledby="versions-heading" className="mt-10">
          <h2 id="versions-heading" className="text-heading font-bold">
            Other platforms and regions
          </h2>
          <ul className="mt-4 grid gap-gutter sm:grid-cols-2 lg:grid-cols-4">
            {product.versions.map((version) => (
              <li key={version.id}>
                <VersionLink version={version} />
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  )
}

function Fact({ name, children }: { name: string; children: ReactNode }) {
  return (
    <div className="flex">
      <dt className="w-24 shrink-0 text-fg-muted">{name}</dt>
      <dd className="font-semibold">{children}</dd>
    </div>
  )
}

function VersionLink({ version }: { version: Product }) {
  return (
    <Link
      to={`/products/${version.slug}`}
      className="flex items-center justify-between gap-3 bg-surface p-4 hover:bg-surface-raised"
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
