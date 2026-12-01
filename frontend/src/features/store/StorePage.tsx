import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useNavigate, useSearchParams } from "react-router";
import { getFilters, listProducts, type Filters } from "../../api/catalog";
import { FilterIcon } from "../../components/icons";
import { Breadcrumbs } from "../../components/ui/Breadcrumbs";
import { Button } from "../../components/ui/Button";
import { ProductGridState } from "../../components/ui/ProductGrid";
import { ActiveFilters } from "./components/ActiveFilters";
import { FilterSidebar } from "./components/FilterSidebar";
import { MobileFilters } from "./components/MobileFilters";
import { Pagination } from "./components/Pagination";
import { SortSelect } from "./components/SortSelect";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";
import {
  activeFilterCount,
  changeFilters,
  emptyState,
  parseStoreParams,
  storeHref,
  toProductQuery,
  toSearchParams,
  type KnownSlugs,
  type StoreChange,
  type StoreState,
} from "./storeState";

/** Page title that follows the filters, e.g. "Results for “elden”", "Steam games", "Gift cards". */
function storeTitle(s: StoreState, f: Filters | undefined): string {
  if (s.q) return `Results for “${s.q}”`;
  const kind = s.kinds.length === 1 ? f?.kinds.find((k) => k.slug === s.kinds[0])?.name : undefined;
  const platform = s.platforms.length === 1 ? f?.platforms.find((p) => p.slug === s.platforms[0])?.name : undefined;
  if (platform && kind) return `${platform} ${kind.toLowerCase()}`;
  if (kind) return kind;
  if (platform) return `${platform} games, gift cards and more`;
  return "Games, gift cards and more";
}

