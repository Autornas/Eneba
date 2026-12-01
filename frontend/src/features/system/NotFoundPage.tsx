import type { ReactNode } from "react";
import { ButtonLink } from "../../components/ui/Button";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";

type Props = {
  title?: string;
  message?: ReactNode;
  /** Buttons; defaults to "Browse the store" + "Go to homepage". */
  actions?: ReactNode;
};

/**
 * The one "not found" page: unknown routes, unknown product slugs, and orders that don't exist
 * or belong to someone else (the API answers 404 for both, so we can't and don't tell which).
 */
export function NotFoundPage({
  title = "Page not found",
  message = "The page you're looking for doesn't exist. The link may be old or mistyped.",
  actions,
}: Props) {
  useDocumentTitle(title);
  return (
    <div className="mx-auto max-w-shell px-4 py-16 text-center md:py-24">
      <p aria-hidden="true" className="text-7xl font-extrabold text-buy md:text-8xl">
        404
      </p>
      <h1 className="mt-3 text-section font-bold">{title}</h1>
      <p className="mx-auto mt-2 max-w-md text-sm text-ink-muted">{message}</p>
      <div className="mt-8 flex flex-wrap justify-center gap-3">
        {actions ?? (
          <>
            <ButtonLink to="/store" className="min-h-11">
              Browse the store
            </ButtonLink>
            <ButtonLink to="/" variant="outlined" className="min-h-11">
              Go to homepage
            </ButtonLink>
          </>
        )}
      </div>
    </div>
  );
}
