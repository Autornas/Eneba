import { Link, useLocation } from "react-router";
import { cx } from "../../lib/cx";
import { MenuIcon } from "../icons";
import { categoriesLink, dealsLink, isActiveLink, navLinks } from "./navLinks";

/** The darker band under the header. Hidden on phones, where the menu drawer replaces it. */
export function SecondaryNav() {
  const { pathname, search } = useLocation();
  const item = (to: string) =>
    cx(
      "flex h-full items-center px-3 text-nav font-semibold whitespace-nowrap transition-colors",
      // Active item: Eneba shows it as a dark tab with yellow text.
      isActiveLink(to, pathname, search) ? "bg-card text-buy" : "text-ink-soft hover:text-ink",
    );

  return (
    <nav aria-label="Categories" className="hidden bg-subnav md:block">
      <ul className="mx-auto flex h-11 max-w-shell items-center px-1">
        <li className="h-full">
          <Link to={categoriesLink.to} className={item(categoriesLink.to)}>
            <MenuIcon size={18} className="mr-2" />
            {categoriesLink.label}
          </Link>
        </li>
        {navLinks.map((l) => (
          <li key={l.to} className="h-full">
            <Link to={l.to} className={item(l.to)}>
              {l.label}
            </Link>
          </li>
        ))}
        <li className="ml-2">
          <Link
            to={dealsLink.to}
            className="rounded-cta border border-ink/30 bg-cta px-3 py-1 text-nav font-bold whitespace-nowrap hover:brightness-110"
          >
            {dealsLink.label}
          </Link>
        </li>
      </ul>
    </nav>
  );
}