export function StorePage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const [filtersOpen, setFiltersOpen] = useState(false);

  // Facets: which platforms/regions exist (for validating the URL) and their counts.
  const filtersQ = useQuery({ queryKey: ["filters"], queryFn: getFilters, staleTime: 5 * 60_000 });
  const known = useMemo<KnownSlugs | undefined>(
    () =>
      filtersQ.data && {
        platforms: filtersQ.data.platforms.map((p) => p.slug),
        regions: filtersQ.data.regions.map((r) => r.slug),
      },
    [filtersQ.data],
  );

  // The URL is the single source of truth: everything below is derived from it.
  const state = useMemo(() => parseStoreParams(params, known), [params, known]);
  useDocumentTitle(state.q ? `Results for “${state.q}”` : "Store");
  const apiQuery = toProductQuery(state);

  const productsQ = useQuery({
    queryKey: ["products", apiQuery],
    queryFn: () => listProducts(apiQuery),
    // Wait for the facets so unknown slugs are already dropped (the API would 400 on them).
    // If /api/filters fails we still load products with format-checked slugs.
    enabled: !filtersQ.isPending,
    // Keep showing the previous page's cards while the next one loads: no flash of skeletons.
    placeholderData: keepPreviousData,
  });

  // Rewrite a messy or invalid URL into its canonical form (replace: no extra history entry).
  useEffect(() => {
    if (filtersQ.isPending) return;
    const canonical = toSearchParams(state).toString();
    if (canonical !== params.toString()) navigate(storeHref(state), { replace: true });
  }, [state, params, filtersQ.isPending, navigate]);

  // A page past the end (e.g. after filtering an old link) jumps to the last real page.
  const totalPages = productsQ.data?.total_pages ?? 0;
  useEffect(() => {
    if (!productsQ.isPlaceholderData && totalPages > 0 && state.page > totalPages) {
      navigate(storeHref({ ...state, page: totalPages }), { replace: true });
    }
  }, [productsQ.isPlaceholderData, totalPages, state, navigate]);

  // Every change becomes a navigation to the new URL (the Layout then scrolls to the top).
  // Changes are updater functions applied to the latest *requested* state, not the state this
  // render saw: React Router runs navigations as transitions, so two quick clicks would both
  // start from the old URL and the second would undo the first. `latest` is reset from the URL
  // whenever it changes (including back/forward).
  const latest = useRef(state);
  useEffect(() => {
    latest.current = state;
  }, [state]);
  const update = useCallback(
    (change: StoreChange) => {
      latest.current = change(latest.current);
      navigate(storeHref(latest.current));
    },
    [navigate],
  );

  const title = storeTitle(state, filtersQ.data);
  const updating = productsQ.isFetching && productsQ.isPlaceholderData;
  const nFilters = activeFilterCount(state);
  const clearFilters = (
    <Button variant="outlined" onClick={() => update(() => emptyState)}>
      Clear filters
    </Button>
  );
  const sidebar = <FilterSidebar state={state} filters={filtersQ.data} onChange={update} />;

  return (
    <div className="mx-auto max-w-shell px-4 py-5">
      <Breadcrumbs items={[{ label: "Home", to: "/" }, { label: "Store", to: "/store" }, ...(title.startsWith("Games,") ? [] : [{ label: title }])]} />
      <h1 className="mt-3 text-[1.625rem] leading-tight font-bold md:text-[1.75rem]">{title}</h1>

      <div className="mt-5 grid gap-5 md:grid-cols-[220px_minmax(0,1fr)]">
        {/* Desktop: sidebar. Phones get the same panel inside a drawer (see MobileFilters). */}
        <aside aria-label="Filters" className="hidden self-start md:block">
          {/* The sections are h3s: this keeps the outline h1 > h2 > h3 (the phone drawer has a visible h2). */}
          <h2 className="sr-only">Filters</h2>
          {sidebar}
        </aside>

        <section aria-label="Results" aria-busy={productsQ.isFetching}>
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() => setFiltersOpen(true)}
              className="flex min-h-11 items-center gap-2 rounded-full bg-chip px-4 py-1.5 text-xs font-bold md:hidden"
            >
              <FilterIcon size={16} />
              Filters{nFilters > 0 && ` (${nFilters})`}
            </button>
            <ActiveFilters state={state} onChange={update} />
          </div>

          <div className="mt-3 mb-4 flex items-center justify-between gap-3">
            {/* role=status: screen readers announce the new count after each filter change. */}
            <p role="status" className="flex items-center gap-2 text-xs font-bold">
              {productsQ.data ? `${productsQ.data.total} results` : " "}
              {updating && (
                <span className="inline-flex items-center gap-1.5 font-semibold text-ink-soft">
                  <span className="size-3 animate-spin rounded-full border-2 border-ink-soft border-t-transparent motion-reduce:animate-none" />
                  Updating…
                </span>
              )}
            </p>
            <SortSelect
              value={state.sort}
              searching={state.q !== ""}
              onChange={(sort) => update((s) => changeFilters(s, { sort }))}
            />
          </div>

          {/* Product cards are h3s; this h2 keeps the outline h1 > h2 > h3 on phones too. */}
          <h2 className="sr-only">Products</h2>
          {/* Previous results stay visible but dimmed while the next page/filter loads. */}
          <div className={updating ? "opacity-60 transition-opacity" : "transition-opacity"}>
            <ProductGridState
              layout="sidebar"
              products={productsQ.data?.items}
              isPending={productsQ.isPending}
              error={productsQ.error}
              onRetry={() => void productsQ.refetch()}
              emptyText={state.q ? `Nothing matches “${state.q}” with these filters.` : "No products match these filters."}
              emptyAction={clearFilters}
            />
          </div>

          {productsQ.data && <Pagination state={state} totalPages={productsQ.data.total_pages} />}
        </section>
      </div>

      <MobileFilters
        open={filtersOpen}
        onClose={() => setFiltersOpen(false)}
        total={productsQ.data?.total}
        loading={productsQ.isFetching}
      >
        {sidebar}
      </MobileFilters>
    </div>
  );
}
