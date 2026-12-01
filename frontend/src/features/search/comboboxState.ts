// Keyboard and open/close state of the header search combobox, as a pure reducer so it can be
// unit-tested. The component only maps DOM events to these actions.
//
// Options are the suggestion rows plus, when there are any, the "See all results" row at the
// end. `active` is the highlighted option (-1 = none: focus stays "in the text field").

export type ComboState = { open: boolean; active: number };

export type ComboAction =
  | { type: "typed" } // the text changed: open, nothing highlighted
  | { type: "focus" } // focus came back to the field: reopen if there is something to show
  | { type: "down"; count: number }
  | { type: "up"; count: number }
  | { type: "hover"; index: number }
  | { type: "results" } // a new list arrived: the old highlight would point at a different row
  | { type: "close" }; // Escape, click outside, or an option was chosen

export const initialCombo: ComboState = { open: false, active: -1 };

export function comboReducer(s: ComboState, a: ComboAction): ComboState {
  switch (a.type) {
    case "typed":
      return { open: true, active: -1 };
    case "focus":
      return s.open ? s : { open: true, active: -1 };
    case "down":
      if (a.count === 0) return { ...s, open: true };
      // Closed: ↓ opens without moving. Open: next option, wrapping from the last to the first.
      if (!s.open) return { open: true, active: -1 };
      return { open: true, active: s.active + 1 >= a.count ? 0 : s.active + 1 };
    case "up":
      if (a.count === 0 || !s.open) return { ...s, open: true };
      // From "nothing" or the first option, ↑ wraps to the last (the APG combobox behaviour).
      return { open: true, active: s.active <= 0 ? a.count - 1 : s.active - 1 };
    case "hover":
      return { ...s, active: a.index };
    case "results":
      return { ...s, active: -1 };
    case "close":
      return { open: false, active: -1 };
  }
}

export type EnterTarget = { kind: "product"; index: number } | { kind: "search" } | { kind: "none" };

/**
 * What Enter does: open the highlighted product, or run the store search (for the "See all"
 * row, or when nothing is highlighted). A query under 2 characters does nothing, matching the
 * search box's own minimum.
 */
export function enterTarget(s: ComboState, productCount: number, query: string): EnterTarget {
  if (s.open && s.active >= 0 && s.active < productCount) return { kind: "product", index: s.active };
  return query.trim().length >= 2 ? { kind: "search" } : { kind: "none" };
}
