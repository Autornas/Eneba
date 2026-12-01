import { Link } from "react-router";
import type { Offer, ProductDetail } from "../../api/catalog";
import { ButtonLink } from "../../components/ui/Button";
import { formatCents } from "../../lib/money";
import { MAX_QUANTITY_PER_OFFER, type CartItem } from "./cartReducer";
import { useCartLines } from "./useCartLines";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";

/**
 * Step 1 of checkout. Shows the localStorage cart with CURRENT prices and stock from the API;
 * lines that sold out or vanished since they were added are flagged and block checkout until
 * removed. Signed-out buyers who press Checkout go through /login and come back to /checkout.
 */
export function CartPage() {
  useDocumentTitle("Cart");
  const { lines, loading, subtotal, keyCount, hasUnavailable, dispatch } = useCartLines();

  return (
    <div className="mx-auto max-w-shell px-4 py-8">
      {lines.length === 0 ? (
        <div className="flex flex-col items-center gap-4 bg-card px-4 py-12 text-center">
          <h1 className="text-section font-bold">Your cart is empty</h1>
          <ButtonLink to="/store" variant="filled">
            Browse the store
          </ButtonLink>
        </div>
      ) : (
        <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_300px]">
          <section className="self-start bg-card" aria-busy={loading}>
            <h1 className="px-4 pt-4 pb-3 text-base font-bold">My cart</h1>
            <ul>
              {lines.map(({ item, product, offer, available }) => (
                <CartRow
                  key={item.offerId}
                  item={item}
                  product={product}
                  offer={offer}
                  available={available}
                  onQuantity={(q) => dispatch({ type: "setQuantity", offerId: item.offerId, quantity: q, stock: offer?.stock ?? 0 })}
                  onRemove={() => dispatch({ type: "remove", offerId: item.offerId })}
                />
              ))}
            </ul>
          </section>

          <aside className="self-start bg-panel p-5" aria-labelledby="cart-summary">
            <h2 id="cart-summary" className="text-lg font-bold">
              Summary
            </h2>
            {hasUnavailable ? (
              <p role="alert" className="mt-4 bg-card px-3 py-2 text-xs font-semibold text-region-local">
                Some items are not available any more. Remove them to continue.
              </p>
            ) : (
              <ButtonLink
                to="/checkout"
                variant="filled"
                className="mt-4 h-11 w-full aria-disabled:pointer-events-none aria-disabled:opacity-60"
                aria-disabled={loading}
              >
                Checkout
              </ButtonLink>
            )}
            <div className="mt-4 flex justify-between text-xs font-semibold">
              <span>
                {keyCount} {keyCount === 1 ? "item" : "items"}
              </span>
              <span className="tabular-nums">{formatCents(subtotal)}</span>
            </div>
            <div className="mt-4 flex items-baseline justify-between border-t border-ink/15 pt-4">
              <span className="text-sm font-bold">Total</span>
              <span className="text-2xl font-extrabold tabular-nums">{formatCents(subtotal)}</span>
            </div>
            <p className="mt-2 text-xs text-ink-soft">Prices are live; the server re-checks price and stock when you pay.</p>
          </aside>
        </div>
      )}
    </div>
  );
}

function CartRow({
  item,
  product,
  offer,
  available,
  onQuantity,
  onRemove,
}: {
  item: CartItem;
  product: ProductDetail | undefined;
  offer: Offer | undefined;
  available: boolean;
  onQuantity: (q: number) => void;
  onRemove: () => void;
}) {
  if (!product) {
    return <li className="mx-4 mb-4 h-24 animate-pulse bg-raised motion-reduce:animate-none" aria-label="Loading item" />;
  }
  return (
    <li className="flex gap-4 border-t border-ink/10 p-4">
      {product.image_url && <img src={product.image_url} alt="" width={72} height={96} className="h-24 w-[72px] shrink-0 object-cover" />}
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <p className="text-xs text-ink-soft">{offer ? <>Sold by <span className="font-bold text-ink">{offer.seller.name}</span></> : "This offer no longer exists"}</p>
        <Link to={`/product/${product.slug}`} className="line-clamp-2 py-0.5 text-sm font-bold hover:underline">
          {product.name}
        </Link>
        <p className="text-xs text-ink-muted">Digital product · key delivered instantly</p>
        {!available && <p className="text-xs font-bold text-region-local">Not available any more</p>}
      </div>
      <div className="flex shrink-0 flex-col items-end justify-between gap-2">
        <button type="button" onClick={onRemove} className="-mr-2 -mt-3 min-h-11 px-2 text-xs font-bold text-buy hover:underline md:mt-0 md:mr-0 md:min-h-0 md:px-0">
          Remove
        </button>
        <div className="flex items-center gap-3">
          {available && offer && (
            <div className="flex items-center gap-1" role="group" aria-label="Quantity">
              <button type="button" onClick={() => onQuantity(item.quantity - 1)} className="size-11 font-bold hover:bg-ink/10 md:size-7" aria-label="Decrease quantity">
                −
              </button>
              <span className="w-5 text-center text-sm font-bold tabular-nums" aria-live="polite">
                {item.quantity}
              </span>
              <button
                type="button"
                onClick={() => onQuantity(item.quantity + 1)}
                disabled={item.quantity >= Math.min(offer.stock, MAX_QUANTITY_PER_OFFER)}
                className="size-11 font-bold hover:bg-ink/10 disabled:opacity-40 md:size-7"
                aria-label="Increase quantity"
              >
                +
              </button>
            </div>
          )}
          <p className="w-20 text-right text-sm font-extrabold tabular-nums">{available && offer ? formatCents(offer.price_cents * item.quantity) : "—"}</p>
        </div>
      </div>
    </li>
  );
}
