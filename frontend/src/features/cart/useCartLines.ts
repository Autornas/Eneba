import { useQueries } from "@tanstack/react-query";
import { useEffect } from "react";
import { getProduct, type Offer, type ProductDetail } from "../../api/catalog";
import { useCart } from "./CartContext";
import type { CartItem } from "./cartReducer";

export type CartLine = {
  item: CartItem;
  product: ProductDetail | undefined; // undefined while loading
  offer: Offer | undefined; // undefined when the offer no longer exists
  available: boolean; // false: offer gone or sold out
};

/**
 * The cart joined with CURRENT prices and stock from the API (cart and checkout pages). This is
 * why the cart stores offer ids and not prices: if a seller repriced or sold out since the item
 * was added, these lines show the truth, and the server re-checks both at checkout anyway.
 */
export function useCartLines() {
  const { cart, dispatch } = useCart();
  const slugs = [...new Set(cart.items.map((i) => i.productSlug))];
  const results = useQueries({
    queries: slugs.map((slug) => ({ queryKey: ["product", slug], queryFn: () => getProduct(slug) })),
  });
  const products = new Map<string, ProductDetail>();
  results.forEach((r) => r.data && products.set(r.data.slug, r.data));
  const loading = results.some((r) => r.isPending);

  const lines: CartLine[] = cart.items.map((item) => {
    const product = products.get(item.productSlug);
    const offer = product?.offers.find((o) => o.id === item.offerId);
    return { item, product, offer, available: !!offer?.in_stock };
  });

  // Live stock may have dropped below what's in the cart: lower those quantities. Lines whose
  // offer is gone or sold out are NOT removed silently; they stay, flagged, so the buyer sees what
  // happened and removes them. (Runs after every render, but only dispatches when a quantity is
  // too high, so it settles after one pass.)
  useEffect(() => {
    for (const { item, offer } of lines) {
      if (offer && offer.stock > 0 && item.quantity > offer.stock) {
        dispatch({ type: "setQuantity", offerId: item.offerId, quantity: item.quantity, stock: offer.stock });
      }
    }
  });

  // Unavailable lines don't count towards the subtotal.
  const subtotal = lines.reduce((sum, l) => sum + (l.available && l.offer ? l.offer.price_cents * l.item.quantity : 0), 0);
  const keyCount = lines.reduce((n, l) => n + (l.available ? l.item.quantity : 0), 0);
  const hasUnavailable = !loading && lines.some((l) => !l.available);

  return { lines, loading, subtotal, keyCount, hasUnavailable, dispatch };
}
