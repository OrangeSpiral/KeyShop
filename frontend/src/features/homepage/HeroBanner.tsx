import type { ReactNode } from 'react'
import { Link } from 'react-router'
import type { Banner } from '../../api/homepage'

type Props = { title: string; banners: Banner[] }

// A strip from edge to edge. The first banner is the widest. On a phone it gets a
// row of its own, and the others share the one below.
export function HeroBanner({ title, banners }: Props) {
  if (banners.length === 0) return null
  const [first, ...others] = banners
  return (
    <section aria-label={title} className="flex flex-col md:h-banner md:flex-row">
      <BannerLink banner={first} className="md:flex-3">
        <span className="max-w-md">
          <span className="block text-banner font-extrabold">{first.title}</span>
          <span className="mt-3 block font-semibold">{first.subtitle}</span>
          <span className="mt-5 inline-flex h-button items-center bg-cta px-6 text-button font-extrabold text-cta-fg">
            Shop now
          </span>
        </span>
        <img
          src={first.imageUrl}
          alt=""
          className="hidden aspect-3/4 h-52 rotate-6 object-cover shadow-2xl sm:block"
        />
      </BannerLink>
      {others.length > 0 && (
        <div className="flex md:flex-2">
          {others.map((banner) => (
            <BannerLink key={banner.id} banner={banner} className="flex-1">
              <span>
                <span className="block text-price font-extrabold">{banner.title}</span>
                <span className="mt-3 block text-small font-semibold">{banner.subtitle}</span>
              </span>
            </BannerLink>
          ))}
        </div>
      )}
    </section>
  )
}

type BannerLinkProps = { banner: Banner; className: string; children: ReactNode }

// The banner's own picture, enlarged and blurred, gives each one a matching background.
function BannerLink({ banner, className, children }: BannerLinkProps) {
  return (
    <Link
      to={banner.ctaUrl}
      className={`group relative flex overflow-hidden p-6 ${className}`}
    >
      <img
        src={banner.imageUrl}
        alt=""
        className="absolute inset-0 size-full scale-125 object-cover blur-xl saturate-150 group-hover:brightness-125"
      />
      {/* Darkens the picture, so the white text is readable on any colour. */}
      <span className="absolute inset-0 bg-nav" />
      <span className="relative flex flex-1 items-center justify-evenly gap-gutter">{children}</span>
    </Link>
  )
}
