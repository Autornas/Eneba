import { isRouteErrorResponse, useLocation, useNavigate, useRouteError } from "react-router";
import { Button, ButtonLink } from "../../components/ui/Button";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";
import { NotFoundPage } from "./NotFoundPage";

/**
 * Route error boundary: a page crashed while rendering. Instead of a blank screen or React
 * Router's developer screen, the visitor gets an explanation and two ways out.
 *
 * "Try again" navigates to the same URL: a new navigation resets the router's error state and
 * renders the page afresh (the cart and the session survive; a full reload would too, but
 * slower). Used inside each layout, so the header and footer stay, and once more at the top
 * level in case a layout itself fails.
 */
export function ErrorPage() {
  const error = useRouteError();
  const navigate = useNavigate();
  const location = useLocation();
  useDocumentTitle("Something went wrong");

  if (isRouteErrorResponse(error) && error.status === 404) return <NotFoundPage />;

  const detail = isRouteErrorResponse(error)
    ? `${error.status} ${error.statusText}`
    : error instanceof Error
      ? error.message
      : "Unknown error";

  return (
    <div role="alert" className="mx-auto max-w-shell px-4 py-16 text-center md:py-24">
      <h1 className="text-section font-bold">Something went wrong</h1>
      <p className="mx-auto mt-2 max-w-md text-sm text-ink-muted">
        This page hit an unexpected error. Trying again usually helps; if it doesn't, the rest of the shop still works.
      </p>
      <p className="mx-auto mt-3 max-w-md text-xs break-words text-ink-muted/80">Details: {detail}</p>
      <div className="mt-8 flex flex-wrap justify-center gap-3">
        <Button className="min-h-11" onClick={() => navigate(location.pathname + location.search + location.hash, { replace: true })}>
          Try again
        </Button>
        <ButtonLink to="/" variant="outlined" className="min-h-11">
          Go to homepage
        </ButtonLink>
      </div>
    </div>
  );
}

/** Dev-only route (/dev/crash) that throws while rendering, to see ErrorPage in the browser. */
export function DevCrash(): never {
  throw new Error("Test crash from /dev/crash (development builds only)");
}
