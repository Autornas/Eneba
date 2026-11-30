import { describe, expect, it } from "vitest";
import {
  cartCount,
  cartReducer,
  emptyCart,
  MAX_QUANTITY_PER_OFFER,
  parseCart,
  serializeCart,
  type CartState,
} from "./cartReducer";

const add = (state: CartState, offerId: number, stock: number, quantity?: number) =>
  cartReducer(state, { type: "add", offerId, productSlug: `p-${offerId}`, stock, quantity });

describe("cartReducer", () => {
  it("adds a new offer with quantity 1", () => {
    expect(add(emptyCart, 7, 5)).toEqual({ items: [{ offerId: 7, productSlug: "p-7", quantity: 1 }] });
  });

  it("adding the same offer again increases its quantity", () => {
    const s = add(add(emptyCart, 7, 5), 7, 5, 2);
    expect(s.items).toEqual([{ offerId: 7, productSlug: "p-7", quantity: 3 }]);
  });

  it("never exceeds the offer's stock", () => {
    let s = emptyCart;
    for (let i = 0; i < 5; i++) s = add(s, 7, 3);
    expect(s.items[0].quantity).toBe(3);
  });

  it("returns the same object when already at the limit (no re-render, no storage write)", () => {
    const full = add(emptyCart, 7, 1);
    expect(add(full, 7, 1)).toBe(full);
  });

  it("never exceeds the per-offer cap even with more stock", () => {
    expect(add(emptyCart, 7, 500, 50).items[0].quantity).toBe(MAX_QUANTITY_PER_OFFER);
  });

  it("ignores out-of-stock offers and non-positive quantities", () => {
    expect(add(emptyCart, 7, 0)).toBe(emptyCart);
    expect(add(emptyCart, 7, 5, 0)).toBe(emptyCart);
    expect(add(emptyCart, 7, 5, -3)).toBe(emptyCart);
  });

  it("setQuantity clamps to stock and removes at 0", () => {
    const s = add(emptyCart, 7, 5);
    expect(cartReducer(s, { type: "setQuantity", offerId: 7, quantity: 9, stock: 4 }).items[0].quantity).toBe(4);
    expect(cartReducer(s, { type: "setQuantity", offerId: 7, quantity: 0, stock: 4 }).items).toEqual([]);
    expect(cartReducer(s, { type: "setQuantity", offerId: 99, quantity: 2, stock: 4 })).toBe(s);
  });

  it("setQuantity removes an item whose stock dropped to 0", () => {
    const s = add(emptyCart, 7, 5, 2);
    expect(cartReducer(s, { type: "setQuantity", offerId: 7, quantity: 2, stock: 0 }).items).toEqual([]);
  });

  it("removes and clears", () => {
    const s = add(add(emptyCart, 1, 5), 2, 5);
    expect(cartReducer(s, { type: "remove", offerId: 1 }).items.map((i) => i.offerId)).toEqual([2]);
    expect(cartReducer(s, { type: "remove", offerId: 99 })).toBe(s);
    expect(cartReducer(s, { type: "clear" })).toEqual(emptyCart);
  });

  it("counts items by quantity", () => {
    expect(cartCount(add(add(emptyCart, 1, 5, 2), 2, 5, 3))).toBe(5);
  });
});

describe("parseCart (localStorage is untrusted)", () => {
  it("round-trips a valid cart", () => {
    const s = add(add(emptyCart, 1, 5, 2), 2, 5);
    expect(parseCart(serializeCart(s))).toEqual(s);
  });

  it.each([null, "", "not json", "{", "null", "42", '"text"', "[]", "{}", '{"items":"nope"}', '{"items":null}'])(
    "%j -> empty cart, no throw",
    (raw) => {
      expect(parseCart(raw)).toEqual(emptyCart);
    },
  );

  it("drops invalid items but keeps valid ones", () => {
    const raw = JSON.stringify({
      items: [
        { offerId: 1, productSlug: "elden-ring", quantity: 2 }, // ok
        { offerId: "1", productSlug: "x", quantity: 1 }, // id is a string
        { offerId: -5, productSlug: "x", quantity: 1 }, // negative id
        { offerId: 1.5, productSlug: "x", quantity: 1 }, // fractional id
        { offerId: 3, productSlug: "<script>", quantity: 1 }, // not a slug
        { offerId: 4, productSlug: "ok-slug", quantity: 0 }, // zero quantity
        { offerId: 5, productSlug: "ok-slug", quantity: "2" }, // quantity is a string
        null,
        "junk",
        { offerId: 6, productSlug: "factorio", quantity: 1, priceCents: 1 }, // extra field ignored
      ],
    });
    expect(parseCart(raw)).toEqual({
      items: [
        { offerId: 1, productSlug: "elden-ring", quantity: 2 },
        { offerId: 6, productSlug: "factorio", quantity: 1 },
      ],
    });
  });

  it("merges duplicate offers and caps quantities", () => {
    const raw = JSON.stringify({
      items: [
        { offerId: 1, productSlug: "a", quantity: 4 },
        { offerId: 1, productSlug: "a", quantity: 9 },
        { offerId: 2, productSlug: "b", quantity: 1000 },
      ],
    });
    expect(parseCart(raw).items).toEqual([
      { offerId: 1, productSlug: "a", quantity: MAX_QUANTITY_PER_OFFER },
      { offerId: 2, productSlug: "b", quantity: MAX_QUANTITY_PER_OFFER },
    ]);
  });
});
