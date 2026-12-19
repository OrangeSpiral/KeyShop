import { useQuery, type QueryClient } from '@tanstack/react-query'
import { fetchMe, type User } from '../../api/auth'
import { ordersKey } from '../orders/orderKeys'

// Where the signed-in user is stored.
const meKey = ['me']

// Login and register call this, so the whole page changes at once.
export async function setUser(queryClient: QueryClient, user: User) {
  // An older "who am I" request that is still running would undo this.
  await queryClient.cancelQueries({ queryKey: meKey })
  // If someone else's session just ended, their orders could still be here.
  queryClient.removeQueries({ queryKey: ordersKey })
  queryClient.setQueryData(meKey, user)
}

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
