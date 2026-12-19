import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useEffect, useState, type FormEvent, type KeyboardEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { fetchSuggestions } from '../../api/products'
import { formatPrice } from '../../design/formatPrice'
import { Icon } from '../../design/Icon'
import { platformNames, regionColors, regionNames } from '../../design/labels'
import { MAX_SEARCH_LENGTH } from '../catalog/storeQuery'
import { moveSelection } from './moveSelection'

const MIN_LENGTH = 2 // characters before we suggest anything
const DEBOUNCE_MS = 200

// The search box in the header, with suggestions while you type.
// initialText: the search in the URL. App gives the bar a new "key" when that
// changes, which starts it again with the new text.
export function SearchBar({ initialText, serverUp }: { initialText: string; serverUp: boolean }) {
  const navigate = useNavigate()
  const [text, setText] = useState(initialText)
  const [open, setOpen] = useState(false)
  // The slug and not the row number: if new suggestions arrive, row 2 could
  // suddenly be another game.
  const [selected, setSelected] = useState<string>()

  // Each answer is stored under its own text and an outdated request is
  // cancelled, so a slow old answer can't replace a newer one.
  const search = useDebounced(text.trim(), DEBOUNCE_MS)
  const { data } = useQuery({
    queryKey: ['suggestions', search],
    queryFn: ({ signal }) => fetchSuggestions(search, signal),
    enabled: serverUp && open && search.length >= MIN_LENGTH,
    placeholderData: keepPreviousData, // so the list doesn't blink on every letter
  })
  const suggestions = (open && text.trim().length >= MIN_LENGTH && data) || []
  const selectedProduct = suggestions.find((product) => product.slug === selected)

  function close() {
    setOpen(false)
    setSelected(undefined)
  }

  function handleKeyDown(event: KeyboardEvent) {
    if (event.key === 'Escape') close()
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault() // otherwise the cursor jumps to the start or end of the text
      setOpen(true)
      const slugs = suggestions.map((product) => product.slug)
      setSelected(moveSelection(slugs, selected, event.key === 'ArrowDown' ? 1 : -1))
    }
  }

  // Enter: opens the selected suggestion, or searches if there is none.
  function handleSubmit(event: FormEvent) {
    event.preventDefault()
    close()
    if (selectedProduct) {
      setText('')
      void navigate(`/products/${selectedProduct.slug}`)
    } else if (text.trim() === '') {
      void navigate('/store')
    } else {
      void navigate(`/search?${new URLSearchParams({ q: text.trim() })}`)
    }
  }

  return (
    <form role="search" onSubmit={handleSubmit} onBlur={close} className="relative">
      {/* A <label>, so a click on the icon puts the cursor in the box. */}
      <label className="flex items-center gap-3 border border-fg px-4 focus-within:border-cta">
        <Icon name="search" className="size-7" />
        <input
          type="text"
          role="combobox"
          aria-label="Search products"
          aria-autocomplete="list"
          aria-controls="search-suggestions"
          aria-expanded={suggestions.length > 0}
          aria-activedescendant={selectedProduct && `suggestion-${selectedProduct.slug}`}
          autoComplete="off"
          enterKeyHint="search"
          maxLength={MAX_SEARCH_LENGTH}
          placeholder="Search for games, gift cards and more"
          value={text}
          onChange={(event) => {
            setText(event.target.value)
            setOpen(true)
            setSelected(undefined)
          }}
          onKeyDown={handleKeyDown}
          className="h-search w-full min-w-0 text-search font-extrabold text-ellipsis outline-none placeholder:text-fg-placeholder"
        />
      </label>
      <div
        id="search-suggestions"
        role="listbox"
        aria-label="Suggestions"
        // Pressing the mouse would move the focus out of the box and close the
        // list before the click arrives.
        onMouseDown={(event) => event.preventDefault()}
        className="absolute inset-x-0 top-full z-10 bg-surface shadow-lg"
      >
        {suggestions.map((product) => (
          <Link
            key={product.slug}
            id={`suggestion-${product.slug}`}
            role="option"
            aria-selected={product === selectedProduct}
            tabIndex={-1} // reached with the arrow keys, not Tab
            to={`/products/${product.slug}`}
            onClick={() => {
              setText('')
              close()
            }}
            className="flex items-center gap-3 px-4 py-2 hover:bg-surface-raised aria-selected:bg-surface-raised"
          >
            <img src={product.coverUrl} alt="" className="aspect-3/4 w-10 object-cover" />
            <span className="min-w-0 flex-1">
              <span className="block font-semibold">{product.title}</span>
              <span className={`text-small ${regionColors[product.region]}`}>
                {platformNames[product.platform]} · {regionNames[product.region]}
              </span>
            </span>
            <span className="font-extrabold">
              {formatPrice(product.minPriceCents, product.currency)}
            </span>
          </Link>
        ))}
      </div>
    </form>
  )
}

// Returns value, but only once it hasn't changed for a while.
function useDebounced(value: string, delayMs: number): string {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delayMs)
    return () => clearTimeout(timer) // value changed before the time was up: start over
  }, [value, delayMs])
  return debounced
}
