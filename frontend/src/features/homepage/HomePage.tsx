import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { fetchHomepage } from '../../api/homepage'
import { yellowButton } from '../../design/buttons'
import { ProductCardSkeleton } from '../../design/ProductCard'
import { BlockRenderer } from './BlockRenderer'
import { cardGrid } from './cardGrid'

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
      <div role="alert" className="bg-surface p-5">
        <p className="font-semibold">Couldn't load the homepage.</p>
        <button type="button" onClick={() => void refetch()} className={`${yellowButton} mt-4`}>
          Try again
        </button>
      </div>
    )
  }
  if (!data) {
    return (
      <div aria-busy="true" aria-label="Loading the homepage" className={cardGrid}>
        {Array.from({ length: 8 }, (_, i) => (
          <ProductCardSkeleton key={i} />
        ))}
      </div>
    )
  }
  // Every block is switched off, or all of them failed.
  if (data.length === 0) {
    return (
      <div className="bg-surface p-5">
        <h1 className="font-semibold">There is nothing on the homepage right now.</h1>
        <Link to="/store" className={`${yellowButton} mt-4`}>
          Go to the store
        </Link>
      </div>
    )
  }
  return (
    <div className="flex flex-col gap-12">
      <h1 className="sr-only">Home</h1>
      {data.map((block) => (
        <BlockRenderer key={block.id} block={block} />
      ))}
    </div>
  )
}
