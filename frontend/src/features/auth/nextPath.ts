import type { Location } from 'react-router'

type Page = Pick<Location, 'pathname' | 'search'>

// The login page's address, remembering the page to come back to:
// /account → /login?next=%2Faccount
export function loginUrl({ pathname, search }: Page): string {
  return `/login?${new URLSearchParams({ next: pathname + search })}`
}

// The header's links to the login and register pages. They come back to the current
// page, or on those two pages themselves, to the page they already remember.
export function authUrl(to: '/login' | '/register', location: Page): string {
  const isAuthPage = location.pathname === '/login' || location.pathname === '/register'
  const search = isAuthPage ? location.search : loginUrl(location).slice('/login'.length)
  return to + search
}

// Reads that page from the URL. Anyone can make a link with any "next", so only
// paths on our own site count: "//evil.com" and "/\evil.com" are other sites to
// a browser. Everything else goes to the homepage.
export function nextPath(params: URLSearchParams): string {
  const next = params.get('next') ?? '/'
  const url = URL.canParse(next, 'https://our.site') ? new URL(next, 'https://our.site') : null
  if (!next.startsWith('/') || url?.origin !== 'https://our.site') return '/'
  return url.pathname + url.search
}
