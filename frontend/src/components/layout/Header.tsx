import { type FormEvent } from "react";
import { Link, useLocation, useNavigate, useSearchParams } from "react-router";
import { useCart } from "../../features/cart/CartContext";
import { BRAND_NAME } from "../../lib/brand";
import { CartIcon, HeartIcon, MenuIcon, SearchIcon, UserIcon } from "../icons";

/**
 * Desktop: wordmark | wide search | "English | EUR" | wishlist, cart, account.
 * Mobile: menu button, wordmark and icons on one row; the search wraps onto its own full-width row.
 */
export function Header({ onOpenMenu }: { onOpenMenu: () => void }) {
  const navigate = useNavigate();
  const location = useLocation();
  const [params] = useSearchParams();
  const currentQ = location.pathname === "/store" ? (params.get("q") ?? "") : "";
  const { count } = useCart();

  function onSearch(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const q = String(new FormData(e.currentTarget).get("q") ?? "").trim();
    if (q.length >= 2) navigate(`/store?q=${encodeURIComponent(q)}`);
  }

  return (
    <header className="bg-page">
      <div className="mx-auto flex max-w-shell flex-wrap items-center gap-x-4 gap-y-3 px-4 py-3 md:flex-nowrap md:py-4">
        <button
          type="button"
          onClick={onOpenMenu}
          className="-ml-1 p-1 text-ink md:hidden"
          aria-label="Open menu"
        >
          <MenuIcon size={24} />
        </button>

        <Link to="/" className="text-2xl font-extrabold tracking-tight md:text-[1.75rem]" aria-label={`${BRAND_NAME} home`}>
          {BRAND_NAME}
          <span className="text-accent">.</span>
        </Link>

        {/* order-last + w-full puts the search on its own row on mobile; md:order-none brings it back inline. */}
        <form role="search" onSubmit={onSearch} className="order-last w-full md:order-none md:flex-1">
          <label className="flex h-11 items-center gap-3 rounded-control border border-ink px-3 focus-within:border-accent md:h-12">
            <SearchIcon className="shrink-0" />
            <span className="sr-only">Search the store</span>
            <input
              key={currentQ} // re-initialise when the URL's q changes (back/forward)
              name="q"
              type="search"
              defaultValue={currentQ}
              required
              minLength={2}
              maxLength={100}
              placeholder="Search games, gift cards and more"
              className="min-w-0 flex-1 bg-transparent text-nav font-semibold text-ink placeholder:text-ink-placeholder focus:outline-none"
            />
          </label>
        </form>

        <span className="hidden shrink-0 text-xs font-semibold whitespace-nowrap lg:block">
          English <span className="px-1 text-ink-muted">|</span> EUR
        </span>

        <nav aria-label="Account" className="ml-auto flex shrink-0 items-center gap-3 md:ml-0">
          <Link to="/" className="p-1 hover:text-accent" aria-label="Wishlist">
            <HeartIcon size={22} />
          </Link>
          <Link to="/cart" className="relative p-1 hover:text-accent" aria-label={count > 0 ? `Cart, ${count} item${count === 1 ? "" : "s"}` : "Cart"}>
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
          <Link to="/" className="flex items-center gap-1.5 p-1 text-xs font-semibold hover:text-accent" aria-label="Sign in or register">
            <UserIcon size={22} />
            <span className="hidden whitespace-nowrap lg:inline" aria-hidden="true">
              Sign in <span className="text-ink-muted">|</span> Register
            </span>
          </Link>
        </nav>
      </div>
    </header>
  );
}
