import { Link, useLocation, useSearchParams } from "react-router";
import { useCart } from "../../features/cart/CartContext";
import { BRAND_NAME } from "../../lib/brand";
import { SearchBox } from "../../features/search/SearchBox";
import { CartIcon, HeartIcon, MenuIcon } from "../icons";
import { AccountMenu } from "./AccountMenu";

/**
 * Desktop: wordmark | wide search | "English | EUR" | wishlist, cart, account.
 * Mobile: menu button, wordmark and icons on one row; the search wraps onto its own full-width row.
 */
export function Header({ onOpenMenu }: { onOpenMenu: () => void }) {
  const location = useLocation();
  const [params] = useSearchParams();
  const currentQ = location.pathname === "/store" ? (params.get("q") ?? "") : "";
  const { count } = useCart();

  return (
    <header className="bg-page">
      <div className="mx-auto flex max-w-shell flex-wrap items-center gap-x-4 gap-y-3 px-4 py-3 md:flex-nowrap md:py-4">
        <button
          type="button"
          onClick={onOpenMenu}
          className="-ml-2.5 flex size-11 items-center justify-center text-ink md:hidden"
          aria-label="Open menu"
        >
          <MenuIcon size={24} />
        </button>

        <Link to="/" className="py-1.5 text-2xl font-extrabold tracking-tight md:text-[1.75rem]" aria-label={`${BRAND_NAME} home`}>
          {BRAND_NAME}
          <span className="text-accent">.</span>
        </Link>

        {/* order-last + w-full puts the search on its own row on mobile; md:order-none brings it back inline. */}
        <SearchBox initialQuery={currentQ} className="order-last w-full md:order-none md:flex-1" />

        <span className="hidden shrink-0 text-xs font-semibold whitespace-nowrap lg:block">
          English <span className="px-1 text-ink-muted">|</span> EUR
        </span>

        <nav aria-label="Account" className="-mr-2 ml-auto flex shrink-0 items-center md:mr-0 md:ml-0 md:gap-1">
          <Link to="/" className="flex size-11 items-center justify-center hover:text-accent" aria-label="Wishlist">
            <HeartIcon size={22} />
          </Link>
          <Link to="/cart" className="relative flex size-11 items-center justify-center hover:text-accent" aria-label={count > 0 ? `Cart, ${count} item${count === 1 ? "" : "s"}` : "Cart"}>
            <CartIcon size={22} />
            {count > 0 && (
              <span
                aria-hidden="true"
                className="absolute -top-1 -right-1.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-buy px-1 text-[10px] font-extrabold text-card tabular-nums"
              >
                {count > 99 ? "99+" : count}
              </span>
            )}
          </Link>
          <AccountMenu />
        </nav>
      </div>
    </header>
  );
}
