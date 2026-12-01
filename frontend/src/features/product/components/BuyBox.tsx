import type { Offer, ProductDetail } from "../../../api/catalog";
import { CartPlusIcon, CheckCircleIcon, InfoIcon } from "../../../components/icons";
import { cx } from "../../../lib/cx";
import { discountPercent, formatCents, formatDiscount } from "../../../lib/money";
import type { BuyFeedback } from "../useBuy";
import { SellerBadge } from "./SellerBadge";

/** Price line used by the buy box, offer rows and the mobile bar: "€59.99 -34%" + big price. */
export function OfferPrice({ offer, retailCents, size = "lg" }: { offer: Offer; retailCents: number; size?: "lg" | "md" }) {
  const discount = discountPercent(offer.price_cents, retailCents);
  return (
    <div className={size === "lg" ? "" : "text-right"}>
      {discount > 0 && (
        // ink-soft, not ink-muted: this sits on the panel colour in the buy box (contrast 5.9 vs 3.7).
        <p className="text-meta text-ink-soft">
          <s>{formatCents(retailCents)}</s> <span className="font-bold text-lime">{formatDiscount(discount)}</span>
        </p>
      )}
      <p className={cx("font-extrabold tabular-nums", size === "lg" ? "text-[2rem] leading-10" : "text-lg leading-6")}>
        {formatCents(offer.price_cents)}
      </p>
    </div>
  );
}

/**
 * The buy panel: best offer's seller, price, Buy now + add to cart, and a link to the other
 * offers. On desktop it's sticky in the right column; on phones it sits under the title.
 */
export function BuyBox({
  product,
  onAddToCart,
  onBuyNow,
  feedback,
}: {
  product: ProductDetail;
  onAddToCart: (offer: Offer) => void;
  onBuyNow: (offer: Offer) => void;
  feedback: BuyFeedback;
}) {
  const inStock = product.offers.filter((o) => o.in_stock);
  const best = inStock[0];
  const others = inStock.slice(1);

  if (!best) {
    return (
      <div className="bg-panel p-5">
        <p className="text-lg font-extrabold">Out of stock</p>
        <p className="mt-1 text-sm text-ink-soft">
          No seller has keys for this edition right now.
          {product.editions.some((e) => e.in_stock && e.slug !== product.slug) && " Other editions below are available."}
        </p>
        <button type="button" disabled className="mt-4 h-11 w-full cursor-not-allowed rounded-control bg-buy/40 font-bold text-card">
          Buy now
        </button>
      </div>
    );
  }

  // The discount here is for the shown (best) offer; the API's discount_percent uses the same
  // offer, so card, listing and buy box agree.
  return (
    <div className="bg-panel p-5">
      <p className="mb-3 text-micro font-bold tracking-wide text-buy uppercase">Best offer</p>
      <SellerBadge name={best.seller.name} rating={best.seller.rating} />

      <div className="mt-4">
        <OfferPrice offer={best} retailCents={product.retail_price_cents} />
        <p className="mt-1 flex items-center gap-1 text-xs text-ink-soft">
          <InfoIcon size={12} /> Final price, no hidden fees. Key delivered instantly.
        </p>
      </div>

      <div className="mt-4 flex gap-2">
        <button
          type="button"
          onClick={() => onBuyNow(best)}
          className="h-11 flex-1 rounded-control bg-buy font-bold text-card hover:brightness-95"
        >
          Buy now
        </button>
        <button
          type="button"
          onClick={() => onAddToCart(best)}
          aria-label="Add to cart"
          title="Add to cart"
          className="flex h-11 w-12 items-center justify-center rounded-control border border-ink hover:bg-ink/10"
        >
          <CartPlusIcon size={22} />
        </button>
      </div>

      {/* aria-live: screen readers announce "Added to cart" without moving focus. */}
      <p aria-live="polite" className="mt-2 min-h-5 text-xs font-semibold">
        {feedback && (
          <span className={cx("inline-flex items-center gap-1", feedback.tone === "ok" ? "text-accent-text" : "text-buy")}>
            {feedback.tone === "ok" && <CheckCircleIcon size={14} />}
            {feedback.text}
          </span>
        )}
      </p>

      {others.length > 0 && (
        <a href="#offers" className="mt-2 block border-t border-page pt-3 text-center text-sm font-bold text-buy hover:underline">
          +{others.length} offer{others.length === 1 ? "" : "s"} from {formatCents(Math.min(...others.map((o) => o.price_cents)))}
        </a>
      )}
    </div>
  );
}
