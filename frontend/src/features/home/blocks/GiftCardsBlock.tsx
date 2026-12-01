import { Link } from "react-router";
import type { GiftCardsData } from "../../../api/home";
import { PlatformIcon } from "../../../components/icons";
import { cx } from "../../../lib/cx";
import { formatCents } from "../../../lib/money";
import { BlockFrame } from "../BlockFrame";
import { ScrollRow } from "../components/ScrollRow";
import { giftCardTitle, safeColor } from "../homeText";
import type { BlockProps } from "../registry";

const ITEM = "flex shrink-0 snap-start basis-[43%] sm:basis-[30%] md:basis-[22.5%] lg:basis-[17.5%]";

/** Big coloured tiles, one per gift card (the reference's "Popular gift cards" row). */
export function GiftCardsBlock({ block, band }: BlockProps) {
  return (
    <BlockFrame<GiftCardsData>
      block={block}
      band={band}
      skeleton={<GiftCardsSkeleton />}
      isEmpty={(d) => d.items.length === 0}
    >
      {(d) => (
        <ScrollRow label={block.title || "Gift cards"}>
          {d.items.map(({ product: p, color_from, color_to }) => (
            <li key={p.slug} className={ITEM}>
              <Link
                to={`/product/${p.slug}`}
                style={{
                  backgroundImage: `linear-gradient(160deg, ${safeColor(color_from, "#311178")}, ${safeColor(color_to, "#150733")})`,
                }}
                className="group relative flex aspect-[5/7] w-full flex-col overflow-hidden p-3 ring-1 ring-transparent transition hover:ring-accent"
              >
                {/* Our own motif: a large faint platform glyph instead of the brand's logo. */}
                <PlatformIcon
                  slug={p.platform.slug}
                  size={150}
                  className="pointer-events-none absolute -right-8 -bottom-6 opacity-15 transition-transform duration-300 group-hover:scale-105 motion-reduce:transition-none"
                />
                <p className="text-meta font-bold tracking-wider text-ink-soft uppercase">{p.platform.name}</p>
                <h3 className="mt-auto text-lg leading-tight font-extrabold">{giftCardTitle(p)}</h3>
                <p className="mt-1 text-meta font-bold text-ink-soft uppercase">{p.region.name}</p>
                <p className={cx("mt-3 text-sm font-extrabold tabular-nums", !p.in_stock && "text-ink-muted")}>
                  {p.in_stock && p.lowest_price_cents !== null ? `From ${formatCents(p.lowest_price_cents)}` : "Out of stock"}
                </p>
              </Link>
            </li>
          ))}
        </ScrollRow>
      )}
    </BlockFrame>
  );
}

function GiftCardsSkeleton() {
  return (
    <div aria-hidden="true" className="flex animate-pulse gap-3 overflow-hidden motion-reduce:animate-none">
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} className={ITEM}>
          <div className="aspect-[5/7] w-full bg-card" />
        </div>
      ))}
    </div>
  );
}
