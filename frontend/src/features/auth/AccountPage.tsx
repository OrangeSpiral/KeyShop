import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { logout } from '../../api/auth'
import { yellowButton } from '../../design/buttons'
import { formatDate } from '../../design/formatDate'
import { meKey, useAuth } from './useAuth'

// Only shown inside ProtectedRoute, so there is a user.
export function AccountPage() {
  const { user } = useAuth(true)
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const signOut = useMutation({
    mutationFn: logout,
    onSuccess: async () => {
      // Leave first: without a user, this page would send them to the login page.
      await navigate('/')
      queryClient.setQueryData(meKey, null)
    },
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
      <button
        type="button"
        onClick={() => signOut.mutate()}
        disabled={signOut.isPending}
        className={`${yellowButton} mt-6 disabled:opacity-50`}
      >
        Log out
      </button>
      {signOut.isError && (
        <p role="alert" className="mt-4 font-semibold text-region-other">
          {signOut.error.message}
        </p>
      )}
    </div>
  )
}
