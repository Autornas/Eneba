// How the app copes with a slow or sleeping API (Render's free tier sleeps after ~15 minutes
// idle; the first request then waits while the instance boots, sometimes ending in a 502/504
// from the proxy).
//
// Retry rules:
// - Only GETs are retried, and only on "the server isn't there right now": a network error or
//   502/503/504. TanStack Query runs every GET of this app (useQuery), so the rule is set once as
//   its default; mutations are never retried automatically.
// - Never 4xx (the request is wrong; repeating it won't help) and never 500 (a bug, not a nap).
// - Never POSTs. Login and register are not idempotent: a register that timed out may have
//   created the account, so a blind retry answers "email taken"; and every login attempt counts
//   against the rate limit. Checkout IS idempotent (Idempotency-Key), but it charges money, so
//   the buyer decides: the page keeps the same key, and pressing Pay again is a safe retry.
// - Backoff 1 s, 2 s, 4 s: three retries cover about 7 s on top of the requests themselves.
//
// "Waking up the server…" notice: shown while any request has been pending for 3 s or more, or
// after a transient failure until the next success (the gap between two retries has no request
// in flight, and the notice shouldn't flicker off in it).

import { ApiError } from "./client";

export const MAX_RETRIES = 3;

const TRANSIENT_STATUS = new Set([502, 503, 504]);

/** fetch() rejects with a TypeError when the network fails; an abort is not a failure. */
export function isNetworkError(err: unknown): boolean {
  return err instanceof TypeError;
}

export function isTransient(err: unknown): boolean {
  if (err instanceof ApiError) return TRANSIENT_STATUS.has(err.status);
  return isNetworkError(err);
}

/** TanStack Query `retry` for queries (GETs). failureCount = failures so far (1 after the first). */
export function shouldRetryQuery(failureCount: number, err: unknown): boolean {
  return isTransient(err) && failureCount <= MAX_RETRIES;
}

/** TanStack Query `retryDelay`: attempt 0 → 1 s, 1 → 2 s, 2 → 4 s, capped at 8 s. */
export const retryDelay = (attempt: number) => Math.min(1000 * 2 ** attempt, 8000);
