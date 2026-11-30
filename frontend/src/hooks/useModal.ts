import { useEffect, type RefObject } from "react";

/**
 * Shared behaviour for drawers/dialogs while `open`: Escape calls onClose, the page behind
 * doesn't scroll, and focus moves into the dialog (to `focusRef`) so keyboard users land in it.
 */
export function useModal(open: boolean, onClose: () => void, focusRef: RefObject<HTMLElement | null>) {
  useEffect(() => {
    if (!open) return;
    focusRef.current?.focus();
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    document.addEventListener("keydown", onKey);
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = prevOverflow;
    };
  }, [open, onClose, focusRef]);
}
