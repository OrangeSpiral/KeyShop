import { describe, expect, it } from 'vitest'
import { authUrl, loginUrl, nextPath } from './nextPath'

const read = (next: string) => nextPath(new URLSearchParams({ next }))

describe('authUrl', () => {
  it('remembers the current page', () => {
    expect(authUrl('/register', { pathname: '/cart', search: '' })).toBe('/register?next=%2Fcart')
  })

  it('keeps what the login and register pages already remember', () => {
    const login = { pathname: '/login', search: '?next=%2Fcart' }
    expect(authUrl('/register', login)).toBe('/register?next=%2Fcart')
    expect(authUrl('/login', { pathname: '/register', search: '' })).toBe('/login')
  })
})

describe('nextPath', () => {
  it('gives back the page that loginUrl remembered', () => {
    const url = loginUrl({ pathname: '/search', search: '?q=elden+ring&platform=steam' })
    expect(url.startsWith('/login?next=')).toBe(true)
    expect(nextPath(new URLSearchParams(url.split('?')[1]))).toBe('/search?q=elden+ring&platform=steam')
  })

  it('goes to the homepage without a next', () => {
    expect(nextPath(new URLSearchParams())).toBe('/')
  })

  it.each([
    'https://evil.com',
    '//evil.com',
    '/\\evil.com',
    '/\t/evil.com',
    'javascript:alert(1)',
    'account',
    '',
  ])('never leaves our site: %j', (next) => {
    expect(read(next)).toBe('/')
  })
})
