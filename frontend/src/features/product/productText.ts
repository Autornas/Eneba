// Small presentational helpers for the product page.

/** Where/how a key is redeemed, per platform slug (shown in the "Activate on …" info block). */
const activation: Record<string, string> = {
  steam: "In the Steam app: Games › Activate a Product on Steam",
  "epic-games": "Epic Games Launcher: profile › Redeem Code",
  gog: "GOG Galaxy: Add games & friends › Redeem GOG code",
  playstation: "PlayStation Store › Redeem codes and gift cards",
  xbox: "Microsoft Store › Redeem a code",
  nintendo: "Nintendo eShop › Redeem Code",
};

export const activationHint = (platformSlug: string) => activation[platformSlug] ?? "Follow the platform's code redemption page";

/** Stable avatar colour per seller name (hue from a tiny string hash). */
export function sellerHue(name: string): number {
  let h = 0;
  for (const ch of name) h = (h * 31 + ch.charCodeAt(0)) % 360;
  return h;
}

/** Rating with one decimal ("4.9"), as sellers are rated 0-5. */
export const formatRating = (rating: number) => rating.toFixed(1);
