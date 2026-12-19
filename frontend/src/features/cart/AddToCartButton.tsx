import { Link } from 'react-router'
import type { Offer } from '../../api/products'
import { outlineButton, plainButton } from '../../design/buttons'
import { MAX_ITEMS } from './cart'
import { addToCart, useCart } from './cartStore'

export function AddToCartButton({ offer }: { offer: Offer }) {
  const cart = useCart()
  if (cart.some((item) => item.offerId === offer.id)) {
    return (
      <Link to="/cart" className={plainButton}>
        In cart
      </Link>
    )
  }
  if (offer.stock === 0) return <span className="font-semibold text-fg-muted">Sold out</span>
  if (cart.length >= MAX_ITEMS) return <span className="font-semibold text-fg-muted">Cart is full</span>
  return (
    <button
      type="button"
      onClick={() => addToCart(offer.id)}
      aria-label={`Add to cart, sold by ${offer.seller.name}`}
      className={outlineButton}
    >
      Add to cart
    </button>
  )
}
