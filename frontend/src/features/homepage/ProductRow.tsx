import { useRef, type ReactNode } from 'react'
import { Link } from 'react-router'
import { outlineButton } from '../../design/buttons'
import { Icon } from '../../design/Icon'
import { pageWidth } from '../../design/pageWidth'

// Each product card goes in an <li> with this class.
export const rowItem = 'w-card shrink-0 snap-start'

type Props = { title: string; showAllUrl?: string; children: ReactNode }

// A homepage block with one row of product cards. Cards that don't fit are
// reached by swiping, or with the arrows.
export function ProductRow({ title, showAllUrl, children }: Props) {
  const list = useRef<HTMLUListElement>(null)
  function scroll(direction: 1 | -1) {
    list.current?.scrollBy({ left: direction * list.current.clientWidth, behavior: 'smooth' })
  }
  return (
    // Every other block has a darker background.
    <section aria-label={title} className="py-10 odd:bg-nav">
      <div className={pageWidth}>
        <div className="flex items-center justify-between gap-4">
          <h2 className="text-heading font-bold">{title}</h2>
          <div className="hidden gap-2 md:flex">
            <button type="button" aria-label="Back" onClick={() => scroll(-1)} className={outlineButton}>
              <Icon name="left" className="size-4" />
            </button>
            <button type="button" aria-label="More" onClick={() => scroll(1)} className={outlineButton}>
              <Icon name="right" className="size-4" />
            </button>
          </div>
        </div>
        <ul ref={list} className="no-scrollbar mt-6 flex snap-x gap-gutter overflow-x-auto">
          {children}
        </ul>
        {showAllUrl && (
          <p className="mt-8 text-center">
            <Link to={showAllUrl} className={`${outlineButton} w-card justify-center`}>
              Show all
            </Link>
          </p>
        )}
      </div>
    </section>
  )
}
