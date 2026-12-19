import { Link } from 'react-router'
import { yellowButton } from '../../design/buttons'

export function EmptyCart() {
  return (
    <div className="bg-surface p-6 md:p-10">
      <h1 className="text-heading font-bold">Your cart is empty</h1>
      <Link to="/store" className={`${yellowButton} mt-6`}>
        Go to the store
      </Link>
    </div>
  )
}
