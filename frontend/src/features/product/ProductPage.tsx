import { useQuery } from "@tanstack/react-query";
import { useParams } from "react-router";
import { ApiError } from "../../api/client";
import { getProduct, type ProductDetail } from "../../api/catalog";
import { Breadcrumbs } from "../../components/ui/Breadcrumbs";
import { Button, ButtonLink } from "../../components/ui/Button";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";
import { NotFoundPage } from "../system/NotFoundPage";
import { cx } from "../../lib/cx";
import { AlsoLike } from "./components/AlsoLike";
import { BuyBox } from "./components/BuyBox";
import { EditionSwitcher } from "./components/EditionSwitcher";
import { InfoBlocks } from "./components/InfoBlocks";
import { MobileBuyBar } from "./components/MobileBuyBar";
import { OfferList } from "./components/OfferList";
import { useBuy } from "./useBuy";

export function ProductPage() {
  const { slug = "" } = useParams();
  const { data: product, isPending, error, refetch } = useQuery({
    queryKey: ["product", slug],
    queryFn: () => getProduct(slug), // a 404 is not retried (default rule: transient errors only)
  });

  // On a 404, ProductNotFound sets the title (a parent's effect would run after the child's).
  const notFound = error instanceof ApiError && error.status === 404;
  useDocumentTitle(product?.name ?? (error && !notFound ? "Couldn't load product" : undefined));

  if (isPending) return <ProductSkeleton />;
  if (notFound) return <ProductNotFound slug={slug} />;
  if (error) {
    return (
      <div role="alert" className="mx-auto max-w-shell px-4 py-16 text-center">
        <h1 className="text-section font-bold">Couldn&apos;t load this product</h1>
        <p className="mt-2 text-sm text-ink-muted">{error.message}. The API may be waking up; try again in a moment.</p>
        <Button variant="outlined" className="mt-6" onClick={() => void refetch()}>
          Try again
        </Button>
      </div>
    );
  }
  // key: a fresh component per product, so feedback/scroll state from the previous edition resets.
  return <ProductView key={product.slug} product={product} />;
}

function ProductView({ product }: { product: ProductDetail }) {
  const { addToCart, buyNow, feedback } = useBuy(product.slug);
  const best = product.offers.find((o) => o.in_stock);
  const buyBox = <BuyBox product={product} onAddToCart={addToCart} onBuyNow={buyNow} feedback={feedback} />;

  return (
    // pb-24 on phones leaves room for the fixed bottom buy bar.
    <div className="mx-auto max-w-shell px-4 pt-5 pb-24 lg:pb-12">
      <Breadcrumbs
        items={[
          { label: "Home", to: "/" },
          { label: "Store", to: "/store" },
          { label: product.platform.name, to: `/store?platform=${product.platform.slug}` },
          { label: product.name },
        ]}
      />

      <div className="mt-5 grid gap-6 lg:grid-cols-[minmax(0,1fr)_300px] lg:gap-8">
        <div className="min-w-0 space-y-8">
          <div className="flex flex-col gap-5 sm:flex-row">
            <div className="relative aspect-[3/4] w-36 shrink-0 self-start overflow-hidden bg-chip sm:w-44">
              {product.image_url && (
                <img
                  src={product.image_url}
                  alt=""
                  width={300}
                  height={400}
                  className={cx("h-full w-full object-cover", !product.in_stock && "opacity-40 grayscale")}
                />
              )}
            </div>
            <div className="min-w-0 flex-1">
              <h1 className="text-2xl leading-tight font-bold md:text-[1.75rem]">{product.name}</h1>
              <div className="mt-5">
                <InfoBlocks product={product} />
              </div>
            </div>
          </div>

          {/* Phones/tablets: the buy box goes right under the title. */}
          <div className="lg:hidden">{buyBox}</div>

          <EditionSwitcher product={product} />

          <section aria-labelledby="about-title">
            <h2 id="about-title" className="mb-2 text-lg font-bold">
              About
            </h2>
            <p className="max-w-prose text-sm leading-relaxed text-ink-soft">{product.description}</p>
          </section>

          <OfferList product={product} onBuy={buyNow} />
        </div>

        {/* Desktop: sticky in the right column, so the price and Buy stay visible while scrolling. */}
        <aside aria-label="Buy" className="hidden lg:block">
          <div className="sticky top-4">{buyBox}</div>
        </aside>
      </div>

      <AlsoLike platformSlug={product.platform.slug} currentSlug={product.slug} />
      <MobileBuyBar offer={best} onBuyNow={buyNow} />
    </div>
  );
}

function ProductNotFound({ slug }: { slug: string }) {
  return (
    <NotFoundPage
      title="Product not found"
      message={
        <>
          There is no product <code className="text-ink-soft">{slug}</code>. It may have been removed, or the link is wrong.
        </>
      }
      actions={
        <>
          <ButtonLink to="/store" className="min-h-11">
            Browse the store
          </ButtonLink>
          <ButtonLink to={`/store?q=${encodeURIComponent(slug.replace(/-/g, " ").slice(0, 60))}`} variant="outlined" className="min-h-11">
            Search for it
          </ButtonLink>
        </>
      }
    />
  );
}

function ProductSkeleton() {
  return (
    // min-h-screen: the footer starts below the fold, so it doesn't jump down when the (taller)
    // product arrives (Lighthouse measured a 0.29 layout shift on desktop before this).
    <div aria-busy="true" aria-label="Loading product" className="mx-auto min-h-screen max-w-shell animate-pulse px-4 py-5 motion-reduce:animate-none">
      <div className="h-3 w-64 rounded-control bg-chip" />
      <div className="mt-5 grid gap-8 lg:grid-cols-[minmax(0,1fr)_300px]">
        <div className="flex gap-5">
          <div className="aspect-[3/4] w-36 shrink-0 bg-chip sm:w-44" />
          <div className="flex-1 space-y-3">
            <div className="h-7 w-3/4 rounded-control bg-chip" />
            <div className="h-7 w-1/2 rounded-control bg-chip" />
            <div className="mt-6 grid gap-4 sm:grid-cols-2">
              {Array.from({ length: 4 }, (_, i) => (
                <div key={i} className="h-10 rounded-control bg-chip" />
              ))}
            </div>
          </div>
        </div>
        <div className="h-64 bg-chip" />
      </div>
    </div>
  );
}
