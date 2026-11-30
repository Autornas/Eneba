# Development log

One short entry per AI session, newest at the bottom: what was done, key decisions, open follow-ups.

## 2026-11-30 — Stack review and project skeleton

**Done**
- Reviewed the planned stack against the assignment. Risks and a checklist are in `docs/risks-and-recommendations.txt`.
- Scaffolded the backend: Go + chi, pgx pool, goose migrations embedded and run on startup (enables `pg_trgm`), `GET /api/health` with a DB round-trip, and empty feature packages.
- Scaffolded the frontend: React + TS + Vite + Tailwind v4, React Router, TanStack Query, typed `/api` client and a temporary status panel.
- Added infra: docker-compose Postgres, `render.yaml`, `vercel.json`, CI and keep-warm workflows.
- Added chat-log export (`scripts/export-chat-logs.mjs` → `docs/ai-logs/`) with local redaction.
- Verified end to end locally: browser → Vite proxy → API → Postgres, including the 503 response when the DB is down. The Docker image builds.
- Opened PR #1 (`chore/project-skeleton` → `main`) with Auto-fix on.
- Added `CLAUDE.md` with project rules for AI sessions.

**Key decisions**
- Same-origin API: the Vercel `/api` rewrite and the Vite dev proxy avoid cross-site cookies and CORS (`vercel.app` and `onrender.com` are on the Public Suffix List).
- Migrations run on app startup, because Render's free tier has no pre-deploy command.
- Modular monolith: homepage blocks get their own package, endpoint and table instead of separate services, to avoid multiple cold starts.
- Keep-warm cron against `/api/health` to hide Render free-tier cold starts.

**Follow-ups**
- Replace `REPLACE-WITH-RENDER-SERVICE` in `frontend/vercel.json` after the first deploy.
- Add the Eneba design reference to `docs/` and replace the placeholder color tokens.
- Design the data model (products, offers, sellers, keys).

## 2026-11-30 — First public deployment

**Done**
- Neon project in Frankfurt (`aws-eu-central-1`), Postgres 17. The API ran locally against it using the pooled string from the git-ignored `.env.local`; the startup migration enabled `pg_trgm` there.
- Render: `eneba-api` from `render.yaml`, pinned to `region: frankfurt`. `DATABASE_URL` is set only in Render's env vars. API → DB latency is about 3 ms.
- Vercel: project `eneba` with root `frontend/`. `vercel.json` rewrites `/api/*` to `https://eneba-api-g3pm.onrender.com`.
- Merged PR #1 (`chore/deploy`) instead of changing Vercel's production branch. Render was switched to `main` afterwards.
- Set the `KEEP_WARM_URL` repo variable to `https://eneba-tau.vercel.app/api/health`. The first manual keep-warm run succeeded.
- Verified: `https://eneba-tau.vercel.app/api/health` → 200 `ok` through the rewrite, the status panel is green, and deep links fall back to the SPA.

**Key decisions**
- Skipped the Neon CLI flow (`neon init`/`neon.ts`). It is aimed at JS apps and would add packages; the Go API only needs `DATABASE_URL`.
- The keep-warm ping goes through the Vercel URL, so it also checks the rewrite, not just Render.

**Follow-ups**
- Watch Neon compute hours: keep-warm queries the DB every 10 min, so Neon rarely suspends. If needed, ping a DB-free liveness endpoint instead.
- Delete the merged `chore/deploy` branch.
- Add the Eneba design reference and replace the placeholder color tokens; design the data model.

## 2026-12-01 — Data model and demo seed

**Done**
- Merged PR #2 (deploy wrap-up) first, then branched `feat/data-model` from the updated `main`.
- Designed the full data model; README has a Mermaid ERD with one sentence per relationship.
- Migration `00002_catalog.sql`: platforms, regions, products, sellers, offers, keys, with CHECK/UNIQUE/FK constraints, filter and price indexes, and a trigram GIN index on `products.name`.
- Idempotent demo seed as a startup step (`internal/seed`, `SEED_DEMO_DATA`): 85 products, 6 sellers, 262 offers, 1,904 keys, 24 offers out of stock. Counts are logged on start and identical on a second run.
- Generated SVG covers at `/api/covers/{slug}.svg` for product images.
- Integration tests (`internal/database/dbtest`, fresh DB per test): seed idempotency, sold keys survive a re-seed, all catalog constraints. CI now has a `postgres:17` service.
- Removed the unused sqlc setup.

**Key decisions**
- Each platform/region edition is its own product; offers carry seller prices; `retail_price_cents` lives on the product as the discount baseline.
- Stock is derived from available keys, not stored, so there is no counter to drift.
- The seed is a startup step, not a migration (data evolves, schema migrations are immutable); it uses set-based `INSERT … SELECT FROM unnest() ON CONFLICT DO NOTHING`.
- Images: self-generated SVG covers (user's choice) over hotlinked box art or a placeholder service.
- Query layer: plain pgx over sqlc (user's choice), because dynamic filters are coming.

**Follow-ups**
- Step 3: catalog API (store filters/sort/pagination, product page with offers, trigram search) and UI.
- Later migrations: users/sessions, orders/order_items, home_blocks/banners as in the ERD.
