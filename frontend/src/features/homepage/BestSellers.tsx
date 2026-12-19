import type { Product } from '../../api/products'
import { ProductCard } from '../../design/ProductCard'
import { cardGrid } from './cardGrid'

export function BestSellers({ title, products }: { title: string; products: Product[] }) {
  if (products.length === 0) return null
  return (
    <section aria-label={title}>
      <h2 className="text-heading font-bold">{title}</h2>
      <ul className={cardGrid}>
        {products.map((product) => (
          <li key={product.id}>
            <ProductCard product={product} />
          </li>
        ))}
      </ul>
    </section>
  )
}
