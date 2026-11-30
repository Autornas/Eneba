import type { Offer } from "../../../api/catalog";
import { formatCents } from "../../../lib/money";

/**
 * Phones: a bar fixed to the bottom with the best price and "Buy now", so buying is always one
 * tap away while scrolling through offers and the description. The page adds bottom padding so
 * the bar never covers the footer.
 */
export function MobileBuyBar({ offer, onBuyNow }: { offer: Offer | undefined; onBuyNow: (o: Offer) => void }) {
  return (
    <div className="fixed inset-x-0 bottom-0 z-40 flex items-center gap-3 border-t border-ink/10 bg-card px-4 py-3 shadow-[0_-8px_24px_rgba(0,0,0,0.35)] lg:hidden">
      <div className="flex-1">
        <p className="text-micro text-ink-muted uppercase">{offer ? "Best price" : "Unavailable"}</p>
        <p className="text-lg leading-6 font-extrabold tabular-nums">{offer ? formatCents(offer.price_cents) : "Out of stock"}</p>
      </div>
      <button
        type="button"
        disabled={!offer}
        onClick={() => offer && onBuyNow(offer)}
        className="h-11 rounded-control bg-buy px-6 font-bold text-card disabled:cursor-not-allowed disabled:opacity-40"
      >
        Buy now
      </button>
    </div>
  );
}
