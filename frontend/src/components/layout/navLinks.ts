// Secondary navigation: each entry is a pre-filtered store link. Slugs match the API
// (platform=playstation is labelled "PSN" like on Eneba).
export type NavLinkItem = { label: string; to: string };

export const navLinks: NavLinkItem[] = [
  { label: "Games", to: "/store?kind=game" },
  { label: "Gift cards", to: "/store?kind=gift_card" },
  { label: "Steam", to: "/store?platform=steam" },
  { label: "PSN", to: "/store?platform=playstation" },
  { label: "Xbox", to: "/store?platform=xbox" },
  { label: "Nintendo", to: "/store?platform=nintendo" },
];

export const categoriesLink: NavLinkItem = { label: "Categories", to: "/store" };

// Red promo pill (Eneba's "Cyber Monday" slot).
export const dealsLink: NavLinkItem = { label: "Top deals", to: "/store?sort=discount" };

/** True when the current URL is exactly this store link (same path and same query params). */
export function isActiveLink(to: string, pathname: string, search: string): boolean {
  const target = new URL(to, "http://x");
  if (target.pathname !== pathname) return false;
  const current = new URLSearchParams(search);
  const wanted = target.searchParams;
  if ([...current.keys()].length !== [...wanted.keys()].length) return false;
  for (const [k, v] of wanted) if (current.get(k) !== v) return false;
  return true;
}
