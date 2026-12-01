import { useEffect, useId, useRef, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router";
import { useAuth } from "../../features/auth/useAuth";
import { loginHref } from "../../lib/safeNext";
import { ChevronDownIcon, UserIcon } from "../icons";

/**
 * Header account area: "Sign in | Register" when signed out, otherwise a button that opens a
 * small menu (email, My orders, Sign out). Closes on Escape, outside click or navigation.
 */
export function AccountMenu() {
  const { user, isLoading, logout } = useAuth();
  const [open, setOpen] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);
  const menuId = useId();
  const location = useLocation();
  const navigate = useNavigate();

  useEffect(() => setOpen(false), [location.pathname]);
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    const onClick = (e: MouseEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("keydown", onKey);
    document.addEventListener("mousedown", onClick);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("mousedown", onClick);
    };
  }, [open]);

  if (isLoading) {
    return <span className="inline-block size-11" aria-hidden="true" />; // reserve space, no flicker
  }

  if (!user) {
    const here = location.pathname + location.search;
    const keepPlace = !here.startsWith("/login") && !here.startsWith("/register") && here !== "/";
    return (
      <Link
        to={keepPlace ? loginHref(here) : "/login"}
        className="flex min-h-11 min-w-11 items-center justify-center gap-1.5 px-1 text-xs font-semibold hover:text-accent"
        aria-label="Sign in or register"
      >
        <UserIcon size={22} />
        <span className="hidden whitespace-nowrap lg:inline" aria-hidden="true">
          Sign in <span className="text-ink-muted">|</span> Register
        </span>
      </Link>
    );
  }

  return (
    <div ref={wrapRef} className="relative">
      <button
        type="button"
        aria-haspopup="true"
        aria-expanded={open}
        aria-controls={menuId}
        onClick={() => setOpen((o) => !o)}
        className="flex min-h-11 min-w-11 items-center justify-center gap-1.5 px-1 text-xs font-semibold hover:text-accent"
      >
        <span className="flex size-6 items-center justify-center rounded-full bg-accent text-[11px] font-extrabold text-card uppercase">
          {user.email.charAt(0)}
        </span>
        <span className="hidden max-w-[14ch] truncate lg:inline">{user.email}</span>
        <span className="sr-only lg:hidden">Account menu</span>
        <ChevronDownIcon size={14} />
      </button>
      {open && (
        <div id={menuId} className="absolute right-0 z-50 mt-2 w-60 bg-panel py-2 shadow-xl">
          <p className="truncate border-b border-page px-4 pb-2 text-xs text-ink-soft">
            Signed in as
            <br />
            <span className="font-bold text-ink">{user.email}</span>
          </p>
          <ul>
            <li>
              <Link to="/orders" className="block px-4 py-2.5 text-sm font-semibold hover:bg-page">
                My orders
              </Link>
            </li>
            <li>
              <button
                type="button"
                disabled={logout.isPending}
                onClick={() => {
                  // Leave first: if we're on a protected page, clearing the user would redirect
                  // to /login (and unmount this header) before a callback here could run.
                  // useAuth's own onSettled still clears the cached user after unmount.
                  setOpen(false);
                  navigate("/");
                  logout.mutate();
                }}
                className="block w-full px-4 py-2.5 text-left text-sm font-semibold hover:bg-page disabled:opacity-60"
              >
                {logout.isPending ? "Signing out…" : "Sign out"}
              </button>
            </li>
          </ul>
        </div>
      )}
    </div>
  );
}
