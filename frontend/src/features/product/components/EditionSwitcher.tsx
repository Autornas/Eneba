import { Link } from "react-router";
import type { ProductDetail } from "../../../api/catalog";
import { PlatformIcon } from "../../../components/icons";
import { cx } from "../../../lib/cx";
import { formatCents } from "../../../lib/money";

/**
 * "Other editions": the same title on other platforms/regions. Each option is a link to that
 * edition's own product page (they are separate products with their own offers).
 */
export function EditionSwitcher({ product }: { product: ProductDetail }) {
  if (product.editions.length < 2) return null;
  return (
    <section aria-labelledby="editions-title">
      <h2 id="editions-title" className="mb-3 text-sm font-bold">
        Other editions
      </h2>
      <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2 xl:grid-cols-3">
        {product.editions.map((e) => {
          const current = e.slug === product.slug;
          return (
            <li key={e.slug}>
              <Link
                to={`/product/${e.slug}`}
                aria-current={current ? "page" : undefined}
                className={cx(
                  "flex items-center gap-2.5 rounded-control border px-3 py-2.5 text-sm transition-colors",
                  current ? "border-buy bg-card" : "border-ink/20 bg-raised hover:border-accent",
                )}
              >
                <PlatformIcon slug={e.platform.slug} size={18} className="shrink-0" />
                <span className="min-w-0 flex-1">
                  <span className="block truncate font-bold">{e.platform.name}</span>
                  <span className={cx("text-micro font-bold uppercase", e.region.slug === "global" ? "text-accent-text" : "text-region-local")}>
                    {e.region.name}
                  </span>
                </span>
                <span className={cx("text-sm font-extrabold tabular-nums", !e.in_stock && "font-semibold text-ink-muted")}>
                  {e.lowest_price_cents !== null ? formatCents(e.lowest_price_cents) : "Out of stock"}
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
