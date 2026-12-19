import { Link, useLocation, useSearchParams } from 'react-router'
import { Icon } from '../design/Icon'
import { platformNames, typeNames } from '../design/labels'
import { authUrl } from '../features/auth/nextPath'
import { useAuth } from '../features/auth/useAuth'
import { useCart } from '../features/cart/cartStore'
import { parseStoreQuery } from '../features/catalog/storeQuery'
import { SearchBar } from '../features/search/SearchBar'
import { BRAND_NAME } from './brand'

// The menu only links to the store with a filter or sort, never to single products.
const menu = [
  { to: '/store?sort=newest', label: 'New releases' },
  { to: '/store?price_max=10', label: 'Under €10' },
  { to: '/store?platform=steam', label: platformNames.steam },
  { to: '/store?platform=xbox', label: platformNames.xbox },
  { to: '/store?platform=psn', label: platformNames.psn },
  { to: '/store?platform=nintendo', label: platformNames.nintendo },
  { to: '/store?type=gift_card', label: typeNames.gift_card },
  { to: '/store?type=subscription', label: typeNames.subscription },
]

export function Header({ serverUp }: { serverUp: boolean }) {
  const searchText = parseStoreQuery(useSearchParams()[0]).q
  return (
    <header>
      {/* On a phone, the search bar gets its own row below the logo and icons. */}
      <div className="mx-auto flex max-w-page flex-wrap items-center gap-gutter px-gutter py-4 md:h-header md:flex-nowrap md:py-0">
        <Link to="/" className="text-logo font-extrabold tracking-tight">
          {BRAND_NAME}
          <span className="text-cta">.</span>
        </Link>
        <div className="order-last w-full md:order-none md:max-w-searchbar md:flex-1">
          <SearchBar key={searchText} initialText={searchText} serverUp={serverUp} />
        </div>
        <div className="ml-auto flex items-center gap-gutter">
          <CartLink />
          <AccountLinks serverUp={serverUp} />
        </div>
      </div>

      <nav aria-label="Categories" className="bg-nav">
        {/* Too wide for a phone, where you can swipe it sideways. */}
        <ul className="mx-auto flex h-nav max-w-page items-center gap-gutter no-scrollbar overflow-x-auto px-gutter font-semibold whitespace-nowrap text-fg-soft">
          <li>
            <Link to="/store" className="flex items-center gap-2 hover:text-fg">
              <Icon name="menu" />
              All products
            </Link>
          </li>
          {menu.map(({ to, label }) => (
            <li key={to}>
              <Link to={to} className="hover:text-fg">
                {label}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
    </header>
  )
}

function CartLink() {
  const count = useCart().reduce((sum, item) => sum + item.quantity, 0)
  return (
    <Link to="/cart" aria-label={`Cart, items: ${count}`} className="relative hover:text-cta">
      <Icon name="cart" className="size-7" />
      {count > 0 && (
        <span className="absolute -top-2 -right-2 min-w-5 rounded-full bg-danger px-1 py-1 text-center text-meta font-extrabold text-fg">
          {count}
        </span>
      )}
    </Link>
  )
}

function AccountLinks({ serverUp }: { serverUp: boolean }) {
  const { user } = useAuth(serverUp)
  const location = useLocation()
  if (user) {
    return (
      <Link to="/account" className="flex items-center gap-2 text-small font-semibold hover:text-cta">
        <Icon name="user" />
        Account
      </Link>
    )
  }
  // While we don't know yet if someone is signed in, the links are there but not visible.
  // A phone only has room for the first one. The login page links to registering.
  return (
    <div
      className={`flex items-center gap-2 text-small font-semibold ${user === undefined ? 'invisible' : ''}`}
    >
      <Icon name="user" />
      <Link to={authUrl('/login', location)} className="hover:text-cta">
        Log in
      </Link>
      <span aria-hidden="true" className="hidden sm:inline">|</span>
      <Link to={authUrl('/register', location)} className="hidden hover:text-cta sm:inline">
        Register
      </Link>
    </div>
  )
}
