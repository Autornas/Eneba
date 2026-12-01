import { useEffect } from "react";
import { BRAND_NAME } from "../lib/brand";

/** "Cart | keymart." – page first, so the useful part survives truncated browser tabs. */
export const pageTitle = (page?: string) => (page ? `${page} | ${BRAND_NAME}.` : `${BRAND_NAME}. – game keys, gift cards and subscriptions`);

/**
 * Sets document.title while the page is mounted and restores the previous one afterwards.
 * Every route calls it (an SPA otherwise keeps the first title for every page, which is what
 * the browser history, bookmarks and screen readers announce on navigation).
 * `undefined` keeps the current title (e.g. while a product is still loading).
 */
export function useDocumentTitle(page: string | undefined, { root = false } = {}) {
  const title = root ? pageTitle() : page === undefined ? undefined : pageTitle(page);
  useEffect(() => {
    if (title === undefined) return;
    const previous = document.title;
    document.title = title;
    return () => {
      document.title = previous;
    };
  }, [title]);
}
