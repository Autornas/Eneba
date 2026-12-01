import { describe, expect, it } from "vitest";
import { ApiError } from "./client";
import { MAX_RETRIES, isTransient, retryDelay, shouldRetryQuery } from "./resilience";
import { SLOW_AFTER_MS, TRANSIENT_GRACE_MS, WakeState } from "./wake";

const http = (status: number) => new ApiError(status, `HTTP ${status}`, null);

describe("retry rules for GETs", () => {
  it("retries network errors and 502/503/504", () => {
    expect(isTransient(new TypeError("Failed to fetch"))).toBe(true);
    for (const s of [502, 503, 504]) expect(isTransient(http(s))).toBe(true);
  });

  it("never retries client errors, 500s or aborts", () => {
    for (const s of [400, 401, 404, 409, 415, 422, 429, 500]) expect(shouldRetryQuery(1, http(s))).toBe(false);
    expect(shouldRetryQuery(1, new DOMException("aborted", "AbortError"))).toBe(false);
    expect(shouldRetryQuery(1, new Error("bug"))).toBe(false);
  });

  it(`stops after ${MAX_RETRIES} retries`, () => {
    const err = http(503);
    expect([1, 2, 3, 4].map((n) => shouldRetryQuery(n, err))).toEqual([true, true, true, false]);
  });

  it("backs off 1 s, 2 s, 4 s, capped at 8 s", () => {
    expect([0, 1, 2, 3, 10].map(retryDelay)).toEqual([1000, 2000, 4000, 8000, 8000]);
  });
});

describe("WakeState (the 'Waking up the server…' notice)", () => {
  it("stays quiet for fast requests", () => {
    const s = new WakeState();
    const id = s.begin(0);
    expect(s.isWaking(SLOW_AFTER_MS - 1)).toBe(false);
    s.end(id, "ok", 500);
    expect(s.isWaking(10_000)).toBe(false);
  });

  it("shows once a request has been pending for 3 s, hides when it succeeds", () => {
    const s = new WakeState();
    const id = s.begin(0);
    expect(s.isWaking(SLOW_AFTER_MS)).toBe(true);
    s.end(id, "ok", 4000);
    expect(s.isWaking(4000)).toBe(false);
  });

  it("stays on between retries after a 502, and off again after a success", () => {
    const s = new WakeState();
    s.end(s.begin(0), "transient", 100); // fast 502: nothing in flight now (waiting to retry)
    expect(s.isWaking(1100)).toBe(true);
    const retry = s.begin(1100);
    expect(s.isWaking(1200)).toBe(true);
    s.end(retry, "ok", 1500);
    expect(s.isWaking(1500)).toBe(false);
  });

  it("gives up after the grace period if nothing else happens", () => {
    const s = new WakeState();
    s.end(s.begin(0), "transient", 0);
    expect(s.isWaking(TRANSIENT_GRACE_MS - 1)).toBe(true);
    expect(s.isWaking(TRANSIENT_GRACE_MS)).toBe(false);
  });

  it("ignores aborted requests", () => {
    const s = new WakeState();
    s.end(s.begin(0), "other", 10);
    expect(s.isWaking(20)).toBe(false);
  });
});
