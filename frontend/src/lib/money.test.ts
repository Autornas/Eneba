import { describe, expect, it } from "vitest";
import { centsToEuroInput, discountPercent, formatCents, parseEuroToCents } from "./money";

describe("parseEuroToCents", () => {
  it.each([
    ["9.5", 950],
    ["9.50", 950],
    ["9,5", 950], // comma decimal separator
    ["9.05", 905],
    ["0.1", 10], // the classic float trap (0.1 * 100 = 10.000000000000002) can't happen
    ["0.29", 29], // 0.29 * 100 = 28.999999999999996 as a float
    ["10", 1000],
    ["10.", 1000],
    [" 12.34 ", 1234],
    ["€5", 500],
    ["5 €", 500],
    ["9999999.99", 999999999],
  ])("%j -> %i cents", (input, cents) => {
    expect(parseEuroToCents(input)).toEqual({ ok: true, cents });
  });

  it("treats an empty box as 'no limit'", () => {
    expect(parseEuroToCents("")).toEqual({ ok: true, cents: null });
    expect(parseEuroToCents("   ")).toEqual({ ok: true, cents: null });
  });

  it.each(["abc", "-1", "9.999", "1e3", "9..5", ".5", "12 34", "10000000", "0x10", "9,5,0"])("rejects %j", (input) => {
    expect(parseEuroToCents(input).ok).toBe(false);
  });
});

describe("centsToEuroInput", () => {
  it.each([
    [1000, "10"],
    [950, "9.50"],
    [905, "9.05"],
    [5, "0.05"],
    [0, "0"],
  ])("%i -> %j", (cents, text) => {
    expect(centsToEuroInput(cents)).toBe(text);
  });

  it("round-trips through parseEuroToCents", () => {
    for (const cents of [0, 1, 99, 100, 950, 1069, 123456]) {
      expect(parseEuroToCents(centsToEuroInput(cents))).toEqual({ ok: true, cents });
    }
  });
});

describe("discountPercent (must match the Go API)", () => {
  it.each([
    [3949, 5999, 34], // card value from the API for Elden Ring (PC) EUROPE
    [5000, 10000, 50],
    [4950, 10000, 51], // exactly .5 rounds up, like the backend
    [6289, 5999, 0], // above retail -> 0, never negative
    [5999, 5999, 0],
    [1, 5999, 100],
  ])("%i vs %i -> %i%%", (price, retail, pct) => {
    expect(discountPercent(price, retail)).toBe(pct);
  });
});

describe("formatCents", () => {
  it.each([
    [0, "€0.00"],
    [950, "€9.50"],
    [123456, "€1,234.56"],
  ])("%i -> %j", (cents, text) => {
    expect(formatCents(cents)).toBe(text);
  });

  it("rejects non-integers and negatives", () => {
    expect(() => formatCents(9.5)).toThrow(RangeError);
    expect(() => formatCents(-1)).toThrow(RangeError);
  });
});
