import { useId, useState } from "react";
import type { Facet } from "../../../api/catalog";
import { SearchIcon } from "../../../components/icons";

/** Checkbox list with counts, like Eneba's "Rūšis" / "Platformos" sections. */
export function CheckboxFilter({
  label,
  options,
  selected,
  onToggle,
  searchable = false,
}: {
  label: string; // accessible group name, e.g. "Platform"
  options: Facet[];
  selected: readonly string[];
  onToggle: (slug: string) => void;
  searchable?: boolean;
}) {
  const [search, setSearch] = useState("");
  const searchId = useId();
  const needle = search.trim().toLowerCase();
  // Selected options stay visible even if they don't match the search, so they can be unticked.
  const visible = needle
    ? options.filter((o) => o.name.toLowerCase().includes(needle) || selected.includes(o.slug))
    : options;

  return (
    <fieldset>
      <legend className="sr-only">{label}</legend>
      {searchable && (
        <div className="mb-3 flex items-center gap-2 rounded-control bg-raised px-2.5">
          <label htmlFor={searchId} className="sr-only">
            Search {label.toLowerCase()}
          </label>
          <input
            id={searchId}
            type="search"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder={`Search ${label.toLowerCase()}`}
            className="h-11 min-w-0 flex-1 bg-transparent text-sm placeholder:text-ink-placeholder focus:outline-none md:h-9"
          />
          <SearchIcon size={16} className="shrink-0 text-ink-soft" />
        </div>
      )}
      <ul className="md:space-y-2.5">
        {visible.map((o) => (
          <li key={o.slug}>
            {/* The whole row is the label, so the text and count are clickable too. */}
            <label className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm md:min-h-0">
              <input
                type="checkbox"
                checked={selected.includes(o.slug)}
                onChange={() => onToggle(o.slug)}
                // accent-color tints the native checkbox: keeps native a11y/keyboard behaviour.
                className="size-4 shrink-0 cursor-pointer accent-buy"
              />
              <span className="flex-1">{o.name}</span>
              <span className="text-xs text-ink-soft tabular-nums">{o.count}</span>
            </label>
          </li>
        ))}
        {visible.length === 0 && <li className="text-xs text-ink-muted">No matches</li>}
      </ul>
    </fieldset>
  );
}
