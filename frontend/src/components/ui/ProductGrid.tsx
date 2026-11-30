import type { ReactNode } from "react";
import type { ProductSummary } from "../../api/catalog";
import { Button } from "./Button";
import { ProductCard, ProductCardSkeleton } from "./ProductCard";

type Layout = "full" | "sidebar";

const columns: Record<Layout, string> = {
  // Full width: 2 columns on phones up to 6 on desktop (the 1080px shell fits six ~170px cards).
  full: "grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6",
  // Next to the 220px filter sidebar (shown from md): 2 -> 3 -> 4 columns of ~200px, like the store reference.
  sidebar: "grid-cols-2 sm:grid-cols-3 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4",
};

export function ProductGrid({ children, layout = "full" }: { children: ReactNode; layout?: Layout }) {
  return <ul className={`grid gap-3 ${columns[layout]}`}>{children}</ul>;
}

type ProductGridStateProps = {
  products: ProductSummary[] | undefined;
  isPending: boolean;
  error: Error | null;
  onRetry: () => void;
  layout?: Layout;
  skeletons?: number;
  emptyText?: string;
  emptyAction?: ReactNode;
};

/** Grid with loading skeletons, an error state with retry, and an empty state. */
export function ProductGridState({
  products,
  isPending,
  error,
  onRetry,
  layout = "full",
  skeletons = 12,
  emptyText = "No products found.",
  emptyAction,
}: ProductGridStateProps) {
  if (isPending) {
    return (
      <div role="status" aria-label="Loading products">
        <ProductGrid layout={layout}>
          {Array.from({ length: skeletons }, (_, i) => (
            <li key={i}>
              <ProductCardSkeleton />
            </li>
          ))}
        </ProductGrid>
      </div>
    );
  }
  if (error) {
    return (
      <div role="alert" className="flex flex-col items-center gap-3 bg-card px-4 py-10 text-center">
        <p className="font-bold">Couldn't load products.</p>
        <p className="text-sm text-ink-muted">
          {error.message}. The API may be waking up (free hosting sleeps); try again in a moment.
        </p>
        <Button variant="outlined" onClick={onRetry}>
          Try again
        </Button>
      </div>
    );
  }
  if (!products || products.length === 0) {
    return (
      <div className="flex flex-col items-center gap-4 bg-card px-4 py-12 text-center">
        <p className="text-ink-muted">{emptyText}</p>
        {emptyAction}
      </div>
    );
  }
  return (
    <ProductGrid layout={layout}>
      {products.map((p) => (
        <li key={p.slug} className="flex">
          <ProductCard product={p} />
        </li>
      ))}
    </ProductGrid>
  );
}
