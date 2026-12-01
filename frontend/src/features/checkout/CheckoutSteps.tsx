import { cx } from "../../lib/cx";

const STEPS = ["Cart", "Payment", "Get your key"] as const;

/** Eneba's checkout stepper: done steps get a check, the current one is teal, later ones dim. */
export function CheckoutSteps({ current }: { current: 1 | 2 | 3 }) {
  return (
    <ol className="flex w-full max-w-xl items-center gap-2 text-xs font-semibold" aria-label="Checkout progress">
      {STEPS.map((label, i) => {
        const step = i + 1;
        const done = step < current;
        const active = step === current;
        return (
          <li key={label} className="flex min-w-0 flex-1 items-center gap-2 last:flex-none" aria-current={active ? "step" : undefined}>
            <span
              className={cx(
                "grid size-5 shrink-0 place-items-center rounded-full text-micro font-bold",
                done && "border border-accent text-accent",
                active && "bg-accent text-card",
                !done && !active && "bg-ink-muted/40 text-ink-muted",
              )}
              aria-hidden
            >
              {done ? "✓" : step}
            </span>
            <span className={cx("whitespace-nowrap", active ? "text-accent" : done ? "text-ink" : "text-ink-muted/70", !active && "max-sm:sr-only")}>
              {label}
              {done && <span className="sr-only"> (done)</span>}
            </span>
            {step < STEPS.length && <span className={cx("h-px min-w-4 flex-1", done ? "bg-accent" : "bg-ink-muted/40")} aria-hidden />}
          </li>
        );
      })}
    </ol>
  );
}
