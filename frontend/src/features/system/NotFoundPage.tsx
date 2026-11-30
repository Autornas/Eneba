import { ButtonLink } from "../../components/ui/Button";

export function NotFoundPage() {
  return (
    <div className="mx-auto max-w-shell px-4 py-20 text-center">
      <h1 className="text-section font-bold">Page not found</h1>
      <p className="mt-2 text-ink-muted">The page you're looking for doesn't exist.</p>
      <ButtonLink to="/" variant="outlined" className="mt-6">
        Go to homepage
      </ButtonLink>
    </div>
  );
}
