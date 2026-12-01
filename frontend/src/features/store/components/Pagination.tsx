import { Link } from "react-router";
import { ChevronLeftIcon, ChevronRightIcon } from "../../../components/icons";
import { cx } from "../../../lib/cx";
import { pageItems, storeHref, type StoreState } from "../storeState";

/**
 * Numbered pages with prev/next. Every page is a real link (<a href="/store?…&page=3">), so it
 * can be opened in a new tab, shared, and the browser's back button returns to the last page.
 */
export function Pagination({ state, totalPages }: { state: StoreState; totalPages: number }) {
  if (totalPages <= 1) return null;
  const href = (page: number) => storeHref({ ...state, page });
  const arrow = "flex size-11 items-center justify-center rounded-control border border-ink/70 md:size-8";

  return (
    <nav aria-label="Pagination" className="mt-8 flex justify-center">
      <ul className="flex items-center gap-1.5">
        <li>
          {state.page > 1 ? (
            <Link to={href(state.page - 1)} className={cx(arrow, "hover:bg-ink/10")} aria-label="Previous page">
              <ChevronLeftIcon size={16} />
            </Link>
          ) : (
            <span className={cx(arrow, "opacity-40")} aria-hidden="true">
              <ChevronLeftIcon size={16} />
            </span>
          )}
        </li>
        {pageItems(state.page, totalPages).map((item, i) =>
          item === "gap" ? (
            <li key={`gap-${i}`} aria-hidden="true" className="px-1 text-sm font-bold text-ink-muted">
              …
            </li>
          ) : (
            <li key={item}>
              <Link
                to={href(item)}
                aria-label={`Page ${item}`}
                aria-current={item === state.page ? "page" : undefined}
                className={cx(
                  "flex h-11 min-w-11 items-center justify-center px-1.5 text-sm font-bold tabular-nums md:h-8 md:min-w-8",
                  item === state.page ? "text-buy" : "hover:text-accent",
                )}
              >
                {item}
              </Link>
            </li>
          ),
        )}
        <li>
          {state.page < totalPages ? (
            <Link to={href(state.page + 1)} className={cx(arrow, "hover:bg-ink/10")} aria-label="Next page">
              <ChevronRightIcon size={16} />
            </Link>
          ) : (
            <span className={cx(arrow, "opacity-40")} aria-hidden="true">
              <ChevronRightIcon size={16} />
            </span>
          )}
        </li>
      </ul>
    </nav>
  );
}
