import { useRef, type ReactNode } from "react";
import { CloseIcon } from "../../../components/icons";
import { useModal } from "../../../hooks/useModal";

/**
 * Full-screen filter drawer for phones. Filters apply immediately (each click updates the URL
 * and the results behind the drawer), so the bottom button only closes it and shows the live
 * result count.
 */
export function MobileFilters({
  open,
  onClose,
  total,
  loading,
  children,
}: {
  open: boolean;
  onClose: () => void;
  total: number | undefined;
  loading: boolean;
  children: ReactNode;
}) {
  const closeRef = useRef<HTMLButtonElement>(null);
  useModal(open, onClose, closeRef);
  if (!open) return null;

  return (
    <div role="dialog" aria-modal="true" aria-labelledby="mobile-filters-title" className="fixed inset-0 z-50 flex flex-col bg-panel md:hidden">
      <div className="flex items-center justify-between border-b border-page px-4 py-3">
        <h2 id="mobile-filters-title" className="text-lg font-bold">
          Filters
        </h2>
        <button ref={closeRef} type="button" onClick={onClose} aria-label="Close filters" className="-mr-2.5 flex size-11 items-center justify-center">
          <CloseIcon />
        </button>
      </div>
      <div className="flex-1 overflow-y-auto">{children}</div>
      <div className="border-t border-page p-4">
        <button type="button" onClick={onClose} className="h-11 w-full rounded-control bg-buy font-bold text-card">
          {loading || total === undefined ? "Show results" : `Show ${total} result${total === 1 ? "" : "s"}`}
        </button>
      </div>
    </div>
  );
}
