// Where orders and payments are stored in the query cache. They all start the
// same, so logging in can remove them at once (see useAuth.ts).
export const ordersKey = ['orders']
export const orderKey = (id: number | string) => [...ordersKey, 'order', String(id)]
