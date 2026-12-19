import { useMutation } from '@tanstack/react-query'
import { Link } from 'react-router'
import { logout } from '../../api/auth'
import { plainButton, yellowButton } from '../../design/buttons'
import { formatDate } from '../../design/formatDate'
import { useAuth } from './useAuth'

// Only shown inside ProtectedRoute, so there is a user.
export function AccountPage() {
  const { user } = useAuth(true)
  const signOut = useMutation({
    mutationFn: logout,
    // A full page load, so nothing of this user stays in the browser's memory.
    onSuccess: () => window.location.assign('/'),
  })
  if (!user) return null

  return (
    <div className="bg-surface p-6 md:p-10">
      <h1 className="text-heading font-bold">Your account</h1>
      <dl className="mt-6 grid gap-2">
        <dt className="text-small text-fg-muted">Email address</dt>
        <dd className="font-semibold break-words">{user.email}</dd>
        <dt className="mt-2 text-small text-fg-muted">Member since</dt>
        <dd className="font-semibold">{formatDate(user.createdAt)}</dd>
      </dl>
      <div className="mt-6 flex gap-3">
        <Link to="/account/orders" className={yellowButton}>
          Your orders
        </Link>
        <button
          type="button"
          onClick={() => signOut.mutate()}
          disabled={signOut.isPending}
          className={`${plainButton} disabled:opacity-50`}
        >
          Log out
        </button>
      </div>
      {signOut.isError && (
        <p role="alert" className="mt-4 font-semibold text-region-other">
          {signOut.error.message}
        </p>
      )}
    </div>
  )
}
