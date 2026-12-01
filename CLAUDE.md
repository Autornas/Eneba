# CLAUDE.md — project rules for AI sessions

## Purpose
Eneba-style digital-key marketplace built for an internship assignment
(spec: `docs/Eneba Internship Assignment.pdf`). Store with filters, homepage blocks, typo-tolerant
search, product page with seller offers, checkout delivering a key, auth. Depth over breadth.

## Stack
- Frontend: React + TypeScript + Vite + Tailwind v4, React Router, TanStack Query → Vercel
- Backend: Go + chi REST, pgx, goose migrations (embedded, run on startup) → Render (Docker)
- Database: PostgreSQL + `pg_trgm` → Neon
- Vercel rewrites `/api/*` to Render, so the browser sees one origin (first-party cookies, no CORS).

## Run locally
```powershell
docker compose up -d db
cd backend; $env:DATABASE_URL = "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable"; go run ./cmd/api
cd frontend; npm install; npm run dev   # http://localhost:5173, proxies /api → :8080
```

## Tests and checks
- Backend: `cd backend; go vet ./...; go test ./...`
- Frontend: `cd frontend; npm run typecheck; npm run build`
- CI (`.github/workflows/ci.yml`) runs the same on every push/PR.

## Conventions
- Prices are integer cents (`BIGINT` / `int64` / `number`), never floats. Format only in the UI.
- TypeScript is `strict`; no `any` (use `unknown` + narrowing).
- All REST endpoints live under `/api`. JSON in, JSON out; errors as `{"error": "..."}`.
- SQL migrations go in `backend/db/migrations` (goose format, `NNNNN_name.sql`).
  They are embedded via `backend/db/embed.go`. Never edit a migration that has already run; add a new one.
- Go errors are wrapped with context: `fmt.Errorf("load product %d: %w", id, err)`.
  Map domain errors to HTTP status codes only in `internal/httpx`.
- No secrets in code or commits. Config comes from env vars; document new ones in `.env.example`.
- Backend layout: `internal/<feature>/` with handler → service → store. Routes are wired in `internal/server`.
- Frontend layout: `src/features/<feature>/`, shared UI in `src/components`, API calls only via `src/api`.

## Domain model
- Products and offers are separate: one product has many offers from different sellers.
  Price, stock and keys belong to the offer, not the product.

## Workflow
- Make small, focused changes; one concern per commit.
- Explain non-obvious decisions (in the reply, and in docs/architecture.md when architectural; the README keeps a short summary that links there).
- Do not add libraries (Go modules or npm packages) without asking the user first.
- Keep `docs/risks-and-recommendations.txt` checkboxes up to date when an item gets done.
- Chat logs are required deliverables: `node scripts/export-chat-logs.mjs` writes them to `docs/ai-logs/`.
  Personal data goes in the git-ignored `scripts/redact.local.txt`.

## End of every session
Append a short entry to `docs/DEV_LOG.md`: date, what was done, key decisions, open follow-ups.
