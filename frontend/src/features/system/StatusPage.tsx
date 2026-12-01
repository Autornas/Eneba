import { HealthPanel } from "./HealthPanel";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";

/** /status: the end-to-end health check (frontend -> /api -> Go -> Postgres). */
export function StatusPage() {
  useDocumentTitle("API status");
  return (
    <div className="mx-auto max-w-shell px-4 py-10">
      <h1 className="text-section font-bold">System status</h1>
      <HealthPanel />
    </div>
  );
}
