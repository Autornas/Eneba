import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { ChevronLeftIcon, ChevronRightIcon } from "../../../components/icons";
import { cx } from "../../../lib/cx";

/**
 * A horizontally scrolling list, like the reference's product rows: swipe on touch screens,
 * round arrow buttons on wider ones. An arrow disappears at its end of the row.
 * Items should be <li className="shrink-0 snap-start ...">.
 */
export function ScrollRow({ label, children, className }: { label: string; children: ReactNode; className?: string }) {
  const ref = useRef<HTMLUListElement>(null);
  const [atStart, setAtStart] = useState(true);
  const [atEnd, setAtEnd] = useState(true);

  const update = useCallback(() => {
    const el = ref.current;
    if (!el) return;
    setAtStart(el.scrollLeft <= 1);
    setAtEnd(el.scrollLeft + el.clientWidth >= el.scrollWidth - 1);
  }, []);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    update();
    const ro = new ResizeObserver(update); // width changes (rotation, resize) change the ends
    ro.observe(el);
    return () => ro.disconnect();
  }, [update, children]);

  const scrollBy = (dir: -1 | 1) => {
    const el = ref.current;
    if (!el) return;
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    el.scrollBy({ left: dir * el.clientWidth * 0.9, behavior: reduce ? "auto" : "smooth" });
  };

  return (
    <div className="relative">
      <ul
        ref={ref}
        onScroll={update}
        aria-label={label}
        className={cx("scrollbar-none flex snap-x snap-mandatory gap-3 overflow-x-auto overscroll-x-contain", className)}
      >
        {children}
      </ul>
      <Arrow side="left" hidden={atStart} onClick={() => scrollBy(-1)} label={`Scroll ${label} left`} />
      <Arrow side="right" hidden={atEnd} onClick={() => scrollBy(1)} label={`Scroll ${label} right`} />
    </div>
  );
}

function Arrow({ side, hidden, onClick, label }: { side: "left" | "right"; hidden: boolean; onClick: () => void; label: string }) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-label={label}
      // Mouse users get arrows from md up; touch users swipe. Hidden (not just disabled) at the
      // ends so the edge cards aren't covered for nothing.
      tabIndex={hidden ? -1 : 0}
      aria-hidden={hidden}
      className={cx(
        "absolute top-1/2 z-10 hidden h-10 w-10 -translate-y-1/2 items-center justify-center rounded-full",
        "bg-card/90 text-ink shadow-lg ring-1 ring-ink/20 transition-opacity hover:bg-raised md:flex",
        side === "left" ? "left-0 -translate-x-1/2" : "right-0 translate-x-1/2",
        hidden && "pointer-events-none opacity-0",
      )}
    >
      {side === "left" ? <ChevronLeftIcon size={20} /> : <ChevronRightIcon size={20} />}
    </button>
  );
}
