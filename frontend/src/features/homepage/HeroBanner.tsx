import { Link } from 'react-router'
import type { Banner } from '../../api/homepage'

type Props = { title: string; banners: Banner[] }

// The first banner takes the full width, the others share the row below it.
export function HeroBanner({ title, banners }: Props) {
  if (banners.length === 0) return null
  return (
    <section aria-label={title}>
      <ul className="grid gap-gutter md:grid-cols-2">
        {banners.map((banner) => (
          <li key={banner.id} className="group md:first:col-span-2">
            <Link
              to={banner.ctaUrl}
              className="flex h-full items-center justify-between gap-gutter bg-surface p-6 hover:bg-surface-raised md:p-10"
            >
              <span>
                <span className="block text-heading font-bold">{banner.title}</span>
                <span className="mt-3 block text-fg-soft">{banner.subtitle}</span>
              </span>
              <img
                src={banner.imageUrl}
                alt=""
                className="aspect-3/4 w-20 shrink-0 object-cover md:group-first:w-40"
              />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
