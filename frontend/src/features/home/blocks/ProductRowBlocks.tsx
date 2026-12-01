import { useEffect, useState, type ReactNode } from "react";
import type { BestsellersData, DealsData } from "../../../api/home";
import { ClockIcon } from "../../../components/icons";
import { ProductCard, ProductCardSkeleton } from "../../../components/ui/ProductCard";
import { BlockFrame } from "../BlockFrame";
import { ScrollRow } from "../components/ScrollRow";
import { formatCountdown } from "../homeText";
import type { BlockProps } from "../registry";

// Card widths: ~2.3 cards visible on a phone up to ~5.5 on desktop. The cut-off card at the
// edge tells the visitor the row scrolls, as on the reference.
const ITEM = "flex shrink-0 snap-start basis-[43%] sm:basis-[30%] md:basis-[22.5%] lg:basis-[17.5%]";

export function ProductRowSkeleton() {
  return (
    <div aria-hidden="true" className="flex gap-3 overflow-hidden">
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} className={ITEM}>
          <div className="w-full">
            <ProductCardSkeleton />
          </div>
        </div>
      ))}
    </div>
  );
}

/** Badge in the cover's top-right corner (the generated cover has its own tag top-left). */
function CardBadge({ children, className }: { children: ReactNode; className: string }) {
  return (
    <span
      className={`pointer-events-none absolute top-0 right-0 z-10 flex items-center gap-1 px-1.5 py-0.5 text-meta font-extrabold tabular-nums ${className}`}
    >
      {children}
    </span>
  );
}

export function BestsellersBlock({ block, band }: BlockProps) {
  return (
    <BlockFrame<BestsellersData>
      block={block}
      band={band}
      skeleton={<ProductRowSkeleton />}
      isEmpty={(d) => d.items.length === 0}
    >
      {(d) => (
        <ScrollRow label={block.title || "Bestsellers"}>
          {d.items.map(({ rank, product }) => (
            <li key={product.slug} className={`relative ${ITEM}`}>
              <CardBadge className="bg-accent text-card">
                <span className="sr-only">Rank </span>#{rank}
              </CardBadge>
              <ProductCard product={product} />
            </li>
          ))}
        </ScrollRow>
      )}
    </BlockFrame>
  );
}

/** Current time, ticking once a second: one timer for the whole row, not one per card. */
function useNow(): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const id = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(id);
  }, []);
  return now;
}

const endFmt = new Intl.DateTimeFormat("en-IE", { dateStyle: "medium", timeStyle: "short" });

export function DealsBlock({ block, band }: BlockProps) {
  return (
    <BlockFrame<DealsData> block={block} band={band} skeleton={<ProductRowSkeleton />} isEmpty={(d) => d.items.length === 0}>
      {(d) => <DealsRow label={block.title || "Deals"} items={d.items} />}
    </BlockFrame>
  );
}

function DealsRow({ label, items }: { label: string; items: DealsData["items"] }) {
  const now = useNow();
  // The response may be up to a minute old (HTTP cache): drop deals that ended since.
  const running = items.filter((it) => Date.parse(it.ends_at) > now);
  if (running.length === 0) return <p className="bg-card p-6 text-center text-ink-muted">Today's deals have ended. New ones soon.</p>;

  return (
    <ScrollRow label={label}>
      {running.map(({ ends_at, product }) => (
        <li key={product.slug} className={`relative ${ITEM}`}>
          <CardBadge className="bg-cta text-ink">
            <ClockIcon size={12} />
            {/* The ticking text is hidden from screen readers (it would be re-read every second). */}
            <span aria-hidden="true">{formatCountdown(Date.parse(ends_at) - now)}</span>
            <span className="sr-only">Deal ends {endFmt.format(new Date(ends_at))}</span>
          </CardBadge>
          <ProductCard product={product} />
        </li>
      ))}
    </ScrollRow>
  );
}
