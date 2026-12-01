// "Waking up the server…" notice: shown while any API request has been pending for 3 s or more,
// or after a transient failure (network error, 502/503/504) until the next success: the gap
// between two retries has no request in flight, and the notice shouldn't flicker off in it.
// No imports, so the API client can report to it without an import cycle.

export const SLOW_AFTER_MS = 3000;
/** After a transient failure with nothing in flight, the notice gives up after this long. */
export const TRANSIENT_GRACE_MS = 20_000;

export type Outcome = "ok" | "transient" | "other";

/** The pure state behind the notice; `now` is passed in so tests don't need real time. */
export class WakeState {
  private inflight = new Map<number, number>(); // request id -> start time
  private nextId = 0;
  private transientAt: number | null = null; // last transient failure, cleared by any success

  begin(now: number): number {
    const id = this.nextId++;
    this.inflight.set(id, now);
    return id;
  }

  end(id: number, outcome: Outcome, now: number): void {
    this.inflight.delete(id);
    if (outcome === "ok") this.transientAt = null;
    else if (outcome === "transient") this.transientAt = now;
  }

  isWaking(now: number): boolean {
    for (const started of this.inflight.values()) if (now - started >= SLOW_AFTER_MS) return true;
    if (this.transientAt === null) return false;
    return this.inflight.size > 0 || now - this.transientAt < TRANSIENT_GRACE_MS;
  }
}

/** The app-wide tracker the API client reports to, plus a tiny subscribe API for React. */
function createWakeTracker() {
  const state = new WakeState();
  const listeners = new Set<() => void>();
  let last = false;
  const check = () => {
    const now = state.isWaking(Date.now());
    if (now !== last) {
      last = now;
      listeners.forEach((l) => l());
    }
  };
  return {
    begin(): number {
      const id = state.begin(Date.now());
      setTimeout(check, SLOW_AFTER_MS + 50); // the request may now count as slow
      return id;
    },
    end(id: number, outcome: Outcome): void {
      state.end(id, outcome, Date.now());
      check();
      if (outcome === "transient") setTimeout(check, TRANSIENT_GRACE_MS + 50); // grace may expire
    },
    isWaking: () => last,
    subscribe(l: () => void): () => void {
      listeners.add(l);
      return () => listeners.delete(l);
    },
  };
}

export const wakeTracker = createWakeTracker();
