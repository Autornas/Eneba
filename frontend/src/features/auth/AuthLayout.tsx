import { Link, Outlet } from "react-router";
import { WakeNotice } from "../../components/layout/WakeNotice";
import { BRAND_NAME } from "../../lib/brand";

/** Login/register pages: like Eneba's, a darker full page with only the wordmark, no store header. */
export function AuthLayout() {
  return (
    <div className="flex min-h-screen flex-col bg-card">
      <header className="px-6 py-4">
        <Link to="/" className="inline-block py-1.5 text-2xl font-extrabold tracking-tight" aria-label={`${BRAND_NAME} home`}>
          {BRAND_NAME}
          <span className="text-accent">.</span>
        </Link>
      </header>
      <main className="mx-auto w-full max-w-shell flex-1 px-4">
        <Outlet />
      </main>
      <footer className="px-6 py-4 text-center text-xs text-ink-muted">
        Internship assignment demo · not affiliated with Eneba · no real purchases
      </footer>
      <WakeNotice />
    </div>
  );
}
