import { BRAND_NAME } from './app/brand'
import { useServerStatus } from './app/useServerStatus'
import { WakeUpBanner } from './app/WakeUpBanner'

export default function App() {
  const { state, retry } = useServerStatus()

  return (
    <div className="flex min-h-screen flex-col">
      <WakeUpBanner state={state} onRetry={retry} />

      <header className="px-gutter">
        <div className="mx-auto flex h-header max-w-page items-center">
          <a href="/" className="text-logo font-extrabold tracking-tight">
            {BRAND_NAME}
            <span className="text-cta">.</span>
          </a>
        </div>
      </header>
      <nav className="h-nav bg-nav" aria-label="Categories" />

      <main className="mx-auto w-full max-w-page flex-1 px-gutter py-10">
        <h1 className="text-heading font-bold">Day 1 skeleton</h1>
        <section className="mt-6 max-w-md bg-surface p-5">
          <h2 className="text-meta font-extrabold uppercase text-fg-muted">Backend status</h2>
          <dl className="mt-4 grid grid-cols-2 gap-y-2">
            <dt className="text-fg-muted">API</dt>
            <dd className="font-extrabold">{state.kind === 'up' ? 'connected' : state.kind}</dd>
            <dt className="text-fg-muted">Database</dt>
            <dd className={state.kind === 'up' ? 'font-extrabold text-positive' : 'font-extrabold'}>
              {state.kind === 'up' ? state.health.db : '-'}
            </dd>
          </dl>
        </section>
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
