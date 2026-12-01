import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createDebouncer } from "../../hooks/useDebouncedValue";
import { comboReducer, enterTarget, initialCombo, type ComboState } from "./comboboxState";
import { highlightParts } from "./highlight";

describe("createDebouncer (the logic of useDebouncedValue)", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("settles only the last value after the quiet period", () => {
    const settled: string[] = [];
    const d = createDebouncer<string>(200, (v) => settled.push(v));
    d.push("e");
    vi.advanceTimersByTime(100);
    d.push("el");
    vi.advanceTimersByTime(100);
    d.push("eld"); // each keystroke restarts the 200 ms wait
    vi.advanceTimersByTime(199);
    expect(settled).toEqual([]);
    vi.advanceTimersByTime(1);
    expect(settled).toEqual(["eld"]);
  });

  it("settles again for a later burst", () => {
    const settled: string[] = [];
    const d = createDebouncer<string>(200, (v) => settled.push(v));
    d.push("elden");
    vi.advanceTimersByTime(200);
    d.push("elden r");
    d.push("elden ring");
    vi.advanceTimersByTime(200);
    expect(settled).toEqual(["elden", "elden ring"]);
  });

  it("cancel drops the pending value (unmount)", () => {
    const onSettle = vi.fn();
    const d = createDebouncer<string>(200, onSettle);
    d.push("x");
    d.cancel();
    vi.advanceTimersByTime(1000);
    expect(onSettle).not.toHaveBeenCalled();
  });
});

const bold = (name: string, q: string) =>
  highlightParts(name, q)
    .filter((p) => p.match)
    .map((p) => p.text);

describe("highlightParts", () => {
  it("bolds the matched part, keeping the name's own case", () => {
    expect(highlightParts("Elden Ring (PC)", "elden")).toEqual([
      { text: "Elden", match: true },
      { text: " Ring (PC)", match: false },
    ]);
  });

  it("matches inside words and the whole query with spaces", () => {
    expect(bold("Marvel's Spider-Man 2", "spider")).toEqual(["Spider"]);
    expect(bold("The Witcher 3: Wild Hunt", "WITCHER 3")).toEqual(["Witcher 3"]);
  });

  it("bolds the words that are literally there when the query has a typo", () => {
    expect(bold("Elden Ring (PC) Steam Key GLOBAL", "eldn ring")).toEqual(["Ring"]);
  });

  it("skips single letters and merges overlaps", () => {
    expect(bold("Hades", "a")).toEqual([]);
    expect(bold("Hollow Knight", "hollow holl")).toEqual(["Hollow"]);
  });

  it("returns the whole name unbolded when nothing matches, and never loses text", () => {
    expect(highlightParts("Factorio", "zzz")).toEqual([{ text: "Factorio", match: false }]);
    const name = "Call of Duty: Black Ops 6 (PC) Steam Key GLOBAL";
    expect(
      highlightParts(name, "black ops key")
        .map((p) => p.text)
        .join(""),
    ).toBe(name);
  });

  it("treats regex characters in the query literally", () => {
    expect(bold("Price (PC) [x]", "(pc)")).toEqual(["(PC)"]);
    expect(bold("abc", ".*")).toEqual([]);
  });
});

describe("comboReducer + enterTarget (keyboard)", () => {
  const run = (s: ComboState, ...actions: Parameters<typeof comboReducer>[1][]) => actions.reduce(comboReducer, s);
  const open: ComboState = { open: true, active: -1 };

  it("↓ moves down and wraps from the last option to the first", () => {
    expect(run(open, { type: "down", count: 3 })).toEqual({ open: true, active: 0 });
    expect(run(open, { type: "down", count: 3 }, { type: "down", count: 3 }, { type: "down", count: 3 })).toEqual({
      open: true,
      active: 2,
    });
    expect(run({ open: true, active: 2 }, { type: "down", count: 3 })).toEqual({ open: true, active: 0 });
  });

  it("↑ from nothing or the first option goes to the last", () => {
    expect(run(open, { type: "up", count: 3 })).toEqual({ open: true, active: 2 });
    expect(run({ open: true, active: 0 }, { type: "up", count: 3 })).toEqual({ open: true, active: 2 });
    expect(run({ open: true, active: 2 }, { type: "up", count: 3 })).toEqual({ open: true, active: 1 });
  });

  it("↓ on a closed list only opens it", () => {
    expect(run(initialCombo, { type: "down", count: 3 })).toEqual({ open: true, active: -1 });
  });

  it("Escape/close, typing and new results reset the highlight", () => {
    expect(run({ open: true, active: 1 }, { type: "close" })).toEqual({ open: false, active: -1 });
    expect(run({ open: false, active: -1 }, { type: "typed" })).toEqual({ open: true, active: -1 });
    expect(run({ open: true, active: 2 }, { type: "results" })).toEqual({ open: true, active: -1 });
  });

  it("arrows with no options don't highlight anything", () => {
    expect(run(open, { type: "down", count: 0 }, { type: "up", count: 0 })).toEqual(open);
  });

  it("Enter opens the highlighted product, otherwise searches the store", () => {
    // 2 products + the "See all" row = 3 options
    expect(enterTarget({ open: true, active: 1 }, 2, "elden")).toEqual({ kind: "product", index: 1 });
    expect(enterTarget({ open: true, active: 2 }, 2, "elden")).toEqual({ kind: "search" }); // "See all" row
    expect(enterTarget({ open: true, active: -1 }, 2, "elden")).toEqual({ kind: "search" });
    expect(enterTarget({ open: false, active: 1 }, 2, "elden")).toEqual({ kind: "search" }); // closed: highlight is stale
    expect(enterTarget(open, 0, " e ")).toEqual({ kind: "none" });
  });
});
