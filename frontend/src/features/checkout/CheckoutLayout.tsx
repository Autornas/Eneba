import { Link, Outlet, useLocation } from "react-router";
import { WakeNotice } from "../../components/layout/WakeNotice";
import { BRAND_NAME } from "../../lib/brand";
import { CheckoutSteps } from "./CheckoutSteps";

/**
 * Cart and payment pages: like Eneba's, a focused page with only the wordmark and the stepper
 * (Cart -> Payment -> Get your key) instead of the full store header.
 */
export function CheckoutLayout() {
  const { pathname } = useLocation();
  return (
    <div className="flex min-h-screen flex-col">
      <header className="bg-subnav">
        <div className="mx-auto flex max-w-shell items-center gap-6 px-4 py-4 sm:gap-10">
          <Link to="/" className="shrink-0 py-1.5 text-2xl font-extrabold tracking-tight" aria-label={`${BRAND_NAME} home`}>
            {BRAND_NAME}
            <span className="text-accent">.</span>
          </Link>
          <CheckoutSteps current={pathname.startsWith("/checkout") ? 2 : 1} />
        </div>
      </header>
      <main className="flex-1">
        <Outlet />
      </main>
      <footer className="px-6 py-4 text-center text-xs text-ink-muted">
        Internship assignment demo · not affiliated with Eneba · no real purchases
      </footer>
      <WakeNotice />
    </div>
  );
}
