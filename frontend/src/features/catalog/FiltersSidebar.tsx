import type { FocusEvent, FormEvent } from 'react'
import type { FacetValue, ProductList } from '../../api/products'
import { platformNames, regionNames, typeNames } from '../../design/labels'
import { parsePriceInput, type StoreQuery } from './storeQuery'

type Props = {
  query: StoreQuery
  data: ProductList | undefined // undefined while the first request is loading
  onChange: (change: Partial<StoreQuery>) => void
}

export function FiltersSidebar({ query, data, onChange }: Props) {
  // A genre from the URL stays visible even if the catalog doesn't have it, so
  // it can be unticked.
  const genres = [...new Set([...(data?.genres ?? []), ...query.genres])]

  return (
    <div className="divide-y divide-line bg-panel">
      <PriceFilter query={query} onChange={onChange} />
      <CheckboxGroup
        title="Product type"
        options={optionsFrom(typeNames)}
        selected={query.types}
        onChange={(types) => onChange({ types })}
      />
      <CheckboxGroup
        title="Platforms"
        options={optionsFrom(platformNames, data?.facets.platform)}
        selected={query.platforms}
        onChange={(platforms) => onChange({ platforms })}
      />
      <CheckboxGroup
        title="Regions"
        options={optionsFrom(regionNames, data?.facets.region)}
        selected={query.regions}
        onChange={(regions) => onChange({ regions })}
      />
      <CheckboxGroup
        title="Genres"
        options={genres.map((genre) => ({ value: genre, label: genreLabel(genre) }))}
        selected={query.genres}
        onChange={(genres) => onChange({ genres })}
      />
    </div>
  )
}

type Option<T> = { value: T; label: string; count?: number }

// Turns a code → name table into options. The API leaves out values that match
// nothing, so a value missing from the facet counts as 0.
function optionsFrom<T extends string>(
  names: Record<T, string>,
  facet?: FacetValue<T>[],
): Option<T>[] {
  return (Object.keys(names) as T[]).map((value) => ({
    value,
    label: names[value],
    count: facet && (facet.find((f) => f.value === value)?.count ?? 0),
  }))
}

// The API sends genres in lower case: "rpg", "action".
function genreLabel(genre: string): string {
  return genre === 'rpg' ? 'RPG' : genre.charAt(0).toUpperCase() + genre.slice(1)
}

type CheckboxGroupProps<T> = {
  title: string
  options: Option<T>[]
  selected: T[]
  onChange: (selected: T[]) => void
}

function CheckboxGroup<T extends string>({
  title,
  options,
  selected,
  onChange,
}: CheckboxGroupProps<T>) {
  return (
    <fieldset className="p-5">
      <legend className="float-left mb-4 font-semibold">{title}</legend>
      <ul className="clear-both space-y-3 text-small font-semibold">
        {options.map(({ value, label, count }) => {
          const checked = selected.includes(value)
          return (
            <li key={value}>
              <label className="flex cursor-pointer items-center gap-3">
                <input
                  type="checkbox"
                  checked={checked}
                  onChange={() =>
                    onChange(checked ? selected.filter((v) => v !== value) : [...selected, value])
                  }
                  className="size-5 accent-cta"
                />
                <span className="flex-1">{label}</span>
                {count !== undefined && <span className="text-fg-muted">{count}</span>}
              </label>
            </li>
          )
        })}
      </ul>
    </fieldset>
  )
}

// Applies when you press Enter or leave a box, not on every key. The boxes keep
// their own text while you type; "key" resets them when the URL changes.
function PriceFilter({ query, onChange }: Pick<Props, 'query' | 'onChange'>) {
  function apply(event: FormEvent<HTMLFormElement> | FocusEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const priceMin = parsePriceInput(String(form.get('min')))
    const priceMax = parsePriceInput(String(form.get('max')))
    if (priceMin !== query.priceMin || priceMax !== query.priceMax) onChange({ priceMin, priceMax })
  }
  const box = {
    type: 'number',
    min: 0,
    className: 'h-control w-full min-w-0 bg-field px-3 font-semibold placeholder:text-fg-muted',
  }

  return (
    <form onSubmit={apply} onBlur={apply} noValidate className="p-5">
      <fieldset>
        <legend className="mb-4 font-semibold">Price range (EUR)</legend>
        <div className="flex items-center gap-2">
          <input
            {...box}
            key={`min-${query.priceMin}`}
            name="min"
            aria-label="Lowest price in euros"
            placeholder="Min"
            defaultValue={query.priceMin}
          />
          <span aria-hidden="true">-</span>
          <input
            {...box}
            key={`max-${query.priceMax}`}
            name="max"
            aria-label="Highest price in euros"
            placeholder="Max"
            defaultValue={query.priceMax}
          />
        </div>
        {/* Enter only submits a form with several inputs if it has a submit button. */}
        <button type="submit" className="sr-only">
          Apply price
        </button>
      </fieldset>
    </form>
  )
}
