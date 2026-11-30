// The store's whole view state lives in the URL query string. This module is the only place
// that reads or writes it:
//
//   URL  --parseStoreParams-->  StoreState  --toSearchParams-->  URL   (canonical form)
//                                   |
//                                   +--toProductQuery-->  GET /api/products
//
// Components never touch URLSearchParams directly: they compute the next StoreState and
// navigate to its URL. Reload, back/forward and shared links therefore restore exactly the
// same view, and there is no second copy of the filters in React state that could drift.

import {
  isProductKind,
  isProductSort,
  type ProductKind,
  type ProductQuery,
  type ProductSort,
} from "../../api/catalog";

export const STORE_PAGE_SIZE = 24;
const MIN_QUERY = 2;
const MAX_QUERY = 100;
const SLUG = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const DIGITS = /^\d{1,9}$/; // cents up to 9 digits; keeps values far inside safe-integer range

export type StoreState = {
  q: string; // "" = no search
  platforms: string[];
  regions: string[];
  kinds: ProductKind[];
  minPrice: number | null; // cents
  maxPrice: number | null; // cents
  sort: ProductSort;
  page: number; // 1-based
};

/** A filter change: computes the next state from the current one (like a React state updater). */
export type StoreChange = (current: StoreState) => StoreState;

/** Slugs that exist, from GET /api/filters. Without them only the slug format is checked. */
export type KnownSlugs = { platforms: readonly string[]; regions: readonly string[] };

export const defaultSort = (q: string): ProductSort => (q ? "relevance" : "newest");

export const emptyState: StoreState = {
  q: "",
  platforms: [],
  regions: [],
  kinds: [],
  minPrice: null,
  maxPrice: null,
  sort: "newest",
  page: 1,
};

/** Splits "steam, XBOX,,steam" into ["steam", "xbox"] (trimmed, lower-case, unique). */
function splitList(raw: string | null): string[] {
  if (!raw) return [];
  const out: string[] = [];
  for (const part of raw.split(",")) {
    const v = part.trim().toLowerCase();
    if (v && !out.includes(v)) out.push(v);
  }
  return out;
}

function parseCents(raw: string | null): number | null {
  if (raw === null || !DIGITS.test(raw)) return null;
  return Number.parseInt(raw, 10);
}

/**
 * URL -> state. Never throws: anything invalid or unknown is dropped and the default is used,
 * so a hand-edited or outdated link still opens a working page.
 */
export function parseStoreParams(params: URLSearchParams, known?: KnownSlugs): StoreState {
  const qRaw = (params.get("q") ?? "").trim().replace(/\s+/g, " ");
  const q = qRaw.length >= MIN_QUERY && qRaw.length <= MAX_QUERY ? qRaw : "";

  const allowed = (values: string[], knownList: readonly string[] | undefined) =>
    values.filter((v) => SLUG.test(v) && (!knownList || knownList.includes(v)));

  let minPrice = parseCents(params.get("min_price"));
  let maxPrice = parseCents(params.get("max_price"));
  if (minPrice !== null && maxPrice !== null && minPrice > maxPrice) {
    [minPrice, maxPrice] = [maxPrice, minPrice]; // obviously swapped: keep the user's intent
  }

  const sortRaw = params.get("sort") ?? "";
  const sort = isProductSort(sortRaw) && (sortRaw !== "relevance" || q !== "") ? sortRaw : defaultSort(q);

  const pageRaw = params.get("page") ?? "";
  const page = DIGITS.test(pageRaw) && Number.parseInt(pageRaw, 10) >= 1 ? Number.parseInt(pageRaw, 10) : 1;

  return {
    q,
    platforms: allowed(splitList(params.get("platform")), known?.platforms),
    regions: allowed(splitList(params.get("region")), known?.regions),
    kinds: splitList(params.get("kind")).filter(isProductKind),
    minPrice,
    maxPrice,
    sort,
    page,
  };
}

/** State -> canonical URL query: fixed key order, defaults left out (page 1, default sort). */
export function toSearchParams(s: StoreState): URLSearchParams {
  const p = new URLSearchParams();
  if (s.q) p.set("q", s.q);
  if (s.platforms.length) p.set("platform", s.platforms.join(","));
  if (s.regions.length) p.set("region", s.regions.join(","));
  if (s.kinds.length) p.set("kind", s.kinds.join(","));
  if (s.minPrice !== null) p.set("min_price", String(s.minPrice));
  if (s.maxPrice !== null) p.set("max_price", String(s.maxPrice));
  if (s.sort !== defaultSort(s.q)) p.set("sort", s.sort);
  if (s.page > 1) p.set("page", String(s.page));
  return p;
}

/** "/store?…" for a state; used by links (pagination) and navigation. */
export const storeHref = (s: StoreState) => {
  const qs = toSearchParams(s).toString();
  return qs ? `/store?${qs}` : "/store";
};

/** State -> API request. */
export function toProductQuery(s: StoreState): ProductQuery {
  return {
    q: s.q || undefined,
    platform: s.platforms,
    region: s.regions,
    kind: s.kinds,
    min_price: s.minPrice ?? undefined,
    max_price: s.maxPrice ?? undefined,
    sort: s.sort,
    page: s.page,
    page_size: STORE_PAGE_SIZE,
  };
}

/**
 * Applies a filter change. Any change except an explicit page jumps back to page 1 (the old page
 * number means nothing for a different result set), and "relevance" falls back to the default
 * sort when the search is removed.
 */
export function changeFilters(s: StoreState, patch: Partial<Omit<StoreState, "page">>): StoreState {
  const next = { ...s, ...patch, page: 1 };
  // The search changed and the user hadn't picked a sort: use the new search's default.
  if (patch.q !== undefined && patch.sort === undefined && s.sort === defaultSort(s.q)) {
    next.sort = defaultSort(next.q);
  }
  // "relevance" means nothing without a search.
  if (next.sort === "relevance" && !next.q) next.sort = defaultSort("");
  return next;
}

/** Toggles one value in a list (checkbox click). */
export function toggle<T>(list: readonly T[], value: T): T[] {
  return list.includes(value) ? list.filter((v) => v !== value) : [...list, value];
}

/** Number of active filters, for the mobile "Filters (n)" button. Search and sort don't count. */
export function activeFilterCount(s: StoreState): number {
  return (
    s.platforms.length + s.regions.length + s.kinds.length + (s.minPrice !== null || s.maxPrice !== null ? 1 : 0)
  );
}

/**
 * Page buttons with gaps: pageItems(5, 20) -> [1, "gap", 4, 5, 6, "gap", 20].
 * Always shows first, last and one neighbour on each side of the current page.
 */
export function pageItems(current: number, total: number): (number | "gap")[] {
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1);
  const pages = new Set([1, total, current - 1, current, current + 1]);
  if (current <= 3) [2, 3, 4].forEach((p) => pages.add(p));
  if (current >= total - 2) [total - 3, total - 2, total - 1].forEach((p) => pages.add(p));
  const sorted = [...pages].filter((p) => p >= 1 && p <= total).sort((a, b) => a - b);
  const out: (number | "gap")[] = [];
  sorted.forEach((p, i) => {
    const prev = sorted[i - 1];
    if (i > 0 && p - prev === 2) out.push(prev + 1); // a "…" for one page is silly: show the page
    else if (i > 0 && p - prev > 2) out.push("gap");
    out.push(p);
  });
  return out;
}
