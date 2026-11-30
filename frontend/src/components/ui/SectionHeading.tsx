import type { ReactNode } from "react";
import { InfoIcon } from "../icons";

/** Section title like Eneba's "Recommended for you ⓘ". */
export function SectionHeading({ children, hint, id }: { children: ReactNode; hint?: string; id?: string }) {
  return (
    <h2 id={id} className="mb-5 flex items-center gap-2 text-section font-bold">
      {children}
      {hint && (
        <span title={hint} className="text-ink-muted">
          <InfoIcon size={14} />
          <span className="sr-only">{hint}</span>
        </span>
      )}
    </h2>
  );
}
