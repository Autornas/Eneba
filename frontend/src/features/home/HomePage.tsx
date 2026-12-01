import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { getHomeLayout } from "../../api/home";
import { BRAND_NAME } from "../../lib/brand";
import { BlockBoundary } from "./BlockBoundary";
import { BlockError } from "./BlockFrame";
import { blockRegistry } from "./blockRegistry";
import { ProductRowSkeleton } from "./blocks/ProductRowBlocks";
import { resolveBlocks } from "./registry";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";

/**
 * The homepage renders whatever GET /api/home lists, in that order. It knows no block by name:
 * each entry's `type` picks a component from the registry, and that component fetches its own
 * endpoint. Hiding or reordering a block is a database change, not a deploy.
 */
export function HomePage() {
  useDocumentTitle(undefined, { root: true });
  const layout = useQuery({ queryKey: ["home-layout"], queryFn: getHomeLayout });
  const blocks = useMemo(() => (layout.data ? resolveBlocks(layout.data, blockRegistry) : []), [layout.data]);

  if (layout.isPending) return <LayoutSkeleton />;
  if (layout.isError) {
    return (
      <div className="mx-auto max-w-shell px-4 py-10">
        <BlockError title="the homepage" message={layout.error.message} onRetry={() => void layout.refetch()} retrying={layout.isFetching} />
      </div>
    );
  }

  // Titled sections alternate page colour / darker band, starting with the page colour like the
  // reference. Counted from the layout, so a block that turns out empty can shift the pattern.
  let titled = 0;
  return (
    <div>
      <h1 className="sr-only">{BRAND_NAME}: game keys, gift cards and subscriptions</h1>
      {blocks.map(({ block, Component }) => {
        const band = block.title.trim() !== "" && titled++ % 2 === 1;
        return (
          <BlockBoundary key={block.id} block={block}>
            <Component block={block} band={band} />
          </BlockBoundary>
        );
      })}
    </div>
  );
}

/** Before the layout arrives we don't know the blocks yet: a generic banner + one row. */
function LayoutSkeleton() {
  return (
    <div role="status" aria-label="Loading homepage" className="mx-auto max-w-shell animate-pulse px-4 py-4 motion-reduce:animate-none">
      <div className="h-56 bg-card md:h-64" />
      <div className="mt-10 mb-5 h-7 w-56 bg-card" />
      <ProductRowSkeleton />
    </div>
  );
}
