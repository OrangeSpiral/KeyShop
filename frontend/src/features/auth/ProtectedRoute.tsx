import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router'
import { yellowButton } from '../../design/buttons'
import { loginUrl } from './nextPath'
import { useAuth } from './useAuth'

// Shows its page to signed-in users and sends everyone else to the login page,
// which brings them back here. This is only for convenience: what keeps data
// safe is that the API checks the session on every request.
export function ProtectedRoute({ serverUp, children }: { serverUp: boolean; children: ReactNode }) {
  const { user, isError, retry } = useAuth(serverUp)
  const location = useLocation()

  if (user) return children
  if (user === null) return <Navigate to={loginUrl(location)} replace />
  if (isError) {
    return (
      <div role="alert" className="bg-surface p-5">
        <p className="font-semibold">Couldn't check if you are signed in.</p>
        <button type="button" onClick={retry} className={`${yellowButton} mt-4`}>
          Try again
        </button>
      </div>
    )
  }
  return <div aria-busy="true" aria-label="Loading" className="h-80 animate-pulse bg-surface" />
}
