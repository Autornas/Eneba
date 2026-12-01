import type { Offer, ProductDetail } from "../../../api/catalog";
import { cx } from "../../../lib/cx";
import { OfferPrice } from "./BuyBox";
import { SellerBadge } from "./SellerBadge";

function OfferRow({ offer, retailCents, onBuy }: { offer: Offer; retailCents: number; onBuy: (o: Offer) => void }) {
  return (
    <li className={cx("flex items-center gap-3 bg-card px-4 py-3 sm:gap-5", !offer.in_stock && "opacity-50")}>
      <div className="min-w-0 flex-1">
        <SellerBadge name={offer.seller.name} rating={offer.seller.rating} />
      </div>
      <p className="hidden text-xs text-ink-soft sm:block">
        {offer.in_stock ? `${offer.stock} key${offer.stock === 1 ? "" : "s"} left` : "Out of stock"}
      </p>
      <OfferPrice offer={offer} retailCents={retailCents} size="md" />
      <button
        type="button"
        onClick={() => onBuy(offer)}
        disabled={!offer.in_stock}
        aria-label={`Buy from ${offer.seller.name}`}
        className="h-11 shrink-0 rounded-control border border-ink px-4 md:h-9 text-sm font-bold hover:bg-ink/10 disabled:cursor-not-allowed disabled:hover:bg-transparent"
      >
        {offer.in_stock ? "Buy" : "Sold out"}
      </button>
    </li>
  );
}

/**
 * "Recommended offer" (cheapest in stock) and "N other offers" (the rest; out-of-stock ones last
 * and disabled — the API already orders them that way).
 */
export function OfferList({ product, onBuy }: { product: ProductDetail; onBuy: (o: Offer) => void }) {
  const [recommended, ...rest] = product.offers.filter((o) => o.in_stock);
  const others = [...rest, ...product.offers.filter((o) => !o.in_stock)];

  return (
    <section id="offers" aria-labelledby="offers-title" className="scroll-mt-4">
      <h2 id="offers-title" className="mb-3 text-lg font-bold">
        Recommended offer
      </h2>
      {recommended ? (
        <ul>
          <OfferRow offer={recommended} retailCents={product.retail_price_cents} onBuy={onBuy} />
        </ul>
      ) : (
        <p className="bg-card px-4 py-4 text-sm text-ink-muted">No seller has stock right now.</p>
      )}

      {others.length > 0 && (
        <>
          <h3 className="mt-6 mb-3 text-lg font-bold">
            <span className="text-accent-text">{others.length}</span> other offer{others.length === 1 ? "" : "s"}
          </h3>
          <ul className="space-y-2">
            {others.map((o) => (
              <OfferRow key={o.id} offer={o} retailCents={product.retail_price_cents} onBuy={onBuy} />
            ))}
          </ul>
        </>
      )}
    </section>
  );
}
