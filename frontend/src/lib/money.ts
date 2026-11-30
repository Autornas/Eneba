// Money arrives from the API as integer cents. We never turn it into a float like 9.5:
// euros and cents are split with integer arithmetic, Intl only supplies the locale's
// currency symbol, grouping and decimal separator.

const eur = new Intl.NumberFormat("en-IE", {
  style: "currency",
  currency: "EUR",
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

/** formatCents(950) === "€9.50", formatCents(123456) === "€1,234.56" */
export function formatCents(cents: number): string {
  if (!Number.isSafeInteger(cents) || cents < 0) {
    throw new RangeError(`formatCents expects a non-negative integer, got ${cents}`);
  }
  const fraction = cents % 100;
  const euros = (cents - fraction) / 100; // exact: the numerator is a multiple of 100

  // Format the whole euros (fraction part "00"), then put the real cents in its place.
  return eur
    .formatToParts(euros)
    .map((part) => (part.type === "fraction" ? String(fraction).padStart(2, "0") : part.value))
    .join("");
}

/** formatDiscount(34) === "-34%" */
export const formatDiscount = (percent: number) => `-${percent}%`;
