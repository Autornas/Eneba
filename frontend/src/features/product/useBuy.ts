import { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import type { Offer } from "../../api/catalog";
import { useCart } from "../cart/CartContext";
import { MAX_QUANTITY_PER_OFFER } from "../cart/cartReducer";

export type BuyFeedback = { tone: "ok" | "limit"; text: string } | null;

/**
 * Add-to-cart / buy-now for one product page. Returns a short-lived feedback message for an
 * aria-live region ("Added to cart" or why nothing was added).
 */
export function useBuy(productSlug: string) {
  const { cart, dispatch } = useCart();
  const navigate = useNavigate();
  const [feedback, setFeedback] = useState<BuyFeedback>(null);

  useEffect(() => {
    if (!feedback) return;
    const t = window.setTimeout(() => setFeedback(null), 3000);
    return () => window.clearTimeout(t);
  }, [feedback]);

  const inCart = (offer: Offer) => cart.items.find((i) => i.offerId === offer.id)?.quantity ?? 0;
  const atLimit = (offer: Offer) => inCart(offer) >= Math.min(offer.stock, MAX_QUANTITY_PER_OFFER);

  function addToCart(offer: Offer): boolean {
    if (!offer.in_stock) return false;
    if (atLimit(offer)) {
      setFeedback({ tone: "limit", text: `You already have all ${inCart(offer)} available keys of this offer in your cart.` });
      return false;
    }
    dispatch({ type: "add", offerId: offer.id, productSlug, stock: offer.stock });
    setFeedback({ tone: "ok", text: "Added to cart" });
    return true;
  }

  /** Buy now = add (if there's room) and go to the cart. */
  function buyNow(offer: Offer) {
    if (!offer.in_stock) return;
    if (!atLimit(offer)) dispatch({ type: "add", offerId: offer.id, productSlug, stock: offer.stock });
    navigate("/cart");
  }

  return { addToCart, buyNow, feedback, inCart };
}
