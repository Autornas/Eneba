import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useEffect, useId, useReducer, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { useNavigate } from "react-router";
import { getSuggestions, type Suggestion } from "../../api/catalog";
import { PlatformIcon, SearchIcon } from "../../components/icons";
import { useDebouncedValue } from "../../hooks/useDebouncedValue";
import { cx } from "../../lib/cx";
import { formatCents } from "../../lib/money";
import { comboReducer, enterTarget, initialCombo } from "./comboboxState";
import { highlightParts } from "./highlight";

const DEBOUNCE_MS = 200;
const MIN_CHARS = 2;

const normalise = (s: string) => s.trim().replace(/\s+/g, " ");
const storeSearch = (q: string) => `/store?q=${encodeURIComponent(q)}`;

/**
 * Header search with suggestions, following the WAI-ARIA combobox pattern: focus stays in the
 * text field; ↑/↓ move a highlight (aria-activedescendant) through the listbox, Enter opens the
 * highlighted product or searches the store, Escape and clicking outside close the list.
 *
 * Requests: the text is debounced (200 ms), and each request gets TanStack Query's AbortSignal.
 * When the query key changes, the old request has no observer left and is aborted; it could
 * also never overwrite the new list, because results are stored per query key.
 */
export function SearchBox({ initialQuery, className }: { initialQuery: string; className?: string }) {
  const navigate = useNavigate();
  const [text, setText] = useState(initialQuery);
  const [combo, dispatch] = useReducer(comboReducer, initialCombo);
  const inputRef = useRef<HTMLInputElement>(null);
  const baseId = useId();
  const listId = `${baseId}-list`;
  const optionId = (i: number) => `${baseId}-opt-${i}`;

  // Back/forward to another /store?q= puts that query in the field.
  useEffect(() => setText(initialQuery), [initialQuery]);

  const typed = normalise(text);
  const settled = useDebouncedValue(typed, DEBOUNCE_MS);
  const enabled = settled.length >= MIN_CHARS;

  const q = useQuery({
    queryKey: ["suggest", settled],
    queryFn: ({ signal }) => getSuggestions(settled, signal),
    enabled,
    staleTime: 30_000, // matches the API's Cache-Control
    retry: false, // the next keystroke is the retry
    placeholderData: keepPreviousData, // keep the old list (dimmed) while the next one loads
  });

  const data = enabled ? q.data : undefined;
  const items: Suggestion[] = data?.items ?? [];
  const waiting = typed !== settled || q.isFetching; // typing or loading
  const optionCount = items.length > 0 ? items.length + 1 : 0; // + the "See all" row
  const panelOpen = combo.open && typed.length >= MIN_CHARS;

  // A new list means the old highlight points at a different product: reset it.
  const resultsFor = data?.query;
  useEffect(() => dispatch({ type: "results" }), [resultsFor]);

  // Keep the highlighted row visible when the list scrolls (long lists on small screens).
  useEffect(() => {
    if (combo.active >= 0) document.getElementById(`${baseId}-opt-${combo.active}`)?.scrollIntoView({ block: "nearest" });
  }, [baseId, combo.active]);

  // Closing when the user clicks outside: while the list is open, "outside" is the dimmed
  // backdrop, which covers the whole page. It closes on its own click (not on mousedown), so
  // the click can't fall through to a product card underneath once the backdrop disappears.
  // Leaving the field by keyboard (Tab) closes the list through onBlur.

  function go(href: string, nextText: string) {
    dispatch({ type: "close" });
    setText(nextText);
    inputRef.current?.blur(); // closes the on-screen keyboard on phones
    navigate(href);
  }

  function submit() {
    const target = enterTarget(combo, panelOpen ? items.length : 0, typed);
    if (target.kind === "product") {
      const p = items[target.index];
      if (p) go(`/product/${p.slug}`, "");
    } else if (target.kind === "search") {
      go(storeSearch(typed), typed);
    }
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    switch (e.key) {
      case "ArrowDown":
        e.preventDefault(); // don't move the text cursor
        dispatch({ type: "down", count: optionCount });
        break;
      case "ArrowUp":
        e.preventDefault();
        dispatch({ type: "up", count: optionCount });
        break;
      case "Escape":
        if (panelOpen) {
          e.preventDefault(); // type=search would also clear the text; only close the list
          dispatch({ type: "close" });
        }
        break;
      case "Enter":
        e.preventDefault();
        submit();
        break;
    }
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault(); // e.g. a phone keyboard's "Go" button
    submit();
  }

  const status = !panelOpen
    ? ""
    : q.isError && !waiting
      ? "Search suggestions are unavailable."
      : !data
        ? ""
        : data.items.length === 0
          ? "No results."
          : `${data.total} ${data.total === 1 ? "result" : "results"}, ${data.items.length} shown. Use the arrow keys to choose.`;

  return (
    <form role="search" onSubmit={onSubmit} className={cx("relative", className)}>
      {/* Dims the page behind the open list, as on the reference. Purely visual: a tap on it
          counts as "outside" and closes the list via the pointerdown listener. */}
      {panelOpen && (
        <div
          aria-hidden="true"
          onMouseDown={(e) => e.preventDefault()} // keep focus in the field until the click completes
          onClick={() => dispatch({ type: "close" })}
          className="fixed inset-0 z-40 bg-black/50"
        />
      )}
      <div className="relative z-50 bg-page">
        <label className="flex h-11 items-center gap-3 rounded-control border border-ink px-3 focus-within:border-accent md:h-12">
          <SearchIcon className="shrink-0" />
          <input
            aria-label="Search the store"
            ref={inputRef}
            name="q"
            type="search"
            role="combobox"
            aria-expanded={panelOpen}
            aria-controls={listId}
            aria-autocomplete="list"
            aria-activedescendant={panelOpen && combo.active >= 0 ? optionId(combo.active) : undefined}
            autoComplete="off"
            spellCheck={false}
            enterKeyHint="search"
            maxLength={100}
            value={text}
            onChange={(e) => {
              setText(e.target.value);
              dispatch({ type: "typed" });
            }}
            onFocus={() => dispatch({ type: "focus" })}
            onClick={() => dispatch({ type: "focus" })} // reopen after Escape without leaving the field
            onBlur={() => dispatch({ type: "close" })} // options and backdrop keep focus here (mousedown preventDefault)
            onKeyDown={onKeyDown}
            placeholder="Search games, gift cards and more"
            className="min-w-0 flex-1 bg-transparent text-nav font-semibold text-ink placeholder:text-ink-placeholder focus:outline-none"
          />
          {panelOpen && waiting && (
            <span aria-hidden="true" className="h-4 w-4 shrink-0 animate-spin rounded-full border-2 border-ink/30 border-t-accent motion-reduce:animate-none" />
          )}
        </label>

        <div
          hidden={!panelOpen}
          className="absolute inset-x-0 top-full z-50 mt-1 max-h-[min(70vh,34rem)] overflow-y-auto bg-card shadow-2xl ring-1 ring-ink/15"
        >
          {q.isError && !waiting ? (
            <p className="px-4 py-3 text-sm text-ink-soft">Couldn't load suggestions. Press Enter to search the store.</p>
          ) : !data ? (
            <p className="px-4 py-3 text-sm text-ink-muted">Searching…</p>
          ) : data.items.length === 0 && !waiting ? (
            <p className="px-4 py-3 text-sm">
              No results for <span className="font-bold">“{data.query}”</span> – try another spelling.
            </p>
          ) : null}

          <ul
            id={listId}
            role="listbox"
            aria-label="Search suggestions"
            aria-busy={waiting}
            className={cx("transition-opacity", waiting && data && "opacity-60")}
          >
            {items.map((p, i) => (
              <li
                key={p.slug}
                id={optionId(i)}
                role="option"
                aria-selected={combo.active === i}
                // mousedown would move focus out of the field (and close the list) before the click.
                onMouseDown={(e) => e.preventDefault()}
                onMouseMove={() => combo.active !== i && dispatch({ type: "hover", index: i })}
                onClick={() => go(`/product/${p.slug}`, "")}
                className={cx("flex cursor-pointer items-center gap-3 px-3 py-2", combo.active === i && "bg-panel shadow-[inset_3px_0_0_var(--color-accent)]")}
              >
                <div className="h-12 w-9 shrink-0 overflow-hidden bg-chip">
                  {/* Not loading="lazy": the browser never started the request for images in this
                      list (seen live), and lazy buys nothing here. At most 6 tiny SVGs, all
                      visible the moment the list opens. */}
                  {p.image_url && <img src={p.image_url} alt="" width={36} height={48} decoding="async" className="h-full w-full object-cover" />}
                </div>
                <div className="min-w-0 flex-1">
                  <p className="line-clamp-2 text-sm leading-snug text-ink-soft">
                    {highlightParts(p.name, data?.query ?? "").map((part, j) =>
                      part.match ? (
                        <strong key={j} className="font-extrabold text-ink">
                          {part.text}
                        </strong>
                      ) : (
                        <span key={j}>{part.text}</span>
                      ),
                    )}
                  </p>
                  <p className="mt-0.5 flex items-center gap-1 text-meta text-ink-muted">
                    <PlatformIcon slug={p.platform.slug} size={12} />
                    {p.platform.name}
                  </p>
                </div>
                <p className={cx("shrink-0 text-right text-sm font-extrabold tabular-nums", p.lowest_price_cents === null && "text-ink-muted")}>
                  {p.lowest_price_cents === null ? "Out of stock" : formatCents(p.lowest_price_cents)}
                </p>
              </li>
            ))}
            {items.length > 0 && (
              <li
                id={optionId(items.length)}
                role="option"
                aria-selected={combo.active === items.length}
                onMouseDown={(e) => e.preventDefault()}
                onMouseMove={() => combo.active !== items.length && dispatch({ type: "hover", index: items.length })}
                onClick={() => go(storeSearch(typed), typed)}
                className={cx(
                  "cursor-pointer border-t border-ink/10 px-4 py-3 text-sm font-bold text-accent-text",
                  combo.active === items.length && "bg-panel shadow-[inset_3px_0_0_var(--color-accent)]",
                )}
              >
                See all results for “{typed}”
                {data && data.query === typed && <span className="font-semibold text-ink-muted"> ({data.total})</span>}
              </li>
            )}
          </ul>
        </div>
      </div>

      {/* Announces the result count (not every keystroke: it only changes when results arrive). */}
      <p role="status" className="sr-only">
        {status}
      </p>
    </form>
  );
}
