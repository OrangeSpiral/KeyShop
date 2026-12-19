import type { ReactNode } from 'react'
import { formatPrice } from '../../design/formatPrice'
import { totalCents, type CartLine } from './cart'

// The panel next to the items, on the cart and checkout pages. children: the
// button to the next step, and what there is to say about it.
export function OrderSummary({ lines, children }: { lines: CartLine[]; children: ReactNode }) {
  const count = lines.reduce((sum, line) => sum + line.quantity, 0)
  const total = formatPrice(totalCents(lines), 'EUR')
  return (
    <section aria-labelledby="summary-heading" className="bg-row p-5">
      <h2 id="summary-heading" className="text-section font-extrabold">
        Summary
      </h2>
      <p className="mt-5 flex justify-between text-small">
        {count} {count === 1 ? 'product' : 'products'}
        <span className="font-extrabold">{total}</span>
      </p>
      <p className="my-5 flex items-center justify-between border-t border-line pt-5 font-extrabold">
        Total
        <span className="text-heading">{total}</span>
      </p>
      {children}
    </section>
  )
}
