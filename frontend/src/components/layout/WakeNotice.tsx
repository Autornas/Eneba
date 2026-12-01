import { useSyncExternalStore } from "react";
import { wakeTracker } from "../../api/wake";

/**
 * "Waking up the server…": appears when a request has taken over 3 s or the API just failed with
 * a 502/503/504/network error, and disappears with the next successful response. The free API
 * host sleeps when idle, so a reviewer opening the site cold sees why the first page is slow
 * instead of a frozen skeleton.
 */
export function WakeNotice() {
  const waking = useSyncExternalStore(wakeTracker.subscribe, wakeTracker.isWaking, () => false);
  return (
    // Always rendered (empty when idle), so screen readers announce the text when it appears.
    <div role="status" aria-live="polite" className="pointer-events-none fixed inset-x-0 bottom-4 z-[60] flex justify-center px-4">
      {waking && (
        <p className="pointer-events-auto flex max-w-md items-center gap-3 rounded-cta bg-card px-4 py-3 text-sm shadow-2xl ring-1 ring-accent/40">
          <span
            aria-hidden="true"
            className="h-4 w-4 shrink-0 animate-spin rounded-full border-2 border-ink/30 border-t-accent motion-reduce:animate-none"
          />
          <span>
            <strong className="font-bold">Waking up the server…</strong> The free hosting sleeps when idle; the first request
            can take up to a minute.
          </span>
        </p>
      )}
    </div>
  );
}
