import { isRouteErrorResponse, useRouteError } from "react-router";
import { buttonClass } from "../../components/ui/Button";

/** Router error boundary: a friendly page instead of React Router's developer screen. */
export function ErrorPage() {
  const error = useRouteError();
  const detail = isRouteErrorResponse(error)
    ? `${error.status} ${error.statusText}`
    : error instanceof Error
      ? error.message
      : "Unknown error";

  return (
    <div className="mx-auto max-w-shell px-4 py-20 text-center">
      <h1 className="text-section font-bold">Something went wrong</h1>
      <p className="mt-2 text-ink-muted">{detail}</p>
      {/* A plain <a> reloads the app, which also resets whatever state broke. */}
      <a href="/" className={buttonClass("outlined", "mt-6")}>
        Reload homepage
      </a>
    </div>
  );
}
