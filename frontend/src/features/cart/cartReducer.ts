// Client cart: pure state + reducer, no React and no storage here (so it's trivially testable).
//
// The cart stores WHICH offer and HOW MANY, never a price. Prices and stock change all the time
// (another buyer takes the last key, a seller reprices), and anything in localStorage can be
// edited by the user. So the cart page always shows current prices from the API, and the
// server will recompute the total and check stock at checkout. A stored price would be stale
// at best and a tampering vector at worst.

export type CartItem = {
  offerId: number;
  productSlug: string; // to fetch the product (name, cover, current offers) for display
  quantity: number;
};

export type CartState = { items: CartItem[] };

export type CartAction =
  | { type: "add"; offerId: number; productSlug: string; stock: number; quantity?: number }
  | { type: "setQuantity"; offerId: number; quantity: number; stock: number }
  | { type: "remove"; offerId: number }
  | { type: "clear" }
  | { type: "replace"; state: CartState }; // another tab changed the cart

/** Even with plenty of stock, one order can hold at most this many keys of one offer. */
export const MAX_QUANTITY_PER_OFFER = 10;
export const CART_STORAGE_KEY = "keymart.cart.v1";
export const emptyCart: CartState = { items: [] };

const clampQuantity = (q: number, stock: number) => Math.min(Math.floor(q), stock, MAX_QUANTITY_PER_OFFER);

/** Returns the same object when nothing changes, so React can skip re-renders and storage writes. */
export function cartReducer(state: CartState, action: CartAction): CartState {
  switch (action.type) {
    case "add": {
      const wanted = action.quantity ?? 1;
      if (action.stock <= 0 || wanted <= 0) return state;
      const existing = state.items.find((i) => i.offerId === action.offerId);
      if (!existing) {
        const quantity = clampQuantity(wanted, action.stock);
        return { items: [...state.items, { offerId: action.offerId, productSlug: action.productSlug, quantity }] };
      }
      const quantity = clampQuantity(existing.quantity + wanted, action.stock);
      if (quantity === existing.quantity) return state; // already at the limit
      return { items: state.items.map((i) => (i === existing ? { ...i, quantity } : i)) };
    }
    case "setQuantity": {
      const existing = state.items.find((i) => i.offerId === action.offerId);
      if (!existing) return state;
      const quantity = clampQuantity(action.quantity, action.stock);
      if (quantity <= 0) return { items: state.items.filter((i) => i !== existing) };
      if (quantity === existing.quantity) return state;
      return { items: state.items.map((i) => (i === existing ? { ...i, quantity } : i)) };
    }
    case "remove": {
      const items = state.items.filter((i) => i.offerId !== action.offerId);
      return items.length === state.items.length ? state : { items };
    }
    case "clear":
      return state.items.length === 0 ? state : emptyCart;
    case "replace":
      return action.state;
  }
}

export const cartCount = (state: CartState) => state.items.reduce((n, i) => n + i.quantity, 0);

const SLUG = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const isRecord = (v: unknown): v is Record<string, unknown> => typeof v === "object" && v !== null;

/**
 * Reads a cart from localStorage text. Storage is user-controlled, so nothing is trusted:
 * invalid JSON or a wrong shape gives an empty cart, invalid items are dropped, quantities are
 * capped, and duplicate offers are merged. Never throws.
 */
export function parseCart(raw: string | null): CartState {
  if (!raw) return emptyCart;
  let data: unknown;
  try {
    data = JSON.parse(raw);
  } catch {
    return emptyCart;
  }
  if (!isRecord(data) || !Array.isArray(data.items)) return emptyCart;

  const items: CartItem[] = [];
  for (const v of data.items) {
    if (!isRecord(v)) continue;
    const { offerId, productSlug, quantity } = v;
    if (typeof offerId !== "number" || !Number.isSafeInteger(offerId) || offerId <= 0) continue;
    if (typeof productSlug !== "string" || !SLUG.test(productSlug)) continue;
    if (typeof quantity !== "number" || !Number.isSafeInteger(quantity) || quantity <= 0) continue;
    const dup = items.find((i) => i.offerId === offerId);
    if (dup) dup.quantity = Math.min(dup.quantity + quantity, MAX_QUANTITY_PER_OFFER);
    else items.push({ offerId, productSlug, quantity: Math.min(quantity, MAX_QUANTITY_PER_OFFER) });
  }
  return { items };
}

export const serializeCart = (state: CartState) => JSON.stringify(state);
