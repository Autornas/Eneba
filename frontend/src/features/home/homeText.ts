import type { ProductSummary } from "../../api/catalog";

const DAY = 86_400_000;
const pad = (n: number) => String(n).padStart(2, "0");

/** Time left until a deal ends: "05:12:33", or "2d 05:12:33" for a day or more; "" when over. */
export function formatCountdown(msLeft: number): string {
  if (!(msLeft > 0)) return "";
  const total = Math.floor(msLeft / 1000);
  const days = Math.floor(total / 86_400);
  const h = Math.floor((total % 86_400) / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  const clock = `${pad(h)}:${pad(m)}:${pad(s)}`;
  return msLeft >= DAY ? `${days}d ${clock}` : clock;
}

// The store a key is redeemed on, as it appears in product names ("... Steam Key EUROPE").
const STORE_IN_NAME: Record<string, string> = {
  steam: "Steam",
  "epic-games": "Epic Games",
  gog: "GOG",
  playstation: "PSN",
  xbox: "Xbox Live",
  nintendo: "eShop",
};

/** "Steam Gift Card 20 EUR Steam Key EUROPE" -> "Steam Gift Card 20 EUR" for a gift card tile. */
export function giftCardTitle(p: Pick<ProductSummary, "name" | "platform" | "region">): string {
  const store = STORE_IN_NAME[p.platform.slug];
  const suffix = store ? ` ${store} Key ${p.region.name}` : "";
  return suffix && p.name.endsWith(suffix) ? p.name.slice(0, -suffix.length) : p.name;
}

/** API colours are "#rrggbb" (checked by the database); anything else falls back. */
export const safeColor = (c: string, fallback: string) => (/^#[0-9a-f]{6}$/i.test(c) ? c : fallback);
