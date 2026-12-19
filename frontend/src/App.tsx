import { Link, Navigate, Route, Routes } from 'react-router'
import { BRAND_NAME } from './app/brand'
import { useServerStatus } from './app/useServerStatus'
import { WakeUpBanner } from './app/WakeUpBanner'
import { StorePage } from './features/catalog/StorePage'

export default function App() {
  const { state, retry } = useServerStatus()

  return (
    <div className="flex min-h-screen flex-col">
      <WakeUpBanner state={state} onRetry={retry} />

      <header className="px-gutter">
        <div className="mx-auto flex h-header max-w-page items-center">
          <Link to="/" className="text-logo font-extrabold tracking-tight">
            {BRAND_NAME}
            <span className="text-cta">.</span>
          </Link>
        </div>
      </header>
      <nav className="h-nav bg-nav" aria-label="Categories" />

      <main className="mx-auto w-full max-w-page flex-1 px-gutter py-10">
        <Routes>
          <Route path="/store" element={<StorePage serverUp={state.kind === 'up'} />} />
          {/* Until the homepage exists (PLAN.md, day 4), "/" opens the store. */}
          <Route path="/" element={<Navigate to="/store" replace />} />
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
