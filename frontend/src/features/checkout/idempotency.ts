// One Idempotency-Key per checkout ATTEMPT, kept in sessionStorage.
//
// Why: the server creates at most one order per key. If the buyer double-clicks "Pay", the
// network drops the response, or the tab reloads mid-payment, the next press must reuse the SAME
// key so the server answers with the original order instead of charging again. Once an attempt
// has a known final outcome (paid, declined, out of stock), the key is retired: trying again is a
// new purchase and needs a new key (re-sending a used key would just replay the old answer).
//
// The attempt is tied to a fingerprint of the cart + payment choice. If either changes, it is a
// different request; reusing the key would get a 422 from the server, so a new key is made.
//
// sessionStorage (not localStorage): it survives a reload but not closing the tab, and it isn't
// shared with other tabs, so two tabs never fight over one attempt.

import type { CheckoutLine, PaymentChoice } from "../../api/orders";

export const ATTEMPT_STORAGE_KEY = "keymart.checkout.attempt.v1";

type Attempt = { key: string; fingerprint: string };

/** The subset of Storage we use, so tests can pass a fake. */
export type KeyValueStorage = Pick<Storage, "getItem" | "setItem" | "removeItem">;

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** Same cart + payment -> same fingerprint, regardless of line order (the server sorts too). */
export function attemptFingerprint(items: CheckoutLine[], payment: PaymentChoice): string {
  const lines = [...items].sort((a, b) => a.offer_id - b.offer_id).map((i) => `${i.offer_id}:${i.quantity}`);
  return `${lines.join(";")}|${payment}`;
}

function read(storage: KeyValueStorage | null): Attempt | null {
  try {
    const raw = storage?.getItem(ATTEMPT_STORAGE_KEY);
    if (!raw) return null;
    const v: unknown = JSON.parse(raw);
    if (typeof v !== "object" || v === null) return null;
    const { key, fingerprint } = v as Record<string, unknown>;
    if (typeof key !== "string" || !UUID.test(key) || typeof fingerprint !== "string") return null;
    return { key, fingerprint };
  } catch {
    return null; // storage blocked or garbage: behave as if there is no open attempt
  }
}

/**
 * The key to send for this cart: the open attempt's key if the cart is the same, otherwise a new
 * one (stored before the request is sent, so a reload mid-request still finds it).
 */
export function attemptKey(
  storage: KeyValueStorage | null,
  fingerprint: string,
  newKey: () => string = () => crypto.randomUUID(),
): string {
  const open = read(storage);
  if (open && open.fingerprint === fingerprint) return open.key;
  const attempt: Attempt = { key: newKey(), fingerprint };
  try {
    storage?.setItem(ATTEMPT_STORAGE_KEY, JSON.stringify(attempt));
  } catch {
    // Without storage the key still protects against double clicks within this page.
  }
  return attempt.key;
}

/** The attempt reached a final answer: the next press starts a new attempt with a new key. */
export function finishAttempt(storage: KeyValueStorage | null): void {
  try {
    storage?.removeItem(ATTEMPT_STORAGE_KEY);
  } catch {
    // ignore
  }
}

/** window.sessionStorage, or null where it is unavailable (it can throw on access). */
export function sessionStore(): KeyValueStorage | null {
  try {
    return window.sessionStorage;
  } catch {
    return null;
  }
}
