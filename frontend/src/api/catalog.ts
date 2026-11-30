import { api } from "./client";

// Types mirror backend/internal/catalog/model.go. All prices are integer cents (EUR).

export type Ref = { slug: string; name: string };

export type ProductKind = "game" | "dlc" | "gift_card" | "subscription";

export type ProductSort = "relevance" | "price_asc" | "price_desc" | "newest" | "discount" | "name";

export type ProductSummary = {
  slug: string;
  name: string;
  image_url: string | null;
  platform: Ref;
  region: Ref;
  kind: ProductKind;
  release_date: string | null; // YYYY-MM-DD
  retail_price_cents: number;
  lowest_price_cents: number | null; // cheapest in-stock offer; null when out of stock
  discount_percent: number | null; // vs retail; null when out of stock
  offer_count: number; // offers with stock
  in_stock: boolean;
};

export type ProductPage = {
  items: ProductSummary[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
};

export type Offer = {
  id: number;
  seller: { name: string; rating: number };
  price_cents: number;
  stock: number;
  in_stock: boolean;
};

export type ProductDetail = ProductSummary & {
  description: string;
  offers: Offer[]; // cheapest in-stock first, out-of-stock last
};

export type Facet = { slug: string; name: string; count: number };

export type Filters = {
  platforms: Facet[];
  regions: Facet[];
  kinds: Facet[];
  price_range: { min_cents: number | null; max_cents: number | null };
};

export type ProductQuery = {
  platform?: string[];
  region?: string[];
  kind?: ProductKind[];
  min_price?: number; // cents
  max_price?: number; // cents
  q?: string; // >= 2 characters
  sort?: ProductSort; // default: relevance with q, newest without
  page?: number; // >= 1
  page_size?: number; // 1-48, default 24
};

/** Serialises a query the way the API expects: lists comma-separated, empty values left out. */
export function productQueryString(query: ProductQuery): string {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query) as [string, unknown][]) {
    if (value === undefined || value === null || value === "") continue;
    if (Array.isArray(value)) {
      if (value.length > 0) params.set(key, value.join(","));
    } else {
      params.set(key, String(value));
    }
  }
  return params.toString();
}

export const listProducts = (query: ProductQuery = {}) => {
  const qs = productQueryString(query);
  return api<ProductPage>(`/products${qs ? `?${qs}` : ""}`);
};

export const getProduct = (slug: string) => api<ProductDetail>(`/products/${encodeURIComponent(slug)}`);

export const getFilters = () => api<Filters>("/filters");
