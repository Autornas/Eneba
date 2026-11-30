import { useQuery } from "@tanstack/react-query";
import { listProducts, type ProductQuery } from "../../api/catalog";
import { ButtonLink } from "../../components/ui/Button";
import { ProductGridState } from "../../components/ui/ProductGrid";
import { SectionHeading } from "../../components/ui/SectionHeading";

// Temporary homepage: one real section. The block-based homepage (banner, best sellers,
// deals from their own endpoints) replaces it in a later step.
const recommended: ProductQuery = { sort: "discount", page_size: 12 };

export function HomePage() {
  const { data, isPending, error, refetch } = useQuery({
    queryKey: ["products", recommended],
    queryFn: () => listProducts(recommended),
  });

  return (
    <section aria-labelledby="recommended" className="py-8 md:py-10">
      <div className="mx-auto max-w-shell px-4">
        <SectionHeading id="recommended" hint="Biggest discounts on products in stock">
          Recommended for you
        </SectionHeading>
        <ProductGridState products={data?.items} isPending={isPending} error={error} onRetry={() => void refetch()} />
        <div className="mt-8 flex justify-center">
          <ButtonLink to="/store?sort=discount" variant="outlined">
            Show all
          </ButtonLink>
        </div>
      </div>
    </section>
  );
}
