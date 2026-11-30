import { useQueries } from "@tanstack/react-query";
import { useEffect } from "react";
import { Link } from "react-router";
import { getProduct, type Offer, type ProductDetail } from "../../api/catalog";
import { ButtonLink } from "../../components/ui/Button";
import { formatCents } from "../../lib/money";
import { useCart } from "./CartContext";
import { MAX_QUANTITY_PER_OFFER, type CartItem } from "./cartReducer";

/**
 * Placeholder cart (the real cart + checkout come later). It shows what's in localStorage with
 * CURRENT prices and stock from the API, which is exactly why the cart stores offer ids and not
 * prices: if a seller repriced or sold out since the item was added, this page shows the truth.
 */
export function CartPage() {
  const { cart, dispatch } = useCart();
  const slugs = [...new Set(cart.items.map((i) => i.productSlug))];
  const results = useQueries({
    queries: slugs.map((slug) => ({ queryKey: ["product", slug], queryFn: () => getProduct(slug) })),
  });
  const products = new Map<string, ProductDetail>();
  results.forEach((r) => r.data && products.set(r.data.slug, r.data));
  const loading = results.some((r) => r.isPending);

  const lines = cart.items.map((item) => {
    const product = products.get(item.productSlug);
    const offer = product?.offers.find((o) => o.id === item.offerId);
    return { item, product, offer };
  });

  // Live stock may have dropped below what's in the cart: lower those quantities. Lines whose
  // offer is gone or sold out are NOT removed silently; they stay, marked "Not available any
  // more", so the buyer sees what happened and removes them. (Runs after every render, but
  // only dispatches when a quantity is too high, so it settles after one pass.)
  useEffect(() => {
    for (const { item, offer } of lines) {
      if (offer && offer.stock > 0 && item.quantity > offer.stock) {
        dispatch({ type: "setQuantity", offerId: item.offerId, quantity: item.quantity, stock: offer.stock });
      }
    }
  });

  // Unavailable lines don't count towards the subtotal.
  const subtotal = lines.reduce((sum, l) => sum + (l.offer?.in_stock ? l.offer.price_cents * l.item.quantity : 0), 0);

  return (
    <div className="mx-auto max-w-shell px-4 py-8">
      <h1 className="text-section font-bold">Your cart</h1>
      {cart.items.length === 0 ? (
        <div className="mt-6 flex flex-col items-center gap-4 bg-card px-4 py-12 text-center">
          <p className="text-ink-muted">Your cart is empty.</p>
          <ButtonLink to="/store" variant="filled">
            Browse the store
          </ButtonLink>
        </div>
      ) : (
        <div className="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
          <ul className="space-y-2" aria-busy={loading}>
            {lines.map(({ item, product, offer }) => (
              <CartLine
                key={item.offerId}
                item={item}
                product={product}
                offer={offer}
                onQuantity={(q) => dispatch({ type: "setQuantity", offerId: item.offerId, quantity: q, stock: offer?.stock ?? 0 })}
                onRemove={() => dispatch({ type: "remove", offerId: item.offerId })}
              />
            ))}
          </ul>
          <aside className="self-start bg-panel p-5">
            <div className="flex items-baseline justify-between">
              <span className="text-sm font-bold">Subtotal</span>
              <span className="text-2xl font-extrabold tabular-nums">{formatCents(subtotal)}</span>
            </div>
            <p className="mt-2 text-xs text-ink-soft">Prices are live; the server re-checks price and stock at checkout.</p>
            <button type="button" disabled className="mt-4 h-11 w-full cursor-not-allowed rounded-control bg-buy/40 font-bold text-card">
              Checkout (coming soon)
            </button>
          </aside>
        </div>
      )}
    </div>
  );
}

function CartLine({
  item,
  product,
  offer,
  onQuantity,
  onRemove,
}: {
  item: CartItem;
  product: ProductDetail | undefined;
  offer: Offer | undefined;
  onQuantity: (q: number) => void;
  onRemove: () => void;
}) {
  if (!product) {
    return <li className="h-20 animate-pulse bg-card motion-reduce:animate-none" aria-label="Loading item" />;
  }
  const unavailable = !offer || !offer.in_stock;
  return (
    <li className="flex items-center gap-4 bg-card p-3">
      {product.image_url && <img src={product.image_url} alt="" width={48} height={64} className="h-16 w-12 shrink-0 object-cover" />}
      <div className="min-w-0 flex-1">
        <Link to={`/product/${product.slug}`} className="line-clamp-2 text-sm font-bold hover:underline">
          {product.name}
        </Link>
        <p className="text-xs text-ink-soft">{offer ? `Sold by ${offer.seller.name}` : "This offer no longer exists"}</p>
        {unavailable && <p className="text-xs font-bold text-region-local">Not available any more</p>}
      </div>
      {!unavailable && (
        <div className="flex items-center gap-1" role="group" aria-label="Quantity">
          <button type="button" onClick={() => onQuantity(item.quantity - 1)} className="size-8 rounded-control border border-ink/40 font-bold" aria-label="Decrease quantity">
            −
          </button>
          <span className="w-6 text-center text-sm font-bold tabular-nums" aria-live="polite">
            {item.quantity}
          </span>
          <button
            type="button"
            onClick={() => onQuantity(item.quantity + 1)}
            disabled={item.quantity >= Math.min(offer.stock, MAX_QUANTITY_PER_OFFER)}
            className="size-8 rounded-control border border-ink/40 font-bold disabled:opacity-40"
            aria-label="Increase quantity"
          >
            +
          </button>
        </div>
      )}
      <p className="w-20 text-right font-extrabold tabular-nums">{offer && !unavailable ? formatCents(offer.price_cents * item.quantity) : "—"}</p>
      <button type="button" onClick={onRemove} className="text-xs font-bold text-buy hover:underline">
        Remove
      </button>
    </li>
  );
}
