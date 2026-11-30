import { useQuery } from "@tanstack/react-query";
import { listProducts, type ProductQuery } from "../../../api/catalog";
import { ProductGridState } from "../../../components/ui/ProductGrid";
import { SectionHeading } from "../../../components/ui/SectionHeading";

/** 6 products from the same platform, excluding the current one (we ask for 7 and drop it). */
export function AlsoLike({ platformSlug, currentSlug }: { platformSlug: string; currentSlug: string }) {
  const query: ProductQuery = { platform: [platformSlug], sort: "discount", page_size: 7 };
  const { data, isPending, error, refetch } = useQuery({
    queryKey: ["products", query],
    queryFn: () => listProducts(query),
  });
  const items = data?.items.filter((p) => p.slug !== currentSlug).slice(0, 6);
  if (data && items?.length === 0) return null;

  return (
    <section aria-labelledby="also-like" className="mt-12">
      <SectionHeading id="also-like">You may also like</SectionHeading>
      <ProductGridState products={items} isPending={isPending} error={error} onRetry={() => void refetch()} skeletons={6} />
    </section>
  );
}
