// The API sends money as whole cents: formatPrice(3499, 'EUR') → "€34.99".
export function formatPrice(cents: number, currency: string): string {
  return new Intl.NumberFormat('en-IE', { style: 'currency', currency }).format(cents / 100)
}
