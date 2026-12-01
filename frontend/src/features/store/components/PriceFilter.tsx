import { useEffect, useId, useState, type KeyboardEvent } from "react";
import { cx } from "../../../lib/cx";
import { centsToEuroInput, parseEuroToCents } from "../../../lib/money";

type Props = {
  minCents: number | null;
  maxCents: number | null;
  onApply: (min: number | null, max: number | null) => void;
};

/**
 * Min/max in euros. The boxes keep their own text while typing; the value is converted to cents
 * and applied (written to the URL) only on Enter or when a box loses focus, so we don't fire a
 * request and push a history entry for every keystroke.
 *
 * When the URL values change from outside (back/forward, "Clear all", a chip) the boxes are
 * refilled from them. That's done by syncing, not by re-mounting with a `key`, so a keyboard
 * user who pressed Enter keeps focus in the box.
 */
const toText = (cents: number | null) => (cents === null ? "" : centsToEuroInput(cents));

export function PriceFilter({ minCents, maxCents, onApply }: Props) {
  const [minText, setMinText] = useState(toText(minCents));
  const [maxText, setMaxText] = useState(toText(maxCents));
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setMinText(toText(minCents));
    setMaxText(toText(maxCents));
    setError(null);
  }, [minCents, maxCents]);
  const errorId = useId();
  const minId = useId();
  const maxId = useId();

  function apply() {
    const min = parseEuroToCents(minText);
    const max = parseEuroToCents(maxText);
    if (!min.ok || !max.ok) {
      setError(!min.ok ? min.error : max.ok ? null : max.error);
      return;
    }
    if (min.cents !== null && max.cents !== null && min.cents > max.cents) {
      setError("Min must not be more than max");
      return;
    }
    setError(null);
    if (min.cents !== minCents || max.cents !== maxCents) onApply(min.cents, max.cents);
  }

  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter") apply();
  };

  const box = cx(
    "h-11 w-full min-w-0 rounded-control border bg-raised px-2.5 md:h-9 text-sm tabular-nums placeholder:text-ink-placeholder focus:border-accent focus:outline-none",
    error ? "border-region-local" : "border-transparent",
  );

  return (
    <div>
      <div className="flex items-center gap-2">
        <label htmlFor={minId} className="sr-only">
          Minimum price in euros
        </label>
        <input
          id={minId}
          inputMode="decimal"
          autoComplete="off"
          placeholder="Min"
          value={minText}
          onChange={(e) => setMinText(e.target.value)}
          onBlur={apply}
          onKeyDown={onKeyDown}
          aria-invalid={error !== null}
          aria-describedby={error ? errorId : undefined}
          className={box}
        />
        <span aria-hidden="true">–</span>
        <label htmlFor={maxId} className="sr-only">
          Maximum price in euros
        </label>
        <input
          id={maxId}
          inputMode="decimal"
          autoComplete="off"
          placeholder="Max"
          value={maxText}
          onChange={(e) => setMaxText(e.target.value)}
          onBlur={apply}
          onKeyDown={onKeyDown}
          aria-invalid={error !== null}
          aria-describedby={error ? errorId : undefined}
          className={box}
        />
      </div>
      {error && (
        <p id={errorId} role="alert" className="mt-2 text-xs text-region-local">
          {error}
        </p>
      )}
    </div>
  );
}
