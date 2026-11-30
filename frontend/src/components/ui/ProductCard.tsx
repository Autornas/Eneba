import { Link } from "react-router";
import type { ProductSummary } from "../../api/catalog";
import { cx } from "../../lib/cx";
import { formatCents, formatDiscount } from "../../lib/money";
import { PlatformIcon } from "../icons";

/**
 * Store card, laid out like Eneba's:
 * cover (3:4) with a platform strip on its bottom edge, 2-line title, region in coloured caps,
 * "From <retail struck through> -X%", and the big price.
 */
export function ProductCard({ product: p }: { product: ProductSummary }) {
  const discount = p.in_stock && p.discount_percent ? p.discount_percent : 0;

  return (
    <Link
      to={`/product/${p.slug}`}
      // A transparent border reserves the 1px so the teal hover border doesn't shift the layout.
      className="group flex w-full flex-col rounded-card border border-transparent bg-card transition-colors hover:border-accent focus-visible:border-accent"
    >
      {/* aspect-ratio reserves the image's space before it loads: no layout shift. */}
      <div className="relative aspect-[3/4] overflow-hidden bg-chip">
        {p.image_url && (
          <img
            src={p.image_url}
            alt="" // decorative: the title below already names the product
            width={300}
            height={400}
            loading="lazy"
            decoding="async"
            className={cx(
              "h-full w-full object-cover transition-transform duration-300 group-hover:scale-[1.03] motion-reduce:transition-none",
              !p.in_stock && "opacity-40 grayscale",
            )}
          />
        )}
        <div className="absolute inset-x-0 bottom-0 flex items-center justify-center gap-1 bg-black/65 py-1 text-micro font-bold">
          <PlatformIcon slug={p.platform.slug} size={12} />
          {p.platform.name}
        </div>
      </div>

      <div className="flex flex-1 flex-col p-2.5">
        {/* min-h of exactly two lines keeps every price on the same baseline across a row. */}
        <h3 className="line-clamp-2 min-h-[2.25rem] text-card-title font-bold">{p.name}</h3>
        <p
          className={cx(
            "mt-1 truncate text-meta font-bold uppercase",
            // Eneba colours the region green when it works for the visitor and red when it may not.
            // We don't know the visitor's country, so: worldwide = teal, region-locked = pink.
            p.region.slug === "global" ? "text-accent-text" : "text-region-local",
          )}
        >
          {p.region.name}
        </p>

        <div className="mt-auto pt-3">
          {p.in_stock && p.lowest_price_cents !== null ? (
            <>
              <p className="text-meta text-ink-muted">
                From
                {discount > 0 && (
                  <>
                    {" "}
                    <s>{formatCents(p.retail_price_cents)}</s>{" "}
                    <span className="font-bold text-lime">{formatDiscount(discount)}</span>
                  </>
                )}
              </p>
              {/* tabular-nums: digits have equal width, so prices line up in the grid. */}
              <p className="text-price font-extrabold tabular-nums">{formatCents(p.lowest_price_cents)}</p>
            </>
          ) : (
            <>
              <p className="text-meta text-ink-muted">&nbsp;</p>
              {/* Same line height as the price (leading-7) so out-of-stock cards keep the row's height. */}
              <p className="text-base leading-7 font-extrabold whitespace-nowrap text-ink-muted">Out of stock</p>
            </>
          )}
        </div>
      </div>
    </Link>
  );
}

/** Placeholder with the same box sizes as ProductCard, so nothing jumps when data arrives. */
export function ProductCardSkeleton() {
  return (
    <div aria-hidden="true" className="flex animate-pulse flex-col bg-card motion-reduce:animate-none">
      <div className="aspect-[3/4] bg-chip" />
      <div className="flex flex-col gap-2 p-2.5">
        <div className="h-3 w-11/12 rounded-control bg-chip" />
        <div className="h-3 w-2/3 rounded-control bg-chip" />
        <div className="mt-1 h-2.5 w-1/3 rounded-control bg-chip" />
        <div className="mt-4 h-2.5 w-1/2 rounded-control bg-chip" />
        <div className="h-6 w-2/5 rounded-control bg-chip" />
      </div>
    </div>
  );
}
