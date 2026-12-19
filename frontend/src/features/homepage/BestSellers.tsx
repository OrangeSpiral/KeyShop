import type { Product } from '../../api/products'
import { ProductCard } from '../../design/ProductCard'
import { ProductRow, rowItem } from './ProductRow'

export function BestSellers({ title, products }: { title: string; products: Product[] }) {
  if (products.length === 0) return null
  return (
    // The store shows the most sold products first.
    <ProductRow title={title} showAllUrl="/store">
      {products.map((product) => (
        <li key={product.id} className={rowItem}>
          <ProductCard product={product} />
        </li>
      ))}
    </ProductRow>
  )
}
