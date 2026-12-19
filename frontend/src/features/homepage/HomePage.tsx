import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { fetchHomepage } from '../../api/homepage'
import { yellowButton } from '../../design/buttons'
import { pageWidth } from '../../design/pageWidth'
import { LoadError } from '../../design/LoadError'
import { ProductCardSkeleton } from '../../design/ProductCard'
import { BlockRenderer } from './BlockRenderer'
import { rowItem } from './ProductRow'

// The API decides which blocks there are and in what order. This page has no
// content of its own.
export function HomePage({ serverUp }: { serverUp: boolean }) {
  const { data, isError, refetch } = useQuery({
    queryKey: ['homepage'],
    queryFn: ({ signal }) => fetchHomepage(signal),
    enabled: serverUp,
  })

  if (isError && !data) {
    return (
      <div className={`${pageWidth} py-10`}>
        <LoadError text="Couldn't load the homepage." onRetry={() => void refetch()} />
      </div>
    )
  }
  if (!data) {
    return (
      <div aria-busy="true" aria-label="Loading the homepage">
        <div className="h-banner animate-pulse bg-surface" />
        <div className={`${pageWidth} flex gap-gutter overflow-hidden py-10`}>
          {Array.from({ length: 6 }, (_, i) => (
            <div key={i} className={rowItem}>
              <ProductCardSkeleton />
            </div>
          ))}
        </div>
      </div>
    )
  }
  // Every block is switched off, or all of them failed.
  if (data.length === 0) {
    return (
      <div className={`${pageWidth} py-10`}>
        <h1 className="font-semibold">There is nothing on the homepage right now.</h1>
        <Link to="/store" className={`${yellowButton} mt-4`}>
          Go to the store
        </Link>
      </div>
    )
  }
  return (
    <>
      <h1 className="sr-only">Home</h1>
      <div>
        {data.map((block) => (
          <BlockRenderer key={block.id} block={block} />
        ))}
      </div>
    </>
  )
}
