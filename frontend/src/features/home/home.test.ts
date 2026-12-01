import { describe, expect, it, vi } from "vitest";
import type { HomeBlock } from "../../api/home";
import { formatCountdown, giftCardTitle, safeColor } from "./homeText";
import { resolveBlocks, type BlockComponent, type BlockRegistry } from "./registry";

const block = (id: string, type: string): HomeBlock => ({ id, type, title: "", endpoint: `/api/home/${id}`, show_all: null });
const A: BlockComponent = () => null;
const B: BlockComponent = () => null;

describe("resolveBlocks", () => {
  const registry: BlockRegistry = { banners: A, deals: B };

  it("keeps the API order and picks the component by type", () => {
    const got = resolveBlocks([block("d", "deals"), block("b", "banners")], registry, vi.fn());
    expect(got.map((r) => [r.block.id, r.Component])).toEqual([
      ["d", B],
      ["b", A],
    ]);
  });

  it("skips unknown types with a warning instead of failing", () => {
    const warn = vi.fn();
    const got = resolveBlocks([block("b", "banners"), block("x", "carousel_3d"), block("d", "deals")], registry, warn);
    expect(got.map((r) => r.block.id)).toEqual(["b", "d"]);
    expect(warn).toHaveBeenCalledOnce();
    expect(warn.mock.calls[0]?.[0]).toContain('unknown type "carousel_3d"');
  });

  it("does not treat Object.prototype members as block types", () => {
    const warn = vi.fn();
    const got = resolveBlocks([block("c", "constructor"), block("t", "toString")], registry, warn);
    expect(got).toEqual([]);
    expect(warn).toHaveBeenCalledTimes(2);
  });

  it("returns nothing for an empty layout", () => {
    expect(resolveBlocks([], registry, vi.fn())).toEqual([]);
  });
});

describe("formatCountdown", () => {
  it("shows hh:mm:ss under a day", () => {
    expect(formatCountdown((5 * 3600 + 12 * 60 + 33) * 1000 + 999)).toBe("05:12:33");
  });
  it("adds days from 24 hours on", () => {
    expect(formatCountdown((2 * 86_400 + 3600 + 1) * 1000)).toBe("2d 01:00:01");
  });
  it("is empty once the deal is over", () => {
    expect(formatCountdown(0)).toBe("");
    expect(formatCountdown(-5000)).toBe("");
    expect(formatCountdown(Number.NaN)).toBe("");
  });
});

describe("giftCardTitle", () => {
  const card = (name: string, platform: string, region: string) => ({
    name,
    platform: { slug: platform, name: platform },
    region: { slug: region.toLowerCase(), name: region },
  });
  it("drops the store and region suffix", () => {
    expect(giftCardTitle(card("Steam Gift Card 20 EUR Steam Key EUROPE", "steam", "EUROPE"))).toBe("Steam Gift Card 20 EUR");
    expect(giftCardTitle(card("Xbox Gift Card 25 USD Xbox Live Key UNITED STATES", "xbox", "UNITED STATES"))).toBe(
      "Xbox Gift Card 25 USD",
    );
    expect(giftCardTitle(card("PlayStation Store Gift Card 20 EUR PSN Key EUROPE", "playstation", "EUROPE"))).toBe(
      "PlayStation Store Gift Card 20 EUR",
    );
  });
  it("leaves other names alone", () => {
    expect(giftCardTitle(card("Some Card", "steam", "EUROPE"))).toBe("Some Card");
    expect(giftCardTitle(card("Card X Key EUROPE", "unknown", "EUROPE"))).toBe("Card X Key EUROPE");
  });
});

describe("safeColor", () => {
  it("accepts #rrggbb only", () => {
    expect(safeColor("#1d3b6e", "#000000")).toBe("#1d3b6e");
    expect(safeColor("red;background:url(x)", "#000000")).toBe("#000000");
  });
});
