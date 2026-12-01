import type { Shortage } from "../../api/orders";
import type { CartAction } from "../cart/cartReducer";

/**
 * A 409 from checkout says which offers are short and how many keys are left. The cart follows:
 * lines with some keys left drop to that many; sold-out lines are kept (the cart then flags them
 * "Not available any more") rather than vanishing without the buyer seeing why.
 */
export function cartActionsForShortages(shortages: Shortage[]): CartAction[] {
  return shortages
    .filter((s) => s.available > 0)
    .map((s) => ({ type: "setQuantity", offerId: s.offer_id, quantity: s.available, stock: s.available }));
}

/** "Only 1 key left of Hades (you wanted 3)." / "Hades is sold out." */
export function shortageText(s: Shortage, name: string): string {
  if (s.available <= 0) return `${name} is sold out.`;
  return `Only ${s.available} ${s.available === 1 ? "key" : "keys"} left of ${name} (you wanted ${s.requested}).`;
}
