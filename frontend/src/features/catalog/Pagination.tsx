import { Link } from 'react-router'
import { pageNumbers } from './pageNumbers'

type Props = {
  page: number
  lastPage: number
  linkTo: (page: number) => string
}

const box = 'flex h-button min-w-button items-center justify-center px-button-x font-semibold'

// Real links, so a page can be opened in a new tab.
export function Pagination({ page, lastPage, linkTo }: Props) {
  if (lastPage <= 1) return null
  const toTop = () => window.scrollTo(0, 0)

  return (
    <nav aria-label="Pages" className="mt-10 flex flex-wrap justify-center gap-2">
      {page > 1 && (
        <Link to={linkTo(page - 1)} onClick={toTop} className={`${box} hover:bg-surface-raised`}>
          Previous
        </Link>
      )}
      {pageNumbers(page, lastPage).map((item, i) =>
        item === 'gap' ? (
          <span key={`gap-${i}`} aria-hidden="true" className={box}>
            …
          </span>
        ) : (
          <Link
            key={item}
            to={linkTo(item)}
            onClick={toTop}
            aria-label={`Page ${item}`}
            aria-current={item === page ? 'page' : undefined}
            className={`${box} ${item === page ? 'bg-cta text-cta-fg' : 'bg-panel hover:bg-surface-raised'}`}
          >
            {item}
          </Link>
        ),
      )}
      {page < lastPage && (
        <Link to={linkTo(page + 1)} onClick={toTop} className={`${box} hover:bg-surface-raised`}>
          Next
        </Link>
      )}
    </nav>
  )
}
