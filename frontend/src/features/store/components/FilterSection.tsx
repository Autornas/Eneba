import { useId, useState, type ReactNode } from "react";
import { ChevronDownIcon } from "../../../components/icons";
import { cx } from "../../../lib/cx";

/**
 * Collapsible sidebar section. The header is a real <button> with aria-expanded/aria-controls,
 * so screen readers announce "Platform, collapsed, button" and the keyboard can toggle it.
 * The yellow badge shows how many values are selected in this section.
 */
export function FilterSection({
  title,
  selected = 0,
  defaultOpen = true,
  children,
}: {
  title: string;
  selected?: number;
  defaultOpen?: boolean;
  children: ReactNode;
}) {
  const [open, setOpen] = useState(defaultOpen);
  const bodyId = useId();

  return (
    <section className="border-b border-page/70 last:border-b-0">
      <h3>
        <button
          type="button"
          aria-expanded={open}
          aria-controls={bodyId}
          onClick={() => setOpen((o) => !o)}
          className="flex w-full items-center gap-2 px-4 py-3.5 text-left text-sm font-bold"
        >
          <span className="flex-1">{title}</span>
          {selected > 0 && (
            <span className="flex size-5 items-center justify-center rounded-full bg-buy text-micro font-extrabold text-card">
              {selected}
              <span className="sr-only"> selected</span>
            </span>
          )}
          <ChevronDownIcon size={16} className={cx("transition-transform motion-reduce:transition-none", open && "rotate-180")} />
        </button>
      </h3>
      <div id={bodyId} hidden={!open} className="px-4 pb-4">
        {children}
      </div>
    </section>
  );
}
