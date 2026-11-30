import { CloseIcon } from "../../../components/icons";
import { formatCents } from "../../../lib/money";
import { changeFilters, emptyState, type StoreChange, type StoreState } from "../storeState";

type Chip = { key: string; label: string; clear: Partial<StoreState> };

/** Removable chips for the active filters ("Platform (2) ×") plus "Clear all". */
export function ActiveFilters({ state, onChange }: { state: StoreState; onChange: (change: StoreChange) => void }) {
  const chips: Chip[] = [];
  if (state.q) chips.push({ key: "q", label: `“${state.q}”`, clear: { q: "" } });
  if (state.kinds.length) chips.push({ key: "kind", label: `Product type (${state.kinds.length})`, clear: { kinds: [] } });
  if (state.regions.length) chips.push({ key: "region", label: `Region (${state.regions.length})`, clear: { regions: [] } });
  if (state.platforms.length) {
    chips.push({ key: "platform", label: `Platform (${state.platforms.length})`, clear: { platforms: [] } });
  }
  if (state.minPrice !== null || state.maxPrice !== null) {
    const from = state.minPrice !== null ? formatCents(state.minPrice) : "€0";
    const to = state.maxPrice !== null ? formatCents(state.maxPrice) : "any";
    chips.push({ key: "price", label: `${from} – ${to}`, clear: { minPrice: null, maxPrice: null } });
  }
  if (chips.length === 0) return null;

  return (
    <ul aria-label="Active filters" className="flex flex-wrap items-center gap-2">
      {chips.map((c) => (
        <li key={c.key}>
          <button
            type="button"
            onClick={() => onChange((s) => changeFilters(s, c.clear))}
            className="flex items-center gap-1.5 rounded-full bg-chip py-1.5 pr-2.5 pl-3.5 text-xs font-bold hover:bg-card"
          >
            {c.label}
            <CloseIcon size={14} aria-hidden="true" />
            <span className="sr-only">Remove filter</span>
          </button>
        </li>
      ))}
      <li>
        <button
          type="button"
          // Keep the sort the user chose; everything else goes back to defaults.
          onClick={() => onChange((s) => changeFilters(emptyState, { sort: s.sort === "relevance" ? "newest" : s.sort }))}
          className="px-1 text-sm font-bold text-buy hover:underline"
        >
          Clear all
        </button>
      </li>
    </ul>
  );
}
