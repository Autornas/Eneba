import { Link, useParams } from "react-router";

/** Placeholder until the product page step: product cards already link here. */
export function ProductPlaceholderPage() {
  const { slug } = useParams();
  return (
    <div className="mx-auto max-w-shell px-4 py-16 text-center">
      <h1 className="text-section font-bold">Product page coming soon</h1>
      <p className="mt-2 text-ink-muted">{slug}</p>
      <Link to="/" className="mt-6 inline-block font-bold text-buy hover:underline">
        Back to the homepage
      </Link>
    </div>
  );
}
