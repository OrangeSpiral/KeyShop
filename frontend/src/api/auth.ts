import { ApiError, getJSON, postJSON } from './client'

export type User = {
  id: number
  email: string
  createdAt: string
}

export type Credentials = { email: string; password: string }

// The signed-in user, or null for a visitor who isn't signed in (401).
export async function fetchMe(signal?: AbortSignal): Promise<User | null> {
  try {
    return await getJSON<User>('/api/auth/me', signal)
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) return null
    throw error
  }
}

export const login = (credentials: Credentials) => postJSON<User>('/api/auth/login', credentials)
export const register = (credentials: Credentials) =>
  postJSON<User>('/api/auth/register', credentials)
export const logout = () => postJSON<void>('/api/auth/logout')
