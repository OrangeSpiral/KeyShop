import { useQuery } from '@tanstack/react-query'
import { fetchMe } from '../../api/auth'

// Where the signed-in user is stored. Login and logout write here too, so the
// whole page changes at once.
export const meKey = ['me']

// user is undefined while we don't know yet, and null for a visitor who isn't
// signed in. The session cookie can't be read by JavaScript, so we ask the API.
export function useAuth(serverUp: boolean) {
  const { data, isError, refetch } = useQuery({
    queryKey: meKey,
    queryFn: ({ signal }) => fetchMe(signal),
    enabled: serverUp,
  })
  return { user: data, isError, retry: () => void refetch() }
}
