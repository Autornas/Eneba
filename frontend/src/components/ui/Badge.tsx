import type { ReactNode } from "react";
import { cx } from "../../lib/cx";

type Tone = "accent" | "lime" | "cta" | "muted";

const tones: Record<Tone, string> = {
  accent: "bg-accent text-card", // teal label on images
  lime: "bg-lime text-card",
  cta: "bg-cta text-ink",
  muted: "bg-chip text-ink-muted",
};

export function Badge({ tone = "accent", className, children }: { tone?: Tone; className?: string; children: ReactNode }) {
  return (
    <span
      className={cx(
        "inline-flex items-center gap-1 rounded-cta px-1.5 py-0.5 text-micro font-bold uppercase tracking-wide",
        tones[tone],
        className,
      )}
    >
      {children}
    </span>
  );
}
