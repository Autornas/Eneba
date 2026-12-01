import { useCallback, useEffect, useState } from "react";
import { Outlet, useLocation } from "react-router";
import { Footer } from "./Footer";
import { Header } from "./Header";
import { MobileMenu } from "./MobileMenu";
import { SecondaryNav } from "./SecondaryNav";
import { WakeNotice } from "./WakeNotice";

/** App shell used on every page: header, secondary nav, page content, footer. */
export function Layout() {
  const [menuOpen, setMenuOpen] = useState(false);
  const closeMenu = useCallback(() => setMenuOpen(false), []);
  const location = useLocation();

  // New page: start at the top, like a normal site.
  // Block body on purpose: an effect may only return a cleanup function, never scrollTo's result.
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [location.pathname, location.search]);

  return (
    <div className="flex min-h-screen flex-col">
      <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:bg-buy focus:px-3 focus:py-2 focus:text-card">
        Skip to content
      </a>
      <Header onOpenMenu={() => setMenuOpen(true)} />
      <SecondaryNav />
      <MobileMenu open={menuOpen} onClose={closeMenu} />
      <main id="main" className="flex-1">
        <Outlet />
      </main>
      <Footer />
      <WakeNotice />
    </div>
  );
}
