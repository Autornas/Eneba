// After login we send the user back to where they were ("/login?next=/checkout"). The `next`
// value comes from the URL, so anyone can craft a link like /login?next=https://evil.example —
// if we navigated there blindly, a real login page on our domain would forward the freshly
// signed-in user to a phishing site that looks trustworthy ("open redirect").
//
// So only same-site relative paths are allowed. Everything else falls back to "/".

const FALLBACK = "/";
const AUTH_PAGES = ["/login", "/register"]; // returning there would just loop

export function safeNext(next: string | null | undefined): string {
  if (!next) return FALLBACK;
  // Must be a path on this site: "/x" — not "//evil.com" (protocol-relative URL) and not "/\evil.com"
  // (browsers treat "\" like "/"), and no control characters or whitespace tricks.
  if (!next.startsWith("/") || next.startsWith("//") || next.startsWith("/\\")) return FALLBACK;
  if (/[\u0000-\u001f\u007f\s]/.test(next)) return FALLBACK;

  // Resolve against a dummy origin: if the result leaves that origin, it wasn't a plain path.
  let url: URL;
  try {
    url = new URL(next, "https://same.invalid");
  } catch {
    return FALLBACK;
  }
  if (url.origin !== "https://same.invalid") return FALLBACK;
  if (AUTH_PAGES.includes(url.pathname)) return FALLBACK;
  return url.pathname + url.search + url.hash;
}

/** "/login?next=…" for the current location (used by ProtectedRoute and the header link). */
export const loginHref = (currentPath: string) => `/login?next=${encodeURIComponent(currentPath)}`;
