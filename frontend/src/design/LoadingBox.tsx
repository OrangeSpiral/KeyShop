// An empty box, shown while a page loads.
export function LoadingBox() {
  return <div aria-busy="true" aria-label="Loading" className="h-80 animate-pulse bg-surface" />
}
