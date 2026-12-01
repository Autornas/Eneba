import type { ProductSummary } from "./catalog";
import { api } from "./client";

// Types mirror backend/internal/home/*. The homepage is a layout (GET /api/home) plus one
// endpoint per block; each block component fetches its own endpoint.

/** One entry of the homepage layout. `type` picks the component, `endpoint` is its data. */
export type HomeBlock = {
  id: string;
  type: string; // not a closed union: the API may send types this build doesn't know yet
  title: string;
  endpoint: string; // "/api/home/..."
  show_all: string | null; // site-relative "Show all" link
};

export type Banner = {
  id: string;
  title: string;
  subtitle: string;
  cta_text: string;
  href: string;
  color_from: string;
  color_to: string;
  accent: string;
  image_urls: string[];
  ends_at: string | null;
};

export type BannersData = { hero: Banner | null; side: Banner[] };

export type Shortcut = { id: string; label: string; icon: string; href: string };
export type ShortcutsData = { items: Shortcut[] };

export type DealsData = { items: { ends_at: string; product: ProductSummary }[] };
export type BestsellersData = { items: { rank: number; product: ProductSummary }[] };
export type GiftCardsData = { items: { color_from: string; color_to: string; product: ProductSummary }[] };

export const getHomeLayout = () => api<HomeBlock[]>("/home");

/**
 * Fetches a block's data from the endpoint the layout gave it. Only same-origin /api paths are
 * followed (the database enforces that too), so the layout can never send the browser elsewhere.
 */
export function getBlock<T>(endpoint: string): Promise<T> {
  if (!/^\/api\/[a-z0-9/_-]+$/.test(endpoint)) {
    return Promise.reject(new Error(`refusing to fetch block endpoint "${endpoint}"`));
  }
  return api<T>(endpoint.slice("/api".length));
}
