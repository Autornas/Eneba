import { StarIcon } from "../../../components/icons";
import { formatRating, sellerHue } from "../productText";

/** Seller initial avatar + name + star rating. */
export function SellerBadge({ name, rating }: { name: string; rating: number }) {
  return (
    <div className="flex min-w-0 items-center gap-2.5">
      <span
        aria-hidden="true"
        className="flex size-9 shrink-0 items-center justify-center rounded-full text-sm font-extrabold"
        // Inline style for the per-seller hue: it's data, not a design token.
        style={{ backgroundColor: `hsl(${sellerHue(name)} 60% 42%)` }}
      >
        {name.charAt(0).toUpperCase()}
      </span>
      <div className="min-w-0">
        <p className="truncate text-sm font-bold">{name}</p>
        <p className="flex items-center gap-1 text-xs text-ink-soft">
          <StarIcon size={12} className="text-buy" />
          <span>
            {formatRating(rating)}
            <span className="sr-only"> out of 5</span>
          </span>
        </p>
      </div>
    </div>
  );
}
