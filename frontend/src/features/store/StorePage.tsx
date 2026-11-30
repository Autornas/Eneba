import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router";
import { listProducts, type ProductQuery, type ProductSort } from "../../api/catalog";
import { ProductGridState } from "../../components/ui/ProductGrid";

const list = (v: string | null) => (v ? v.split(",").filter(Boolean) : undefined);

/** Reads the store filters from the URL (the shape the header and nav links produce). */
function queryFromParams(p: URLSearchParams): ProductQuery {
  return {
    q: p.get("q") ?? undefined,
    platform: list(p.get("platform")),
    region: list(p.get("region")),
    kind: list(p.get("kind")) as ProductQuery["kind"],
    sort: (p.get("sort") ?? undefined) as ProductSort | undefined,
    page_size: 48,
  };
}

/**
 * Placeholder store: shows the results for the URL's filters so the header search and nav
 * links already work. The filter panel, sorting control and pagination come in the store step.
 */
export function StorePage() {
  const [params] = useSearchParams();
  const query = queryFromParams(params);
  const { data, isPending, error, refetch } = useQuery({
    queryKey: ["products", query],
    queryFn: () => listProducts(query),
  });

  return (
    <div className="mx-auto max-w-shell px-4 py-8">
      <h1 className="text-section font-bold">{query.q ? `Results for “${query.q}”` : "Games, gift cards and more"}</h1>
      <p className="mt-1 mb-6 text-sm text-ink-muted">
        {data ? `${data.total} results` : " "}
      </p>
      <ProductGridState
        products={data?.items}
        isPending={isPending}
        error={error}
        onRetry={() => void refetch()}
        emptyText="Nothing matches. Try another spelling or fewer filters."
      />
    </div>
  );
}
