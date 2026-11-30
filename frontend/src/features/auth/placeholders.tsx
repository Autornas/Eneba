import { ButtonLink } from "../../components/ui/Button";
import { useAuth } from "./useAuth";

// Protected placeholders: checkout comes in step 8, order history after it.

export function CheckoutPlaceholder() {
  const { user } = useAuth();
  return (
    <div className="mx-auto max-w-shell px-4 py-16 text-center">
      <h1 className="text-section font-bold">Checkout</h1>
      <p className="mt-2 text-ink-soft">Signed in as {user?.email}. Payment and key delivery come in the next step.</p>
      <ButtonLink to="/cart" variant="outlined" className="mt-6">
        Back to cart
      </ButtonLink>
    </div>
  );
}

export function OrdersPlaceholder() {
  const { user } = useAuth();
  return (
    <div className="mx-auto max-w-shell px-4 py-16 text-center">
      <h1 className="text-section font-bold">My orders</h1>
      <p className="mt-2 text-ink-soft">No orders yet for {user?.email}. Your keys will appear here after checkout.</p>
      <ButtonLink to="/store" variant="filled" className="mt-6">
        Browse the store
      </ButtonLink>
    </div>
  );
}
