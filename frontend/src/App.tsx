import { useEffect } from 'react'
import {
  Link,
  Route,
  Routes,
  useLocation,
  useNavigationType,
  useSearchParams,
  type Location,
} from 'react-router'
import { BRAND_NAME } from './app/brand'
import { useServerStatus } from './app/useServerStatus'
import { WakeUpBanner } from './app/WakeUpBanner'
import { AccountPage } from './features/auth/AccountPage'
import { AuthPage } from './features/auth/AuthPage'
import { loginUrl } from './features/auth/nextPath'
import { ProtectedRoute } from './features/auth/ProtectedRoute'
import { useAuth } from './features/auth/useAuth'
import { StorePage } from './features/catalog/StorePage'
import { parseStoreQuery } from './features/catalog/storeQuery'
import { HomePage } from './features/homepage/HomePage'
import { ProductPage } from './features/product/ProductPage'
import { SearchBar } from './features/search/SearchBar'

export default function App() {
  const { state, retry } = useServerStatus()
  const serverUp = state.kind === 'up'
  const searchText = parseStoreQuery(useSearchParams()[0]).q
  const { user } = useAuth(serverUp)
  const location = useLocation()
  useScrollToTop()

  return (
    <div className="flex min-h-screen flex-col">
      <WakeUpBanner state={state} onRetry={retry} />

      <header className="px-gutter">
        <div className="mx-auto flex h-header max-w-page items-center gap-gutter">
          <Link to="/" className="text-logo font-extrabold tracking-tight">
            {BRAND_NAME}
            <span className="text-cta">.</span>
          </Link>
          <SearchBar key={searchText} initialText={searchText} serverUp={serverUp} />
          {/* While we don't know yet if someone is signed in, the link is there but not visible. */}
          <Link
            to={user ? '/account' : loginLink(location)}
            className={`font-semibold hover:text-cta ${user === undefined ? 'invisible' : ''}`}
          >
            {user ? 'Account' : 'Log in'}
          </Link>
        </div>
      </header>
      <nav className="h-nav bg-nav px-gutter" aria-label="Categories">
        <div className="mx-auto flex h-full max-w-page items-center gap-gutter font-semibold text-fg-soft">
          <Link to="/store" className="hover:text-fg">
            Store
          </Link>
        </div>
      </nav>

      <main className="mx-auto w-full max-w-page flex-1 px-gutter py-10">
        <Routes>
          <Route path="/" element={<HomePage serverUp={serverUp} />} />
          <Route path="/store" element={<StorePage serverUp={serverUp} />} />
          <Route path="/search" element={<StorePage serverUp={serverUp} />} />
          <Route path="/products/:slug" element={<ProductPage serverUp={serverUp} />} />
          <Route path="/login" element={<AuthPage key="login" mode="login" serverUp={serverUp} />} />
          <Route
            path="/register"
            element={<AuthPage key="register" mode="register" serverUp={serverUp} />}
          />
          <Route
            path="/account"
            element={
              <ProtectedRoute serverUp={serverUp}>
                <AccountPage />
              </ProtectedRoute>
            }
          />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </main>

      <footer className="bg-footer px-gutter py-6 text-small text-fg-muted">
        <p className="mx-auto max-w-page">
          {BRAND_NAME} is a demo project built for an internship assignment. It is not affiliated
          with, endorsed by or connected to Eneba. Nothing here is for sale.
        </p>
      </footer>
    </div>
  )
}

// The header's "Log in" link comes back to the current page. On the login and
// register pages it keeps the page they already remember.
function loginLink(location: Location): string {
  const isAuthPage = location.pathname === '/login' || location.pathname === '/register'
  return isAuthPage ? `/login${location.search}` : loginUrl(location)
}

// A new page starts at the top. The browser only does this by itself for full
// page loads. "POP" is Back or Forward, where it restores the old position.
function useScrollToTop() {
  const { pathname } = useLocation()
  const navigationType = useNavigationType()
  useEffect(() => {
    if (navigationType !== 'POP') window.scrollTo(0, 0)
  }, [pathname, navigationType])
}

function NotFound() {
  return (
    <>
      <h1 className="text-heading font-bold">Page not found</h1>
      <Link to="/store" className="mt-4 inline-block text-cta hover:underline">
        Go to the store
      </Link>
    </>
  )
}
