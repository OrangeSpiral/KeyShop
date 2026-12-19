import { useEffect } from 'react'
import { Link, Outlet, Route, Routes, useLocation, useNavigationType } from 'react-router'
import { BRAND_NAME } from './app/brand'
import { Header } from './app/Header'
import { useServerStatus } from './app/useServerStatus'
import { WakeUpBanner } from './app/WakeUpBanner'
import { pageWidth } from './design/pageWidth'
import { AccountPage } from './features/auth/AccountPage'
import { AuthPage } from './features/auth/AuthPage'
import { ProtectedRoute } from './features/auth/ProtectedRoute'
import { CartPage } from './features/cart/CartPage'
import { StorePage } from './features/catalog/StorePage'
import { CheckoutPage } from './features/checkout/CheckoutPage'
import { PaymentPage } from './features/checkout/PaymentPage'
import { HomePage } from './features/homepage/HomePage'
import { OrderPage } from './features/orders/OrderPage'
import { OrdersPage } from './features/orders/OrdersPage'
import { ProductPage } from './features/product/ProductPage'

export default function App() {
  const { state, retry } = useServerStatus()
  const serverUp = state.kind === 'up'
  useScrollToTop()

  return (
    <div className="flex min-h-screen flex-col">
      <WakeUpBanner state={state} onRetry={retry} />

      <Header serverUp={serverUp} />

      <main className="flex-1">
        <Routes>
          <Route path="/" element={<HomePage serverUp={serverUp} />} />
          {/* The homepage has bands from edge to edge. All other pages stay in the middle. */}
          <Route
            element={
              <div className={`${pageWidth} py-10`}>
                <Outlet />
              </div>
            }
          >
            <Route path="/store" element={<StorePage serverUp={serverUp} />} />
            <Route path="/search" element={<StorePage serverUp={serverUp} />} />
            <Route path="/products/:slug" element={<ProductPage serverUp={serverUp} />} />
            <Route path="/login" element={<AuthPage key="login" mode="login" serverUp={serverUp} />} />
            <Route
              path="/register"
              element={<AuthPage key="register" mode="register" serverUp={serverUp} />}
            />
            <Route path="/cart" element={<CartPage serverUp={serverUp} />} />
            {/* Only for signed-in users. <Outlet> is whichever page below matches. */}
            <Route
              element={
                <ProtectedRoute serverUp={serverUp}>
                  <Outlet />
                </ProtectedRoute>
              }
            >
              <Route path="/checkout" element={<CheckoutPage />} />
              <Route path="/pay/:paymentId" element={<PaymentPage />} />
              <Route path="/account" element={<AccountPage />} />
              <Route path="/account/orders" element={<OrdersPage />} />
              <Route path="/account/orders/:orderId" element={<OrderPage />} />
            </Route>
            <Route path="*" element={<NotFound />} />
          </Route>
        </Routes>
      </main>

      <footer className="bg-footer py-6 text-small text-fg-muted">
        <p className={pageWidth}>
          {BRAND_NAME} is a demo project built for an internship assignment. It is not affiliated
          with, endorsed by or connected to Eneba. Nothing here is for sale.
        </p>
      </footer>
    </div>
  )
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
