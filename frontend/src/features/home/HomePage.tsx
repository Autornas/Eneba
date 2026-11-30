import { HealthPanel } from "../system/HealthPanel";

// Placeholder. Will render the block layout returned by GET /api/home.
export function HomePage() {
  return (
    <div className="px-4 py-12">
      <h1 className="text-center text-3xl font-bold">Eneba Marketplace</h1>
      <p className="mt-2 text-center text-white/70">Skeleton — features coming soon.</p>
      <HealthPanel />
    </div>
  );
}
