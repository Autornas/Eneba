import { useEffect, useRef } from "react";
import { Link } from "react-router";
import { BRAND_NAME } from "../../lib/brand";
import { ChevronRightIcon, CloseIcon } from "../icons";
import { categoriesLink, dealsLink, navLinks } from "./navLinks";

/** Slide-in menu for phones, like Eneba's left drawer. Closes on Escape, backdrop click or navigation. */
export function MobileMenu({ open, onClose }: { open: boolean; onClose: () => void }) {
  const closeRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;
    closeRef.current?.focus();
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    // Stop the page behind the drawer from scrolling.
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = prevOverflow;
    };
  }, [open, onClose]);

  if (!open) return null;

  const links = [categoriesLink, ...navLinks, dealsLink];
  return (
    <div className="fixed inset-0 z-50 md:hidden" role="dialog" aria-modal="true" aria-label="Menu">
      <button type="button" aria-label="Close menu" className="absolute inset-0 bg-black/60" onClick={onClose} tabIndex={-1} />
      <div className="relative flex h-full w-72 max-w-[85vw] flex-col bg-panel shadow-xl">
        <div className="flex items-center justify-between px-4 py-4">
          <span className="text-xl font-extrabold">
            {BRAND_NAME}
            <span className="text-accent">.</span>
          </span>
          <button ref={closeRef} type="button" onClick={onClose} aria-label="Close menu" className="p-1">
            <CloseIcon />
          </button>
        </div>
        <ul className="flex-1 overflow-y-auto">
          {links.map((l) => (
            <li key={l.to}>
              <Link to={l.to} onClick={onClose} className="flex items-center justify-between px-4 py-3 text-nav font-semibold hover:bg-page">
                {l.label}
                <ChevronRightIcon size={16} className="text-ink-muted" />
              </Link>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
