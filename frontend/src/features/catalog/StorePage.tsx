import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { fetchProducts, type Product } from '../../api/products'
import { ProductCard, ProductCardSkeleton } from '../../design/ProductCard'
import { FiltersSidebar } from './FiltersSidebar'
import { Pagination } from './Pagination'
import { parseStoreQuery, sortNames, toQueryString, type Sort, type StoreQuery } from './storeQuery'

const grid = 'mt-6 grid grid-cols-2 gap-gutter md:grid-cols-3 xl:grid-cols-4'
const yellowButton =
  'inline-flex h-button items-center bg-cta px-button-x text-button font-extrabold text-cta-fg'

function storeUrl(query: StoreQuery): string {
  const queryString = toQueryString(query)
  return queryString ? `/store?${queryString}` : '/store'
}

// serverUp: products are only requested once the health check says the API and
// database are awake. Until then the skeleton shows, under the wake-up banner.
export function StorePage({ serverUp }: { serverUp: boolean }) {
  const [params] = useSearchParams()
  const navigate = useNavigate()
  const [filtersOpen, setFiltersOpen] = useState(false) // only matters on small screens

  const query = parseStoreQuery(params)
  const queryString = toQueryString(query)
  const { data, isError, isPlaceholderData, refetch } = useQuery({
    queryKey: ['products', queryString],
    queryFn: ({ signal }) => fetchProducts(queryString, signal),
    enabled: serverUp,
    placeholderData: keepPreviousData, // keep showing the old results until the new ones arrive
  })

  // A changed filter or sort gives a different list, so go back to its first page.
  function change(changes: Partial<StoreQuery>) {
    void navigate(storeUrl({ ...query, ...changes, page: 1 }))
  }

  return (
    <>
      <h1 className="text-heading font-bold">Store</h1>

      <div className="mt-6 flex flex-col gap-gutter lg:flex-row lg:items-start">
        <aside aria-label="Filters" className="lg:w-sidebar lg:shrink-0">
          <button
            type="button"
            aria-expanded={filtersOpen}
            onClick={() => setFiltersOpen(!filtersOpen)}
            className={`${yellowButton} lg:hidden`}
          >
            {filtersOpen ? 'Hide filters' : 'Show filters'}
          </button>
          <div className={filtersOpen ? 'mt-4 lg:mt-0' : 'hidden lg:block'}>
            <FiltersSidebar query={query} data={data} onChange={change} />
          </div>
        </aside>

        <section aria-labelledby="results-heading" className="min-w-0 flex-1">
          <h2 id="results-heading" className="sr-only">
            Results
          </h2>
          <div className="flex flex-wrap items-center justify-between gap-4">
            <p aria-live="polite" className="text-small">
              {data && (
                <>
                  Results found: <strong>{data.total}</strong>
                </>
              )}
            </p>
            <div className="flex flex-wrap items-center gap-4">
              {hasFilters(query) && (
                <Link to="/store" className="text-small text-cta hover:underline">
                  Clear all
                </Link>
              )}
              <label className="flex items-center gap-2 text-small">
                Sort by
                <select
                  value={query.sort}
                  onChange={(event) => change({ sort: event.target.value as Sort })}
                  className="h-button bg-surface px-button-x font-semibold"
                >
                  {Object.entries(sortNames).map(([value, label]) => (
                    <option key={value} value={value}>
                      {label}
                    </option>
                  ))}
                </select>
              </label>
            </div>
          </div>

          {data ? (
            <div className={isPlaceholderData ? 'opacity-50' : ''}>
              <Products items={data.items} total={data.total} firstPage={storeUrl({ ...query, page: 1 })} />
              <Pagination
                page={query.page}
                lastPage={Math.ceil(data.total / data.pageSize)}
                linkTo={(page) => storeUrl({ ...query, page })}
              />
            </div>
          ) : isError ? (
            <div role="alert" className="mt-6 bg-surface p-5">
              <p className="font-semibold">Couldn't load the products.</p>
              <button
                type="button"
                onClick={() => void refetch()}
                className={`${yellowButton} mt-4`}
              >
                Try again
              </button>
            </div>
          ) : (
            <div aria-busy="true" aria-label="Loading products" className={grid}>
              {Array.from({ length: 12 }, (_, i) => (
                <ProductCardSkeleton key={i} />
              ))}
            </div>
          )}
        </section>
      </div>
    </>
  )
}

function hasFilters(query: StoreQuery): boolean {
  return toQueryString({ ...query, sort: 'newest', page: 1 }) !== ''
}

type ProductsProps = { items: Product[]; total: number; firstPage: string }

function Products({ items, total, firstPage }: ProductsProps) {
  if (total === 0) {
    return <p className="mt-6 bg-surface p-5">No products match these filters.</p>
  }
  if (items.length === 0) {
    // An old link to a page that no longer exists.
    return (
      <div className="mt-6 bg-surface p-5">
        <p>There are no products on this page.</p>
        <Link to={firstPage} className={`${yellowButton} mt-4`}>
          Go to the first page
        </Link>
      </div>
    )
  }
  return (
    <ul className={grid}>
      {items.map((product) => (
        <li key={product.id}>
          <ProductCard product={product} />
        </li>
      ))}
    </ul>
  )
}
