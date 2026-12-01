import { useEffect, useMemo, useState } from "react";

type Timers = {
  setTimeout: (fn: () => void, ms: number) => unknown;
  clearTimeout: (id: unknown) => void;
};

const realTimers: Timers = {
  setTimeout: (fn, ms) => globalThis.setTimeout(fn, ms),
  clearTimeout: (id) => globalThis.clearTimeout(id as ReturnType<typeof globalThis.setTimeout>),
};

export type Debouncer<T> = {
  /** A new value: restarts the wait. Only the last value pushed within `delayMs` settles. */
  push: (value: T) => void;
  /** Drop the pending value (on unmount). */
  cancel: () => void;
};

/**
 * The timing logic behind useDebouncedValue, kept free of React so it can be tested with fake
 * timers (the frontend tests run in Node without a DOM library).
 */
export function createDebouncer<T>(delayMs: number, onSettle: (value: T) => void, timers: Timers = realTimers): Debouncer<T> {
  let pending: unknown = null;
  const cancel = () => {
    if (pending !== null) timers.clearTimeout(pending);
    pending = null;
  };
  return {
    push(value) {
      cancel();
      pending = timers.setTimeout(() => {
        pending = null;
        onSettle(value);
      }, delayMs);
    },
    cancel,
  };
}

/**
 * `value`, but only after it has stopped changing for `delayMs`. Typing "elden" quickly gives
 * one settled value ("elden") instead of five, so the search box sends one request.
 */
export function useDebouncedValue<T>(value: T, delayMs: number): T {
  const [settled, setSettled] = useState(value);
  const debouncer = useMemo(() => createDebouncer<T>(delayMs, setSettled), [delayMs]);
  useEffect(() => {
    debouncer.push(value);
  }, [debouncer, value]);
  useEffect(() => () => debouncer.cancel(), [debouncer]);
  return settled;
}
