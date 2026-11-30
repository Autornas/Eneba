import { Navigate, Outlet, useLocation } from "react-router";
import { loginHref } from "../../lib/safeNext";
import { useAuth } from "./useAuth";

/**
 * Wraps routes that need a signed-in user (/checkout, /orders). Signed out -> /login?next=<here>,
 * and the login page sends the user back after signing in. This is UX only: the API enforces
 * access itself (RequireAuth -> 401), so a user editing the frontend gains nothing.
 */
export function ProtectedRoute() {
  const { user, isLoading } = useAuth();
  const location = useLocation();

  if (isLoading) {
    return (
      <div role="status" className="mx-auto max-w-shell px-4 py-20 text-center text-ink-soft">
        Checking your session…
      </div>
    );
  }
  if (!user) {
    return <Navigate to={loginHref(location.pathname + location.search)} replace />;
  }
  return <Outlet />;
}
