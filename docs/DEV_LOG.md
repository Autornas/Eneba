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
