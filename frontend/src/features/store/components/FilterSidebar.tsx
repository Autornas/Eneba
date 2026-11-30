import type { Filters } from "../../../api/catalog";
import { isProductKind } from "../../../api/catalog";
import { changeFilters, toggle, type StoreChange, type StoreState } from "../storeState";
import { CheckboxFilter } from "./CheckboxFilter";
import { FilterSection } from "./FilterSection";
import { PriceFilter } from "./PriceFilter";

/**
 * The filter panel. It owns no filter state: it renders `state` (parsed from the URL) and sends
 * changes up as updater functions, which the page applies and writes back to the URL.
 */
export function FilterSidebar({
  state,
  filters,
  onChange,
}: {
  state: StoreState;
  filters: Filters | undefined;
  onChange: (change: StoreChange) => void;
}) {
  const priceSelected = state.minPrice !== null || state.maxPrice !== null ? 1 : 0;

  return (
    <div className="bg-panel">
      <FilterSection title="Price range (EUR)" selected={priceSelected}>
        <PriceFilter
          minCents={state.minPrice}
          maxCents={state.maxPrice}
          onApply={(minPrice, maxPrice) => onChange((s) => changeFilters(s, { minPrice, maxPrice }))}
        />
      </FilterSection>

      {filters ? (
        <>
          <FilterSection title="Product type" selected={state.kinds.length}>
            <CheckboxFilter
              label="Product type"
              options={filters.kinds}
              selected={state.kinds}
              onToggle={(slug) => {
                if (isProductKind(slug)) onChange((s) => changeFilters(s, { kinds: toggle(s.kinds, slug) }));
              }}
            />
          </FilterSection>
          <FilterSection title="Region" selected={state.regions.length}>
            <CheckboxFilter
              label="Region"
              options={filters.regions}
              selected={state.regions}
              onToggle={(slug) => onChange((s) => changeFilters(s, { regions: toggle(s.regions, slug) }))}
            />
          </FilterSection>
          <FilterSection title="Platform" selected={state.platforms.length}>
            <CheckboxFilter
              label="Platform"
              options={filters.platforms}
              selected={state.platforms}
              onToggle={(slug) => onChange((s) => changeFilters(s, { platforms: toggle(s.platforms, slug) }))}
              searchable
            />
          </FilterSection>
        </>
      ) : (
        <div aria-hidden="true" className="animate-pulse space-y-3 p-4 motion-reduce:animate-none">
          {Array.from({ length: 8 }, (_, i) => (
            <div key={i} className="h-4 rounded-control bg-page/70" />
          ))}
        </div>
      )}
    </div>
  );
}
