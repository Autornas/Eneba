import { Link } from "react-router";
import { ChevronRightIcon } from "../icons";

export type Crumb = { label: string; to?: string };

/** "Home › Store › Results" — the last crumb is the current page and isn't a link. */
export function Breadcrumbs({ items }: { items: Crumb[] }) {
  return (
    <nav aria-label="Breadcrumb">
      <ol className="flex flex-wrap items-center gap-1 text-xs text-ink-soft">
        {items.map((c, i) => {
          const last = i === items.length - 1;
          return (
            // Phones: the current page (always the page's h1 too) is hidden, so the trail of 44 px
            // tap targets fits on one row. Screen readers still get it from the h1.
            <li key={`${c.label}-${i}`} className={last && i > 0 ? "hidden items-center gap-1 md:flex" : "flex items-center gap-1"}>
              {i > 0 && <ChevronRightIcon size={12} className="text-ink-muted" />}
              {c.to && !last ? (
                <Link to={c.to} className="inline-flex min-h-11 min-w-11 items-center hover:text-ink hover:underline md:min-h-0 md:min-w-0">
                  {c.label}
                </Link>
              ) : (
                <span aria-current={last ? "page" : undefined} className="max-w-[24ch] truncate">
                  {c.label}
                </span>
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
