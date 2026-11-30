import type { ReactNode } from "react";
import type { ProductSummary } from "../../api/catalog";
import { Button } from "./Button";
import { ProductCard, ProductCardSkeleton } from "./ProductCard";

/** 2 columns on phones up to 6 on desktop (the 1080px shell fits six ~170px cards). */
export function ProductGrid({ children }: { children: ReactNode }) {
  return <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">{children}</ul>;
}

type ProductGridStateProps = {
  products: ProductSummary[] | undefined;
  isPending: boolean;
  error: Error | null;
  onRetry: () => void;
  skeletons?: number;
  emptyText?: string;
};

/** Grid with loading skeletons, an error state with retry, and an empty state. */
export function ProductGridState({
  products,
  isPending,
  error,
  onRetry,
  skeletons = 12,
  emptyText = "No products found.",
}: ProductGridStateProps) {
  if (isPending) {
    return (
      <div role="status" aria-label="Loading products">
        <ProductGrid>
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
    return <p className="bg-card px-4 py-10 text-center text-ink-muted">{emptyText}</p>;
  }
  return (
    <ProductGrid>
      {products.map((p) => (
        <li key={p.slug} className="flex">
          <ProductCard product={p} />
        </li>
      ))}
    </ProductGrid>
  );
}
