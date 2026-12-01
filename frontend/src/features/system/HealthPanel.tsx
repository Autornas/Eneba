import { useQuery } from "@tanstack/react-query";
import { ApiError } from "../../api/client";
import { getHealth, type Health } from "../../api/health";

// Temporary skeleton check: proves frontend -> /api proxy -> Go -> Postgres works end to end.
export function HealthPanel() {
  const { data, error, isPending, refetch, isFetching } = useQuery({
    queryKey: ["health"],
    queryFn: getHealth,
    retry: 1,
  });

  // A 503 still carries a health body describing what is down.
  const health = data ?? (error instanceof ApiError ? (error.body as Health | undefined) : undefined);

  return (
    <section className="mt-6 max-w-md bg-card p-6 shadow-lg">
      <header className="mb-4 flex items-center justify-between">
        <h2 className="text-lg font-semibold">Backend health</h2>
        <button
          type="button"
          onClick={() => refetch()}
          className="min-h-11 rounded-control bg-buy px-3 py-1 text-sm font-bold text-card hover:brightness-95 disabled:opacity-60 md:min-h-0"
          disabled={isFetching}
        >
          {isFetching ? "Checking…" : "Recheck"}
        </button>
      </header>

      {isPending && <p className="text-white/70">Contacting API… (a sleeping server can take ~30 s)</p>}

      {!isPending && !health && (
        <p className="text-region-local" data-testid="health-error">
          API unreachable: {error?.message}
        </p>
      )}

      {health && (
        <dl className="grid grid-cols-2 gap-y-2 text-sm" data-testid="health-panel">
          <dt className="text-white/60">API</dt>
          <dd className={health.status === "ok" ? "text-accent-text" : "text-region-local"}>{health.status}</dd>
          <dt className="text-white/60">Database</dt>
          <dd className={health.database.ok ? "text-accent-text" : "text-region-local"}>
            {health.database.ok ? `connected (${health.database.latency_ms} ms)` : health.database.error}
          </dd>
          <dt className="text-white/60">Postgres</dt>
          <dd>{health.database.version ?? "—"}</dd>
          <dt className="text-white/60">pg_trgm</dt>
          <dd>{health.database.pg_trgm ? "enabled" : "missing"}</dd>
          <dt className="text-white/60">Uptime</dt>
          <dd>{health.uptime_sec}s</dd>
        </dl>
      )}
    </section>
  );
}
