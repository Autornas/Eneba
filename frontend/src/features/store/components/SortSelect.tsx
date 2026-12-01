import { useId } from "react";
import { isProductSort, type ProductSort } from "../../../api/catalog";
import { SortIcon } from "../../../components/icons";

const OPTIONS: { value: ProductSort; label: string }[] = [
  { value: "relevance", label: "Most relevant" },
  { value: "price_asc", label: "Price: low to high" },
  { value: "price_desc", label: "Price: high to low" },
  { value: "newest", label: "Newest" },
  { value: "discount", label: "Biggest discount" },
  { value: "name", label: "Name A–Z" },
];

/**
 * A native <select>: free keyboard support, screen-reader support and the phone's own picker.
 * "Most relevant" only exists while searching.
 */
export function SortSelect({
  value,
  searching,
  onChange,
}: {
  value: ProductSort;
  searching: boolean;
  onChange: (sort: ProductSort) => void;
}) {
  const id = useId();
  return (
    <div className="flex items-center gap-2">
      <SortIcon size={18} />
      <label htmlFor={id} className="sr-only">
        Sort by
      </label>
      <select
        id={id}
        value={value}
        onChange={(e) => {
          if (isProductSort(e.target.value)) onChange(e.target.value);
        }}
        className="min-h-11 cursor-pointer bg-transparent py-1 text-sm font-bold focus:outline-none md:min-h-0 [&>option]:bg-card"
      >
        {OPTIONS.filter((o) => searching || o.value !== "relevance").map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
    </div>
  );
}
