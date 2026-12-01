import { describe, expect, it } from "vitest";
import { ATTEMPT_STORAGE_KEY, attemptFingerprint, attemptKey, finishAttempt, type KeyValueStorage } from "./idempotency";
import { cartActionsForShortages, shortageText } from "./shortages";

function memoryStorage(): KeyValueStorage & { data: Map<string, string> } {
  const data = new Map<string, string>();
  return {
    data,
    getItem: (k) => data.get(k) ?? null,
    setItem: (k, v) => void data.set(k, v),
    removeItem: (k) => void data.delete(k),
  };
}

let n = 0;
const seqKey = () => `00000000-0000-4000-8000-${String(++n).padStart(12, "0")}`;

describe("attemptFingerprint", () => {
  it("ignores line order but not quantities or payment", () => {
    const a = attemptFingerprint([{ offer_id: 2, quantity: 1 }, { offer_id: 1, quantity: 3 }], "success");
    const b = attemptFingerprint([{ offer_id: 1, quantity: 3 }, { offer_id: 2, quantity: 1 }], "success");
    expect(a).toBe(b);
    expect(attemptFingerprint([{ offer_id: 1, quantity: 2 }, { offer_id: 2, quantity: 1 }], "success")).not.toBe(a);
    expect(attemptFingerprint([{ offer_id: 1, quantity: 3 }, { offer_id: 2, quantity: 1 }], "decline")).not.toBe(a);
  });
});

describe("attemptKey", () => {
  const fp = attemptFingerprint([{ offer_id: 1, quantity: 1 }], "success");

  it("reuses the key for the same cart (double click, retry, reload)", () => {
    const s = memoryStorage();
    const first = attemptKey(s, fp, seqKey);
    expect(attemptKey(s, fp, seqKey)).toBe(first);
    expect(s.data.has(ATTEMPT_STORAGE_KEY)).toBe(true); // stored before the request goes out
  });

  it("makes a new key when the cart or payment changes", () => {
    const s = memoryStorage();
    const first = attemptKey(s, fp, seqKey);
    const other = attemptKey(s, attemptFingerprint([{ offer_id: 1, quantity: 2 }], "success"), seqKey);
    expect(other).not.toBe(first);
  });

  it("makes a new key after the attempt finished (e.g. declined, then try again)", () => {
    const s = memoryStorage();
    const first = attemptKey(s, fp, seqKey);
    finishAttempt(s);
    expect(attemptKey(s, fp, seqKey)).not.toBe(first);
  });

  it("treats garbage in storage as no attempt", () => {
    const s = memoryStorage();
    s.setItem(ATTEMPT_STORAGE_KEY, "{not json");
    const k = attemptKey(s, fp, seqKey);
    expect(k).toMatch(/^[0-9a-f-]{36}$/);
    s.setItem(ATTEMPT_STORAGE_KEY, JSON.stringify({ key: "not-a-uuid", fingerprint: fp }));
    expect(attemptKey(s, fp, seqKey)).not.toBe("not-a-uuid");
  });

  it("works without storage, and when storage throws", () => {
    expect(attemptKey(null, fp, seqKey)).toMatch(/^[0-9a-f-]{36}$/);
    const broken: KeyValueStorage = {
      getItem: () => {
        throw new Error("blocked");
      },
      setItem: () => {
        throw new Error("blocked");
      },
      removeItem: () => {
        throw new Error("blocked");
      },
    };
    expect(attemptKey(broken, fp, seqKey)).toMatch(/^[0-9a-f-]{36}$/);
    expect(() => finishAttempt(broken)).not.toThrow();
  });

  it("uses crypto.randomUUID by default", () => {
    expect(attemptKey(memoryStorage(), fp)).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
  });
});

describe("shortages", () => {
  it("lowers quantities to what is left and keeps sold-out lines for the cart to flag", () => {
    expect(
      cartActionsForShortages([
        { offer_id: 1, requested: 3, available: 1 },
        { offer_id: 2, requested: 1, available: 0 },
      ]),
    ).toEqual([{ type: "setQuantity", offerId: 1, quantity: 1, stock: 1 }]);
  });

  it("describes each shortage", () => {
    expect(shortageText({ offer_id: 1, requested: 3, available: 1 }, "Hades")).toBe("Only 1 key left of Hades (you wanted 3).");
    expect(shortageText({ offer_id: 1, requested: 5, available: 2 }, "Hades")).toBe("Only 2 keys left of Hades (you wanted 5).");
    expect(shortageText({ offer_id: 1, requested: 1, available: 0 }, "Hades")).toBe("Hades is sold out.");
  });
});
