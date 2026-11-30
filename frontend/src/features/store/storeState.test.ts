import { describe, expect, it } from "vitest";
import {
  activeFilterCount,
  changeFilters,
  emptyState,
  pageItems,
  parseStoreParams,
  storeHref,
  toProductQuery,
  toSearchParams,
  toggle,
  type KnownSlugs,
  type StoreState,
} from "./storeState";

const known: KnownSlugs = {
  platforms: ["steam", "xbox", "playstation", "nintendo"],
  regions: ["global", "europe"],
};
const parse = (qs: string, k: KnownSlugs | undefined = known) => parseStoreParams(new URLSearchParams(qs), k);

describe("parseStoreParams", () => {
  it("empty URL -> defaults", () => {
    expect(parse("")).toEqual(emptyState);
  });

  it("reads every filter", () => {
    expect(
      parse("q=elden&platform=steam,xbox&region=europe&kind=game,dlc&min_price=1000&max_price=5000&sort=price_asc&page=3"),
    ).toEqual({
      q: "elden",
      platforms: ["steam", "xbox"],
      regions: ["europe"],
      kinds: ["game", "dlc"],
      minPrice: 1000,
      maxPrice: 5000,
      sort: "price_asc",
      page: 3,
    } satisfies StoreState);
  });

  it("normalises lists: trims, lower-cases, removes duplicates and empty items", () => {
    expect(parse("platform=%20Steam,,XBOX,steam").platforms).toEqual(["steam", "xbox"]);
  });

  it("drops unknown platforms/regions/kinds instead of failing", () => {
    const s = parse("platform=steam,psn&region=mars&kind=game,hardware");
    expect(s.platforms).toEqual(["steam"]);
    expect(s.regions).toEqual([]);
    expect(s.kinds).toEqual(["game"]);
  });

  it("without known slugs only checks the slug format", () => {
    expect(parseStoreParams(new URLSearchParams("platform=psn,Bad%20Slug,a_b")).platforms).toEqual(["psn"]);
  });

  it.each([
    ["sort=bogus", "newest"],
    ["sort=relevance", "newest"], // relevance needs a search
    ["q=elden", "relevance"], // default with a search
    ["q=elden&sort=name", "name"],
    ["q=e&sort=relevance", "newest"], // 1-char search is ignored, so relevance is too
  ])("sort: %s -> %s", (qs, sort) => {
    expect(parse(qs).sort).toBe(sort);
  });

  it.each(["page=0", "page=-2", "page=abc", "page=1.5", "page="])("invalid page %s -> 1", (qs) => {
    expect(parse(qs).page).toBe(1);
  });

  it.each(["min_price=-1", "min_price=9.99", "min_price=abc", "min_price=1e5"])("invalid price %s is ignored", (qs) => {
    expect(parse(qs).minPrice).toBeNull();
  });

  it("swaps a reversed price range", () => {
    const s = parse("min_price=5000&max_price=1000");
    expect([s.minPrice, s.maxPrice]).toEqual([1000, 5000]);
  });

  it("ignores too short or too long searches and collapses spaces", () => {
    expect(parse("q=a").q).toBe("");
    expect(parse(`q=${"x".repeat(101)}`).q).toBe("");
    expect(parse("q=%20elden%20%20ring%20").q).toBe("elden ring");
  });
});

describe("toSearchParams", () => {
  it("leaves defaults out", () => {
    expect(toSearchParams(emptyState).toString()).toBe("");
    expect(toSearchParams({ ...emptyState, q: "elden", sort: "relevance" }).toString()).toBe("q=elden");
  });

  it("is canonical: parse -> serialise gives a fixed key order", () => {
    const messy = "page=2&sort=price_desc&kind=dlc&platform=xbox,steam&q=elden";
    expect(toSearchParams(parse(messy)).toString()).toBe("q=elden&platform=xbox%2Csteam&kind=dlc&sort=price_desc&page=2");
  });

  it("round-trips: parse(serialise(state)) === state", () => {
    const states: StoreState[] = [
      emptyState,
      { ...emptyState, platforms: ["steam"], kinds: ["gift_card"], minPrice: 0, maxPrice: 950, page: 4 },
      { ...emptyState, q: "zelda tears", sort: "relevance", regions: ["europe", "global"] },
      { ...emptyState, sort: "discount", maxPrice: 1999 },
    ];
    for (const s of states) {
      expect(parseStoreParams(toSearchParams(s), known)).toEqual(s);
    }
  });

  it("builds hrefs", () => {
    expect(storeHref(emptyState)).toBe("/store");
    expect(storeHref({ ...emptyState, page: 2 })).toBe("/store?page=2");
  });
});

describe("changeFilters", () => {
  const onPage3: StoreState = { ...emptyState, platforms: ["steam"], page: 3 };

  it("resets to page 1 on any filter change", () => {
    expect(changeFilters(onPage3, { kinds: ["game"] }).page).toBe(1);
    expect(changeFilters(onPage3, { sort: "name" }).page).toBe(1);
  });

  it("switches to relevance when a search starts, and back when it is cleared", () => {
    const searching = changeFilters(emptyState, { q: "elden" });
    expect(searching.sort).toBe("relevance");
    expect(changeFilters(searching, { q: "" }).sort).toBe("newest");
  });

  it("keeps a sort the user picked when the search changes", () => {
    const s = { ...emptyState, q: "elden", sort: "price_asc" as const };
    expect(changeFilters(s, { q: "zelda" }).sort).toBe("price_asc");
  });
});

describe("helpers", () => {
  it("toggle adds and removes", () => {
    expect(toggle(["a"], "b")).toEqual(["a", "b"]);
    expect(toggle(["a", "b"], "a")).toEqual(["b"]);
  });

  it("counts active filters (price range counts once)", () => {
    expect(activeFilterCount({ ...emptyState, platforms: ["a", "b"], kinds: ["game"], minPrice: 1, maxPrice: 2 })).toBe(4);
  });

  it("maps state to the API query", () => {
    expect(toProductQuery({ ...emptyState, minPrice: 500 })).toMatchObject({ min_price: 500, page: 1, page_size: 24 });
  });

  it.each([
    [1, 5, [1, 2, 3, 4, 5]],
    [1, 20, [1, 2, 3, 4, "gap", 20]],
    [5, 20, [1, "gap", 4, 5, 6, "gap", 20]],
    [19, 20, [1, "gap", 17, 18, 19, 20]],
    [4, 8, [1, 2, 3, 4, 5, "gap", 8]],
  ])("pageItems(%i, %i)", (current, total, expected) => {
    expect(pageItems(current, total)).toEqual(expected);
  });
});
