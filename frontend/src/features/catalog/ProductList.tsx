import { useQuery } from '@tanstack/react-query'
import { fetchProducts, type Product } from '../../api/products'
import { ProductCard, ProductCardSkeleton } from '../../design/ProductCard'

const grid = 'mt-6 grid grid-cols-2 gap-gutter md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-6'

// serverUp: products are only requested once the health check says the API and
// database are awake. Until then the skeleton shows, under the wake-up banner.
export function ProductList({ serverUp }: { serverUp: boolean }) {
  const { data, isError, refetch } = useQuery({
    queryKey: ['products'],
    queryFn: ({ signal }) => fetchProducts(signal),
    enabled: serverUp,
  })

  return (
    <section aria-labelledby="products-heading">
      <h1 id="products-heading" className="text-heading font-bold">
        Newest products
      </h1>
      {data && (
        <p className="mt-2 text-fg-muted">
          Showing {data.items.length} of {data.total}
        </p>
      )}

      {data ? (
        <Products items={data.items} />
      ) : isError ? (
        <div role="alert" className="mt-6 bg-surface p-5">
          <p className="font-semibold">Couldn't load the products.</p>
          <button
            type="button"
            onClick={() => void refetch()}
            className="mt-4 h-button bg-cta px-button-x text-button font-extrabold text-cta-fg"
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
  )
}

function Products({ items }: { items: Product[] }) {
  if (items.length === 0) return <p className="mt-6 bg-surface p-5">There are no products yet.</p>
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
