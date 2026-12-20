import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { fetchProducts, type Product } from '../../api/products'
import { yellowButton } from '../../design/buttons'
import { ProductCard, ProductCardSkeleton } from '../../design/ProductCard'
import { FiltersSidebar } from './FiltersSidebar'
import { Pagination } from './Pagination'
import {
  hasFilters,
  parseStoreQuery,
  sortNames,
  storeUrl,
  toQueryString,
  withoutFilters,
  type Sort,
  type StoreQuery,
} from './storeQuery'

const grid = 'mt-6 grid grid-cols-2 gap-gutter md:grid-cols-3 xl:grid-cols-4'

// Shows /store and /search: search results are the store with a search applied.
//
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

  // For "hades steam", the API answers that it searched for "hades" on Steam. Put
  // that in the URL, so the Steam box is ticked and can be unticked. "replace"
  // keeps the first URL out of the history, or Back would lead here again.
  const searchedAs = isPlaceholderData ? undefined : data?.searchedAs
  const understoodUrl =
    searchedAs && storeUrl({ ...query, q: searchedAs.text, platforms: searchedAs.platforms })
  useEffect(() => {
    if (understoodUrl) void navigate(understoodUrl, { replace: true })
  }, [understoodUrl, navigate])

  // A changed filter or sort gives a different list, so go back to its first page.
  function change(changes: Partial<StoreQuery>) {
    void navigate(storeUrl({ ...query, ...changes, page: 1 }))
  }

  return (
    <>
      <h1 className="text-heading font-bold break-words">
        {query.q === '' ? 'Store' : <>Results for “{query.q}”</>}
      </h1>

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
                <Link
                  to={storeUrl(withoutFilters(query))}
                  className="text-small text-cta hover:underline"
                >
                  Clear filters
                </Link>
              )}
              <label className="flex items-center gap-2 text-small">
                Sort by
                <select
                  value={query.sort}
                  onChange={(event) => change({ sort: event.target.value as Sort })}
                  className="h-button bg-surface px-button-x font-semibold"
                >
                  {Object.entries(sortNames)
                    .filter(([value]) => value !== 'relevance' || query.q !== '')
                    .map(([value, label]) => (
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
              {data.similar && data.items.length > 0 && (
                <p role="status" className="mt-6 bg-surface p-5">
                  No exact match, showing similar results
                </p>
              )}
              <Products items={data.items} total={data.total} query={query} />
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

type ProductsProps = { items: Product[]; total: number; query: StoreQuery }

function Products({ items, total, query }: ProductsProps) {
  if (total === 0) {
    return (
      <p className="mt-6 bg-surface p-5">
        {hasFilters(query)
          ? 'No products match these filters.'
          : 'No products found. Check the spelling, or try a shorter search.'}
      </p>
    )
  }
  if (items.length === 0) {
    // An old link to a page that no longer exists.
    return (
      <div className="mt-6 bg-surface p-5">
        <p>There are no products on this page.</p>
        <Link to={storeUrl({ ...query, page: 1 })} className={`${yellowButton} mt-4`}>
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
