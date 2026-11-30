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

export type EuroParseResult = { ok: true; cents: number | null } | { ok: false; error: string };

// Up to 7 whole-euro digits and up to 2 decimals, "." or "," as decimal separator.
const EURO_INPUT = /^(\d{1,7})(?:[.,](\d{0,2}))?$/;

/**
 * Turns what a user typed into a price box into integer cents, without ever making a float:
 * "9.5" -> 950, "9,05" -> 905, "10" -> 1000, "" -> null (no limit), "9.999" / "abc" / "-1" -> error.
 * The string is split into its euro and cent digits and each part is parsed as an integer.
 */
export function parseEuroToCents(input: string): EuroParseResult {
  const s = input.trim().replace(/^€\s*|\s*€$/g, "");
  if (s === "") return { ok: true, cents: null };
  const m = EURO_INPUT.exec(s);
  if (!m) return { ok: false, error: "Enter an amount like 9.99" };
  const euros = Number.parseInt(m[1], 10);
  const cents = Number.parseInt((m[2] ?? "").padEnd(2, "0"), 10);
  return { ok: true, cents: euros * 100 + cents };
}

/** The inverse, for showing a stored limit in the input: 1000 -> "10", 950 -> "9.50". */
export function centsToEuroInput(cents: number): string {
  const fraction = cents % 100;
  const euros = (cents - fraction) / 100;
  return fraction === 0 ? String(euros) : `${euros}.${String(fraction).padStart(2, "0")}`;
}

/**
 * Discount of a price vs retail, in whole percent, never below 0. Same integer formula as the
 * API (round half up of 100 * (retail - price) / retail), so every screen shows the same number.
 * Math.floor of an integer division is exact for safe integers.
 */
export function discountPercent(priceCents: number, retailCents: number): number {
  return Math.max(0, Math.floor((200 * (retailCents - priceCents) + retailCents) / (2 * retailCents)));
}

/** formatDiscount(34) === "-34%" */
export const formatDiscount = (percent: number) => `-${percent}%`;
