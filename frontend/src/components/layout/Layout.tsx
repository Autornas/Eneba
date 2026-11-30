import { Link, Outlet } from "react-router";

// App shell. Header will host the global search bar, cart and account menu.
export function Layout() {
  return (
    <div className="flex min-h-screen flex-col">
      <header className="bg-brand-700">
        <div className="mx-auto flex h-16 max-w-7xl items-center px-4">
          <Link to="/" className="text-xl font-extrabold tracking-tight">
            eneba
          </Link>
        </div>
      </header>
      <main className="flex-1">
        <Outlet />
      </main>
      <footer className="border-t border-white/10 py-6 text-center text-sm text-white/50">
        Internship assignment demo — no real purchases.
      </footer>
    </div>
  );
}
